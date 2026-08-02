package handler

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/config"
	"linjinforum/internal/model"
	"linjinforum/internal/settings"
)

// SiteHandler 站点公开信息。
type SiteHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

// NewSiteHandler 创建站点信息处理器。
func NewSiteHandler(db *gorm.DB, cfg *config.Config) *SiteHandler {
	return &SiteHandler{db: db, cfg: cfg}
}

// opt 读取动态配置：站点设置优先，回退环境变量默认值。
func (h *SiteHandler) opt(key, fallback string) string {
	return settings.Get(h.db, key, fallback)
}

// SiteName 返回当前站点名称。
func (h *SiteHandler) SiteName() string {
	return h.opt(model.SettingSiteName, h.cfg.AppName)
}

// Info 公开站点信息：站点名 + 可用的第三方登录方式 + 是否开启注册邮箱验证。
func (h *SiteHandler) Info(c *gin.Context) {
	telegramName := h.opt(model.SettingTelegramName, h.cfg.TelegramBotName)
	OK(c, gin.H{
		"site_name":    h.SiteName(),
		"email_verify": h.opt(model.SettingEmailVerify, "") == "true",
		"oauth": gin.H{
			"github": h.opt(model.SettingOAuthGitHubID, h.cfg.OAuthGitHubClientID) != "" &&
				h.opt(model.SettingOAuthGitHubSecret, h.cfg.OAuthGitHubClientSecret) != "",
			"google": h.opt(model.SettingOAuthGoogleID, h.cfg.OAuthGoogleClientID) != "" &&
				h.opt(model.SettingOAuthGoogleSecret, h.cfg.OAuthGoogleClientSecret) != "",
			"telegram": gin.H{
				"enabled": h.opt(model.SettingTelegramToken, h.cfg.TelegramBotToken) != "" && telegramName != "",
				"bot":     telegramName,
			},
		},
	})
}
