package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/model"
)

// TagHandler 标签相关接口。
type TagHandler struct {
	db *gorm.DB
}

// NewTagHandler 创建标签处理器。
func NewTagHandler(db *gorm.DB) *TagHandler {
	return &TagHandler{db: db}
}

// tagWithCount 标签 + 使用次数（嵌入 Tag 使 JSON 扁平化）。
type tagWithCount struct {
	model.Tag
	ThreadCount int64 `json:"thread_count"`
}

// List 标签列表（按使用次数降序，公开）。
func (h *TagHandler) List(c *gin.Context) {
	var tags []tagWithCount
	err := h.db.Model(&model.Tag{}).
		Select("tags.*, COUNT(thread_tags.thread_id) AS thread_count").
		Joins("LEFT JOIN thread_tags ON thread_tags.tag_id = tags.id").
		Group("tags.id").
		Order("thread_count DESC, tags.id ASC").
		Find(&tags).Error
	if err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	OK(c, tags)
}
