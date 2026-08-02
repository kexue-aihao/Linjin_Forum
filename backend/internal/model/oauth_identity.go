package model

import "time"

// OAuthIdentity 第三方账号绑定：一个论坛账号可绑定多个提供商身份。
type OAuthIdentity struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	Provider    string    `gorm:"size:16;not null;uniqueIndex:uniq_provider_uid" json:"provider"` // github / google / telegram
	ProviderUID string    `gorm:"size:128;not null;uniqueIndex:uniq_provider_uid" json:"provider_uid"`
	DisplayName string    `gorm:"size:128" json:"display_name"` // 提供商侧的昵称/登录名（展示用）
	CreatedAt   time.Time `json:"created_at"`
}
