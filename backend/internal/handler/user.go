package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// UserHandler 用户主页与资料接口。
type UserHandler struct {
	db *gorm.DB
}

// NewUserHandler 创建用户处理器。
func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{db: db}
}

// Get 公开用户资料 + 统计（公开）。
func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	var user model.User
	if err := h.db.First(&user, id).Error; err != nil {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}

	// 收到的赞（帖子 + 楼层）
	var likeCount int64
	h.db.Model(&model.Like{}).
		Where(`(target_type = ? AND target_id IN (SELECT id FROM threads WHERE author_id = ?))
			OR (target_type = ? AND target_id IN (SELECT id FROM posts WHERE author_id = ?))`,
			model.LikeTargetThread, id, model.LikeTargetPost, id).
		Count(&likeCount)

	OK(c, gin.H{"user": user.Public(), "like_received": likeCount})
}

// Threads 用户发布的帖子分页（公开）。
func (h *UserHandler) Threads(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	page, pageSize := parsePagination(c)

	q := h.db.Model(&model.Thread{}).Where("author_id = ?", id)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	var threads []model.Thread
	if err := q.Preload("Author").Preload("Board").Preload("Tags").
		Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&threads).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	for i := range threads {
		threads[i].Author = threads[i].Author.Public()
	}
	OK(c, pageResult(threads, total, page, pageSize))
}

// userPost 用户回复条目：楼层 + 所属帖子标题。
type userPost struct {
	model.Post
	ThreadTitle string `json:"thread_title"`
}

// Posts 用户发布的回复分页（公开）。
func (h *UserHandler) Posts(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	page, pageSize := parsePagination(c)

	q := h.db.Model(&model.Post{}).Where("posts.author_id = ?", id)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	var items []userPost
	if err := q.Select("posts.*, threads.title AS thread_title").
		Joins("JOIN threads ON threads.id = posts.thread_id").
		Order("posts.id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&items).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	OK(c, pageResult(items, total, page, pageSize))
}

type profileUpdateReq struct {
	Nickname *string `json:"nickname" binding:"omitempty,max=64"`
	Avatar   *string `json:"avatar" binding:"omitempty,max=512"`
	Bio      *string `json:"bio" binding:"omitempty,max=500"`
}

// UpdateProfile 修改当前用户资料（登录）。
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var req profileUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	uid := middleware.CurrentUserID(c)

	updates := map[string]any{}
	if req.Nickname != nil {
		if v := strings.TrimSpace(*req.Nickname); v != "" {
			updates["nickname"] = v
		}
	}
	if req.Avatar != nil {
		updates["avatar"] = strings.TrimSpace(*req.Avatar)
	}
	if req.Bio != nil {
		updates["bio"] = strings.TrimSpace(*req.Bio)
	}
	if len(updates) == 0 {
		Err(c, http.StatusBadRequest, "没有可更新的字段")
		return
	}
	if err := h.db.Model(&model.User{}).Where("id = ?", uid).Updates(updates).Error; err != nil {
		Err(c, http.StatusInternalServerError, "更新失败")
		return
	}

	var user model.User
	if err := h.db.First(&user, uid).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	OK(c, user.Public())
}

type passwordUpdateReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// UpdatePassword 修改密码（校验旧密码；新密码执行注册同等强度策略）。
func (h *UserHandler) UpdatePassword(c *gin.Context) {
	var req passwordUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		Err(c, http.StatusBadRequest, msg)
		return
	}
	uid := middleware.CurrentUserID(c)

	var user model.User
	if err := h.db.First(&user, uid).Error; err != nil {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)) != nil {
		Err(c, http.StatusUnauthorized, "旧密码错误")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if err := h.db.Model(&model.User{}).Where("id = ?", uid).
		Update("password_hash", string(hash)).Error; err != nil {
		Err(c, http.StatusInternalServerError, "更新失败")
		return
	}
	OK(c, gin.H{"updated": true})
}
