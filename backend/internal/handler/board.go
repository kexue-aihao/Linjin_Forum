package handler

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/model"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}$`)

// BoardHandler 版块相关接口。
type BoardHandler struct {
	db *gorm.DB
}

// NewBoardHandler 创建版块处理器。
func NewBoardHandler(db *gorm.DB) *BoardHandler {
	return &BoardHandler{db: db}
}

type boardReq struct {
	Name        string `json:"name" binding:"required,min=1,max=64"`
	Slug        string `json:"slug" binding:"required,max=64"`
	Description string `json:"description" binding:"max=255"`
	SortOrder   int    `json:"sort_order"`
}

// List 版块列表（公开）。
func (h *BoardHandler) List(c *gin.Context) {
	var boards []model.Board
	if err := h.db.Order("sort_order asc, id asc").Find(&boards).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	OK(c, boards)
}

// Get 版块详情（公开）。
func (h *BoardHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的版块 ID")
		return
	}
	var board model.Board
	if err := h.db.First(&board, id).Error; err != nil {
		Err(c, http.StatusNotFound, "版块不存在")
		return
	}
	OK(c, board)
}

// Create 创建版块（管理员）。
func (h *BoardHandler) Create(c *gin.Context) {
	var req boardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	if !slugPattern.MatchString(req.Slug) {
		Err(c, http.StatusBadRequest, "slug 只能包含小写字母、数字和连字符（2-63 位）")
		return
	}

	board := model.Board{
		Name:        strings.TrimSpace(req.Name),
		Slug:        strings.ToLower(req.Slug),
		Description: strings.TrimSpace(req.Description),
		SortOrder:   req.SortOrder,
	}
	if err := h.db.Create(&board).Error; err != nil {
		if isUniqueViolation(err) {
			Err(c, http.StatusConflict, "slug 已存在")
			return
		}
		Err(c, http.StatusInternalServerError, "创建版块失败")
		return
	}
	Created(c, board)
}

// Update 编辑版块（管理员）。
func (h *BoardHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的版块 ID")
		return
	}
	var board model.Board
	if err := h.db.First(&board, id).Error; err != nil {
		Err(c, http.StatusNotFound, "版块不存在")
		return
	}

	var req boardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	if !slugPattern.MatchString(req.Slug) {
		Err(c, http.StatusBadRequest, "slug 只能包含小写字母、数字和连字符（2-63 位）")
		return
	}

	board.Name = strings.TrimSpace(req.Name)
	board.Slug = strings.ToLower(req.Slug)
	board.Description = strings.TrimSpace(req.Description)
	board.SortOrder = req.SortOrder

	if err := h.db.Save(&board).Error; err != nil {
		if isUniqueViolation(err) {
			Err(c, http.StatusConflict, "slug 已存在")
			return
		}
		Err(c, http.StatusInternalServerError, "更新版块失败")
		return
	}
	OK(c, board)
}

// Delete 删除版块（管理员）。存在帖子时禁止删除。
func (h *BoardHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的版块 ID")
		return
	}

	var threadCount int64
	if err := h.db.Model(&model.Thread{}).Where("board_id = ?", id).Count(&threadCount).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if threadCount > 0 {
		Err(c, http.StatusConflict, "该版块下存在帖子，无法删除")
		return
	}

	if err := h.db.Delete(&model.Board{}, id).Error; err != nil {
		Err(c, http.StatusInternalServerError, "删除版块失败")
		return
	}
	OK(c, gin.H{"deleted": true})
}
