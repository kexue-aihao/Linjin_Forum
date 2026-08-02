package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/model"
)

// SearchHandler 搜索相关接口。
type SearchHandler struct {
	db     *gorm.DB
	driver string // pg | sqlite
}

// NewSearchHandler 创建搜索处理器。
func NewSearchHandler(db *gorm.DB, driver string) *SearchHandler {
	return &SearchHandler{db: db, driver: driver}
}

// Search 全文搜索帖子或楼层。PG 使用 tsvector，SQLite 降级为 LIKE。
func (h *SearchHandler) Search(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		Err(c, http.StatusBadRequest, "缺少搜索关键词")
		return
	}
	if len(q) > 100 {
		q = q[:100]
	}
	typ := c.DefaultQuery("type", "thread")
	page, pageSize := parsePagination(c)

	switch typ {
	case "post":
		h.searchPosts(c, q, page, pageSize)
	default:
		h.searchThreads(c, q, page, pageSize)
	}
}

func (h *SearchHandler) searchThreads(c *gin.Context, q string, page, pageSize int) {
	base := h.db.Model(&model.Thread{}).Where("threads.deleted_at IS NULL")
	if h.driver == "pg" {
		base = base.Where(
			"to_tsvector('simple', threads.title || ' ' || threads.content) @@ plainto_tsquery('simple', ?)",
			q,
		)
	} else {
		like := "%" + q + "%"
		base = base.Where("threads.title LIKE ? OR threads.content LIKE ?", like, like)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	var threads []model.Thread
	if err := base.Preload("Author").Preload("Board").
		Order("threads.id desc").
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

func (h *SearchHandler) searchPosts(c *gin.Context, q string, page, pageSize int) {
	base := h.db.Model(&model.Post{}).Where("posts.deleted_at IS NULL")
	if h.driver == "pg" {
		base = base.Where("to_tsvector('simple', posts.content) @@ plainto_tsquery('simple', ?)", q)
	} else {
		base = base.Where("posts.content LIKE ?", "%"+q+"%")
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	var posts []model.Post
	if err := base.Preload("Author").
		Order("posts.id desc").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&posts).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	for i := range posts {
		posts[i].Author = posts[i].Author.Public()
	}
	OK(c, pageResult(posts, total, page, pageSize))
}
