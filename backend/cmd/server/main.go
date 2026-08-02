// 麟烬论坛后端服务入口。
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"linjinforum/internal/config"
	"linjinforum/internal/database"
	"linjinforum/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[FATAL] 配置加载失败: %v", err)
	}

	// 生产模式（GIN_MODE=release 由部署环境控制）关闭调试日志
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 数据库连接 + 自动迁移
	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("[FATAL] 数据库初始化失败: %v", err)
	}
	log.Printf("[INFO] 数据库连接成功（driver=%s）", cfg.DBDriver)

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	router.New(cfg, db).Register(engine)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("[INFO] %s 启动，监听 :%s", cfg.AppName, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[FATAL] HTTP 服务异常退出: %v", err)
		}
	}()

	// 优雅停机
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[INFO] 收到退出信号，正在优雅关闭…")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] 关闭异常: %v", err)
	}
	log.Println("[INFO] 服务已退出")
}
