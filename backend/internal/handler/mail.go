package handler

import (
	"crypto/subtle"
	"fmt"
	mathrand "math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/config"
	"linjinforum/internal/mail"
	"linjinforum/internal/model"
	"linjinforum/internal/settings"
)

// MailHandler 邮件相关：注册邮箱验证码 + 管理员测试发信。
type MailHandler struct {
	db   *gorm.DB
	cfg  *config.Config
	site *SiteHandler
}

// NewMailHandler 创建邮件处理器。
func NewMailHandler(db *gorm.DB, cfg *config.Config, site *SiteHandler) *MailHandler {
	return &MailHandler{db: db, cfg: cfg, site: site}
}

// smtpConfig 从站点设置读取 SMTP 配置。
func (h *MailHandler) smtpConfig() mail.Config {
	port, _ := strconv.Atoi(settings.Get(h.db, model.SettingSMTPPort, "465"))
	return mail.Config{
		Host:     settings.Get(h.db, model.SettingSMTPHost, ""),
		Port:     port,
		Username: settings.Get(h.db, model.SettingSMTPUser, ""),
		Password: settings.Get(h.db, model.SettingSMTPPass, ""),
		From:     settings.Get(h.db, model.SettingSMTPFrom, ""),
		TLS:      settings.Get(h.db, model.SettingSMTPTLS, "ssl"),
	}
}

type emailCodeReq struct {
	Email string `json:"email" binding:"required,email,max=255"`
}

// SendEmailCode 发送注册邮箱验证码（POST /auth/email-code，仅站点开启邮箱验证时可用）。
func (h *MailHandler) SendEmailCode(c *gin.Context) {
	if settings.Get(h.db, model.SettingEmailVerify, "") != "true" {
		Err(c, http.StatusNotFound, "站点未开启邮箱验证")
		return
	}
	var req emailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "邮箱格式不正确")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var cnt int64
	h.db.Model(&model.User{}).Where("email = ?", email).Count(&cnt)
	if cnt > 0 {
		Err(c, http.StatusConflict, "该邮箱已被注册")
		return
	}

	smtpCfg := h.smtpConfig()
	if !smtpCfg.Configured() {
		Err(c, http.StatusServiceUnavailable, "站点未配置邮件服务，请联系管理员")
		return
	}

	code, limitMsg := mailCodes.begin(email)
	if limitMsg != "" {
		Err(c, http.StatusTooManyRequests, limitMsg)
		return
	}

	site := h.site.SiteName()
	subject := fmt.Sprintf("【%s】邮箱验证码", site)
	body := fmt.Sprintf("您正在注册 %s，验证码：%s\r\n\r\n验证码 10 分钟内有效。如非本人操作，请忽略本邮件。", site, code)
	if err := mail.Send(smtpCfg, email, subject, body); err != nil {
		Err(c, http.StatusInternalServerError, "邮件发送失败："+err.Error())
		return
	}
	OK(c, gin.H{"sent": true})
}

// TestMail 管理员测试 SMTP 配置（POST /admin/settings/test-mail）。
func (h *MailHandler) TestMail(c *gin.Context) {
	var req struct {
		To string `json:"to" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "请填写有效的收件邮箱")
		return
	}
	smtpCfg := h.smtpConfig()
	if !smtpCfg.Configured() {
		Err(c, http.StatusBadRequest, "请先保存 SMTP 配置（服务器 / 端口 / 发件地址）")
		return
	}
	site := h.site.SiteName()
	err := mail.Send(smtpCfg, req.To,
		fmt.Sprintf("【%s】SMTP 配置测试", site),
		"这是一封测试邮件，收到即说明站点邮件服务配置成功。")
	if err != nil {
		Err(c, http.StatusInternalServerError, "发送失败："+err.Error())
		return
	}
	OK(c, gin.H{"sent": true})
}

// verifyEmailCode 校验并消费注册验证码（供注册流程调用）。
func verifyEmailCode(email, code string) bool {
	return mailCodes.verify(email, code)
}

// ---- 验证码存储（内存实现；容器单实例部署，重启后未使用的验证码失效属预期行为）----

type mailCodeEntry struct {
	code      string
	expires   time.Time
	lastSent  time.Time
	windowAt  time.Time // 小时级发送窗口起点
	sendCount int       // 窗口内发送次数
	attempts  int       // 校验失败次数
}

type mailCodeStore struct {
	mu    sync.Mutex
	items map[string]*mailCodeEntry
}

var mailCodes = &mailCodeStore{items: map[string]*mailCodeEntry{}}

// begin 频控检查通过后生成并记录新验证码；返回 (code, 限流提示)。
func (s *mailCodeStore) begin(email string) (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()

	// 懒清理，防止长期运行内存膨胀
	if len(s.items) > 1000 {
		for k, e := range s.items {
			if now.After(e.expires) && now.Sub(e.windowAt) >= time.Hour {
				delete(s.items, k)
			}
		}
	}

	e := s.items[email]
	if e != nil {
		if now.Sub(e.lastSent) < time.Minute {
			return "", "发送太频繁，请 1 分钟后再试"
		}
		if now.Sub(e.windowAt) < time.Hour && e.sendCount >= 5 {
			return "", "发送次数过多，请 1 小时后再试"
		}
	}
	if e == nil || now.Sub(e.windowAt) >= time.Hour {
		e = &mailCodeEntry{windowAt: now}
		s.items[email] = e
	}
	e.code = fmt.Sprintf("%06d", mathrand.IntN(1000000))
	e.expires = now.Add(10 * time.Minute)
	e.lastSent = now
	e.sendCount++
	e.attempts = 0
	return e.code, ""
}

// verify 校验验证码：过期/超过 5 次错误尝试即作废，成功后立即消费。
func (s *mailCodeStore) verify(email, code string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.items[email]
	if e == nil || e.code == "" || time.Now().After(e.expires) {
		return false
	}
	e.attempts++
	if e.attempts > 5 {
		delete(s.items, email)
		return false
	}
	if subtle.ConstantTimeCompare([]byte(e.code), []byte(code)) != 1 {
		return false
	}
	delete(s.items, email)
	return true
}
