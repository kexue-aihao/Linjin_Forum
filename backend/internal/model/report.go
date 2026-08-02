package model

import "time"

type ReportStatus string

const (
	ReportPending   ReportStatus = "pending"   // 待处理
	ReportResolved  ReportStatus = "resolved"  // 已处理（内容被删除）
	ReportDismissed ReportStatus = "dismissed" // 已忽略（举报不成立）
)

type ReportTargetType string

const (
	ReportTargetThread ReportTargetType = "thread"
	ReportTargetPost   ReportTargetType = "post"
)

// Report 内容举报记录。同一用户对同一目标仅可举报一次。
type Report struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	ReporterID uint             `gorm:"not null;index;uniqueIndex:uniq_reporter_target" json:"reporter_id"`
	TargetType ReportTargetType `gorm:"size:16;not null;uniqueIndex:uniq_reporter_target" json:"target_type"`
	TargetID   uint             `gorm:"not null;index;uniqueIndex:uniq_reporter_target" json:"target_id"`
	Reason     string           `gorm:"size:500;not null" json:"reason"`
	Status     ReportStatus     `gorm:"size:16;default:pending;index" json:"status"`
	HandledBy  uint             `json:"handled_by"` // 处理人（管理员）
	HandledAt  *time.Time       `json:"handled_at"`
	Reporter   *User            `gorm:"foreignKey:ReporterID" json:"reporter,omitempty"`
	CreatedAt  time.Time        `json:"created_at"`
}
