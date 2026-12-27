package x6cn

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/catalog"
)

// Status is what the page shows. Secrets are not included.
type Status struct {
	LoggedIn              bool   `json:"loggedIn"`
	Line                  string `json:"line"`
	DeviceID              string `json:"deviceId,omitempty"`
	Org                   string `json:"org,omitempty"`
	Balance               string `json:"balance,omitempty"`
	Currency              string `json:"currency,omitempty"`
	Points                string `json:"points,omitempty"`
	Plan                  string `json:"plan,omitempty"`
	Models                int    `json:"models,omitempty"`
	Busy                  bool   `json:"busy"`
	NeedsLogin            bool   `json:"needsLogin,omitempty"`
	Error                 string `json:"error,omitempty"`
	SMSEnabled            bool   `json:"smsEnabled"`
	RegistrationEnabled   bool   `json:"registrationEnabled"`
	InvitationCodeEnabled bool   `json:"invitationCodeEnabled"`
	Requires2FA           bool   `json:"requires2fa,omitempty"`
	TempToken             string `json:"-"`
	Console               string `json:"console,omitempty"`
}

// App is this install's domestic session.
type App struct {
	Dir     string
	Client  *Client
	Version string

	mu         sync.Mutex
	access     string
	until      time.Time
	busy       bool
	needs      bool
	err        string
	models     int
	settings   PublicSettings
	temp       string
	refreshing chan struct{}
	refreshErr error
}

func (a *App) dir() string {
	if a.Dir != "" {
		return a.Dir
	}
	return appdir.Config()
}

func (a *App) client() *Client {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Client != nil {
		if a.Client.Version == "" {
			a.Client.Version = a.Version
		}
		return a.Client
	}
	a.Client = &Client{Version: a.Version}
	return a.Client
}

// Status is the current account, without tokens or the API key.
func (a *App) Status() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := Load(a.dir())
	st := Status{
		Line: "cn", DeviceID: s.DeviceID, Busy: a.busy, NeedsLogin: a.needs, Error: a.err,
		SMSEnabled: a.settings.SMSEnabled, RegistrationEnabled: a.settings.RegistrationEnabled,
		InvitationCodeEnabled: a.settings.InvitationCodeEnabled, Console: SiteURL(),
		Requires2FA: a.temp != "",
	}
	if err != nil {
		st.Error = err.Error()
		return st
	}
	st.LoggedIn = s.APIKey != ""
	st.Models = a.models
	st.Org = s.Display
	st.Balance = s.Balance
	st.Currency = s.Currency
	st.Plan = s.Plan
	if st.Currency == "" && st.LoggedIn {
		st.Currency = "USD"
	}
	return st
}

// Resume loads public settings and, when a session is saved, refreshes
// the model list. A missing device record bootstraps again.
func (a *App) Resume() {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if set, err := a.client().PublicSettings(ctx); err == nil {
		a.mu.Lock()
		a.settings = set
		a.mu.Unlock()
	}
	s, err := Load(a.dir())
	if err != nil || s.APIKey == "" {
		return
	}
	if s.KeyOnly {
		return
	}
	_ = a.RefreshModels(ctx)
}

// Settings returns the last public settings, fetching them when empty.
func (a *App) Settings(ctx context.Context) (PublicSettings, error) {
	set, err := a.client().PublicSettings(ctx)
	if err != nil {
		return PublicSettings{}, err
	}
	a.mu.Lock()
	a.settings = set
	a.mu.Unlock()
	return set, nil
}

// Challenge fetches a captcha puzzle.
func (a *App) Challenge(ctx context.Context) (Challenge, error) {
	return a.client().Challenge(ctx)
}

// Verify submits captcha clicks.
func (a *App) Verify(ctx context.Context, key string, dots []int) error {
	return a.client().Verify(ctx, key, dots)
}

// SMSSend sends a login code.
func (a *App) SMSSend(ctx context.Context, phone string) (int, error) {
	return a.client().SMSSend(ctx, phone)
}

// SMSLogin signs in with a phone and code, then bootstraps.
func (a *App) SMSLogin(ctx context.Context, phone, code string) (Status, error) {
	tok, err := a.client().SMSLogin(ctx, phone, code)
	if err != nil {
		return a.Status(), err
	}
	return a.finishLogin(ctx, tok)
}

// EmailLogin signs in with email and password, then bootstraps.
func (a *App) EmailLogin(ctx context.Context, email, password string) (Status, error) {
	tok, err := a.client().EmailLogin(ctx, email, password)
	if err != nil {
		return a.Status(), err
	}
	return a.finishLogin(ctx, tok)
}

