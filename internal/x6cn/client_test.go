package x6cn

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type station struct {
	mu            sync.Mutex
	smsCookie     bool
	refreshN      atomic.Int32
	bootstrapN    atomic.Int32
	logoutN       atomic.Int32
	authLogoutN   atomic.Int32
	modelsMissing bool
	expireAccess  bool
	refreshFail   bool
	need2FA       bool
	rateLimit     bool
	lastUA        string
	lastLang      string
	smsBody       string
	access        string
	refresh       string
}

func (s *station) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.lastUA = r.Header.Get("User-Agent")
	s.lastLang = r.Header.Get("Accept-Language")
	s.mu.Unlock()
	write := func(status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	ok := func(data any) {
		write(200, map[string]any{"code": 0, "message": "success", "data": data})
	}
	switch {
	case r.URL.Path == "/api/v1/settings/public":
		ok(map[string]any{"sms_enabled": true, "registration_enabled": true, "api_base_url": "http://" + r.Host + "/v1", "site_name": "X6"})
	case r.URL.Path == "/x6h/challenge":
		write(200, map[string]any{"key": "abc", "image": "data:image/jpeg;base64,xx", "thumb": "data:image/png;base64,yy", "n": 3})
	case r.URL.Path == "/x6h/verify":
		http.SetCookie(w, &http.Cookie{Name: "x6h", Value: "pass", Path: "/", HttpOnly: true})
		write(200, map[string]any{"ok": true})
	case r.URL.Path == "/api/v1/auth/sms/send":
		if s.rateLimit {
			w.Header().Set("Retry-After", "7")
			write(429, map[string]any{"error": "rate limit exceeded", "message": "Too many requests, please try again later"})
			return
		}
		c, err := r.Cookie("x6h")
		if err != nil || c.Value == "" {
			write(403, map[string]any{"code": 403, "message": "请先完成人机验证"})
			return
		}
		ok(map[string]any{"message": "验证码已发送", "countdown": 45})
	case r.URL.Path == "/api/v1/auth/sms/login":
		b, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.smsBody = string(b)
		s.mu.Unlock()
		if s.need2FA {
			ok(map[string]any{"requires_2fa": true, "temp_token": "tmp", "user_email_masked": "138****8000"})
			return
		}
		ok(map[string]any{"access_token": "acc", "refresh_token": "rt1", "expires_in": 86400, "token_type": "Bearer"})
	case r.URL.Path == "/api/v1/auth/login":
		ok(map[string]any{"access_token": "acc", "refresh_token": "rt1", "expires_in": 86400})
	case r.URL.Path == "/api/v1/auth/login/2fa":
		ok(map[string]any{"access_token": "acc", "refresh_token": "rt1", "expires_in": 86400})
	case r.URL.Path == "/api/v1/auth/refresh":
		s.refreshN.Add(1)
		time.Sleep(20 * time.Millisecond)
		if s.refreshFail {
			write(401, map[string]any{"code": "REFRESH_TOKEN_EXPIRED", "message": "refresh expired"})
			return
		}
		ok(map[string]any{"access_token": "acc2", "refresh_token": "rt2", "expires_in": 86400})
	case r.URL.Path == "/api/v1/client/bootstrap":
		if s.expireAccess && r.Header.Get("Authorization") == "Bearer acc" {
			write(401, map[string]any{"code": "TOKEN_EXPIRED", "message": "Token has expired"})
			return
		}
		if r.Header.Get("Authorization") == "" {
			write(401, map[string]any{"code": "UNAUTHORIZED", "message": "missing"})
			return
		}
		s.bootstrapN.Add(1)
		ok(map[string]any{
			"api_key": "sk-device", "base_url": "http://" + r.Host + "/v1",
			"models": []map[string]any{{"id": "zhipu/glm-5.4-discount", "vendor": "zhipu"}, {"id": "moonshot/kimi-k3.1-pro-discount"}},
			"user":   map[string]any{"display": "138****8000", "balance": 12.5, "currency": "USD", "subscription": map[string]any{"plan": "积分月卡"}},
		})
	case r.URL.Path == "/api/v1/client/models":
		if s.expireAccess && r.Header.Get("Authorization") == "Bearer acc" {
			write(401, map[string]any{"code": "TOKEN_EXPIRED", "message": "Token has expired"})
			return
		}
		if s.modelsMissing {
			write(404, map[string]any{"code": 404, "message": "gone", "reason": "CLIENT_DEVICE_NOT_FOUND"})
			return
		}
		ok(map[string]any{"base_url": "http://" + r.Host + "/v1", "models": []map[string]any{{"id": "zhipu/glm-5.4-discount"}, {"id": "deepseek/deepseek-flash-discount"}}})
	case r.URL.Path == "/api/v1/client/logout":
		s.logoutN.Add(1)
		ok(map[string]any{"message": "Logged out successfully"})
	case r.URL.Path == "/api/v1/auth/logout":
		s.authLogoutN.Add(1)
		ok(map[string]any{"message": "Logged out successfully"})
	case r.URL.Path == "/v1/models":
		write(200, map[string]any{"object": "list", "data": []map[string]any{{"id": "zhipu/glm-5.4-discount"}}})
	default:
		http.NotFound(w, r)
	}
}

