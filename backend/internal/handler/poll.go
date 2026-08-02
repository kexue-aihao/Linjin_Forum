package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// PollHandler 投票相关接口。
type PollHandler struct {
	db *gorm.DB
}

// NewPollHandler 创建投票处理器。
func NewPollHandler(db *gorm.DB) *PollHandler {
	return &PollHandler{db: db}
}

// pollCreateReq 发帖时附带的投票参数。
type pollCreateReq struct {
	Question     string   `json:"question"`
	Options      []string `json:"options"`
	MaxChoices   int      `json:"max_choices"`
	DurationDays int      `json:"duration_days"`
}

// buildPoll 校验投票参数并构造模型（ThreadID 由调用方回填）。
// 校验失败返回用户可读的错误消息。
func buildPoll(req *pollCreateReq) (*model.Poll, string) {
	question := strings.TrimSpace(req.Question)
	if utf8.RuneCountInString(question) > 200 {
		return nil, "投票主题最多 200 字"
	}

	seen := make(map[string]bool)
	var labels []string
	for _, raw := range req.Options {
		label := strings.TrimSpace(raw)
		if label == "" {
			continue
		}
		if utf8.RuneCountInString(label) > 100 {
			return nil, "单个投票选项最多 100 字"
		}
		if seen[label] {
			return nil, "投票选项不能重复"
		}
		seen[label] = true
		labels = append(labels, label)
	}
	if len(labels) < 2 {
		return nil, "投票至少需要 2 个选项"
	}
	if len(labels) > 20 {
		return nil, "投票选项最多 20 个"
	}

	maxChoices := req.MaxChoices
	if maxChoices <= 0 {
		maxChoices = 1
	}
	if maxChoices > len(labels) {
		return nil, "每人可选数量不能超过选项数"
	}
	if req.DurationDays < 0 || req.DurationDays > 365 {
		return nil, "投票期限需在 0-365 天之间（0 表示长期有效）"
	}

	poll := &model.Poll{Question: question, MaxChoices: maxChoices}
	if req.DurationDays > 0 {
		endsAt := time.Now().Add(time.Duration(req.DurationDays) * 24 * time.Hour)
		poll.EndsAt = &endsAt
	}
	for i, label := range labels {
		poll.Options = append(poll.Options, model.PollOption{Label: label, Position: i})
	}
	return poll, ""
}

// auditTexts 返回投票中需要过审计的用户文本（主题 + 各选项）。
func (r *pollCreateReq) auditTexts() []string {
	return append([]string{r.Question}, r.Options...)
}

type voteReq struct {
	OptionIDs []uint `json:"option_ids" binding:"required,min=1,max=20"`
}

// Vote 对帖子的投票进行投票（登录用户，一人一次，不可撤销）。
func (h *PollHandler) Vote(c *gin.Context) {
	threadID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var req voteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "请至少选择一个投票选项")
		return
	}
	uid := middleware.CurrentUserID(c)

	var poll model.Poll
	if err := h.db.Preload("Options").Where("thread_id = ?", threadID).First(&poll).Error; err != nil {
		Err(c, http.StatusNotFound, "该帖子没有投票")
		return
	}
	if poll.IsEnded() {
		Err(c, http.StatusUnprocessableEntity, "投票已截止")
		return
	}

	// 去重并校验选项归属
	valid := make(map[uint]bool, len(poll.Options))
	for _, o := range poll.Options {
		valid[o.ID] = true
	}
	dedup := make(map[uint]bool, len(req.OptionIDs))
	var optionIDs []uint
	for _, id := range req.OptionIDs {
		if !valid[id] {
			Err(c, http.StatusUnprocessableEntity, "包含无效的投票选项")
			return
		}
		if dedup[id] {
			continue
		}
		dedup[id] = true
		optionIDs = append(optionIDs, id)
	}
	if len(optionIDs) > poll.MaxChoices {
		Err(c, http.StatusUnprocessableEntity, fmt.Sprintf("最多只能选择 %d 项", poll.MaxChoices))
		return
	}

	var voted int64
	h.db.Model(&model.PollVote{}).Where("poll_id = ? AND user_id = ?", poll.ID, uid).Count(&voted)
	if voted > 0 {
		Err(c, http.StatusConflict, "你已经投过票了")
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		for _, oid := range optionIDs {
			if err := tx.Create(&model.PollVote{PollID: poll.ID, OptionID: oid, UserID: uid}).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.PollOption{}).Where("id = ?", oid).
				UpdateColumn("vote_count", gorm.Expr("vote_count + 1")).Error; err != nil {
				return err
			}
		}
		return tx.Model(&model.Poll{}).Where("id = ?", poll.ID).
			UpdateColumn("voter_count", gorm.Expr("voter_count + 1")).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			Err(c, http.StatusConflict, "你已经投过票了")
			return
		}
		Err(c, http.StatusInternalServerError, "投票失败")
		return
	}

	fresh := loadPollByThread(h.db, uint(threadID), uid)
	if fresh == nil {
		Err(c, http.StatusInternalServerError, "投票失败")
		return
	}
	OK(c, fresh)
}

// loadPollByThread 加载帖子的投票（选项按位置有序）并填充动态状态；无投票返回 nil。
func loadPollByThread(db *gorm.DB, threadID, uid uint) *model.Poll {
	var poll model.Poll
	err := db.Preload("Options", orderPollOptions).
		Where("thread_id = ?", threadID).First(&poll).Error
	if err != nil {
		return nil
	}
	attachPollState(db, &poll, uid)
	return &poll
}

// orderPollOptions 选项按创建时的排列顺序返回。
func orderPollOptions(db *gorm.DB) *gorm.DB {
	return db.Order("position asc, id asc")
}

// attachPollState 填充投票的动态状态：是否截止、当前用户已投的选项。
func attachPollState(db *gorm.DB, poll *model.Poll, uid uint) {
	if poll == nil {
		return
	}
	poll.Ended = poll.IsEnded()
	if uid == 0 {
		return
	}
	var ids []uint
	db.Model(&model.PollVote{}).
		Where("poll_id = ? AND user_id = ?", poll.ID, uid).
		Order("option_id asc").Pluck("option_id", &ids)
	if ids == nil {
		ids = []uint{}
	}
	poll.MyOptionIDs = ids
}
