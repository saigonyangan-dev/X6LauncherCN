//go:build relayonly

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

// Every supported writer uses this build's provider id and gateway, can
// switch models, and Disconnect puts the previous files back.
func TestDomesticWritersIsolateAndRestore(t *testing.T) {
	if magpieID != "x6-launcher-cn" {
		t.Fatalf("provider id %s", magpieID)
	}
	if gateway.DefaultAddr != "127.0.0.1:3427" {
		t.Fatalf("gateway %s", gateway.DefaultAddr)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("MAGPIE_ADDR", "127.0.0.1:3425")
	t.Setenv("RELAY_LAUNCHER_ADDR", "127.0.0.1:3426")
	t.Setenv("X6_LAUNCHER_CN_ADDR", "")

	models := []string{
		"zhipu/glm-5.4-discount",
		"anthropic/claude-haiku-5-5-discount",
		"openai/gpt-6.2-sol-discount",
		"google/gemini-4-argon-default",
	}
	if err := provider.Save(provider.Provider{
		ID: "x6-cn", Name: "X6 国内站", Preset: "x6-cn", Key: "sk-test",
		Chat: "https://x6.huibuluo.com/v1", Responses: "https://x6.huibuluo.com/v1",
		Anthropic: "https://x6.huibuluo.com", Gemini: "https://x6.huibuluo.com/v1beta",
		Models: models,
	}); err != nil {
		t.Fatal(err)
	}
	listed := make([]catalog.Model, len(models))
	for i, id := range models {
		listed[i] = catalog.Model{ID: id}
	}
	if err := catalog.SaveLive("x6-cn", "https://x6.huibuluo.com/v1", listed); err != nil {
		t.Fatal(err)
	}

	// The cards on the domestic home screen. Codex's desktop card shares
	// the CLI config, so the writer is checked once.
	ids := []string{
		"claude", "codex", "gemini", "opencode", "cline", "qwen", "droid",
		"kimi", "hermes", "pi", "qoder", "qoder-cn", "grok", "zcode",
		"workbuddy", "claude-desktop", "antigravity", "dsh", "cherrystudio",
	}
	connected := 0
	for _, id := range ids {
		a, err := Find(id)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		before := domesticAgentFiles(t, a)
		if id == "cherrystudio" {
			link := CherryStudioLink(gateway.URL())
			if !strings.Contains(link, "cherrystudio://") {
				t.Errorf("cherry link %s", link)
			}
			if strings.Contains(link, "3425") || strings.Contains(link, "3426") || strings.Contains(link, "relay-launcher") {
				t.Errorf("cherry link points at another launcher: %s", link)
			}
			connected++
			continue
		}
		if err := a.Connect(); err != nil {
			t.Errorf("%s connect: %v", id, err)
			continue
		}
		if !a.Wired() {
			t.Errorf("%s did not wire", id)
			continue
		}
		connected++
		after := domesticAgentFiles(t, a)
		if !strings.Contains(after, "x6-launcher-cn") && !strings.Contains(after, "3427") && !strings.Contains(after, gateway.URL()) {
			t.Errorf("%s wrote neither the provider id nor the gateway:\n%s", id, after)
		}
		if strings.Contains(after, "127.0.0.1:3425") || strings.Contains(after, "127.0.0.1:3426") {
			t.Errorf("%s pointed at another launcher's port:\n%s", id, after)
		}
		if strings.Contains(after, `"magpie"`) || strings.Contains(after, `"Magpie"`) || strings.Contains(after, "relay-launcher") {
			t.Errorf("%s kept an upstream provider name:\n%s", id, after)
		}
		if f := a.Field("model"); f != nil && f.Options != nil {
			// The picker and the CLI both spell a catalog id the way this
			// agent writes it. A raw id is not that spelling: OpenCode and
			// Qwen treat it as the user's own model and leave the gateway.
			want := "x6-cn/openai/gpt-6.2-sol-discount"
			if id == "claude" || id == "claude-desktop" {
				want = "x6-cn/anthropic/claude-haiku-5-5-discount"
			}
			spelled, err := a.Spell("model", want)
			if err != nil {
				spelled = ""
				for _, o := range f.Options(a.Values()) {
					if o.Ref == "" || o.Value == f.Get() {
						continue
					}
					if strings.Contains(o.Ref, "gpt-6.2-sol") || strings.Contains(o.Ref, "claude-haiku") || strings.Contains(o.Ref, "glm-5.4") || strings.Contains(o.Ref, "gemini-4-argon") {
						spelled = o.Value
						break
					}
				}
				if spelled == "" {
					t.Logf("%s model switch: %v", id, err)
				}
			}
			if spelled != "" && spelled != f.Get() {
				if err := a.Pick("model", spelled); err != nil {
					t.Errorf("%s model switch to %s: %v", id, spelled, err)
				} else if !a.Wired() {
					t.Errorf("%s unwired itself when the model changed to %s", id, spelled)
				} else if got := domesticAgentFiles(t, a); !strings.Contains(got, "gpt-6.2-sol") && !strings.Contains(got, "claude-haiku") && !strings.Contains(got, "glm-5.4") && !strings.Contains(got, "gemini-4-argon") {
					t.Errorf("%s model switch left no domestic model:\n%s", id, got)
				}
			}
		}
		if err := a.Disconnect(); err != nil {
			t.Errorf("%s disconnect: %v", id, err)
			continue
		}
		if a.Wired() {
			t.Errorf("%s still wired after disconnect", id)
		}
		restored := domesticAgentFiles(t, a)
		if id != "codex" && strings.Contains(restored, "127.0.0.1:3427") && !strings.Contains(before, "127.0.0.1:3427") {
			t.Errorf("%s left the gateway after disconnect:\n%s", id, restored)
		}
		if id == "codex" && strings.Contains(restored, `model_provider = "x6-launcher-cn"`) {
			t.Errorf("codex left model_provider set:\n%s", restored)
		}
	}
	if connected != len(ids) {
		t.Fatalf("connected %d of %d agents", connected, len(ids))
	}
}

func domesticAgentFiles(t *testing.T, a *Agent) string {
	t.Helper()
	var b strings.Builder
	roots := []string{a.Path, a.Dir}
	if a.ID == "claude-desktop" && a.Path != "" {
		// The gateway URL lives in the 3p profile library, beside the
		// config file the card names.
		roots = append(roots, filepath.Join(filepath.Dir(filepath.Dir(a.Path)), "Claude-3p"))
	}
	seen := map[string]bool{}
	for _, root := range roots {
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		info, err := os.Stat(root)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			raw, err := os.ReadFile(root)
			if err == nil {
				b.WriteString(root)
				b.WriteByte('\n')
				b.Write(raw)
				b.WriteByte('\n')
			}
			continue
		}
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || info.Size() > 1<<20 {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			b.WriteString(path)
			b.WriteByte('\n')
			b.Write(raw)
			b.WriteByte('\n')
			return nil
		})
	}
	return b.String()
}
