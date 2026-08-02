package model

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

type UserStatus string

const (
	UserActive UserStatus = "active"
	UserBanned UserStatus = "banned"
)

// User 用户表。
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"size:32;uniqueIndex;not null" json:"username"`
	Email        string         `gorm:"size:255;uniqueIndex;not null" json:"-"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Nickname     string         `gorm:"size:64" json:"nickname"`
	Avatar       string         `gorm:"size:512" json:"avatar"`
	Bio          string         `gorm:"size:500" json:"bio"`
	Role         UserRole       `gorm:"size:16;default:user;not null" json:"role"`
	Status       UserStatus     `gorm:"size:16;default:active;not null" json:"status"`
	ThreadCount  int            `gorm:"default:0" json:"thread_count"`
	PostCount    int            `gorm:"default:0" json:"post_count"`
	Points       int            `gorm:"not null;default:0" json:"points"` // 签到积分（可用于帖子加热）
	TOTPSecret   string         `gorm:"size:64" json:"-"`                        // TOTP 密钥（绑定中/已启用）
	TOTPEnabled  bool           `gorm:"default:false" json:"totp_enabled"`       // 二步验证已启用
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// Public 返回脱敏后的公开用户信息（不含邮箱与密码）。
func (u *User) Public() *User {
	if u == nil {
		return nil
	}
	return &User{
		ID:          u.ID,
		Username:    u.Username,
		Nickname:    u.Nickname,
		Avatar:      u.Avatar,
		Bio:         u.Bio,
		Role:        u.Role,
		Status:      u.Status,
		ThreadCount: u.ThreadCount,
		PostCount:   u.PostCount,
		Points:      u.Points,
		TOTPEnabled: u.TOTPEnabled,
		CreatedAt:   u.CreatedAt,
	}
}
