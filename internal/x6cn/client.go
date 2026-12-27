package x6cn

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Client talks to one domestic station. The cookie jar keeps the x6h
// captcha cookie for the SMS send that follows.
type Client struct {
	Site    string
	HTTP    *http.Client
	Version string
	ua      string
	mu      sync.Mutex
}

func (c *Client) site() string {
	s, err := c.resolvedSite()
	if err != nil {
		return ""
	}
	return s
}

func (c *Client) resolvedSite() (string, error) {
	raw := SiteURL()
	if c != nil && c.Site != "" {
		raw = strings.TrimRight(c.Site, "/")
	}
	return CheckOrigin(raw)
}

func (c *Client) http() *http.Client {
	if c == nil {
		jar, _ := cookiejar.New(nil)
		return &http.Client{Timeout: 30 * time.Second, Jar: jar}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.HTTP != nil {
		// A caller-supplied client still has to keep the x6h cookie from
		// /x6h/verify through /api/v1/auth/sms/send.
		if c.HTTP.Jar == nil {
			jar, _ := cookiejar.New(nil)
			c.HTTP.Jar = jar
		}
		return c.HTTP
	}
	jar, _ := cookiejar.New(nil)
	c.HTTP = &http.Client{Timeout: 30 * time.Second, Jar: jar}
	return c.HTTP
}

func (c *Client) userAgent() string {
	if c == nil {
		return UserAgent("")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ua != "" {
		return c.ua
	}
	c.ua = UserAgent(c.Version)
	return c.ua
}

func (c *Client) do(ctx context.Context, method, path string, body any, token string) (int, http.Header, []byte, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, nil, err
		}
		rdr = bytes.NewReader(b)
	}
	site, err := c.resolvedSite()
	if err != nil {
		return 0, nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, site+path, rdr)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("User-Agent", c.userAgent())
	req.Header.Set("Accept-Language", "zh-CN")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.http().Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return res.StatusCode, res.Header, nil, err
	}
	return res.StatusCode, res.Header, raw, nil
}

