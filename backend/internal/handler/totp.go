package handler

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"

	"linjinforum/internal/config"
	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// TOTPHandler 二步验证：绑定/解绑 + 验证码免密登录。
// 兼容 Google Authenticator / Microsoft Authenticator 等标准 TOTP 客户端（RFC 6238）。
type TOTPHandler struct {
	db    *gorm.DB
	cfg   *config.Config
	site  *SiteHandler
	guard *totpGuard
}

// NewTOTPHandler 创建二步验证处理器。
func NewTOTPHandler(db *gorm.DB, cfg *config.Config, site *SiteHandler) *TOTPHandler {
	return &TOTPHandler{db: db, cfg: cfg, site: site, guard: newTOTPGuard()}
}

// Setup 生成 TOTP 密钥（未确认前不生效，可重复生成覆盖）。
// 返回 otpauth:// 链接（扫码用）与密钥明文（手动添加用），
// 标签格式：签发方 = 站点名称，账户 = 用户名，验证器中显示为「站点名 (用户名)」。
func (h *TOTPHandler) Setup(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var user model.User
	if err := h.db.First(&user, uid).Error; err != nil {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}
	if user.TOTPEnabled {
		Err(c, http.StatusConflict, "二步验证已启用，如需重新绑定请先解绑")
		return
	}

	issuer := h.site.SiteName()
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: user.Username,
	})
	if err != nil {
		Err(c, http.StatusInternalServerError, "密钥生成失败")
		return
	}
	if err := h.db.Model(&user).Update("totp_secret", key.Secret()).Error; err != nil {
		Err(c, http.StatusInternalServerError, "密钥保存失败")
		return
	}
	OK(c, gin.H{
		"secret":  key.Secret(), // 手动添加用
		"url":     key.URL(),    // otpauth://，前端渲染二维码
		"issuer":  issuer,
		"account": user.Username,
	})
}

type totpCodeReq struct {
	Code string `json:"code" binding:"required,len=6,numeric"`
}

// Confirm 输入验证码确认启用二步验证。
func (h *TOTPHandler) Confirm(c *gin.Context) {
	var req totpCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "请输入 6 位数字验证码")
		return
	}
	uid := middleware.CurrentUserID(c)
	var user model.User
	if err := h.db.First(&user, uid).Error; err != nil {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}
	if user.TOTPSecret == "" {
		Err(c, http.StatusBadRequest, "请先生成密钥")
		return
	}
	if user.TOTPEnabled {
		Err(c, http.StatusConflict, "二步验证已启用")
		return
	}
	if !totp.Validate(req.Code, user.TOTPSecret) {
		Err(c, http.StatusUnprocessableEntity, "验证码不正确，请确认验证器时间同步后重试")
		return
	}
	if err := h.db.Model(&user).Update("totp_enabled", true).Error; err != nil {
		Err(c, http.StatusInternalServerError, "启用失败")
		return
	}
	OK(c, gin.H{"enabled": true})
}

// Disable 输入验证码解绑二步验证。
func (h *TOTPHandler) Disable(c *gin.Context) {
	var req totpCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "请输入 6 位数字验证码")
		return
	}
	uid := middleware.CurrentUserID(c)
	var user model.User
	if err := h.db.First(&user, uid).Error; err != nil {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}
	if !user.TOTPEnabled {
		Err(c, http.StatusBadRequest, "二步验证未启用")
		return
	}
	if !totp.Validate(req.Code, user.TOTPSecret) {
		Err(c, http.StatusUnprocessableEntity, "验证码不正确")
		return
	}
	if err := h.db.Model(&user).Updates(map[string]any{
		"totp_secret": "", "totp_enabled": false,
	}).Error; err != nil {
		Err(c, http.StatusInternalServerError, "解绑失败")
		return
	}
	OK(c, gin.H{"enabled": false})
}

type totpLoginReq struct {
	Username string `json:"username" binding:"required"`
	Code     string `json:"code" binding:"required,len=6,numeric"`
}

// Login 用户名 + 动态验证码免密登录。
func (h *TOTPHandler) Login(c *gin.Context) {
	var req totpLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "请输入用户名和 6 位数字验证码")
		return
	}
	username := strings.TrimSpace(req.Username)

	// 防爆破：同一用户名连续失败限速
	if !h.guard.allow(username) {
		Err(c, http.StatusTooManyRequests, "尝试过于频繁，请 5 分钟后再试")
		return
	}

	var user model.User
	err := h.db.Where("username = ?", username).First(&user).Error
	if err != nil || !user.TOTPEnabled || !totp.Validate(req.Code, user.TOTPSecret) {
		h.guard.recordFail(username)
		// 统一错误信息，避免探测用户名/绑定状态
		Err(c, http.StatusUnauthorized, "用户名或验证码错误")
		return
	}
	// 防重放：同一时间窗内已用过的验证码拒绝
	if !h.guard.markUsed(user.ID, req.Code) {
		Err(c, http.StatusUnauthorized, "该验证码已使用，请等待下一个验证码")
		return
	}
	if user.Status == model.UserBanned {
		Err(c, http.StatusForbidden, "账号已被封禁，请联系管理员")
		return
	}

	auth := &AuthHandler{db: h.db, cfg: h.cfg}
	token, err := auth.issueToken(&user)
	if err != nil {
		Err(c, http.StatusInternalServerError, "签发登录凭证失败")
		return
	}
	h.guard.reset(username)
	OK(c, gin.H{"token": token, "user": user.Public()})
}

// ---- 防爆破 / 防重放（进程内状态，单实例部署适用）----

type totpGuard struct {
	mu       sync.Mutex
	fails    map[string][]time.Time // username -> 失败时间点
	lastCode map[uint]string        // userID -> 最近成功使用的验证码
}

func newTOTPGuard() *totpGuard {
	return &totpGuard{fails: map[string][]time.Time{}, lastCode: map[uint]string{}}
}

const (
	totpMaxFails    = 5
	totpFailWindow  = 5 * time.Minute
)

func (g *totpGuard) allow(username string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	recent := g.recentFailsLocked(username)
	g.fails[username] = recent
	return len(recent) < totpMaxFails
}

func (g *totpGuard) recordFail(username string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.fails[username] = append(g.recentFailsLocked(username), time.Now())
}

func (g *totpGuard) reset(username string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.fails, username)
}

// markUsed 记录验证码使用；重复使用返回 false。
func (g *totpGuard) markUsed(userID uint, code string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.lastCode[userID] == code {
		return false
	}
	g.lastCode[userID] = code
	return true
}

func (g *totpGuard) recentFailsLocked(username string) []time.Time {
	cutoff := time.Now().Add(-totpFailWindow)
	var recent []time.Time
	for _, t := range g.fails[username] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	return recent
}
