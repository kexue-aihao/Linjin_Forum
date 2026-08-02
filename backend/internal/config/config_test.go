package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// 清理环境变量影响
	for _, k := range []string{"FORUM_PORT", "FORUM_DB_HOST", "FORUM_JWT_SECRET", "FORUM_DB_DRIVER"} {
		os.Unsetenv(k)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() 失败: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("默认端口 = %q, want 8080", cfg.Port)
	}
	if cfg.DBDriver != "pg" {
		t.Errorf("默认 DBDriver = %q, want pg", cfg.DBDriver)
	}
	if cfg.JWTSecret == "" {
		t.Error("JWTSecret 未配置时应生成临时密钥")
	}
	if !cfg.AdminBootstrap {
		t.Error("默认 AdminBootstrap 应为 true")
	}
}

func TestLoadInvalidDBDriver(t *testing.T) {
	os.Setenv("FORUM_DB_DRIVER", "mysql")
	defer os.Unsetenv("FORUM_DB_DRIVER")

	if _, err := Load(); err == nil {
		t.Error("非法 DB_DRIVER 应返回错误")
	}
}

func TestDSN(t *testing.T) {
	cfg := &Config{
		DBHost: "db", DBPort: "5432", DBUser: "forum",
		DBPassword: "pw", DBName: "forum", DBSSLMode: "disable",
	}
	want := "host=db port=5432 user=forum password=pw dbname=forum sslmode=disable"
	if got := cfg.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}
