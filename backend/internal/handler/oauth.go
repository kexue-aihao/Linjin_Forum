package handler

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"linjinforum/internal/config"
	"linjinforum/internal/model"
	"linjinforum/internal/settings"
)

// OAuthHandler 第三方登录：GitHub / Google（授权码流程）+ Telegram（登录组件）。
type OAuthHandler struct {
	db   *gorm.DB
	cfg  *config.Config
	http *http.Client
}

// NewOAuthHandler 创建第三方登录处理器。
func NewOAuthHandler(db *gorm.DB, cfg *config.Config) *OAuthHandler {
	return &OAuthHandler{db: db, cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

// ---- 动态配置（站点设置优先，环境变量回退；管理后台可在线修改）----

func (h *OAuthHandler) opt(key, fallback string) string {
	return settings.Get(h.db, key, fallback)
}

func (h *OAuthHandler) githubClientID() string {
	return h.opt(model.SettingOAuthGitHubID, h.cfg.OAuthGitHubClientID)
}

func (h *OAuthHandler) githubClientSecret() string {
	return h.opt(model.SettingOAuthGitHubSecret, h.cfg.OAuthGitHubClientSecret)
}

func (h *OAuthHandler) googleClientID() string {
	return h.opt(model.SettingOAuthGoogleID, h.cfg.OAuthGoogleClientID)
}

func (h *OAuthHandler) googleClientSecret() string {
	return h.opt(model.SettingOAuthGoogleSecret, h.cfg.OAuthGoogleClientSecret)
}

func (h *OAuthHandler) telegramBotToken() string {
	return h.opt(model.SettingTelegramToken, h.cfg.TelegramBotToken)
}

func (h *OAuthHandler) externalURL() string {
	return h.opt(model.SettingExternalURL, h.cfg.ExternalURL)
}

// oauthProfile 各提供商归一化后的用户信息。
type oauthProfile struct {
	Provider    string
	UID         string
	DisplayName string // 提供商侧昵称/登录名
	Email       string // 可为空
	Username    string // 建号时的首选用户名
}

// ---- 授权跳转 ----

// Redirect 跳转到提供商授权页（GET /api/auth/oauth/:provider）。
func (h *OAuthHandler) Redirect(c *gin.Context) {
	provider := c.Param("provider")
	state := h.signState()
	redirectURI := h.callbackURL(c, provider)

	var target string
	switch provider {
	case "github":
		if h.githubClientID() == "" {
			Err(c, http.StatusNotFound, "GitHub 登录未启用")
			return
		}
		target = "https://github.com/login/oauth/authorize?" + url.Values{
			"client_id":    {h.githubClientID()},
			"redirect_uri": {redirectURI},
			"scope":        {"read:user user:email"},
			"state":        {state},
		}.Encode()
	case "google":
		if h.googleClientID() == "" {
			Err(c, http.StatusNotFound, "Google 登录未启用")
			return
		}
		target = "https://accounts.google.com/o/oauth2/v2/auth?" + url.Values{
			"client_id":     {h.googleClientID()},
			"redirect_uri":  {redirectURI},
			"response_type": {"code"},
			"scope":         {"openid email profile"},
			"state":         {state},
		}.Encode()
	default:
		Err(c, http.StatusNotFound, "不支持的登录方式")
		return
	}
	c.Redirect(http.StatusFound, target)
}

// Callback 提供商回调（GET /api/auth/oauth/:provider/callback）。
// 成功后跳转前端 /oauth/result#token=...（token 放 fragment，不进服务器日志）。
func (h *OAuthHandler) Callback(c *gin.Context) {
	provider := c.Param("provider")
	if !h.verifyState(c.Query("state")) {
		h.resultRedirect(c, "", "登录状态校验失败，请重试")
		return
	}
	code := c.Query("code")
	if code == "" {
		h.resultRedirect(c, "", "授权被取消")
		return
	}

	var profile *oauthProfile
	var err error
	switch provider {
	case "github":
		profile, err = h.githubProfile(c, code)
	case "google":
		profile, err = h.googleProfile(c, code)
	default:
		h.resultRedirect(c, "", "不支持的登录方式")
		return
	}
	if err != nil {
		h.resultRedirect(c, "", "获取账号信息失败："+err.Error())
		return
	}

	token, errMsg := h.loginWithProfile(profile)
	h.resultRedirect(c, token, errMsg)
}

// TelegramLogin Telegram 登录组件回调（POST，组件 JS 拿到用户数据后提交）。
func (h *OAuthHandler) TelegramLogin(c *gin.Context) {
	botToken := h.telegramBotToken()
	if botToken == "" {
		Err(c, http.StatusNotFound, "Telegram 登录未启用")
		return
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		Err(c, http.StatusBadRequest, "参数不合法")
		return
	}
	if !verifyTelegramAuth(payload, botToken) {
		Err(c, http.StatusUnauthorized, "Telegram 登录校验失败")
		return
	}
	// auth_date 超过 24 小时视为过期
	if ts, ok := payload["auth_date"].(float64); ok {
		if time.Since(time.Unix(int64(ts), 0)) > 24*time.Hour {
			Err(c, http.StatusUnauthorized, "登录凭证已过期，请重新登录")
			return
		}
	}

	uid := telegramField(payload, "id")
	username := telegramField(payload, "username")
	first := telegramField(payload, "first_name")
	last := telegramField(payload, "last_name")
	display := strings.TrimSpace(first + " " + last)
	if display == "" {
		display = username
	}
	if username == "" {
		username = "tg_" + uid
	}

	token, errMsg := h.loginWithProfile(&oauthProfile{
		Provider:    "telegram",
		UID:         uid,
		DisplayName: display,
		Username:    username,
	})
	if errMsg != "" {
		Err(c, http.StatusForbidden, errMsg)
		return
	}
	OK(c, gin.H{"token": token})
}

// ---- 提供商 API ----

func (h *OAuthHandler) githubProfile(c *gin.Context, code string) (*oauthProfile, error) {
	// 换取 access token
	form := url.Values{
		"client_id":     {h.githubClientID()},
		"client_secret": {h.githubClientSecret()},
		"code":          {code},
		"redirect_uri":  {h.callbackURL(c, "github")},
	}
	req, _ := http.NewRequest(http.MethodPost,
		"https://github.com/login/oauth/access_token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := h.doJSON(req, &tokenResp); err != nil {
		return nil, err
	}
	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("GitHub 未返回访问令牌")
	}

	// 拉取用户信息
	req, _ = http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	var user struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := h.doJSON(req, &user); err != nil {
		return nil, err
	}
	display := user.Name
	if display == "" {
		display = user.Login
	}
	return &oauthProfile{
		Provider:    "github",
		UID:         strconv.FormatInt(user.ID, 10),
		DisplayName: display,
		Email:       user.Email,
		Username:    user.Login,
	}, nil
}

func (h *OAuthHandler) googleProfile(c *gin.Context, code string) (*oauthProfile, error) {
	form := url.Values{
		"client_id":     {h.googleClientID()},
		"client_secret": {h.googleClientSecret()},
		"code":          {code},
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {h.callbackURL(c, "google")},
	}
	req, _ := http.NewRequest(http.MethodPost,
		"https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := h.doJSON(req, &tokenResp); err != nil {
		return nil, err
	}
	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("Google 未返回访问令牌")
	}

	req, _ = http.NewRequest(http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	var user struct {
		Sub   string `json:"sub"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := h.doJSON(req, &user); err != nil {
		return nil, err
	}
	username := user.Name
	if i := strings.Index(user.Email, "@"); i > 0 {
		username = user.Email[:i]
	}
	return &oauthProfile{
		Provider:    "google",
		UID:         user.Sub,
		DisplayName: user.Name,
		Email:       user.Email,
		Username:    username,
	}, nil
}

func (h *OAuthHandler) doJSON(req *http.Request, out any) error {
	resp, err := h.http.Do(req)
	if err != nil {
		return fmt.Errorf("请求提供商失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("提供商响应 HTTP %d", resp.StatusCode)
	}
	return json.Unmarshal(body, out)
}

// ---- 账号绑定 / 建号 ----

// loginWithProfile 按 (provider, uid) 找绑定账号；不存在则自动建号。返回 (token, 错误信息)。
func (h *OAuthHandler) loginWithProfile(p *oauthProfile) (string, string) {
	var identity model.OAuthIdentity
	var user model.User

	err := h.db.Where("provider = ? AND provider_uid = ?", p.Provider, p.UID).First(&identity).Error
	if err == nil {
		if err := h.db.First(&user, identity.UserID).Error; err != nil {
			return "", "绑定的账号不存在"
		}
	} else {
		created, cerr := h.createOAuthUser(p)
		if cerr != nil {
			return "", "创建账号失败，请稍后重试"
		}
		user = *created
	}

	if user.Status == model.UserBanned {
		return "", "账号已被封禁，请联系管理员"
	}
	auth := &AuthHandler{db: h.db, cfg: h.cfg}
	token, err := auth.issueToken(&user)
	if err != nil {
		return "", "签发登录凭证失败"
	}
	return token, ""
}

var usernameSanitizer = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

func (h *OAuthHandler) createOAuthUser(p *oauthProfile) (*model.User, error) {
	// 生成唯一用户名
	base := usernameSanitizer.ReplaceAllString(p.Username, "")
	if len(base) < 2 {
		base = p.Provider + "_" + p.UID
	}
	if len(base) > 24 {
		base = base[:24]
	}
	username := base
	for i := 0; i < 5; i++ {
		var cnt int64
		h.db.Model(&model.User{}).Where("username = ?", username).Count(&cnt)
		if cnt == 0 {
			break
		}
		username = fmt.Sprintf("%s_%s", base, randomHex(3))
	}

	email := strings.ToLower(strings.TrimSpace(p.Email))
	if email == "" {
		email = fmt.Sprintf("%s_%s@oauth.invalid", p.Provider, p.UID)
	}

	// OAuth 账号不设可用密码：写入随机串的哈希（无法用密码登录，可绑定 TOTP）
	randomPw := randomHex(32)
	hash, err := bcrypt.GenerateFromPassword([]byte(randomPw), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	nickname := p.DisplayName
	if nickname == "" {
		nickname = username
	}

	role := model.RoleUser
	if h.cfg.AdminBootstrap {
		var userCount int64
		if err := h.db.Model(&model.User{}).Count(&userCount).Error; err == nil && userCount == 0 {
			role = model.RoleAdmin
		}
	}

	user := model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Nickname:     nickname,
		Role:         role,
		Status:       model.UserActive,
	}
	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return tx.Create(&model.OAuthIdentity{
			UserID:      user.ID,
			Provider:    p.Provider,
			ProviderUID: p.UID,
			DisplayName: p.DisplayName,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ---- state 签名（无状态防 CSRF）----

// signState 生成 base64(nonce|ts|hmac) 的短时效 state。
func (h *OAuthHandler) signState() string {
	nonce := randomHex(8)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	mac := h.stateMAC(nonce, ts)
	return base64.RawURLEncoding.EncodeToString([]byte(nonce + "|" + ts + "|" + mac))
}

func (h *OAuthHandler) verifyState(state string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		return false
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 3 {
		return false
	}
	ts, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Since(time.Unix(ts, 0)) > 10*time.Minute {
		return false
	}
	expect := h.stateMAC(parts[0], parts[1])
	return hmac.Equal([]byte(expect), []byte(parts[2]))
}

func (h *OAuthHandler) stateMAC(nonce, ts string) string {
	m := hmac.New(sha256.New, []byte(h.cfg.JWTSecret))
	m.Write([]byte("oauth-state|" + nonce + "|" + ts))
	return hex.EncodeToString(m.Sum(nil))
}

// ---- Telegram 校验 ----

// verifyTelegramAuth 按官方算法校验登录组件数据：
// secret = SHA256(bot_token)，hash = HMAC-SHA256(按键排序的 k=v 换行串, secret)。
func verifyTelegramAuth(payload map[string]any, botToken string) bool {
	gotHash, _ := payload["hash"].(string)
	if gotHash == "" {
		return false
	}
	keys := make([]string, 0, len(payload))
	for k := range payload {
		if k != "hash" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+telegramField(payload, k))
	}
	checkString := strings.Join(pairs, "\n")

	secret := sha256.Sum256([]byte(botToken))
	m := hmac.New(sha256.New, secret[:])
	m.Write([]byte(checkString))
	expect := hex.EncodeToString(m.Sum(nil))
	return hmac.Equal([]byte(expect), []byte(gotHash))
}

// telegramField 将 Telegram 载荷字段统一转为字符串（数字不带小数点）。
func telegramField(payload map[string]any, key string) string {
	switch v := payload[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatInt(int64(v), 10)
	case bool:
		return strconv.FormatBool(v)
	default:
		return ""
	}
}

// ---- 工具 ----

// callbackURL 计算 OAuth 回调地址：优先站点设置/环境变量的对外地址，否则按请求推导。
func (h *OAuthHandler) callbackURL(c *gin.Context, provider string) string {
	base := strings.TrimRight(h.externalURL(), "/")
	if base == "" {
		scheme := "http"
		if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
			scheme = proto
		} else if c.Request.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + c.Request.Host
	}
	return base + "/api/auth/oauth/" + provider + "/callback"
}

// resultRedirect 跳转前端结果页；token/错误放 URL fragment（不进服务器访问日志）。
func (h *OAuthHandler) resultRedirect(c *gin.Context, token, errMsg string) {
	base := strings.TrimRight(h.externalURL(), "/")
	if base == "" {
		scheme := "http"
		if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
			scheme = proto
		} else if c.Request.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + c.Request.Host
	}
	if errMsg != "" {
		c.Redirect(http.StatusFound, base+"/oauth/result#error="+url.QueryEscape(errMsg))
		return
	}
	c.Redirect(http.StatusFound, base+"/oauth/result#token="+url.QueryEscape(token))
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b)
}
