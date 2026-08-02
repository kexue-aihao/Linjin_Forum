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

// ThreadHandler 帖子相关接口。
type ThreadHandler struct {
	db *gorm.DB
}

// NewThreadHandler 创建帖子处理器。
func NewThreadHandler(db *gorm.DB) *ThreadHandler {
	return &ThreadHandler{db: db}
}

type threadCreateReq struct {
	BoardID uint           `json:"board_id" binding:"required"`
	Title   string         `json:"title" binding:"required,min=2,max=200"`
	Content string         `json:"content" binding:"required,min=1"`
	Tags    []string       `json:"tags" binding:"max=8"`
	Poll    *pollCreateReq `json:"poll"`
}

type threadUpdateReq struct {
	Title   string   `json:"title" binding:"required,min=2,max=200"`
	Content string   `json:"content" binding:"required,min=1"`
	Tags    []string `json:"tags" binding:"max=8"`
}

// Create 发布帖子（登录用户）。
func (h *ThreadHandler) Create(c *gin.Context) {
	var req threadCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}
	uid := middleware.CurrentUserID(c)

	// 投票参数先行校验，避免帖子入库后投票创建失败留下半成品
	var poll *model.Poll
	if req.Poll != nil {
		var msg string
		if poll, msg = buildPoll(req.Poll); msg != "" {
			Err(c, http.StatusBadRequest, msg)
			return
		}
	}

	// 内容审计：标题、正文与投票文本命中违禁规则则拒绝发布
	auditTexts := []string{req.Title, req.Content}
	if req.Poll != nil {
		auditTexts = append(auditTexts, req.Poll.auditTexts()...)
	}
	if v := audit.Check(h.db, auditTexts...); v != nil {
		Err(c, http.StatusBadRequest, v.Message())
		return
	}

	var board model.Board
	if err := h.db.First(&board, req.BoardID).Error; err != nil {
		Err(c, http.StatusNotFound, "版块不存在")
		return
	}

	thread := model.Thread{
		BoardID:     req.BoardID,
		AuthorID:    uid,
		Title:       strings.TrimSpace(req.Title),
		Content:     strings.TrimSpace(req.Content),
		ContentHTML: markdown.RenderToHTML(req.Content),
		Status:      model.ThreadNormal,
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&thread).Error; err != nil {
			return err
		}
		if poll != nil {
			poll.ThreadID = thread.ID
			if err := tx.Create(poll).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Err(c, http.StatusInternalServerError, "发布帖子失败")
		return
	}

	// 关联标签
	if err := h.replaceTags(c, &thread, req.Tags); err != nil {
		Err(c, http.StatusInternalServerError, "标签处理失败")
		return
	}

	// 版块帖子计数 +1
	h.db.Model(&model.Board{}).Where("id = ?", req.BoardID).
		UpdateColumn("thread_count", gorm.Expr("thread_count + 1"))

	// 作者帖子计数 +1
	h.db.Model(&model.User{}).Where("id = ?", uid).
		UpdateColumn("thread_count", gorm.Expr("thread_count + 1"))

	Created(c, h.loadThread(thread.ID, uid))
}

