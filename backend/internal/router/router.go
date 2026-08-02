// Package router 负责注册全部 HTTP 路由。
package router

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"linjinforum/internal/config"
	"linjinforum/internal/handler"
	"linjinforum/internal/middleware"
)

// Router 持有服务依赖并注册路由。
type Router struct {
	cfg *config.Config
	db  *gorm.DB
}

// New 创建路由器。
func New(cfg *config.Config, db *gorm.DB) *Router {
	return &Router{cfg: cfg, db: db}
}

// Register 注册全部路由到 engine。
func (r *Router) Register(engine *gin.Engine) {
	// 单镜像部署：后端直接托管前端构建产物（含 SPA 回退）
	if r.cfg.FrontendDist != "" {
		registerFrontend(engine, r.cfg.FrontendDist)
	}

	api := engine.Group("/api")

	// 健康检查
	api.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		if sqlDB, err := r.db.DB(); err == nil {
			if err := sqlDB.PingContext(c.Request.Context()); err != nil {
				dbStatus = "error"
			}
		} else {
			dbStatus = "error"
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"db":      dbStatus,
			"app":     r.cfg.AppName,
			"version": "0.1.0",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

	// 站点公开信息（站点名 + 可用登录方式）
	siteHandler := handler.NewSiteHandler(r.db, r.cfg)
	api.GET("/site", siteHandler.Info)

	// 认证
	authHandler := handler.NewAuthHandler(r.db, r.cfg)
	totpHandler := handler.NewTOTPHandler(r.db, r.cfg, siteHandler)
	oauthHandler := handler.NewOAuthHandler(r.db, r.cfg)
	mailHandler := handler.NewMailHandler(r.db, r.cfg, siteHandler)
	auth := api.Group("/auth")
	{
		auth.POST("/login-totp", totpHandler.Login)
		auth.GET("/oauth/:provider", oauthHandler.Redirect)
		auth.GET("/oauth/:provider/callback", oauthHandler.Callback)
		auth.POST("/oauth/telegram", oauthHandler.TelegramLogin)
		auth.POST("/email-code", mailHandler.SendEmailCode)
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.GET("/me", middleware.AuthRequired(r.cfg), authHandler.Me)
	}

	// 版块（公开）
	boardHandler := handler.NewBoardHandler(r.db)
	boards := api.Group("/boards")
	{
		boards.GET("", boardHandler.List)
		boards.GET("/:id", boardHandler.Get)
	}

	// 帖子（公开读 / 登录写）；详情用可选鉴权以便返回当前用户投票状态
	threadHandler := handler.NewThreadHandler(r.db)
	pollHandler := handler.NewPollHandler(r.db)
	heatHandler := handler.NewHeatHandler(r.db)
	threads := api.Group("/threads")
	{
		threads.GET("", threadHandler.List)
		threads.GET("/:id", middleware.AuthOptional(r.cfg), threadHandler.Get)
		threads.POST("", middleware.AuthRequired(r.cfg), threadHandler.Create)
		threads.PUT("/:id", middleware.AuthRequired(r.cfg), threadHandler.Update)
		threads.DELETE("/:id", middleware.AuthRequired(r.cfg), threadHandler.Delete)
		threads.POST("/:id/vote", middleware.AuthRequired(r.cfg), pollHandler.Vote)
		threads.POST("/:id/heat", middleware.AuthRequired(r.cfg), heatHandler.Heat)
	}

	// 楼层/评论（公开读 / 登录写）
	postHandler := handler.NewPostHandler(r.db)
	posts := api.Group("/posts")
	{
		posts.POST("/threads/:id", middleware.AuthRequired(r.cfg), postHandler.Create)
		posts.GET("/threads/:id", postHandler.List)
		posts.DELETE("/:id", middleware.AuthRequired(r.cfg), postHandler.Delete)
	}

	// 点赞（登录切换 / 公开查询状态）
	likeHandler := handler.NewLikeHandler(r.db)
	likes := api.Group("/likes")
	{
		likes.POST("/toggle", middleware.AuthRequired(r.cfg), likeHandler.Toggle)
		likes.GET("/status", likeHandler.Status)
	}

	// 搜索（公开，PG 全文检索 / SQLite LIKE 降级）
	searchHandler := handler.NewSearchHandler(r.db, r.cfg.DBDriver)
	api.GET("/search", searchHandler.Search)

	// 标签（公开）
	tagHandler := handler.NewTagHandler(r.db)
	api.GET("/tags", tagHandler.List)

	// 通知（登录）
	notificationHandler := handler.NewNotificationHandler(r.db)
	notifications := api.Group("/notifications", middleware.AuthRequired(r.cfg))
	{
		notifications.GET("", notificationHandler.List)
		notifications.GET("/unread-count", notificationHandler.UnreadCount)
		notifications.POST("/read", notificationHandler.MarkRead)
	}

	// 私信（登录）
	messageHandler := handler.NewMessageHandler(r.db)
	messages := api.Group("/messages", middleware.AuthRequired(r.cfg))
	{
		messages.GET("/conversations", messageHandler.Conversations)
		messages.GET("/unread-count", messageHandler.UnreadCount)
		messages.GET("/with/:id", messageHandler.History)
		messages.POST("/to/:id", messageHandler.Send)
	}

	// 用户主页（公开读）
	userHandler := handler.NewUserHandler(r.db)
	users := api.Group("/users")
	{
		users.GET("/:id", userHandler.Get)
		users.GET("/:id/threads", userHandler.Threads)
		users.GET("/:id/posts", userHandler.Posts)
	}

	// 当前用户资料维护（登录；与 /users/:id 分开避免路由通配冲突）
	checkinHandler := handler.NewCheckinHandler(r.db)
	me := api.Group("/me", middleware.AuthRequired(r.cfg))
	{
		me.PUT("/profile", userHandler.UpdateProfile)
		me.PUT("/password", userHandler.UpdatePassword)
		me.POST("/totp/setup", totpHandler.Setup)
		me.POST("/totp/confirm", totpHandler.Confirm)
		me.POST("/totp/disable", totpHandler.Disable)
		me.POST("/checkin", checkinHandler.Do)
		me.GET("/checkin/status", checkinHandler.Status)
	}

	// 内容举报（登录）
	reportHandler := handler.NewReportHandler(r.db)
	api.POST("/reports", middleware.AuthRequired(r.cfg), reportHandler.Create)

	// 管理后台（需管理员）
	adminHandler := handler.NewAdminHandler(r.db, r.cfg)
	admin := api.Group("/admin", middleware.AuthRequired(r.cfg), middleware.AdminRequired())
	{
		admin.GET("/stats", adminHandler.Stats)
		admin.GET("/settings", adminHandler.GetSettings)
		admin.PUT("/settings", adminHandler.UpdateSettings)
		admin.POST("/settings/test-mail", mailHandler.TestMail)

		adminBoards := admin.Group("/boards")
		{
			adminBoards.POST("", boardHandler.Create)
			adminBoards.PUT("/:id", boardHandler.Update)
			adminBoards.DELETE("/:id", boardHandler.Delete)
		}
		adminThreads := admin.Group("/threads")
		{
			adminThreads.POST("/:id/pin", threadHandler.SetPinned)
			adminThreads.POST("/:id/essence", threadHandler.SetEssence)
			adminThreads.POST("/:id/lock", threadHandler.Lock)
			adminThreads.POST("/:id/feature", threadHandler.SetFeatured)
		}
		adminUsers := admin.Group("/users")
		{
			adminUsers.GET("", adminHandler.Users)
			adminUsers.POST("/:id/status", adminHandler.SetUserStatus)
			adminUsers.POST("/:id/role", adminHandler.SetUserRole)
		}
		admin.GET("/posts", adminHandler.Posts)
		admin.DELETE("/tags/:id", adminHandler.DeleteTag)

		adminAudit := admin.Group("/audit-rules")
		{
			adminAudit.GET("", adminHandler.AuditRules)
			adminAudit.POST("", adminHandler.CreateAuditRule)
			adminAudit.PUT("/:id", adminHandler.UpdateAuditRule)
			adminAudit.DELETE("/:id", adminHandler.DeleteAuditRule)
		}

		adminReports := admin.Group("/reports")
		{
			adminReports.GET("", reportHandler.AdminList)
			adminReports.POST("/:id/resolve", reportHandler.AdminResolve)
		}

	}
}

// registerFrontend 托管前端静态资源：
//   - 命中真实文件直接返回（/assets 指纹资源带一个月不可变缓存）
//   - /api 前缀的未知路径返回 JSON 404
//   - 其余路径回退到 index.html（SPA 前端路由）
func registerFrontend(engine *gin.Engine, dist string) {
	index := filepath.Join(dist, "index.html")
	engine.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") || p == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
			return
		}
		// filepath.Clean 归一化路径，配合前导 / 防止目录穿越
		full := filepath.Join(dist, filepath.Clean("/"+p))
		if st, err := os.Stat(full); err == nil && !st.IsDir() {
			if strings.HasPrefix(p, "/assets/") {
				c.Header("Cache-Control", "public, max-age=2592000, immutable")
			}
			c.File(full)
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.File(index)
	})
}