// Login2FA finishes a login that asked for TOTP.
func (a *App) Login2FA(ctx context.Context, totp string) (Status, error) {
	a.mu.Lock()
	temp := a.temp
	a.mu.Unlock()
	if temp == "" {
		return a.Status(), &Error{Message: "没有待完成的二次验证"}
	}
	tok, err := a.client().Login2FA(ctx, temp, totp)
	if err != nil {
		return a.Status(), err
	}
	return a.finishLogin(ctx, tok)
}

// UseAPIKey saves a pasted key when the user cannot sign in. The gateway
// is the public api_base_url, or the station's /v1 when that is empty.
func (a *App) UseAPIKey(ctx context.Context, key string) (Status, error) {
	if key == "" {
		return a.Status(), &Error{Message: "请填写 API Key"}
	}
	base := ""
	if set, err := a.client().PublicSettings(ctx); err == nil {
		base = set.APIBaseURL
		a.mu.Lock()
		a.settings = set
		a.mu.Unlock()
	}
	if base == "" {
		site, err := a.client().resolvedSite()
		if err != nil {
			return a.Status(), err
		}
		base = site + "/v1"
	} else if _, err := CheckBaseURL(base); err != nil {
		return a.Status(), err
	}
	s, err := Load(a.dir())
	if err != nil {
		return a.Status(), err
	}
	s.APIKey = key
	s.BaseURL = base
	s.KeyOnly = true
	s.Display = "API Key"
	if err := Write(a.dir(), s); err != nil {
		return a.Status(), err
	}
	n, err := ApplyKey(key, base, nil)
	a.mu.Lock()
	a.models = n
	a.needs = false
	a.err = ""
	if err != nil {
		a.err = err.Error()
	}
	a.mu.Unlock()
	return a.Status(), err
}

func (a *App) finishLogin(ctx context.Context, tok Tokens) (Status, error) {
	if tok.Requires2FA {
		a.mu.Lock()
		a.temp = tok.TempToken
		a.mu.Unlock()
		st := a.Status()
		st.Requires2FA = true
		return st, nil
	}
	if tok.AccessToken == "" {
		return a.Status(), &Error{Message: "登录没有返回 access_token"}
	}
	a.mu.Lock()
	a.temp = ""
	a.access = tok.AccessToken
	if tok.ExpiresIn > 0 {
		a.until = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	} else {
		a.until = time.Now().Add(24 * time.Hour)
	}
	a.busy = true
	a.err = ""
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.busy = false
		a.mu.Unlock()
	}()

	s, err := Load(a.dir())
	if err != nil {
		return a.Status(), err
	}
	if tok.RefreshToken != "" {
		s.RefreshToken = tok.RefreshToken
	}
	if err := Write(a.dir(), s); err != nil {
		return a.Status(), err
	}
	if err := a.bootstrap(ctx); err != nil {
		a.mu.Lock()
		a.err = err.Error()
		a.mu.Unlock()
		return a.Status(), err
	}
	return a.Status(), nil
}

func (a *App) bootstrap(ctx context.Context) error {
	s, err := Load(a.dir())
	if err != nil {
		return err
	}
	if s.DeviceID == "" {
		if err := Write(a.dir(), s); err != nil {
			return err
		}
		s, err = Load(a.dir())
		if err != nil {
			return err
		}
	}
	token, err := a.accessToken(ctx)
	if err != nil {
		return err
	}
	got, err := a.client().Bootstrap(ctx, token, s.DeviceID, DeviceName(), a.version())
	if err != nil {
		var he *Error
		if errors.As(err, &he) && he.Code == "TOKEN_EXPIRED" {
			if rerr := a.refresh(ctx); rerr != nil {
				return rerr
			}
			token, err = a.accessToken(ctx)
			if err != nil {
				return err
			}
			got, err = a.client().Bootstrap(ctx, token, s.DeviceID, DeviceName(), a.version())
		}
		if err != nil {
			return err
		}
	}
	s.APIKey = got.APIKey
	s.BaseURL = got.BaseURL
	s.KeyOnly = false
	s.Display = got.User.Display
	s.Balance = moneyText(got.User.Balance)
	s.Currency = got.User.Currency
	if got.User.Subscription != nil {
		s.Plan = got.User.Subscription.Plan
	}
	if err := Write(a.dir(), s); err != nil {
		return err
	}
	n, err := ApplyKey(got.APIKey, got.BaseURL, got.Models)
	a.mu.Lock()
	a.models = n
	a.needs = false
	a.mu.Unlock()
	return err
}

