package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// LikeHandler 点赞相关接口。
type LikeHandler struct {
	db *gorm.DB
}

// NewLikeHandler 创建点赞处理器。
func NewLikeHandler(db *gorm.DB) *LikeHandler {
	return &LikeHandler{db: db}
}

type likeToggleReq struct {
	TargetType model.LikeTargetType `json:"target_type" binding:"required,oneof=thread post"`
	TargetID   uint                 `json:"target_id" binding:"required"`
}

// Toggle 切换点赞状态（登录用户）。
func (h *LikeHandler) Toggle(c *gin.Context) {
	var req likeToggleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	uid := middleware.CurrentUserID(c)

	// 校验目标存在并取作者
	targetAuthor, ok := h.verifyTarget(c, req.TargetType, req.TargetID)
	if !ok {
		return
	}

	var like model.Like
	err := h.db.Where("user_id = ? AND target_type = ? AND target_id = ?",
		uid, req.TargetType, req.TargetID).First(&like).Error

	if err == nil {
		// 已点赞 → 取消
		if err := h.db.Delete(&like).Error; err != nil {
			Err(c, http.StatusInternalServerError, "操作失败")
			return
		}
		h.adjustCount(req.TargetType, req.TargetID, -1)
		OK(c, gin.H{"liked": false, "like_count": h.getCount(req.TargetType, req.TargetID)})
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// 未点赞 → 点赞
	if err := h.db.Create(&model.Like{
		UserID:     uid,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
	}).Error; err != nil {
		Err(c, http.StatusInternalServerError, "点赞失败")
		return
	}
	h.adjustCount(req.TargetType, req.TargetID, 1)

	// 点赞通知（不通知自己）
	if targetAuthor > 0 && targetAuthor != uid {
		var threadID uint
		if req.TargetType == model.LikeTargetPost {
			var p model.Post
			if h.db.First(&p, req.TargetID).Error == nil {
				threadID = p.ThreadID
			}
		} else {
			threadID = req.TargetID
		}
		h.db.Create(&model.Notification{
			UserID:   targetAuthor,
			Type:     model.NotifyLike,
			ActorID:  uid,
			ThreadID: threadID,
			PostID:   req.TargetID,
			Content:  "赞了你的内容",
		})
	}

	OK(c, gin.H{"liked": true, "like_count": h.getCount(req.TargetType, req.TargetID)})
}

// Status 查询当前用户对目标的点赞状态（未登录视为未点赞）。
func (h *LikeHandler) Status(c *gin.Context) {
	targetType := model.LikeTargetType(c.DefaultQuery("target_type", ""))
	targetID, err := parseUintQuery(c, "target_id")
	if err != nil {
		Err(c, http.StatusBadRequest, "参数不合法")
		return
	}
	if targetType != model.LikeTargetThread && targetType != model.LikeTargetPost {
		Err(c, http.StatusBadRequest, "target_type 必须是 thread 或 post")
		return
	}

	uid := middleware.CurrentUserID(c)
	liked := false
	if uid > 0 {
		var count int64
		h.db.Model(&model.Like{}).
			Where("user_id = ? AND target_type = ? AND target_id = ?", uid, targetType, targetID).
			Count(&count)
		liked = count > 0
	}
	OK(c, gin.H{
		"liked":      liked,
		"like_count": h.getCount(targetType, targetID),
	})
}

// ---- 内部辅助 ----

// verifyTarget 校验目标存在并返回目标作者 ID。
func (h *LikeHandler) verifyTarget(c *gin.Context, targetType model.LikeTargetType, targetID uint) (uint, bool) {
	switch targetType {
	case model.LikeTargetThread:
		var t model.Thread
		if err := h.db.First(&t, targetID).Error; err != nil {
			Err(c, http.StatusNotFound, "帖子不存在")
			return 0, false
		}
		return t.AuthorID, true
	case model.LikeTargetPost:
		var p model.Post
		if err := h.db.First(&p, targetID).Error; err != nil {
			Err(c, http.StatusNotFound, "楼层不存在")
			return 0, false
		}
		return p.AuthorID, true
	}
	Err(c, http.StatusBadRequest, "不支持的点赞目标")
	return 0, false
}

// adjustCount 调整帖子/楼层点赞计数（兼容 PostgreSQL 与 SQLite）。
func (h *LikeHandler) adjustCount(targetType model.LikeTargetType, targetID uint, delta int) {
	expr := nonNegativeDelta("like_count", delta)
	switch targetType {
	case model.LikeTargetThread:
		h.db.Model(&model.Thread{}).Where("id = ?", targetID).
			UpdateColumn("like_count", gorm.Expr(expr))
	case model.LikeTargetPost:
		h.db.Model(&model.Post{}).Where("id = ?", targetID).
			UpdateColumn("like_count", gorm.Expr(expr))
	}
}

// getCount 读取当前点赞数（读目标表上的冗余计数）。
func (h *LikeHandler) getCount(targetType model.LikeTargetType, targetID uint) int64 {
	var count int64
	switch targetType {
	case model.LikeTargetThread:
		var t model.Thread
		if h.db.Select("like_count").First(&t, targetID).Error == nil {
			count = int64(t.LikeCount)
		}
	case model.LikeTargetPost:
		var p model.Post
		if h.db.Select("like_count").First(&p, targetID).Error == nil {
			count = int64(p.LikeCount)
		}
	}
	return count
}

// parseUintQuery 解析 uint 类型查询参数。
func parseUintQuery(c *gin.Context, key string) (uint, error) {
	v := c.Query(key)
	if v == "" {
		return 0, errors.New("missing param")
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(n), nil
}
