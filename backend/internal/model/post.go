package model

import (
	"time"

	"gorm.io/gorm"
)

// Post 楼层/评论表。ParentID = 0 表示顶层楼层，>0 表示对某楼层的嵌套回复。
type Post struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	ThreadID    uint           `gorm:"not null;index" json:"thread_id"`
	AuthorID    uint           `gorm:"not null;index" json:"author_id"`
	ParentID    uint           `gorm:"default:0;index" json:"parent_id"`
	Content     string         `gorm:"type:text;not null" json:"content"`
	ContentHTML string         `gorm:"type:text" json:"content_html"`
	LikeCount   int            `gorm:"default:0" json:"like_count"`
	Author      *User          `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Replies     []Post         `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
