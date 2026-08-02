package model

import "time"

// Setting 站点级键值配置（如站点名称），管理员可在后台修改。
type Setting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 预定义配置键。
const (
	SettingSiteName = "site_name"
)
