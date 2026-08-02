package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/audit"
	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
	"linjinforum/internal/settings"
)

// AdminHandler 管理后台接口（统计/用户/内容/标签/审计）。
type AdminHandler struct {
	db *gorm.DB
}

// NewAdminHandler 创建管理后台处理器。
func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{db: db}
}

// Stats 仪表盘统计。
func (h *AdminHandler) Stats(c *gin.Context) {
	var users, threads, posts, boards int64
	h.db.Model(&model.User{}).Count(&users)
	h.db.Model(&model.Thread{}).Count(&threads)
	h.db.Model(&model.Post{}).Count(&posts)
	h.db.Model(&model.Board{}).Count(&boards)

	today := time.Now().Truncate(24 * time.Hour)
	var newUsers, newThreads, pendingReports int64
	h.db.Model(&model.User{}).Where("created_at >= ?", today).Count(&newUsers)
	h.db.Model(&model.Thread{}).Where("created_at >= ?", today).Count(&newThreads)
	h.db.Model(&model.Report{}).Where("status = ?", model.ReportPending).Count(&pendingReports)

	OK(c, gin.H{
		"users":           users,
		"threads":         threads,
		"posts":           posts,
		"boards":          boards,
		"new_users":       newUsers,
		"new_threads":     newThreads,
		"pending_reports": pendingReports,
	})
}

// Users 用户列表（支持用户名/昵称模糊搜索）。
func (h *AdminHandler) Users(c *gin.Context) {
	page, pageSize := parsePagination(c)
	q := h.db.Model(&model.User{})
	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("username LIKE ? OR nickname LIKE ?", like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	var users []model.User
	if err := q.Order("id ASC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&users).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	pub := make([]*model.User, len(users))
	for i := range users {
		pub[i] = users[i].Public()
	}
	OK(c, pageResult(pub, total, page, pageSize))
}

// SetUserStatus 封禁/解封用户。
func (h *AdminHandler) SetUserStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	var req struct {
		Status model.UserStatus `json:"status" binding:"required,oneof=active banned"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "status 必须是 active 或 banned")
		return
	}
	if uint(id) == middleware.CurrentUserID(c) {
		Err(c, http.StatusBadRequest, "不能修改自己的状态")
		return
	}
	res := h.db.Model(&model.User{}).Where("id = ?", id).Update("status", req.Status)
	if res.Error != nil {
		Err(c, http.StatusInternalServerError, "操作失败")
		return
	}
	if res.RowsAffected == 0 {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}
	OK(c, gin.H{"updated": true})
}

// SetUserRole 设置用户角色。
func (h *AdminHandler) SetUserRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}
	var req struct {
		Role model.UserRole `json:"role" binding:"required,oneof=user admin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "role 必须是 user 或 admin")
		return
	}
	if uint(id) == middleware.CurrentUserID(c) {
		Err(c, http.StatusBadRequest, "不能修改自己的角色")
		return
	}
	res := h.db.Model(&model.User{}).Where("id = ?", id).Update("role", req.Role)
	if res.Error != nil {
		Err(c, http.StatusInternalServerError, "操作失败")
		return
	}
	if res.RowsAffected == 0 {
		Err(c, http.StatusNotFound, "用户不存在")
		return
	}
	OK(c, gin.H{"updated": true})
}

// Posts 最近楼层列表（内容审核用，支持关键字）。
func (h *AdminHandler) Posts(c *gin.Context) {
	page, pageSize := parsePagination(c)
	q := h.db.Model(&model.Post{})
	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		q = q.Where("content LIKE ?", "%"+kw+"%")
	}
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
		Preload("Author").
		Find(&items).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	for i := range items {
		items[i].Author = items[i].Author.Public()
	}
	OK(c, pageResult(items, total, page, pageSize))
}

// DeleteTag 删除标签（连带解除帖子关联）。
func (h *AdminHandler) DeleteTag(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的标签 ID")
		return
	}
	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM thread_tags WHERE tag_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Tag{}, id).Error
	})
	if err != nil {
		Err(c, http.StatusInternalServerError, "删除失败")
		return
	}
	OK(c, gin.H{"deleted": true})
}

// ---- 站点设置 ----

type siteSettingsReq struct {
	SiteName string `json:"site_name" binding:"required,min=1,max=64"`
}

// UpdateSettings 更新站点设置（当前支持站点名称）。
func (h *AdminHandler) UpdateSettings(c *gin.Context) {
	var req siteSettingsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "站点名称不能为空且不超过 64 字")
		return
	}
	if err := settings.Set(h.db, model.SettingSiteName, strings.TrimSpace(req.SiteName)); err != nil {
		Err(c, http.StatusInternalServerError, "保存失败")
		return
	}
	OK(c, gin.H{"site_name": strings.TrimSpace(req.SiteName)})
}

// ---- 审计规则 ----

// AuditRules 审计规则列表。
func (h *AdminHandler) AuditRules(c *gin.Context) {
	var rules []model.AuditRule
	if err := h.db.Order("id ASC").Find(&rules).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	OK(c, rules)
}

type auditRuleReq struct {
	Pattern string `json:"pattern" binding:"required,min=1,max=512"`
	Note    string `json:"note" binding:"max=128"`
	Enabled *bool  `json:"enabled"`
}

// CreateAuditRule 新建审计规则（校验正则合法性）。
func (h *AdminHandler) CreateAuditRule(c *gin.Context) {
	var req auditRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	if err := audit.Validate(req.Pattern); err != nil {
		Err(c, http.StatusBadRequest, "正则表达式无效："+err.Error())
		return
	}
	rule := model.AuditRule{
		Pattern: strings.TrimSpace(req.Pattern),
		Note:    strings.TrimSpace(req.Note),
		Enabled: true,
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}
	if err := h.db.Create(&rule).Error; err != nil {
		Err(c, http.StatusInternalServerError, "创建失败")
		return
	}
	Created(c, rule)
}

// UpdateAuditRule 更新审计规则。
func (h *AdminHandler) UpdateAuditRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的规则 ID")
		return
	}
	var rule model.AuditRule
	if err := h.db.First(&rule, id).Error; err != nil {
		Err(c, http.StatusNotFound, "规则不存在")
		return
	}
	var req auditRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	if err := audit.Validate(req.Pattern); err != nil {
		Err(c, http.StatusBadRequest, "正则表达式无效："+err.Error())
		return
	}
	rule.Pattern = strings.TrimSpace(req.Pattern)
	rule.Note = strings.TrimSpace(req.Note)
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}
	if err := h.db.Save(&rule).Error; err != nil {
		Err(c, http.StatusInternalServerError, "更新失败")
		return
	}
	OK(c, rule)
}

// DeleteAuditRule 删除审计规则。
func (h *AdminHandler) DeleteAuditRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的规则 ID")
		return
	}
	if err := h.db.Delete(&model.AuditRule{}, id).Error; err != nil {
		Err(c, http.StatusInternalServerError, "删除失败")
		return
	}
	OK(c, gin.H{"deleted": true})
}

