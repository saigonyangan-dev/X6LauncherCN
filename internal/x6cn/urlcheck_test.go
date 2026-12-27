package x6cn

import (
	"strings"
	"testing"
)

func TestCheckOriginRequiresHTTPSExceptLoopback(t *testing.T) {
	ok := []string{
		"https://x6.huibuluo.com",
		"https://x6.huibuluo.com/",
		"https://test.huibuluo.com",
		"http://127.0.0.1:8080",
		"http://localhost:9",
		"http://[::1]:3427",
	}
	for _, raw := range ok {
		if _, err := CheckOrigin(raw); err != nil {
			t.Errorf("CheckOrigin(%q): %v", raw, err)
		}
	}
	bad := []string{
		"http://x6.huibuluo.com",
		"http://example.com",
		"ftp://x6.huibuluo.com",
		"https://",
		"not-a-url",
		"https://user:pass@x6.huibuluo.com",
		"javascript:alert(1)",
		"http://192.168.1.8",
	}
	for _, raw := range bad {
		if _, err := CheckOrigin(raw); err == nil {
			t.Errorf("CheckOrigin(%q) accepted an invalid station", raw)
		}
	}
}

func TestCheckBaseURLRequiresHTTPSExceptLoopback(t *testing.T) {
	got, err := CheckBaseURL("https://x6.huibuluo.com/v1")
	if err != nil || got != "https://x6.huibuluo.com/v1" {
		t.Fatalf("https base: %q %v", got, err)
	}
	if _, err := CheckBaseURL("http://127.0.0.1:9/v1"); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckBaseURL("http://evil.example/v1"); err == nil {
		t.Fatal("plain http gateway was accepted")
	}
	if _, err := CheckBaseURL("file:///tmp/v1"); err == nil {
		t.Fatal("file URL was accepted")
	}
}

func TestResolveSiteURLRejectsInvalidOverride(t *testing.T) {
	t.Setenv("X6_CN_SITE_URL", "http://evil.example")
	if _, err := ResolveSiteURL(); err == nil {
		t.Fatal("http override was accepted")
	} else if !strings.Contains(err.Error(), "https") {
		t.Fatalf("error %v", err)
	}
	t.Setenv("X6_CN_SITE_URL", "http://127.0.0.1:1234")
	got, err := ResolveSiteURL()
	if err != nil || got != "http://127.0.0.1:1234" {
		t.Fatalf("loopback override: %q %v", got, err)
	}
}

func TestApplyKeyRejectsInvalidBaseURL(t *testing.T) {
	if _, err := applyKey("sk-test", "http://evil.example/v1", nil); err == nil {
		t.Fatal("applyKey accepted a non-https bootstrap base_url")
	}
}
