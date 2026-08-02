package handler

import (
	"regexp"
	"strconv"
	"strings"
)

// isUniqueViolation 判断错误是否为唯一约束冲突（兼容 PostgreSQL 与 SQLite）。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "23505") // PostgreSQL unique_violation
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// slugify 将名称转换为 URL 友好的 slug（小写 + 连字符）。
func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugChars.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// nonNegativeDelta 生成兼容 PostgreSQL 与 SQLite 的非负增减表达式：
// CASE WHEN col + delta < 0 THEN 0 ELSE col + delta END（SQLite 无 GREATEST）。
func nonNegativeDelta(column string, delta int) string {
	return "CASE WHEN " + column + " + " + strconv.Itoa(delta) +
		" < 0 THEN 0 ELSE " + column + " + " + strconv.Itoa(delta) + " END"
}
