package handler

import (
	"errors"
	"fmt"
	mathrand "math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/middleware"
	"linjinforum/internal/model"
)

// cstZone 签到日界采用中国标准时间（UTC+8），避免容器 UTC 时区导致
// 「北京时间早上 8 点才能签新一天」的违和感。
var cstZone = time.FixedZone("CST", 8*3600)

// checkinDay 返回当前签到日（YYYY-MM-DD，UTC+8）。
func checkinDay() string {
	return time.Now().In(cstZone).Format("2006-01-02")
}

// CheckinHandler 每日签到与积分。
type CheckinHandler struct {
	db *gorm.DB
}

// NewCheckinHandler 创建签到处理器。
func NewCheckinHandler(db *gorm.DB) *CheckinHandler {
	return &CheckinHandler{db: db}
}

// Do 签到：每天一次，随机获得 1-10 积分。
func (h *CheckinHandler) Do(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	day := checkinDay()

	var existing model.CheckIn
	if err := h.db.Where("user_id = ? AND day = ?", uid, day).First(&existing).Error; err == nil {
		Err(c, http.StatusConflict, "今天已经签到过了，明天再来吧")
		return
	}

	points := mathrand.IntN(10) + 1
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&model.CheckIn{UserID: uid, Day: day, Points: points}).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", uid).
			UpdateColumn("points", gorm.Expr("points + ?", points)).Error
	})
	if err != nil {
		// 并发双击等场景由唯一索引兜底
		if isUniqueViolation(err) {
			Err(c, http.StatusConflict, "今天已经签到过了，明天再来吧")
			return
		}
		Err(c, http.StatusInternalServerError, "签到失败")
		return
	}

	var user model.User
	h.db.Select("points").First(&user, uid)
	var days int64
	h.db.Model(&model.CheckIn{}).Where("user_id = ?", uid).Count(&days)
	OK(c, gin.H{"points_earned": points, "points": user.Points, "day": day, "total_days": days})
}

// Status 今日签到状态与积分余额。
func (h *CheckinHandler) Status(c *gin.Context) {
	uid := middleware.CurrentUserID(c)

	var ci model.CheckIn
	checked := h.db.Where("user_id = ? AND day = ?", uid, checkinDay()).First(&ci).Error == nil
	var user model.User
	h.db.Select("points").First(&user, uid)
	var days int64
	h.db.Model(&model.CheckIn{}).Where("user_id = ?", uid).Count(&days)
	OK(c, gin.H{
		"checked_today": checked,
		"today_points":  ci.Points,
		"points":        user.Points,
		"total_days":    days,
	})
}

// ---- 帖子加热 ----

var errInsufficientPoints = errors.New("insufficient points")

// HeatHandler 帖子加热：消耗积分提升帖子热度（1 积分 = 1 热度），任何登录用户可为任意帖子加热。
type HeatHandler struct {
	db *gorm.DB
}

// NewHeatHandler 创建加热处理器。
func NewHeatHandler(db *gorm.DB) *HeatHandler {
	return &HeatHandler{db: db}
}

type heatReq struct {
	Points int `json:"points" binding:"required,min=1,max=10000"`
}

// Heat 给帖子加热（POST /threads/:id/heat）。
func (h *HeatHandler) Heat(c *gin.Context) {
	threadID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Err(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}
	var req heatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, http.StatusBadRequest, "加热积分需在 1-10000 之间")
		return
	}
	uid := middleware.CurrentUserID(c)

	var thread model.Thread
	if err := h.db.First(&thread, threadID).Error; err != nil {
		Err(c, http.StatusNotFound, "帖子不存在")
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		// 条件更新原子扣减，余额不足时零行受影响
		res := tx.Model(&model.User{}).
			Where("id = ? AND points >= ?", uid, req.Points).
			UpdateColumn("points", gorm.Expr("points - ?", req.Points))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errInsufficientPoints
		}
		if err := tx.Create(&model.HeatRecord{ThreadID: thread.ID, UserID: uid, Points: req.Points}).Error; err != nil {
			return err
		}
		return tx.Model(&model.Thread{}).Where("id = ?", thread.ID).
			UpdateColumn("heat_count", gorm.Expr("heat_count + ?", req.Points)).Error
	})
	if errors.Is(err, errInsufficientPoints) {
		Err(c, http.StatusUnprocessableEntity, "积分不足，每日签到可获得 1-10 积分")
		return
	}
	if err != nil {
		Err(c, http.StatusInternalServerError, "加热失败")
		return
	}

	// 通知作者（自己加热自己的帖子不通知）
	if thread.AuthorID != uid {
		h.db.Create(&model.Notification{
			UserID:   thread.AuthorID,
			Type:     model.NotifyHeat,
			ActorID:  uid,
			ThreadID: thread.ID,
			Content:  fmt.Sprintf("+%d 热度 🔥", req.Points),
		})
	}

	var t model.Thread
	h.db.Select("heat_count").First(&t, thread.ID)
	var u model.User
	h.db.Select("points").First(&u, uid)
	OK(c, gin.H{"heat_count": t.HeatCount, "points": u.Points})
}
