package model

import "time"

type LikeTargetType string

const (
	LikeTargetThread LikeTargetType = "thread"
	LikeTargetPost   LikeTargetType = "post"
)

// Like 点赞表（多态：帖子 / 楼层评论）。
type Like struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null;uniqueIndex:idx_like_unique" json:"user_id"`
	TargetType LikeTargetType `gorm:"size:16;not null;uniqueIndex:idx_like_unique" json:"target_type"`
	TargetID   uint           `gorm:"not null;uniqueIndex:idx_like_unique" json:"target_id"`
	CreatedAt  time.Time      `json:"created_at"`
}
