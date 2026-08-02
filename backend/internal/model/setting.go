package model

import "time"

// Setting 站点级键值配置（如站点名称），管理员可在后台修改。
type Setting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 预定义配置键。除站点名外，读取时均以站点设置优先、环境变量回退。
const (
	SettingSiteName    = "site_name"
	SettingExternalURL = "external_url" // 站点对外地址（OAuth 回调等）

	// SMTP 邮件服务
	SettingSMTPHost    = "smtp_host"
	SettingSMTPPort    = "smtp_port"
	SettingSMTPUser    = "smtp_user"
	SettingSMTPPass    = "smtp_pass"
	SettingSMTPFrom    = "smtp_from"
	SettingSMTPTLS     = "smtp_tls"     // ssl | starttls | none
	SettingEmailVerify = "email_verify" // "true" 时注册需邮箱验证码

	// 第三方登录
	SettingOAuthGitHubID     = "oauth_github_client_id"
	SettingOAuthGitHubSecret = "oauth_github_client_secret"
	SettingOAuthGoogleID     = "oauth_google_client_id"
	SettingOAuthGoogleSecret = "oauth_google_client_secret"
	SettingTelegramToken     = "telegram_bot_token"
	SettingTelegramName      = "telegram_bot_name"
)
