package config

import (
	"crypto/rand"
	"encoding/base64"
)

// randomSecret 生成 base64 编码的随机密钥（开发模式兜底用）。
func randomSecret(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// 理论上极不可能失败；兜底返回固定字符串避免 panic
		return "dev-secret-not-secure"
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