func testApp(t *testing.T, s *station) (*App, *httptest.Server) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	app := &App{Dir: filepath.Join(home, "cfg"), Client: &Client{Site: srv.URL, Version: "test"}, Version: "test"}
	return app, srv
}

func TestDomesticLoginBootstrapKeepsModelIDs(t *testing.T) {
	s := &station{}
	app, _ := testApp(t, s)
	ctx := context.Background()
	set, err := app.Settings(ctx)
	if err != nil || !set.SMSEnabled {
		t.Fatalf("settings %+v %v", set, err)
	}
	ch, err := app.Challenge(ctx)
	if err != nil || ch.N != 3 {
		t.Fatalf("challenge %+v %v", ch, err)
	}
	if err := app.Verify(ctx, ch.Key, []int{1, 2, 3, 4, 5, 6}); err != nil {
		t.Fatal(err)
	}
	if n, err := app.SMSSend(ctx, "13800138000"); err != nil || n != 45 {
		t.Fatalf("countdown %d %v", n, err)
	}
	st, err := app.SMSLogin(ctx, "13800138000", "482913")
	if err != nil {
		t.Fatal(err)
	}
	if !st.LoggedIn || st.Org != "138****8000" || st.Balance != "12.5" || st.Plan != "积分月卡" {
		t.Fatalf("status %+v", st)
	}
	if strings.Contains(s.smsBody, "promo_code") || strings.Contains(s.smsBody, "invitation_code") || strings.Contains(s.smsBody, "aff_code") {
		t.Fatalf("sms login sent promo fields: %s", s.smsBody)
	}
	if !strings.HasPrefix(s.lastUA, "x6-launcher-cn/") || s.lastLang != "zh-CN" {
		t.Fatalf("ua %q lang %q", s.lastUA, s.lastLang)
	}
	saved, err := Load(app.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if saved.APIKey != "sk-device" || !strings.HasSuffix(saved.BaseURL, "/v1") {
		t.Fatalf("saved %+v", saved)
	}
	info, err := os.Stat(filepath.Join(app.Dir, File))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %o", info.Mode().Perm())
	}
	if st.Models != 2 {
		t.Fatalf("models %d", st.Models)
	}
}

func TestSMSSendWithoutCaptchaAsksAgain(t *testing.T) {
	app, _ := testApp(t, &station{})
	_, err := app.SMSSend(context.Background(), "13800138000")
	var he *Error
	if err == nil || !errorsAs(err, &he) || he.Code != "CAPTCHA_REQUIRED" {
		t.Fatalf("err %v", err)
	}
}

