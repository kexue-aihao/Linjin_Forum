package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"linjinforum/internal/config"
	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
	"linjinforum/internal/settings"
)

// AuthHandler 用户认证相关接口。
type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

// NewAuthHandler 创建认证处理器。
func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

type registerReq struct {
	Username  string `json:"username" binding:"required,min=2,max=32"`
	Email     string `json:"email" binding:"required,email,max=255"`
	Password  string `json:"password" binding:"required"`
	EmailCode string `json:"email_code"` // 站点开启邮箱验证时必填
}

// 密码策略：至少 64 个字符（高强度随机串），且不超过 bcrypt 的 72 字节上限。
const (
	passwordMinChars = 64
	passwordMaxBytes = 72
)

// validatePassword 校验密码策略，返回面向用户的错误信息（空串表示通过）。
func validatePassword(pw string) string {
	if len([]rune(pw)) < passwordMinChars {
		return "密码长度不能少于 64 个字符，请使用「生成安全密码」按钮生成"
	}
	if len(pw) > passwordMaxBytes {
		return "密码超过 72 字节上限，请使用字母数字符号组合（避免多字节字符）"
	}
	return ""
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册，成功后直接签发 JWT。
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if msg := validatePassword(req.Password); msg != "" {
		Err(c, http.StatusBadRequest, msg)
		return
	}

	var count int64
	if err := h.db.Model(&model.User{}).
		Where("username = ? OR email = ?", req.Username, req.Email).
		Count(&count).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if count > 0 {
		Err(c, http.StatusConflict, "用户名或邮箱已被注册")
		return
	}

	// 站点开启邮箱验证时校验验证码（校验成功即消费，放在重复检查之后避免白白烧码）
	if settings.Get(h.db, model.SettingEmailVerify, "") == "true" {
		if !verifyEmailCode(req.Email, strings.TrimSpace(req.EmailCode)) {
			Err(c, http.StatusUnprocessableEntity, "邮箱验证码错误或已过期")
			return
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// 管理员引导：开启 FORUM_ADMIN_BOOTSTRAP 时，站点首个注册用户自动成为管理员
	role := model.RoleUser
	if h.cfg.AdminBootstrap {
		var userCount int64
		if err := h.db.Model(&model.User{}).Count(&userCount).Error; err == nil && userCount == 0 {
			role = model.RoleAdmin
		}
	}

	user := model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
		Nickname:     req.Username,
		Role:         role,
		Status:       model.UserActive,
	}
	if err := h.db.Create(&user).Error; err != nil {
		Err(c, http.StatusInternalServerError, "注册失败，请稍后重试")
		return
	}

	token, err := h.issueToken(&user)
	if err != nil {
		Err(c, http.StatusInternalServerError, "签发登录凭证失败")
		return
	}
	Created(c, gin.H{"token": token, "user": user.Public()})
}

// Login 用户登录。
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法")
		return
	}

	var user model.User
	err := h.db.Where("username = ?", strings.TrimSpace(req.Username)).First(&user).Error
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		// 统一错误信息，避免用户名枚举
		Err(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if user.Status == model.UserBanned {
		Err(c, http.StatusForbidden, "账号已被封禁，请联系管理员")
		return
	}

	token, err := h.issueToken(&user)
	if err != nil {
		Err(c, http.StatusInternalServerError, "签发登录凭证失败")
		return
	}
	OK(c, gin.H{"token": token, "user": user.Public()})
}

// Me 返回当前登录用户信息。
func (h *AuthHandler) Me(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var user model.User
	if err := h.db.First(&user, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			Err(c, http.StatusNotFound, "用户不存在")
			return
		}
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	OK(c, user.Public())
}

func (h *AuthHandler) issueToken(u *model.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": string(u.Role),
		"iat":  now.Unix(),
		"exp":  now.Add(h.cfg.JWTExpire()).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(h.cfg.JWTSecret))
}
