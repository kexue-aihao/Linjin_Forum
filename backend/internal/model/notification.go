package model

import "time"

type NotificationType string

const (
	NotifyReply   NotificationType = "reply"   // 收到回复
	NotifyLike    NotificationType = "like"    // 被点赞
	NotifyMessage NotificationType = "message" // 收到私信
	NotifyHeat    NotificationType = "heat"    // 帖子被加热
	NotifySystem  NotificationType = "system"  // 系统通知
)

// Notification 站内通知表。
type Notification struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	UserID    uint             `gorm:"not null;index" json:"user_id"` // 接收者
	Type      NotificationType `gorm:"size:16;not null" json:"type"`
	ActorID   uint             `gorm:"index" json:"actor_id"` // 触发者（0 = 系统）
	ThreadID  uint             `json:"thread_id"`
	PostID    uint             `json:"post_id"`
	Content   string           `gorm:"size:255" json:"content"`
	IsRead    bool             `gorm:"default:false;index" json:"is_read"`
	Actor     *User            `gorm:"foreignKey:ActorID" json:"actor,omitempty"`
	Thread    *Thread          `gorm:"foreignKey:ThreadID" json:"thread,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}
