package x6cn

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// CheckOrigin accepts an https origin, or http on loopback for local
// tests and development. Userinfo, empty hosts and other schemes fail.
func CheckOrigin(raw string) (string, error) {
	u, err := parseCheckedURL(raw)
	if err != nil {
		return "", err
	}
	if u.Path != "" && u.Path != "/" {
		return "", fmt.Errorf("%q is not a station origin: remove the path", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%q is not a station origin: remove the query or fragment", raw)
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host, "/"), nil
}

// CheckBaseURL accepts a bootstrap or pasted gateway base. https is
// required, except http on loopback. A path such as /v1 is kept.
func CheckBaseURL(raw string) (string, error) {
	u, err := parseCheckedURL(raw)
	if err != nil {
		return "", err
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%q is not a gateway base: remove the query or fragment", raw)
	}
	out := u.Scheme + "://" + u.Host + strings.TrimRight(u.EscapedPath(), "/")
	return out, nil
}

func parseCheckedURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("the address is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%q is not a valid URL: %w", raw, err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%q is missing a scheme or host", raw)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%q must not include a username or password", raw)
	}
	host := u.Hostname()
	if host == "" {
		return nil, fmt.Errorf("%q is missing a host", raw)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return u, nil
	case "http":
		if loopbackHost(host) {
			return u, nil
		}
		return nil, fmt.Errorf("%q must use https (http is allowed only for localhost, 127.0.0.1 or [::1])", raw)
	default:
		return nil, fmt.Errorf("%q must use https, not %s", raw, u.Scheme)
	}
}

func loopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ResolveSiteURL is the station origin after X6_CN_SITE_URL is checked.
func ResolveSiteURL() (string, error) {
	return CheckOrigin(SiteURL())
}
