package model

import "time"

// Board 版块表。
type Board struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Slug        string    `gorm:"size:64;uniqueIndex;not null" json:"slug"`
	Description string    `gorm:"size:255" json:"description"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	ThreadCount int       `gorm:"default:0" json:"thread_count"`
	PostCount   int       `gorm:"default:0" json:"post_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
