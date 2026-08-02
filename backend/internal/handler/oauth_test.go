package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"linjinforum/internal/config"
)

func testOAuthHandler() *OAuthHandler {
	return &OAuthHandler{cfg: &config.Config{JWTSecret: "test-secret-for-unit"}}
}

func TestOAuthStateRoundtrip(t *testing.T) {
	h := testOAuthHandler()
	state := h.signState()
	if !h.verifyState(state) {
		t.Fatal("合法 state 应通过校验")
	}
}

func TestOAuthStateRejectsTampered(t *testing.T) {
	h := testOAuthHandler()
	state := h.signState()
	tampered := state[:len(state)-2] + "xx"
	if h.verifyState(tampered) {
		t.Fatal("篡改的 state 不应通过")
	}
	if h.verifyState("") || h.verifyState("garbage") {
		t.Fatal("垃圾 state 不应通过")
	}
	// 换密钥后旧 state 失效
	other := &OAuthHandler{cfg: &config.Config{JWTSecret: "another-secret"}}
	if other.verifyState(state) {
		t.Fatal("跨密钥 state 不应通过")
	}
}

func TestTelegramAuthVerify(t *testing.T) {
	botToken := "123456:TEST_BOT_TOKEN"
	payload := map[string]any{
		"id":         float64(987654321),
		"first_name": "张",
		"username":   "zhangsan",
		"auth_date":  float64(time.Now().Unix()),
	}
	// 按官方算法计算合法 hash
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+telegramField(payload, k))
	}
	secret := sha256.Sum256([]byte(botToken))
	m := hmac.New(sha256.New, secret[:])
	m.Write([]byte(strings.Join(pairs, "\n")))
	payload["hash"] = hex.EncodeToString(m.Sum(nil))

	if !verifyTelegramAuth(payload, botToken) {
		t.Fatal("合法 Telegram 载荷应通过校验")
	}
	payload["username"] = "hacker"
	if verifyTelegramAuth(payload, botToken) {
		t.Fatal("被篡改的载荷不应通过")
	}
}

func TestTOTPGenerateValidate(t *testing.T) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "测试论坛", AccountName: "alice"})
	if err != nil {
		t.Fatalf("生成失败: %v", err)
	}
	if !strings.Contains(key.URL(), "issuer=") || !strings.Contains(key.URL(), "alice") {
		t.Fatalf("otpauth URL 应包含签发方与账户: %s", key.URL())
	}
	code, err := totp.GenerateCode(key.Secret(), time.Now())
	if err != nil {
		t.Fatalf("生成验证码失败: %v", err)
	}
	if !totp.Validate(code, key.Secret()) {
		t.Fatal("当前时间窗验证码应通过")
	}
	if totp.Validate("000000", key.Secret()) && code != "000000" {
		t.Fatal("错误验证码不应通过")
	}
}

func TestTOTPGuard(t *testing.T) {
	g := newTOTPGuard()
	for i := 0; i < totpMaxFails; i++ {
		if !g.allow("bob") {
			t.Fatalf("第 %d 次失败前不应封锁", i+1)
		}
		g.recordFail("bob")
	}
	if g.allow("bob") {
		t.Fatal("达到失败上限后应封锁")
	}
	g.reset("bob")
	if !g.allow("bob") {
		t.Fatal("重置后应放行")
	}
	// 防重放
	if !g.markUsed(1, "123456") {
		t.Fatal("首次使用应放行")
	}
	if g.markUsed(1, "123456") {
		t.Fatal("重复使用同一验证码应拒绝")
	}
	if !g.markUsed(1, "654321") {
		t.Fatal("新验证码应放行")
	}
}
