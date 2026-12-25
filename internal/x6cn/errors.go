package x6cn

import (
	"fmt"
	"strconv"
)

// Error is a station response the client did not accept. Code is the
// stable reason or auth code; Message is for display.
type Error struct {
	HTTP       int
	Code       string
	Message    string
	RetryAfter int
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("HTTP %d", e.HTTP)
}

func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok || e == nil || t == nil {
		return false
	}
	return t.Code != "" && e.Code == t.Code
}

var (
	ErrTokenExpired   = &Error{Code: "TOKEN_EXPIRED"}
	ErrDeviceNotFound = &Error{Code: "CLIENT_DEVICE_NOT_FOUND"}
	ErrNeedCaptcha    = &Error{Code: "CAPTCHA_REQUIRED", Message: "请先完成人机验证"}
	ErrRefreshInvalid = &Error{Code: "REFRESH_TOKEN_INVALID"}
	ErrRefreshExpired = &Error{Code: "REFRESH_TOKEN_EXPIRED"}
	ErrNeedsLogin     = &Error{Code: "NEEDS_LOGIN", Message: "请重新登录"}
)

func retryAfter(h string) int {
	n, _ := strconv.Atoi(h)
	return n
}