// RefreshModels asks /api/v1/client/models. CLIENT_DEVICE_NOT_FOUND
// bootstraps again. A key-only session asks /v1/models through the provider.
func (a *App) RefreshModels(ctx context.Context) error {
	s, err := Load(a.dir())
	if err != nil {
		return err
	}
	if s.APIKey == "" {
		return ErrNeedsLogin
	}
	if s.KeyOnly || s.RefreshToken == "" {
		n, err := ApplyKey(s.APIKey, s.BaseURL, nil)
		a.mu.Lock()
		a.models = n
		a.mu.Unlock()
		return err
	}
	token, err := a.accessToken(ctx)
	if err != nil {
		return err
	}
	got, err := a.client().Models(ctx, token, s.DeviceID)
	if err != nil {
		var he *Error
		if errors.As(err, &he) && he.Code == "TOKEN_EXPIRED" {
			if rerr := a.refresh(ctx); rerr != nil {
				return rerr
			}
			token, err = a.accessToken(ctx)
			if err != nil {
				return err
			}
			got, err = a.client().Models(ctx, token, s.DeviceID)
		}
	}
	if err != nil {
		var he *Error
		if errors.As(err, &he) && he.Code == "CLIENT_DEVICE_NOT_FOUND" {
			return a.bootstrap(ctx)
		}
		return err
	}
	if got.BaseURL != "" && got.BaseURL != s.BaseURL {
		s.BaseURL = got.BaseURL
		_ = Write(a.dir(), s)
	}
	n, err := ApplyKey(s.APIKey, s.BaseURL, got.Models)
	a.mu.Lock()
	a.models = n
	a.mu.Unlock()
	return err
}

func (a *App) accessToken(ctx context.Context) (string, error) {
	a.mu.Lock()
	access, until := a.access, a.until
	a.mu.Unlock()
	if access != "" && time.Until(until) > 5*time.Minute {
		return access, nil
	}
	if err := a.refresh(ctx); err != nil {
		return "", err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.access == "" {
		return "", ErrNeedsLogin
	}
	return a.access, nil
}

// refresh is single-flight: the station invalidates a refresh token on
// first use, so two overlapping refreshes would sign the user out.
func (a *App) refresh(ctx context.Context) (err error) {
	a.mu.Lock()
	if a.refreshing != nil {
		ch := a.refreshing
		a.mu.Unlock()
		select {
		case <-ch:
			a.mu.Lock()
			err := a.refreshErr
			a.mu.Unlock()
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	ch := make(chan struct{})
	a.refreshing = ch
	a.refreshErr = nil
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.refreshErr = err
		a.refreshing = nil
		close(ch)
		a.mu.Unlock()
	}()

	s, err := Load(a.dir())
	if err != nil {
		return err
	}
	if s.RefreshToken == "" {
		a.mu.Lock()
		a.needs = true
		a.mu.Unlock()
		return ErrNeedsLogin
	}
	tok, err := a.client().Refresh(ctx, s.RefreshToken)
	if err != nil {
		a.mu.Lock()
		a.needs = true
		a.err = err.Error()
		a.mu.Unlock()
		return err
	}
	if tok.RefreshToken != "" {
		s.RefreshToken = tok.RefreshToken
		if err := Write(a.dir(), s); err != nil {
			return err
		}
	}
	a.mu.Lock()
	a.access = tok.AccessToken
	if tok.ExpiresIn > 0 {
		a.until = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	} else {
		a.until = time.Now().Add(24 * time.Hour)
	}
	a.needs = false
	a.mu.Unlock()
	return nil
}

// Logout revokes the device key, clears the session, and unwires agents.
func (a *App) Logout(ctx context.Context) error {
	s, _ := Load(a.dir())
	if s.RefreshToken != "" {
		if s.DeviceID != "" {
			if token, err := a.accessToken(ctx); err == nil {
				_ = a.client().ClientLogout(ctx, token, s.DeviceID, true)
			}
		}
		_ = a.client().AuthLogout(ctx, s.RefreshToken)
	}
	_ = Unwire()
	_ = DropKey()
	_, err := ClearSecrets(a.dir())
	a.mu.Lock()
	a.access = ""
	a.until = time.Time{}
	a.temp = ""
	a.models = 0
	a.needs = false
	a.err = ""
	a.mu.Unlock()
	_ = catalog.SaveLive("x6-cn", "", nil)
	return err
}

func (a *App) version() string {
	if a.Version != "" {
		return a.Version
	}
	return "dev"
}

// DeviceName is the name bootstrap records, at most 64 characters.
func DeviceName() string {
	name := "X6 启动器（国内版）"
	if h, err := os.Hostname(); err == nil && h != "" {
		name += " " + h
	}
	r := []rune(name)
	if len(r) > 64 {
		r = r[:64]
	}
	return string(r)
}