func TestEmailLoginAnd2FA(t *testing.T) {
	s := &station{need2FA: true}
	app, _ := testApp(t, s)
	ctx := context.Background()
	st, err := app.SMSLogin(ctx, "13800138000", "482913")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Requires2FA || st.LoggedIn {
		t.Fatalf("%+v", st)
	}
	st, err = app.Login2FA(ctx, "123456")
	if err != nil || !st.LoggedIn {
		t.Fatalf("%+v %v", st, err)
	}

	s2 := &station{}
	app2, _ := testApp(t, s2)
	st, err = app2.EmailLogin(ctx, "user@example.com", "secret")
	if err != nil || !st.LoggedIn {
		t.Fatalf("email %+v %v", st, err)
	}
}

func TestTokenExpiredRefreshIsSingleFlight(t *testing.T) {
	s := &station{expireAccess: true}
	app, _ := testApp(t, s)
	ctx := context.Background()
	if err := Write(app.Dir, Saved{DeviceID: "device-01", RefreshToken: "rt1", APIKey: "sk-old", BaseURL: "http://example/v1"}); err != nil {
		t.Fatal(err)
	}
	app.access = "acc"
	app.until = time.Now().Add(time.Hour)
	var wg sync.WaitGroup
	errc := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errc <- app.RefreshModels(ctx)
		}()
	}
	wg.Wait()
	close(errc)
	for err := range errc {
		if err != nil {
			t.Fatal(err)
		}
	}
	if n := s.refreshN.Load(); n != 1 {
		t.Fatalf("refresh called %d times", n)
	}
}

func TestModelsNotFoundBootstrapsAgain(t *testing.T) {
	s := &station{modelsMissing: true}
	app, _ := testApp(t, s)
	if err := Write(app.Dir, Saved{DeviceID: "device-01", RefreshToken: "rt1", APIKey: "sk-old", BaseURL: "http://example/v1"}); err != nil {
		t.Fatal(err)
	}
	app.access = "acc2"
	app.until = time.Now().Add(time.Hour)
	if err := app.RefreshModels(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.bootstrapN.Load() != 1 {
		t.Fatalf("bootstrap %d", s.bootstrapN.Load())
	}
	saved, _ := Load(app.Dir)
	if saved.APIKey != "sk-device" {
		t.Fatalf("%+v", saved)
	}
}

func TestLogoutClearsSecretsAndKeepsDevice(t *testing.T) {
	app, _ := testApp(t, &station{})
	ctx := context.Background()
	if _, err := app.EmailLogin(ctx, "user@example.com", "secret"); err != nil {
		t.Fatal(err)
	}
	before, _ := Load(app.Dir)
	if err := app.Logout(ctx); err != nil {
		t.Fatal(err)
	}
	after, _ := Load(app.Dir)
	if after.APIKey != "" || after.RefreshToken != "" {
		t.Fatalf("secrets kept: %+v", after)
	}
	if after.DeviceID == "" || after.DeviceID != before.DeviceID {
		t.Fatalf("device id changed: %s -> %s", before.DeviceID, after.DeviceID)
	}
	if app.Status().LoggedIn {
		t.Fatal("still logged in")
	}
}

func TestRateLimitAndBareCaptcha403(t *testing.T) {
	s := &station{rateLimit: true}
	app, _ := testApp(t, s)
	_, err := app.SMSSend(context.Background(), "13800138000")
	var he *Error
	if err == nil || !errorsAs(err, &he) || he.HTTP != 429 || he.RetryAfter != 7 {
		t.Fatalf("rate limit %v", err)
	}

	raw := []byte(`{"code":403}`)
	_, err = parseAPI(403, http.Header{}, raw)
	if err == nil || !errorsAs(err, &he) || he.Code != "CAPTCHA_REQUIRED" {
		t.Fatalf("bare 403 %v", err)
	}

	_, err = parseAPI(403, http.Header{}, []byte(`{"code":403,"message":"Backend mode is active. User self-service is disabled."}`))
	if err == nil || !errorsAs(err, &he) || he.Code == "CAPTCHA_REQUIRED" {
		t.Fatalf("backend mode 403 taken as captcha: %v", err)
	}
}

func TestFailedRefreshDoesNotLookSuccessful(t *testing.T) {
	s := &station{expireAccess: true, refreshFail: true}
	app, _ := testApp(t, s)
	if err := Write(app.Dir, Saved{DeviceID: "device-01", RefreshToken: "rt1", APIKey: "sk-old", BaseURL: "http://example/v1"}); err != nil {
		t.Fatal(err)
	}
	app.access = "acc"
	app.until = time.Now().Add(time.Hour)
	var wg sync.WaitGroup
	errc := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errc <- app.RefreshModels(context.Background())
		}()
	}
	wg.Wait()
	close(errc)
	for err := range errc {
		if err == nil {
			t.Fatal("a failed refresh was reported as success")
		}
	}
	if n := s.refreshN.Load(); n != 1 {
		t.Fatalf("refresh called %d times", n)
	}
}

