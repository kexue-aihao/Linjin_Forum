package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// NotificationHandler 站内通知接口。
type NotificationHandler struct {
	db *gorm.DB
}

// NewNotificationHandler 创建通知处理器。
func NewNotificationHandler(db *gorm.DB) *NotificationHandler {
	return &NotificationHandler{db: db}
}

// List 当前用户通知分页列表（unread=1 时仅未读）。
func (h *NotificationHandler) List(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	page, pageSize := parsePagination(c)

	q := h.db.Model(&model.Notification{}).Where("user_id = ?", uid)
	if c.Query("unread") == "1" {
		q = q.Where("is_read = ?", false)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	var items []model.Notification
	if err := q.Preload("Actor").
		Preload("Thread", func(db *gorm.DB) *gorm.DB { return db.Select("id, title") }).
		Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&items).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	for i := range items {
		items[i].Actor = items[i].Actor.Public()
	}
	OK(c, pageResult(items, total, page, pageSize))
}

// UnreadCount 未读通知数。
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var count int64
	h.db.Model(&model.Notification{}).
		Where("user_id = ? AND is_read = ?", uid, false).Count(&count)
	OK(c, gin.H{"count": count})
}

type notificationReadReq struct {
	IDs []uint `json:"ids"`
	All bool   `json:"all"`
}

// MarkRead 标记已读：ids 指定若干条，或 all=true 全部。
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	var req notificationReadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	if !req.All && len(req.IDs) == 0 {
		Err(c, http.StatusBadRequest, "需提供 ids 或 all=true")
		return
	}
	uid := middleware.CurrentUserID(c)
	q := h.db.Model(&model.Notification{}).Where("user_id = ?", uid)
	if !req.All {
		q = q.Where("id IN ?", req.IDs)
	}
	if err := q.Update("is_read", true).Error; err != nil {
		Err(c, http.StatusInternalServerError, "操作失败")
		return
	}
	OK(c, gin.H{"updated": true})
}
