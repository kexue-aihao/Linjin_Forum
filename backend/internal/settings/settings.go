// Package settings 提供站点级键值配置的读写（带默认值回退）。
package settings

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"linjinforum/internal/model"
)

// Get 读取配置值；不存在或读取失败时返回 fallback。
func Get(db *gorm.DB, key, fallback string) string {
	var s model.Setting
	if err := db.First(&s, "key = ?", key).Error; err != nil || s.Value == "" {
		return fallback
	}
	return s.Value
}

// Set 写入配置（upsert）。
func Set(db *gorm.DB, key, value string) error {
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&model.Setting{Key: key, Value: value}).Error
}