func TestLogoutCallsBothStationEndpoints(t *testing.T) {
	s := &station{}
	app, _ := testApp(t, s)
	if _, err := app.EmailLogin(context.Background(), "user@example.com", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := app.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.logoutN.Load() != 1 || s.authLogoutN.Load() != 1 {
		t.Fatalf("logout calls client=%d auth=%d", s.logoutN.Load(), s.authLogoutN.Load())
	}
}

func TestLogoutRevokesRefreshWhenDeviceIDMissing(t *testing.T) {
	s := &station{}
	app, _ := testApp(t, s)
	if err := Write(app.Dir, Saved{RefreshToken: "rt1", APIKey: "sk-old", BaseURL: "http://example/v1"}); err != nil {
		t.Fatal(err)
	}
	saved, _ := Load(app.Dir)
	saved.DeviceID = ""
	// Write fills an empty device id, so clear it on disk after the save.
	raw, _ := json.Marshal(saved)
	if err := os.WriteFile(filepath.Join(app.Dir, File), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := app.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.authLogoutN.Load() != 1 {
		t.Fatalf("auth logout %d", s.authLogoutN.Load())
	}
}

func TestSessionFileStays0600(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, File)
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".tmp", []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, Saved{RefreshToken: "rt", APIKey: "sk"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %o", info.Mode().Perm())
	}
}

func TestUseAPIKeyUsesPublicBase(t *testing.T) {
	s := &station{}
	app, srv := testApp(t, s)
	st, err := app.UseAPIKey(context.Background(), "sk-manual")
	if err != nil || !st.LoggedIn {
		t.Fatalf("%+v %v", st, err)
	}
	saved, _ := Load(app.Dir)
	if saved.APIKey != "sk-manual" || saved.BaseURL != srv.URL+"/v1" || !saved.KeyOnly {
		t.Fatalf("%+v", saved)
	}
}

func TestBasesFromBootstrapURL(t *testing.T) {
	chat, anth, gem := Bases("https://x6.huibuluo.com/v1")
	if chat != "https://x6.huibuluo.com/v1" || anth != "https://x6.huibuluo.com" || gem != "https://x6.huibuluo.com/v1beta" {
		t.Fatalf("%s %s %s", chat, anth, gem)
	}
}

func TestNumericBusinessCodeWithoutReasonIsAnError(t *testing.T) {
	_, err := parseAPI(200, nil, []byte(`{"code":400,"message":"验证码错误或已过期"}`))
	if err == nil {
		t.Fatal("a non-zero code with no reason was treated as success")
	}
	var he *Error
	if !errorsAs(err, &he) || he.Message != "验证码错误或已过期" {
		t.Fatalf("%v", err)
	}
}

func TestConcurrentFirstRequestsShareOneClient(t *testing.T) {
	s := &station{}
	app, srv := testApp(t, s)
	t.Setenv("X6_CN_SITE_URL", srv.URL)
	fresh := &App{Dir: app.Dir, Version: "test"}
	var wg sync.WaitGroup
	errc := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := fresh.Challenge(context.Background()); err != nil {
				errc <- err
			}
		}()
	}
	wg.Wait()
	close(errc)
	for err := range errc {
		t.Fatal(err)
	}
	if fresh.Client == nil || fresh.Client.HTTP == nil || fresh.Client.HTTP.Jar == nil {
		t.Fatal("concurrent challenges did not share a cookie jar")
	}
}
