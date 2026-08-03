package handler

import (
	"net/http"
	"regexp"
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
	if runes := []rune(q); len(runes) > 100 {
		q = string(runes[:100])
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
	condition, args := h.threadSearchCondition(q)
	base = base.Where(condition, args...)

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
	condition, args := h.postSearchCondition(q)
	base = base.Where(condition, args...)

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

// threadSearchCondition performs a broad literal keyword search across the
// thread title, body, and non-deleted replies.
func (h *SearchHandler) threadSearchCondition(q string) (string, []any) {
	keywords := searchKeywords(q)
	parts := make([]string, 0, len(keywords))
	args := make([]any, 0, len(keywords)*3)

	for _, keyword := range keywords {
		if h.driver == "pg" {
			pattern := regexp.QuoteMeta(keyword)
			parts = append(parts, "(threads.title ~* ? OR threads.content ~* ? OR EXISTS (SELECT 1 FROM posts AS search_posts WHERE search_posts.thread_id = threads.id AND search_posts.deleted_at IS NULL AND search_posts.content ~* ?))")
			args = append(args, pattern, pattern, pattern)
			continue
		}

		pattern := "%" + escapeLike(keyword) + "%"
		parts = append(parts, "(threads.title LIKE ? ESCAPE '\\' OR threads.content LIKE ? ESCAPE '\\' OR EXISTS (SELECT 1 FROM posts AS search_posts WHERE search_posts.thread_id = threads.id AND search_posts.deleted_at IS NULL AND search_posts.content LIKE ? ESCAPE '\\'))")
		args = append(args, pattern, pattern, pattern)
	}

	return strings.Join(parts, " OR "), args
}

func (h *SearchHandler) postSearchCondition(q string) (string, []any) {
	keywords := searchKeywords(q)
	parts := make([]string, 0, len(keywords))
	args := make([]any, 0, len(keywords))

	for _, keyword := range keywords {
		if h.driver == "pg" {
			parts = append(parts, "posts.content ~* ?")
			args = append(args, regexp.QuoteMeta(keyword))
			continue
		}

		parts = append(parts, "posts.content LIKE ? ESCAPE '\\'")
		args = append(args, "%"+escapeLike(keyword)+"%")
	}

	return strings.Join(parts, " OR "), args
}

func searchKeywords(q string) []string {
	keywords := strings.Fields(q)
	if len(keywords) == 0 {
		return []string{q}
	}
	return keywords
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "%", `\%`)
	return strings.ReplaceAll(value, "_", `\_`)
}
