package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// ReportHandler 内容举报：用户提交 + 管理员审核。
type ReportHandler struct {
	db *gorm.DB
}

// NewReportHandler 创建举报处理器。
func NewReportHandler(db *gorm.DB) *ReportHandler {
	return &ReportHandler{db: db}
}

type reportCreateReq struct {
	TargetType model.ReportTargetType `json:"target_type" binding:"required,oneof=thread post"`
	TargetID   uint                   `json:"target_id" binding:"required"`
	Reason     string                 `json:"reason" binding:"required,min=2,max=500"`
}

// Create 提交举报（登录用户；同一目标同一用户仅一次）。
func (h *ReportHandler) Create(c *gin.Context) {
	var req reportCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "请填写举报理由（2-500 字）")
		return
	}
	uid := middleware.CurrentUserID(c)

	// 目标存在性校验 + 不能举报自己的内容
	var authorID uint
	switch req.TargetType {
	case model.ReportTargetThread:
		var t model.Thread
		if err := h.db.First(&t, req.TargetID).Error; err != nil {
			Err(c, http.StatusNotFound, "帖子不存在")
			return
		}
		authorID = t.AuthorID
	case model.ReportTargetPost:
		var p model.Post
		if err := h.db.First(&p, req.TargetID).Error; err != nil {
			Err(c, http.StatusNotFound, "楼层不存在")
			return
		}
		authorID = p.AuthorID
	}
	if authorID == uid {
		Err(c, http.StatusBadRequest, "不能举报自己发布的内容")
		return
	}

	// 重复举报检测（配合唯一索引双保险）
	var count int64
	h.db.Model(&model.Report{}).
		Where("reporter_id = ? AND target_type = ? AND target_id = ?", uid, req.TargetType, req.TargetID).
		Count(&count)
	if count > 0 {
		Err(c, http.StatusConflict, "你已举报过该内容，管理员会尽快处理")
		return
	}

	report := model.Report{
		ReporterID: uid,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
		Reason:     strings.TrimSpace(req.Reason),
		Status:     model.ReportPending,
	}
	if err := h.db.Create(&report).Error; err != nil {
		if isUniqueViolation(err) {
			Err(c, http.StatusConflict, "你已举报过该内容，管理员会尽快处理")
			return
		}
		Err(c, http.StatusInternalServerError, "举报提交失败")
		return
	}
	Created(c, gin.H{"submitted": true})
}

// reportItem 管理端列表条目：举报 + 目标内容预览。
type reportItem struct {
	model.Report
	TargetTitle   string `json:"target_title"`   // thread 标题 / post 所属帖子标题
	TargetExcerpt string `json:"target_excerpt"` // 目标内容摘要
	TargetGone    bool   `json:"target_gone"`    // 目标已被删除
	ThreadID      uint   `json:"thread_id"`      // 跳转用（post 目标为其所属帖子）
}

