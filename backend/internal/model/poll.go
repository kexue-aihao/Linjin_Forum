package model

import "time"

// Poll 投票（附属于帖子，一帖最多一个，随帖创建后不可修改）。
type Poll struct {
	ID         uint         `gorm:"primaryKey" json:"id"`
	ThreadID   uint         `gorm:"not null;uniqueIndex" json:"thread_id"`
	Question   string       `gorm:"size:200" json:"question"`
	MaxChoices int          `gorm:"not null;default:1" json:"max_choices"`
	EndsAt     *time.Time   `json:"ends_at"`
	VoterCount int          `gorm:"not null;default:0" json:"voter_count"`
	Options    []PollOption `gorm:"foreignKey:PollID" json:"options,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`

	// 以下为按请求计算的动态状态，不入库。
	// MyOptionIDs：未登录为 null，已登录未投票为 []，已投票为选项 ID 列表。
	Ended       bool   `gorm:"-" json:"ended"`
	MyOptionIDs []uint `gorm:"-" json:"my_option_ids"`
}

// IsEnded 判断投票是否已过截止时间（EndsAt 为空表示长期有效）。
func (p *Poll) IsEnded() bool {
	return p.EndsAt != nil && time.Now().After(*p.EndsAt)
}

// PollOption 投票选项。
type PollOption struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	PollID    uint   `gorm:"not null;index" json:"poll_id"`
	Label     string `gorm:"size:100;not null" json:"label"`
	Position  int    `gorm:"not null;default:0" json:"position"`
	VoteCount int    `gorm:"not null;default:0" json:"vote_count"`
}

// PollVote 投票记录。唯一索引兜底同一用户对同一选项重复投票；
// 「一人一次」由应用层在写入前校验（多选场景一次提交多行）。
type PollVote struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PollID    uint      `gorm:"not null;index;uniqueIndex:idx_poll_vote_unique" json:"poll_id"`
	OptionID  uint      `gorm:"not null;uniqueIndex:idx_poll_vote_unique" json:"option_id"`
	UserID    uint      `gorm:"not null;index;uniqueIndex:idx_poll_vote_unique" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}
