package model

import "time"

// Message 私信表。会话按 (sender_id, receiver_id) 用户对聚合。
type Message struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	SenderID   uint      `gorm:"not null;index" json:"sender_id"`
	ReceiverID uint      `gorm:"not null;index" json:"receiver_id"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	IsRead     bool      `gorm:"default:false;index" json:"is_read"`
	Sender     *User     `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
