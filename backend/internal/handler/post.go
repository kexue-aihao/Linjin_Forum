package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/audit"
	"linjinforum/internal/markdown"
	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// PostHandler 楼层/评论相关接口。
type PostHandler struct {
	db *gorm.DB
}

// NewPostHandler 创建楼层处理器。
func NewPostHandler(db *gorm.DB) *PostHandler {
	return &PostHandler{db: db}
}

type postCreateReq struct {
	Content  string `json:"content" binding:"required,min=1"`
	ParentID uint   `json:"parent_id"`
}

// Create 发布楼层/回复（登录用户）。回复楼层时向楼层作者发送通知。
func (h *PostHandler) Create(c *gin.Context) {
	threadID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var req postCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	uid := middleware.CurrentUserID(c)

	// 内容审计：回复正文命中违禁规则则拒绝发布
	if v := audit.Check(h.db, req.Content); v != nil {
		Err(c, http.StatusBadRequest, v.Message())
		return
	}

	var thread model.Thread
	if err := h.db.First(&thread, threadID).Error; err != nil {
		Err(c, http.StatusNotFound, "帖子不存在")
		return
	}
	if thread.Status == model.ThreadLocked {
		Err(c, http.StatusForbidden, "帖子已锁定，无法回复")
		return
	}

	// 校验父楼层属于同一帖子
	if req.ParentID > 0 {
		var parent model.Post
		if err := h.db.First(&parent, req.ParentID).Error; err != nil {
			Err(c, http.StatusNotFound, "被回复的楼层不存在")
			return
		}
		if parent.ThreadID != uint(threadID) {
			Err(c, http.StatusBadRequest, "被回复的楼层不属于该帖子")
			return
		}
	}

	post := model.Post{
		ThreadID:    uint(threadID),
		AuthorID:    uid,
		ParentID:    req.ParentID,
		Content:     strings.TrimSpace(req.Content),
		ContentHTML: markdown.RenderToHTML(req.Content),
	}
	if err := h.db.Create(&post).Error; err != nil {
		Err(c, http.StatusInternalServerError, "回复失败")
		return
	}

	// 计数更新
	h.db.Model(&model.Thread{}).Where("id = ?", threadID).
		UpdateColumn("reply_count", gorm.Expr("reply_count + 1")).
		UpdateColumn("last_replied_at", gorm.Expr("CURRENT_TIMESTAMP"))
	h.db.Model(&model.Board{}).Where("id = ?", thread.BoardID).
		UpdateColumn("post_count", gorm.Expr("post_count + 1"))
	h.db.Model(&model.User{}).Where("id = ?", uid).
		UpdateColumn("post_count", gorm.Expr("post_count + 1"))

	// 回复通知（不通知自己）
	var notifyUserID uint
	if req.ParentID > 0 {
		var parent model.Post
		h.db.First(&parent, req.ParentID)
		notifyUserID = parent.AuthorID
	} else {
		notifyUserID = thread.AuthorID
	}
	if notifyUserID > 0 && notifyUserID != uid {
		content := strings.TrimSpace(req.Content)
		// 按字符（rune）截断，避免把多字节 UTF-8 字符切断
		if runes := []rune(content); len(runes) > 50 {
			content = string(runes[:50]) + "…"
		}
		h.db.Create(&model.Notification{
			UserID:   notifyUserID,
			Type:     model.NotifyReply,
			ActorID:  uid,
			ThreadID: uint(threadID),
			PostID:   post.ID,
			Content:  content,
		})
	}

	post.Author = h.loadPostAuthor(post.AuthorID)
	Created(c, post)
}

// List 帖子楼层分页列表（公开）。顶层楼层，含其下嵌套回复。
func (h *PostHandler) List(c *gin.Context) {
	threadID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	page, pageSize := parsePagination(c)

	q := h.db.Model(&model.Post{}).Where("thread_id = ? AND parent_id = 0", threadID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	var posts []model.Post
	if err := q.Preload("Author").Preload("Replies.Author").
		Order("id asc").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&posts).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	for i := range posts {
		posts[i].Author = posts[i].Author.Public()
		for j := range posts[i].Replies {
			posts[i].Replies[j].Author = posts[i].Replies[j].Author.Public()
		}
	}
	OK(c, pageResult(posts, total, page, pageSize))
}

// Delete 删除楼层（作者本人或管理员），回退计数。
func (h *PostHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的楼层 ID")
		return
	}
	var post model.Post
	if err := h.db.First(&post, id).Error; err != nil {
		Err(c, http.StatusNotFound, "楼层不存在")
		return
	}
	uid := middleware.CurrentUserID(c)
	if uid != post.AuthorID && middleware.CurrentUserRole(c) != "admin" {
		Err(c, http.StatusForbidden, "无权删除该楼层")
		return
	}

	if err := h.db.Delete(&post).Error; err != nil {
		Err(c, http.StatusInternalServerError, "删除失败")
		return
	}

	var thread model.Thread
	if err := h.db.First(&thread, post.ThreadID).Error; err == nil {
		h.db.Model(&model.Thread{}).Where("id = ?", post.ThreadID).
			UpdateColumn("reply_count", gorm.Expr(nonNegativeDelta("reply_count", -1)))
		h.db.Model(&model.Board{}).Where("id = ?", thread.BoardID).
			UpdateColumn("post_count", gorm.Expr(nonNegativeDelta("post_count", -1)))
	}
	h.db.Model(&model.User{}).Where("id = ?", post.AuthorID).
		UpdateColumn("post_count", gorm.Expr(nonNegativeDelta("post_count", -1)))
	OK(c, gin.H{"deleted": true})
}

func (h *PostHandler) loadPostAuthor(id uint) *model.User {
	var u model.User
	if err := h.db.First(&u, id).Error; err != nil {
		return nil
	}
	return u.Public()
}
