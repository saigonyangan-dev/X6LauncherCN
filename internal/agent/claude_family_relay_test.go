//go:build relayonly

package agent

import (
	"testing"

	"github.com/yetone/magpie/internal/catalog"
)

func TestPickFamilyMapsEachClaudeAlias(t *testing.T) {
	models := []catalog.Model{
		{ID: "x6-cn/anthropic/claude-opus-4-20250101"},
		{ID: "x6-cn/anthropic/claude-opus-5-5"},
		{ID: "x6-cn/anthropic/claude-sonnet-4-5"},
		{ID: "x6-cn/anthropic/claude-haiku-4-5"},
		{ID: "x6-cn/anthropic/claude-fable-5-2-discount"},
		{ID: "x6-cn/openai/gpt-6"},
	}
	got := map[string]string{}
	for _, tier := range []string{"opus", "sonnet", "haiku", "fable"} {
		got[tier] = pickFamily(tier, models)
	}
	want := map[string]string{
		"opus":   "x6-cn/anthropic/claude-opus-5-5",
		"sonnet": "x6-cn/anthropic/claude-sonnet-4-5",
		"haiku":  "x6-cn/anthropic/claude-haiku-4-5",
		"fable":  "x6-cn/anthropic/claude-fable-5-2-discount",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %s, want %s", k, got[k], v)
		}
	}
	if pickFamily("opus", nil) != "" {
		t.Fatal("an empty catalog must not invent a model")
	}
}
