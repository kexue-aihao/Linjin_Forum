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
		// 本项目用 "0 = 无" 约定表达可选关联（如顶层楼层 parent_id=0、系统通知 actor_id=0），
		// 由应用层校验引用有效性；数据库外键会拒绝这类合法写入（PG 强制、SQLite 默认不强制，
		// 曾导致「本地正常、线上回复失败」），故关闭自动建外键。
		DisableForeignKeyConstraintWhenMigrating: true,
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
	// audit_rules/reports/settings/oauth_identities/polls + thread_tags 连接表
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
		&model.Setting{},
		&model.OAuthIdentity{},
		&model.Poll{},
		&model.PollOption{},
		&model.PollVote{},
		&model.CheckIn{},
		&model.HeatRecord{},
	); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 历史部署清理：早期版本迁移创建过与 "0 = 无" 约定冲突的外键，逐个移除（幂等）
	if cfg.DBDriver == "pg" {
		if err := dropLegacyConstraints(db); err != nil {
			return nil, fmt.Errorf("清理历史外键约束失败: %w", err)
		}
	}

	if err := seed(db); err != nil {
		return nil, fmt.Errorf("初始化种子数据失败: %w", err)
	}
	return db, nil
}

// dropLegacyConstraints 移除旧版本在 PG 上创建的、与 "0 = 无" 语义冲突的外键约束。
// 按列查询 information_schema 定位约束名（不依赖 GORM 命名规则），不存在则跳过。
func dropLegacyConstraints(db *gorm.DB) error {
	type fkRow struct {
		TableName      string
		ConstraintName string
	}
	var rows []fkRow
	err := db.Raw(`
		SELECT DISTINCT tc.table_name, tc.constraint_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
		  ON tc.constraint_name = kcu.constraint_name
		 AND tc.table_schema = kcu.table_schema
		WHERE tc.constraint_type = 'FOREIGN KEY'
		  AND tc.table_schema = current_schema()
		  AND (
		       (tc.table_name = 'posts'         AND kcu.column_name = 'parent_id')
		    OR (tc.table_name = 'notifications' AND kcu.column_name IN ('actor_id', 'thread_id'))
		  )`).Scan(&rows).Error
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := db.Exec(fmt.Sprintf(
			`ALTER TABLE %q DROP CONSTRAINT IF EXISTS %q`, r.TableName, r.ConstraintName,
		)).Error; err != nil {
			return err
		}
	}
	return nil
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
