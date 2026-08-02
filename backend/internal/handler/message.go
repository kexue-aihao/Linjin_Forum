package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// MessageHandler 私信接口。
type MessageHandler struct {
	db *gorm.DB
}

// NewMessageHandler 创建私信处理器。
func NewMessageHandler(db *gorm.DB) *MessageHandler {
	return &MessageHandler{db: db}
}

// conversation 会话摘要：对方用户 + 最后一条消息 + 未读数。
type conversation struct {
	User        *model.User   `json:"user"`
	LastMessage model.Message `json:"last_message"`
	Unread      int64         `json:"unread"`
}

// Conversations 会话列表（按最后消息倒序）。
func (h *MessageHandler) Conversations(c *gin.Context) {
	uid := middleware.CurrentUserID(c)

	// 每个会话（用户对）取最后一条消息
	var lastMsgs []model.Message
	err := h.db.Raw(`
		SELECT m.* FROM messages m
		JOIN (
			SELECT MAX(id) AS max_id FROM messages
			WHERE sender_id = ? OR receiver_id = ?
			GROUP BY CASE WHEN sender_id = ? THEN receiver_id ELSE sender_id END
		) t ON t.max_id = m.id
		ORDER BY m.id DESC`, uid, uid, uid).Scan(&lastMsgs).Error
	if err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// 各会话未读数（对方发给我且未读）
	type unreadRow struct {
		SenderID uint
		Cnt      int64
	}
	var unreadRows []unreadRow
	h.db.Model(&model.Message{}).
		Select("sender_id, COUNT(*) AS cnt").
		Where("receiver_id = ? AND is_read = ?", uid, false).
		Group("sender_id").Scan(&unreadRows)
	unreadMap := make(map[uint]int64, len(unreadRows))
	for _, r := range unreadRows {
		unreadMap[r.SenderID] = r.Cnt
	}

	// 批量加载对方用户
	partnerIDs := make([]uint, 0, len(lastMsgs))
	for _, m := range lastMsgs {
		pid := m.SenderID
		if pid == uid {
			pid = m.ReceiverID
		}
		partnerIDs = append(partnerIDs, pid)
	}
	userMap := make(map[uint]*model.User, len(partnerIDs))
	if len(partnerIDs) > 0 {
		var users []model.User
		h.db.Where("id IN ?", partnerIDs).Find(&users)
		for i := range users {
			userMap[users[i].ID] = users[i].Public()
		}
	}

	convs := make([]conversation, 0, len(lastMsgs))
	for _, m := range lastMsgs {
		pid := m.SenderID
		if pid == uid {
			pid = m.ReceiverID
		}
		convs = append(convs, conversation{
			User:        userMap[pid],
			LastMessage: m,
			Unread:      unreadMap[pid],
		})
	}
	OK(c, convs)
}

// History 与某用户的消息分页（倒序），同时将对方发来的未读标记为已读。
func (h *MessageHandler) History(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	otherID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || otherID == 0 {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	page, pageSize := parsePagination(c)

	q := h.db.Model(&model.Message{}).Where(
		"(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
		uid, otherID, otherID, uid)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	var msgs []model.Message
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&msgs).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// 对方发来的未读 → 已读
	h.db.Model(&model.Message{}).
		Where("sender_id = ? AND receiver_id = ? AND is_read = ?", otherID, uid, false).
		Update("is_read", true)

	OK(c, pageResult(msgs, total, page, pageSize))
}

type messageSendReq struct {
	Content string `json:"content" binding:"required,min=1,max=2000"`
}

// Send 发送私信。
func (h *MessageHandler) Send(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	otherID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || otherID == 0 {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	if uint(otherID) == uid {
		Err(c, http.StatusBadRequest, "不能给自己发私信")
		return
	}
	var req messageSendReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}

	var receiver model.User
	if err := h.db.First(&receiver, otherID).Error; err != nil {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}

	msg := model.Message{
		SenderID:   uid,
		ReceiverID: uint(otherID),
		Content:    strings.TrimSpace(req.Content),
	}
	if err := h.db.Create(&msg).Error; err != nil {
		Err(c, http.StatusInternalServerError, "发送失败")
		return
	}
	Created(c, msg)
}

// UnreadCount 未读私信总数。
func (h *MessageHandler) UnreadCount(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var count int64
	h.db.Model(&model.Message{}).
		Where("receiver_id = ? AND is_read = ?", uid, false).Count(&count)
	OK(c, gin.H{"count": count})
}
