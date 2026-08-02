package model

import "time"

// AuditRule 内容审计规则：正则命中即拒绝发布。
type AuditRule struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Pattern   string    `gorm:"size:512;not null" json:"pattern"` // Go 正则表达式
	Note      string    `gorm:"size:128" json:"note"`             // 规则说明（拒绝时展示给用户）
	Enabled   bool      `gorm:"default:true;index" json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
