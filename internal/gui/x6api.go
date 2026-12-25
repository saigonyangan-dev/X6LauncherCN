//go:build relayonly

package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/x6cn"
)

func contextTimeout(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d)
}

// x6 is this install's domestic station session.
var x6 = &x6cn.App{}

func init() {
	x6cn.Unwire = func() error {
		var err error
		for _, a := range agent.All() {
			if a == nil || !a.Wired() {
				continue
			}
			if e := a.Disconnect(); e != nil && err == nil {
				err = e
			}
		}
		return err
	}
}

func harnessRoutes(mux *http.ServeMux, w Windows) {
	x6.Version = Version
	go x6.Resume()
	mux.HandleFunc("GET /api/x6/session", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, x6.Status())
	})
	mux.HandleFunc("GET /api/x6/settings", func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := contextTimeout(r, 20*time.Second)
		defer cancel()
		set, err := x6.Settings(ctx)
		if err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, set)
	})
	mux.HandleFunc("GET /api/x6/challenge", func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := contextTimeout(r, 20*time.Second)
		defer cancel()
		ch, err := x6.Challenge(ctx)
		if err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, ch)
	})
	mux.HandleFunc("POST /api/x6/verify", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Key  string `json:"key"`
			Dots []int  `json:"dots"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		ctx, cancel := contextTimeout(r, 20*time.Second)
		defer cancel()
		if err := x6.Verify(ctx, body.Key, body.Dots); err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/x6/sms/send", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Phone string `json:"phone"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		ctx, cancel := contextTimeout(r, 20*time.Second)
		defer cancel()
		n, err := x6.SMSSend(ctx, body.Phone)
		if err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, map[string]int{"countdown": n})
	})
	mux.HandleFunc("POST /api/x6/sms/login", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Phone string `json:"phone"`
			Code  string `json:"code"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		ctx, cancel := contextTimeout(r, 45*time.Second)
		defer cancel()
		st, err := x6.SMSLogin(ctx, body.Phone, body.Code)
		if err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, st)
	})
	mux.HandleFunc("POST /api/x6/login", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			Key      string `json:"key"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		ctx, cancel := contextTimeout(r, 45*time.Second)
		defer cancel()
		var (
			st  x6cn.Status
			err error
		)
		if body.Key != "" {
			st, err = x6.UseAPIKey(ctx, body.Key)
		} else {
			st, err = x6.EmailLogin(ctx, body.Email, body.Password)
		}
		if err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, st)
	})
	mux.HandleFunc("POST /api/x6/login/2fa", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Code string `json:"code"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		ctx, cancel := contextTimeout(r, 45*time.Second)
		defer cancel()
		st, err := x6.Login2FA(ctx, body.Code)
		if err != nil {
			x6Fail(rw, err)
			return
		}
		writeJSON(rw, st)
	})
	mux.HandleFunc("POST /api/x6/logout", func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := contextTimeout(r, 20*time.Second)
		defer cancel()
		if err := x6.Logout(ctx); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, x6.Status())
	})
}

func x6Fail(rw http.ResponseWriter, err error) {
	code := ""
	retry := 0
	var he *x6cn.Error
	if errors.As(err, &he) {
		code = he.Code
		retry = he.RetryAfter
	}
	rw.Header().Set("Content-Type", "application/json")
	if retry > 0 {
		rw.Header().Set("Retry-After", fmt.Sprintf("%d", retry))
	}
	rw.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(rw).Encode(map[string]any{"error": err.Error(), "code": code, "retryAfter": retry})
}
