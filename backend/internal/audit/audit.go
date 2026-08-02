// Package audit 提供基于正则规则的内容审计：命中启用中的规则即拒绝发布。
package audit

import (
	"log"
	"regexp"
	"sync"

	"gorm.io/gorm"

	"linjinforum/internal/model"
)

// 编译缓存：以 pattern 原文为键，进程内复用编译结果。
var (
	cacheMu sync.RWMutex
	cache   = map[string]*regexp.Regexp{}
)

func compiled(pattern string) (*regexp.Regexp, error) {
	cacheMu.RLock()
	re, ok := cache[pattern]
	cacheMu.RUnlock()
	if ok {
		return re, nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	cacheMu.Lock()
	cache[pattern] = re
	cacheMu.Unlock()
	return re, nil
}

// Validate 校验规则正则是否合法（管理端保存前调用）。
func Validate(pattern string) error {
	_, err := compiled(pattern)
	return err
}

// Violation 命中详情。
type Violation struct {
	RuleID uint
	Note   string
}

// Check 依次用启用中的规则匹配 texts，返回首个命中的规则；无命中返回 nil。
// 规则表异常时放行（审计属增强功能，不阻塞正常发布），但记录日志。
func Check(db *gorm.DB, texts ...string) *Violation {
	var rules []model.AuditRule
	if err := db.Where("enabled = ?", true).Find(&rules).Error; err != nil {
		log.Printf("[audit] 加载审计规则失败（本次放行）: %v", err)
		return nil
	}
	for _, rule := range rules {
		re, err := compiled(rule.Pattern)
		if err != nil {
			log.Printf("[audit] 规则 #%d 正则无效（跳过）: %v", rule.ID, err)
			continue
		}
		for _, text := range texts {
			if text != "" && re.MatchString(text) {
				return &Violation{RuleID: rule.ID, Note: rule.Note}
			}
		}
	}
	return nil
}

// Message 生成拒绝发布的用户提示。
func (v *Violation) Message() string {
	if v.Note != "" {
		return "内容包含违禁词汇（" + v.Note + "），无法发布"
	}
	return "内容包含违禁词汇，无法发布"
}
