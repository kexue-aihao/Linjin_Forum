package model

import "time"

// CheckIn 每日签到记录（每用户每天一条，随机获得 1-10 积分）。
// Day 为 UTC+8（中国标准时间）日期，格式 YYYY-MM-DD。
type CheckIn struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_checkin_user_day" json:"user_id"`
	Day       string    `gorm:"size:10;not null;uniqueIndex:idx_checkin_user_day" json:"day"`
	Points    int       `gorm:"not null" json:"points"`
	CreatedAt time.Time `json:"created_at"`
}

// HeatRecord 帖子加热记录（消耗积分，1 积分 = 1 热度）。
type HeatRecord struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ThreadID  uint      `gorm:"not null;index" json:"thread_id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Points    int       `gorm:"not null" json:"points"`
	CreatedAt time.Time `json:"created_at"`
}
