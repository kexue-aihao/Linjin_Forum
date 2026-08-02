package model

import "time"

// Tag 标签表。
type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:32;uniqueIndex;not null" json:"name"`
	Slug      string    `gorm:"size:64" json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}
