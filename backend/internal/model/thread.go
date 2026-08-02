package model

import (
	"time"

	"gorm.io/gorm"
)

type ThreadStatus string

const (
	ThreadNormal ThreadStatus = "normal"
	ThreadLocked ThreadStatus = "locked"
)

// Thread 帖子表。
type Thread struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	BoardID       uint           `gorm:"not null;index" json:"board_id"`
	AuthorID      uint           `gorm:"not null;index" json:"author_id"`
	Title         string         `gorm:"size:200;not null" json:"title"`
	Content       string         `gorm:"type:text;not null" json:"content"`
	ContentHTML   string         `gorm:"type:text" json:"content_html"`
	IsPinned      bool           `gorm:"default:false;index" json:"is_pinned"`
	IsEssence     bool           `gorm:"default:false" json:"is_essence"`
	IsFeatured    bool           `gorm:"default:false;index" json:"is_featured"` // 官方收录
	HeatCount     int            `gorm:"not null;default:0" json:"heat_count"`   // 热度（用户消耗积分加热）
	ViewCount     int            `gorm:"default:0" json:"view_count"`
	LikeCount     int            `gorm:"default:0" json:"like_count"`
	ReplyCount    int            `gorm:"default:0" json:"reply_count"`
	LastRepliedAt *time.Time     `json:"last_replied_at"`
	Status        ThreadStatus   `gorm:"size:16;default:normal;not null" json:"status"`
	Author        *User          `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Board         *Board         `gorm:"foreignKey:BoardID" json:"board,omitempty"`
	Tags          []Tag          `gorm:"many2many:thread_tags" json:"tags,omitempty"`
	Poll          *Poll          `gorm:"foreignKey:ThreadID" json:"poll,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
