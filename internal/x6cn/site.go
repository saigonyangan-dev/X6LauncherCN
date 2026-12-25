// Package x6cn is X6 启动器（国内版）'s sign-in to the domestic station:
// captcha, SMS or email login, bootstrap, and the device session.
package x6cn

import (
	"os"
	"runtime"
	"strings"
)

const (
	// DefaultSite is the production domestic station. Override with
	// X6_CN_SITE_URL for a development host.
	DefaultSite = "https://x6.huibuluo.com"
	// ClientName is the client field bootstrap records.
	ClientName = "x6-launcher-cn"
	// File is the session file inside the app's config directory.
	File = "x6-session.json"
)

// SiteURL is the station origin, without a trailing slash.
func SiteURL() string {
	if v := strings.TrimSpace(os.Getenv("X6_CN_SITE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return DefaultSite
}

// UserAgent is fixed for the life of a login. The station can bind a
// session to IP and User-Agent; a changing UA would sign the user out.
func UserAgent(version string) string {
	if version == "" {
		version = "dev"
	}
	return "x6-launcher-cn/" + version + " (" + runtime.GOOS + ")"
}

// Bases splits a bootstrap base_url (ending in /v1) into the Chat and
// Responses base, the Anthropic origin, and the Gemini /v1beta base.
func Bases(baseURL string) (chat, anthropic, gemini string) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return "", "", ""
	}
	if !strings.HasSuffix(baseURL, "/v1") {
		baseURL += "/v1"
	}
	origin := strings.TrimSuffix(baseURL, "/v1")
	return baseURL, origin, origin + "/v1beta"
}
