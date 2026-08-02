// Package database 负责数据库连接、自动迁移与种子数据。
package database

import (
	"fmt"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"linjinforum/internal/config"
	"linjinforum/internal/model"
)

// Open 建立数据库连接（pg / sqlite 双驱动）并执行自动迁移与种子初始化。
func Open(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.DBDriver {
	case "pg":
		dialector = postgres.Open(cfg.DSN())
	case "sqlite":
		dialector = sqlite.Open(cfg.SQLitePath)
	default:
		return nil, fmt.Errorf("不支持的数据库驱动: %s", cfg.DBDriver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层连接失败: %w", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 自动迁移：users/boards/threads/posts/likes/tags/notifications/messages
	// audit_rules/reports + thread_tags 连接表
	if err := db.AutoMigrate(
		&model.User{},
		&model.Board{},
		&model.Thread{},
		&model.Post{},
		&model.Like{},
		&model.Tag{},
		&model.Notification{},
		&model.Message{},
		&model.AuditRule{},
		&model.Report{},
	); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	if err := seed(db); err != nil {
		return nil, fmt.Errorf("初始化种子数据失败: %w", err)
	}
	return db, nil
}

// seed 在空库时写入默认版块。
func seed(db *gorm.DB) error {
	var boardCount int64
	if err := db.Model(&model.Board{}).Count(&boardCount).Error; err != nil {
		return err
	}
	if boardCount == 0 {
		boards := []model.Board{
			{Name: "综合讨论", Slug: "general", Description: "天南海北，畅所欲言", SortOrder: 1},
			{Name: "技术交流", Slug: "tech", Description: "编程与技术分享", SortOrder: 2},
			{Name: "站务反馈", Slug: "feedback", Description: "意见与建议、问题反馈", SortOrder: 3},
		}
		if err := db.Create(&boards).Error; err != nil {
			return err
		}
	}
	return nil
}