// List 帖子分页列表（公开）。支持 board_id、sort=latest|hot。
func (h *ThreadHandler) List(c *gin.Context) {
	page, pageSize := parsePagination(c)
	sort := c.DefaultQuery("sort", "latest")
	boardID, _ := strconv.ParseUint(c.DefaultQuery("board_id", "0"), 10, 64)
	tag := c.Query("tag")

	q := h.db.Model(&model.Thread{}).Where("threads.deleted_at IS NULL")
	if boardID > 0 {
		q = q.Where("threads.board_id = ?", boardID)
	}
	if tag != "" {
		// 子查询筛选，避免 JOIN 产生重复行与列名冲突
		q = q.Where("threads.id IN (?)", h.db.Table("thread_tags").
			Select("thread_tags.thread_id").
			Joins("JOIN tags ON tags.id = thread_tags.tag_id").
			Where("tags.name = ?", tag))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// Poll 仅用于列表页展示「投票」徽标，不加载选项与个人状态
	q = q.Preload("Author").Preload("Board").Preload("Tags").Preload("Poll")
	switch sort {
	case "hot":
		// 加热热度权重最高（1 积分 = 10 热度分），其次回复/点赞/浏览
		q = q.Order("threads.is_pinned desc").
			Order("(threads.heat_count * 10 + threads.like_count * 2 + threads.reply_count * 4 + threads.view_count) desc").
			Order("threads.id desc")
	default: // latest
		q = q.Order("threads.is_pinned desc").
			Order("coalesce(threads.last_replied_at, threads.created_at) desc").
			Order("threads.id desc")
	}

	var threads []model.Thread
	if err := q.Offset((page - 1) * pageSize).Limit(pageSize).Find(&threads).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// 脱敏作者
	for i := range threads {
		threads[i].Author = threads[i].Author.Public()
	}
	OK(c, pageResult(threads, total, page, pageSize))
}

// Get 帖子详情（公开）。浏览量 +1；楼层由 /posts/threads/:id 分页接口提供。
func (h *ThreadHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}

	var thread model.Thread
	err = h.db.Preload("Author").Preload("Board").Preload("Tags").
		Preload("Poll.Options", orderPollOptions).First(&thread, id).Error
	if err != nil {
		Err(c, http.StatusNotFound, "帖子不存在")
		return
	}
	thread.Author = thread.Author.Public()
	attachPollState(h.db, thread.Poll, middleware.CurrentUserID(c))

	// 浏览量 +1，返回值同步更新
	h.db.Model(&model.Thread{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	thread.ViewCount++

	OK(c, thread)
}

// Update 编辑帖子（作者本人或管理员）。
func (h *ThreadHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var thread model.Thread
	if err := h.db.First(&thread, id).Error; err != nil {
		Err(c, http.StatusNotFound, "帖子不存在")
		return
	}
	if !h.canModify(c, &thread) {
		Err(c, http.StatusForbidden, "无权编辑该帖子")
		return
	}

	var req threadUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法："+strings.Split(err.Error(), "\n")[0])
		return
	}

	if v := audit.Check(h.db, req.Title, req.Content); v != nil {
		Err(c, http.StatusBadRequest, v.Message())
		return
	}

	thread.Title = strings.TrimSpace(req.Title)
	thread.Content = strings.TrimSpace(req.Content)
	thread.ContentHTML = markdown.RenderToHTML(req.Content)
	if err := h.db.Save(&thread).Error; err != nil {
		Err(c, http.StatusInternalServerError, "更新帖子失败")
		return
	}
	if err := h.replaceTags(c, &thread, req.Tags); err != nil {
		Err(c, http.StatusInternalServerError, "标签处理失败")
		return
	}
	OK(c, h.loadThread(thread.ID, middleware.CurrentUserID(c)))
}

// Delete 删除帖子（作者本人或管理员），软删除并回退计数。
func (h *ThreadHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var thread model.Thread
	if err := h.db.First(&thread, id).Error; err != nil {
		Err(c, http.StatusNotFound, "帖子不存在")
		return
	}
	if !h.canModify(c, &thread) {
		Err(c, http.StatusForbidden, "无权删除该帖子")
		return
	}

	if err := h.db.Delete(&thread).Error; err != nil {
		Err(c, http.StatusInternalServerError, "删除帖子失败")
		return
	}
	// 回退计数
	h.db.Model(&model.Board{}).Where("id = ?", thread.BoardID).
		UpdateColumn("thread_count", gorm.Expr("thread_count - 1"))
	h.db.Model(&model.User{}).Where("id = ?", thread.AuthorID).
		UpdateColumn("thread_count", gorm.Expr("thread_count - 1"))
	OK(c, gin.H{"deleted": true})
}

// SetPinned 置顶/取消置顶（管理员）。
func (h *ThreadHandler) SetPinned(c *gin.Context) {
	h.setFlag(c, "is_pinned")
}

// SetEssence 精华/取消精华（管理员）。
func (h *ThreadHandler) SetEssence(c *gin.Context) {
	h.setFlag(c, "is_essence")
}

// SetFeatured 官方收录/取消收录（管理员）。
func (h *ThreadHandler) SetFeatured(c *gin.Context) {
	h.setFlag(c, "is_featured")
}

// Lock 锁定/解锁帖子（管理员）。
func (h *ThreadHandler) Lock(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var req struct {
		Locked bool `json:"locked"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法")
		return
	}
	status := model.ThreadNormal
	if req.Locked {
		status = model.ThreadLocked
	}
	if err := h.db.Model(&model.Thread{}).Where("id = ?", id).Update("status", status).Error; err != nil {
		Err(c, http.StatusInternalServerError, "操作失败")
		return
	}
	OK(c, gin.H{"status": status})
}

// ---- 内部辅助 ----

func (h *ThreadHandler) setFlag(c *gin.Context, field string) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var req struct {
		Value bool `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法")
		return
	}
	if err := h.db.Model(&model.Thread{}).Where("id = ?", id).Update(field, req.Value).Error; err != nil {
		Err(c, http.StatusInternalServerError, "操作失败")
		return
	}
	OK(c, gin.H{field: req.Value})
}

// canModify 判断当前用户是否为作者或管理员。
func (h *ThreadHandler) canModify(c *gin.Context, t *model.Thread) bool {
	uid := middleware.CurrentUserID(c)
	if uid == t.AuthorID {
		return true
	}
	return middleware.CurrentUserRole(c) == "admin"
}

// loadThread 预加载作者/版块/标签/投票后返回（作者脱敏，投票附带 uid 的个人状态）。
func (h *ThreadHandler) loadThread(id, uid uint) *model.Thread {
	var t model.Thread
	err := h.db.Preload("Author").Preload("Board").Preload("Tags").
		Preload("Poll.Options", orderPollOptions).First(&t, id).Error
	if err != nil {
		return nil
	}
	t.Author = t.Author.Public()
	attachPollState(h.db, t.Poll, uid)
	return &t
}

// replaceTags 按名称数组替换帖子标签（不存在则创建）。
func (h *ThreadHandler) replaceTags(c *gin.Context, thread *model.Thread, names []string) error {
	var tags []model.Tag
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if len(name) > 32 {
			name = name[:32]
		}
		var tag model.Tag
		err := h.db.Where("name = ?", name).FirstOrCreate(&tag, model.Tag{Name: name, Slug: slugify(name)}).Error
		if err != nil {
			return err
		}
		tags = append(tags, tag)
	}
	return h.db.Model(thread).Association("Tags").Replace(tags)
}