type envelope struct {
	Code    any             `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
	OK      *bool           `json:"ok"`
}

func parseAPI(status int, hdr http.Header, raw []byte) (json.RawMessage, error) {
	var env envelope
	_ = json.Unmarshal(raw, &env)
	code := ""
	switch v := env.Code.(type) {
	case string:
		code = v
	case float64:
		if v != 0 {
			code = env.Reason
			if code == "" {
				code = fmt.Sprintf("%.0f", v)
			}
		}
	}
	if env.Reason != "" {
		code = env.Reason
	}
	// nginx answers a missing or expired x6h cookie with 403 and no
	// reason, and the message names 人机验证. A business 403 names its
	// reason. Backend mode is also a 403 with no reason, and its
	// message does not mention the captcha.
	if status == 403 && env.Reason == "" && code != "TOKEN_EXPIRED" && code != "UNAUTHORIZED" && captchaGate(env.Message) {
		msg := env.Message
		if msg == "" {
			msg = "请先完成人机验证"
		}
		return nil, &Error{HTTP: status, Code: "CAPTCHA_REQUIRED", Message: msg, RetryAfter: retryAfter(hdr.Get("Retry-After"))}
	}
	if status == 429 {
		msg := env.Message
		if msg == "" {
			msg = env.Error
		}
		if code == "" {
			code = "RATE_LIMITED"
		}
		return nil, &Error{HTTP: status, Code: code, Message: msg, RetryAfter: retryAfter(hdr.Get("Retry-After"))}
	}
	if status >= 400 || (code != "" && code != "0") {
		msg := env.Message
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		if code == "" {
			code = fmt.Sprintf("HTTP_%d", status)
		}
		return nil, &Error{HTTP: status, Code: code, Message: msg, RetryAfter: retryAfter(hdr.Get("Retry-After"))}
	}
	if len(env.Data) > 0 && string(env.Data) != "null" {
		return env.Data, nil
	}
	return raw, nil
}

// PublicSettings is GET /api/v1/settings/public.
type PublicSettings struct {
	SMSEnabled            bool   `json:"sms_enabled"`
	RegistrationEnabled   bool   `json:"registration_enabled"`
	InvitationCodeEnabled bool   `json:"invitation_code_enabled"`
	PromoCodeEnabled      bool   `json:"promo_code_enabled"`
	TOTPEnabled           bool   `json:"totp_enabled"`
	APIBaseURL            string `json:"api_base_url"`
	BackendModeEnabled    bool   `json:"backend_mode_enabled"`
	SiteName              string `json:"site_name"`
}

func (c *Client) PublicSettings(ctx context.Context) (PublicSettings, error) {
	st, hdr, raw, err := c.do(ctx, http.MethodGet, "/api/v1/settings/public", nil, "")
	if err != nil {
		return PublicSettings{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return PublicSettings{}, err
	}
	var out PublicSettings
	if err := json.Unmarshal(data, &out); err != nil {
		return PublicSettings{}, err
	}
	return out, nil
}

// Challenge is GET /x6h/challenge.
type Challenge struct {
	Key   string `json:"key"`
	Image string `json:"image"`
	Thumb string `json:"thumb"`
	N     int    `json:"n"`
}

func (c *Client) Challenge(ctx context.Context) (Challenge, error) {
	st, _, raw, err := c.do(ctx, http.MethodGet, "/x6h/challenge", nil, "")
	if err != nil {
		return Challenge{}, err
	}
	if st != 200 {
		return Challenge{}, &Error{HTTP: st, Message: "人机验证题目获取失败"}
	}
	var ch Challenge
	if err := json.Unmarshal(raw, &ch); err != nil {
		return Challenge{}, err
	}
	if ch.Key == "" || ch.Image == "" {
		return Challenge{}, &Error{HTTP: st, Message: "人机验证题目获取失败"}
	}
	return ch, nil
}

// Verify posts the click coordinates. On success the jar holds x6h.
func (c *Client) Verify(ctx context.Context, key string, dots []int) error {
	st, _, raw, err := c.do(ctx, http.MethodPost, "/x6h/verify", map[string]any{"key": key, "dots": dots}, "")
	if err != nil {
		return err
	}
	var got struct {
		OK bool `json:"ok"`
	}
	_ = json.Unmarshal(raw, &got)
	if st != 200 || !got.OK {
		return &Error{HTTP: st, Code: "CAPTCHA_FAILED", Message: "人机验证没有通过，请再试一次"}
	}
	return nil
}

// SMSSend asks for a login code. The captcha cookie must already be in the jar.
func (c *Client) SMSSend(ctx context.Context, phone string) (countdown int, err error) {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/auth/sms/send", map[string]string{"phone": phone, "scene": "login"}, "")
	if err != nil {
		return 0, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return 0, err
	}
	var out struct {
		Countdown int `json:"countdown"`
	}
	_ = json.Unmarshal(data, &out)
	if out.Countdown == 0 {
		out.Countdown = 60
	}
	return out.Countdown, nil
}

// Tokens is a successful login or refresh.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Requires2FA  bool   `json:"requires_2fa"`
	TempToken    string `json:"temp_token"`
	UserEmail    string `json:"user_email_masked"`
}

func decodeTokens(data json.RawMessage) (Tokens, error) {
	var t Tokens
	if err := json.Unmarshal(data, &t); err != nil {
		return Tokens{}, err
	}
	return t, nil
}

// SMSLogin signs in with a phone number and code. Promo and invite fields
// are omitted: this launcher does not collect them.
func (c *Client) SMSLogin(ctx context.Context, phone, code string) (Tokens, error) {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/auth/sms/login", map[string]string{
		"phone": phone, "code": code,
	}, "")
	if err != nil {
		return Tokens{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return Tokens{}, err
	}
	return decodeTokens(data)
}

// EmailLogin signs in with email and password.
func (c *Client) EmailLogin(ctx context.Context, email, password string) (Tokens, error) {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": email, "password": password,
	}, "")
	if err != nil {
		return Tokens{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return Tokens{}, err
	}
	return decodeTokens(data)
}

// Login2FA finishes a login that asked for a TOTP code.
func (c *Client) Login2FA(ctx context.Context, temp, totp string) (Tokens, error) {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/auth/login/2fa", map[string]string{
		"temp_token": temp, "totp_code": totp,
	}, "")
	if err != nil {
		return Tokens{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return Tokens{}, err
	}
	return decodeTokens(data)
}

// Refresh rotates the refresh token. Callers must single-flight this.
func (c *Client) Refresh(ctx context.Context, refresh string) (Tokens, error) {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": refresh,
	}, "")
	if err != nil {
		return Tokens{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return Tokens{}, err
	}
	return decodeTokens(data)
}

// Model is one bootstrap or models-list row. The id is kept verbatim.
type Model struct {
	ID            string `json:"id"`
	DisplayName   string `json:"display_name"`
	Vendor        string `json:"vendor"`
	ContextWindow int    `json:"context_window"`
}

// BootstrapResult is POST /api/v1/client/bootstrap.
type BootstrapResult struct {
	APIKey  string  `json:"api_key"`
	BaseURL string  `json:"base_url"`
	Models  []Model `json:"models"`
	User    struct {
		Display      string `json:"display"`
		Balance      any    `json:"balance"`
		Currency     string `json:"currency"`
		Subscription *struct {
			Plan string `json:"plan"`
		} `json:"subscription"`
	} `json:"user"`
}

func (c *Client) Bootstrap(ctx context.Context, token, deviceID, deviceName, version string) (BootstrapResult, error) {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/client/bootstrap", map[string]string{
		"device_id": deviceID, "device_name": deviceName, "client": ClientName, "client_version": version,
	}, token)
	if err != nil {
		return BootstrapResult{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return BootstrapResult{}, err
	}
	var out BootstrapResult
	if err := json.Unmarshal(data, &out); err != nil {
		return BootstrapResult{}, err
	}
	if out.APIKey == "" || out.BaseURL == "" {
		return BootstrapResult{}, &Error{Message: "bootstrap 没有返回 API Key 或网关地址"}
	}
	return out, nil
}

// ModelsResult is GET /api/v1/client/models.
type ModelsResult struct {
	BaseURL string  `json:"base_url"`
	Models  []Model `json:"models"`
}

func (c *Client) Models(ctx context.Context, token, deviceID string) (ModelsResult, error) {
	q := url.Values{"device_id": {deviceID}}
	st, hdr, raw, err := c.do(ctx, http.MethodGet, "/api/v1/client/models?"+q.Encode(), nil, token)
	if err != nil {
		return ModelsResult{}, err
	}
	data, err := parseAPI(st, hdr, raw)
	if err != nil {
		return ModelsResult{}, err
	}
	var out ModelsResult
	if err := json.Unmarshal(data, &out); err != nil {
		return ModelsResult{}, err
	}
	return out, nil
}

// ClientLogout records the device logout. revoke stops the device key.
func (c *Client) ClientLogout(ctx context.Context, token, deviceID string, revoke bool) error {
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/client/logout", map[string]any{
		"device_id": deviceID, "revoke_key": revoke,
	}, token)
	if err != nil {
		return err
	}
	_, err = parseAPI(st, hdr, raw)
	if err != nil {
		var he *Error
		if errorsAs(err, &he) && he.Code == "CLIENT_DEVICE_NOT_FOUND" {
			return nil
		}
	}
	return err
}

// AuthLogout revokes the refresh token.
func (c *Client) AuthLogout(ctx context.Context, refresh string) error {
	if refresh == "" {
		return nil
	}
	st, hdr, raw, err := c.do(ctx, http.MethodPost, "/api/v1/auth/logout", map[string]string{
		"refresh_token": refresh,
	}, "")
	if err != nil {
		return err
	}
	_, err = parseAPI(st, hdr, raw)
	return err
}

func captchaGate(msg string) bool {
	return msg == "" || strings.Contains(msg, "人机验证")
}

func errorsAs(err error, target **Error) bool {
	if err == nil {
		return false
	}
	e, ok := err.(*Error)
	if !ok {
		return false
	}
	*target = e
	return true
}
