// Package config 负责加载后端运行时配置（环境变量 + .env 文件）。
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config 为后端全部运行时配置。
type Config struct {
	// HTTP 服务
	Port         string // 监听端口，默认 8080
	FrontendDist string // 前端静态文件目录（生产模式下由后端托管，可空）

	// PostgreSQL
	DBDriver   string // pg | sqlite（sqlite 仅用于本地开发/测试）
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string // disable | require
	SQLitePath string // sqlite 驱动时的数据库文件路径

	// 安全
	JWTSecret      string // JWT 签名密钥（生产必须配置，留空则开发模式自动生成）
	JWTExpireHours int    // JWT 有效期（小时）

	// OAuth 登录（对应 client id/secret 均配置时该提供商生效）
	ExternalURL             string // 站点对外地址（如 https://bbs.example.com），OAuth 回调用；留空按请求推导
	OAuthGitHubClientID     string
	OAuthGitHubClientSecret string
	OAuthGoogleClientID     string
	OAuthGoogleClientSecret string
	TelegramBotToken        string // Telegram 登录组件校验用
	TelegramBotName         string // Telegram Bot 用户名（不含 @），前端组件加载用

	// 其他
	AppName        string
	AdminBootstrap bool // 首次启动是否允许创建管理员
}

// Load 从 .env（若存在）与环境变量加载配置。
// 环境变量优先级高于 .env 文件；未设置时应用默认值。
func Load() (*Config, error) {
	// 加载项目根目录的 .env（可选，忽略不存在的情况）
	_ = godotenv.Load()
	// 兼容：也尝试加载 backend/.env
	_ = godotenv.Load(".env.backend")

	cfg := &Config{
		Port:             getEnv("FORUM_PORT", "8080"),
		FrontendDist:     getEnv("FORUM_FRONTEND_DIST", ""),
		DBDriver:         getEnv("FORUM_DB_DRIVER", "pg"),
		DBHost:           getEnv("FORUM_DB_HOST", "localhost"),
		DBPort:           getEnv("FORUM_DB_PORT", "5432"),
		DBUser:           getEnv("FORUM_DB_USER", "forum"),
		DBPassword:       getEnv("FORUM_DB_PASSWORD", "forum"),
		DBName:           getEnv("FORUM_DB_NAME", "forum"),
		DBSSLMode:        getEnv("FORUM_DB_SSLMODE", "disable"),
		SQLitePath:       getEnv("FORUM_DB_SQLITE_PATH", "forum.db"),
		JWTSecret:        getEnv("FORUM_JWT_SECRET", ""),
		JWTExpireHours:   getEnvInt("FORUM_JWT_EXPIRE_HOURS", 168),

		ExternalURL:             getEnv("FORUM_EXTERNAL_URL", ""),
		OAuthGitHubClientID:     getEnv("FORUM_OAUTH_GITHUB_CLIENT_ID", ""),
		OAuthGitHubClientSecret: getEnv("FORUM_OAUTH_GITHUB_CLIENT_SECRET", ""),
		OAuthGoogleClientID:     getEnv("FORUM_OAUTH_GOOGLE_CLIENT_ID", ""),
		OAuthGoogleClientSecret: getEnv("FORUM_OAUTH_GOOGLE_CLIENT_SECRET", ""),
		TelegramBotToken:        getEnv("FORUM_TELEGRAM_BOT_TOKEN", ""),
		TelegramBotName:         getEnv("FORUM_TELEGRAM_BOT_NAME", ""),

		AppName:          getEnv("FORUM_APP_NAME", "麟烬论坛"),
		AdminBootstrap:   getEnvBool("FORUM_ADMIN_BOOTSTRAP", true),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.DBDriver != "pg" && c.DBDriver != "sqlite" {
		return fmt.Errorf("FORUM_DB_DRIVER 必须是 pg 或 sqlite，当前为 %q", c.DBDriver)
	}
	if c.JWTSecret == "" {
		// 开发模式：自动生成临时密钥并告警
		c.JWTSecret = randomSecret(48)
		fmt.Fprintln(os.Stderr, "[WARN] FORUM_JWT_SECRET 未配置，已生成临时开发密钥（重启后失效），生产环境必须显式配置")
	}
	return nil
}

// DSN 返回 PostgreSQL 连接串。
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

// JWTExpire 返回 JWT 有效期。
func (c *Config) JWTExpire() time.Duration {
	return time.Duration(c.JWTExpireHours) * time.Hour
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}