// AdminList 管理员：举报列表（默认待处理，status=all 查看全部）。
func (h *ReportHandler) AdminList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	status := c.DefaultQuery("status", string(model.ReportPending))

	q := h.db.Model(&model.Report{})
	if status != "all" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	var reports []model.Report
	if err := q.Preload("Reporter").Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&reports).Error; err != nil {
		Err(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	items := make([]reportItem, len(reports))
	for i, r := range reports {
		r.Reporter = r.Reporter.Public()
		item := reportItem{Report: r}
		switch r.TargetType {
		case model.ReportTargetThread:
			var t model.Thread
			if err := h.db.First(&t, r.TargetID).Error; err != nil {
				item.TargetGone = true
			} else {
				item.TargetTitle = t.Title
				item.TargetExcerpt = excerpt(t.Content, 120)
				item.ThreadID = t.ID
			}
		case model.ReportTargetPost:
			var p model.Post
			if err := h.db.First(&p, r.TargetID).Error; err != nil {
				item.TargetGone = true
			} else {
				item.TargetExcerpt = excerpt(p.Content, 120)
				item.ThreadID = p.ThreadID
				var t model.Thread
				if h.db.First(&t, p.ThreadID).Error == nil {
					item.TargetTitle = t.Title
				}
			}
		}
		items[i] = item
	}
	OK(c, pageResult(items, total, page, pageSize))
}

type reportResolveReq struct {
	Action string `json:"action" binding:"required,oneof=dismiss delete"`
}

// AdminResolve 管理员处理举报：dismiss 忽略 / delete 删除被举报内容。
// 删除内容时，同目标的其他待处理举报一并标记为已处理。
func (h *ReportHandler) AdminResolve(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的举报 ID")
		return
	}
	var req reportResolveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "action 必须是 dismiss 或 delete")
		return
	}
	var report model.Report
	if err := h.db.First(&report, id).Error; err != nil {
		Err(c, http.StatusNotFound, "举报不存在")
		return
	}
	if report.Status != model.ReportPending {
		Err(c, http.StatusConflict, "该举报已处理")
		return
	}
	adminID := middleware.CurrentUserID(c)
	now := time.Now()

	if req.Action == "dismiss" {
		if err := h.db.Model(&report).Updates(map[string]any{
			"status": model.ReportDismissed, "handled_by": adminID, "handled_at": now,
		}).Error; err != nil {
			Err(c, http.StatusInternalServerError, "操作失败")
			return
		}
		OK(c, gin.H{"status": model.ReportDismissed})
		return
	}

	// delete：删除目标内容 + 批量解决同目标待处理举报
	err = h.db.Transaction(func(tx *gorm.DB) error {
		switch report.TargetType {
		case model.ReportTargetThread:
			var t model.Thread
			if err := tx.First(&t, report.TargetID).Error; err == nil {
				if err := tx.Delete(&t).Error; err != nil {
					return err
				}
				tx.Model(&model.Board{}).Where("id = ?", t.BoardID).
					UpdateColumn("thread_count", gorm.Expr(nonNegativeDelta("thread_count", -1)))
				tx.Model(&model.User{}).Where("id = ?", t.AuthorID).
					UpdateColumn("thread_count", gorm.Expr(nonNegativeDelta("thread_count", -1)))
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		case model.ReportTargetPost:
			var p model.Post
			if err := tx.First(&p, report.TargetID).Error; err == nil {
				if err := tx.Delete(&p).Error; err != nil {
					return err
				}
				var t model.Thread
				if tx.First(&t, p.ThreadID).Error == nil {
					tx.Model(&model.Thread{}).Where("id = ?", p.ThreadID).
						UpdateColumn("reply_count", gorm.Expr(nonNegativeDelta("reply_count", -1)))
					tx.Model(&model.Board{}).Where("id = ?", t.BoardID).
						UpdateColumn("post_count", gorm.Expr(nonNegativeDelta("post_count", -1)))
				}
				tx.Model(&model.User{}).Where("id = ?", p.AuthorID).
					UpdateColumn("post_count", gorm.Expr(nonNegativeDelta("post_count", -1)))
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		// 同目标全部待处理举报一并结案
		return tx.Model(&model.Report{}).
			Where("target_type = ? AND target_id = ? AND status = ?",
				report.TargetType, report.TargetID, model.ReportPending).
			Updates(map[string]any{
				"status": model.ReportResolved, "handled_by": adminID, "handled_at": now,
			}).Error
	})
	if err != nil {
		Err(c, http.StatusInternalServerError, "操作失败")
		return
	}
	OK(c, gin.H{"status": model.ReportResolved})
}

// excerpt 生成按字符截断的内容摘要。
func excerpt(s string, n int) string {
	s = strings.TrimSpace(s)
	if runes := []rune(s); len(runes) > n {
		return string(runes[:n]) + "…"
	}
	return s
}
