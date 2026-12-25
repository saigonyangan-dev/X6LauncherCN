package x6cn

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Saved is what an install keeps. DeviceID never changes. Access tokens
// stay in memory. The API key and refresh token are written with mode 0600.
type Saved struct {
	DeviceID     string `json:"device_id"`
	RefreshToken string `json:"refresh_token,omitempty"`
	APIKey       string `json:"api_key,omitempty"`
	BaseURL      string `json:"base_url,omitempty"`
	Display      string `json:"display,omitempty"`
	Balance      string `json:"balance,omitempty"`
	Currency     string `json:"currency,omitempty"`
	Plan         string `json:"plan,omitempty"`
	KeyOnly      bool   `json:"key_only,omitempty"`
}

// Load reads the session file. A missing file is an empty session.
func Load(dir string) (Saved, error) {
	b, err := os.ReadFile(filepath.Join(dir, File))
	if os.IsNotExist(err) {
		return Saved{}, nil
	}
	if err != nil {
		return Saved{}, err
	}
	var s Saved
	if err := json.Unmarshal(b, &s); err != nil {
		return Saved{}, fmt.Errorf("reading the X6 session: %w", err)
	}
	return s, nil
}

// Write stores s with mode 0600. DeviceID is filled once when empty.
func Write(dir string, s Saved) error {
	if s.DeviceID == "" {
		id, err := newUUID()
		if err != nil {
			return err
		}
		s.DeviceID = id
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, File)
	tmp := path + ".tmp"
	// A leftover temp file keeps the mode it was created with, and
	// WriteFile does not tighten an existing file. Remove it, write,
	// then chmod so the session never lands wider than 0600.
	_ = os.Remove(tmp)
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Chmod(path, 0o600)
}

// ClearSecrets drops tokens and the API key. The device id stays.
func ClearSecrets(dir string) (Saved, error) {
	s, err := Load(dir)
	if err != nil {
		return Saved{}, err
	}
	s.RefreshToken, s.APIKey, s.BaseURL = "", "", ""
	s.Display, s.Balance, s.Currency, s.Plan = "", "", "", ""
	s.KeyOnly = false
	if err := Write(dir, s); err != nil {
		return Saved{}, err
	}
	return s, nil
}

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func moneyText(v any) string {
	switch n := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(n)
	case float64:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", n), "0"), ".")
	case json.Number:
		return n.String()
	default:
		return strings.TrimSpace(fmt.Sprint(n))
	}
}
