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

// SiteName 返回当前站点名称（后台设置优先，回退环境变量默认值）。
func (h *SiteHandler) SiteName() string {
	return settings.Get(h.db, model.SettingSiteName, h.cfg.AppName)
}

// Info 公开站点信息：站点名 + 可用的第三方登录方式。
func (h *SiteHandler) Info(c *gin.Context) {
	OK(c, gin.H{
		"site_name": h.SiteName(),
		"oauth": gin.H{
			"github": h.cfg.OAuthGitHubClientID != "" && h.cfg.OAuthGitHubClientSecret != "",
			"google": h.cfg.OAuthGoogleClientID != "" && h.cfg.OAuthGoogleClientSecret != "",
			"telegram": gin.H{
				"enabled": h.cfg.TelegramBotToken != "" && h.cfg.TelegramBotName != "",
				"bot":     h.cfg.TelegramBotName,
			},
		},
	})
}
