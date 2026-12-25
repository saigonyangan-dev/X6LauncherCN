package caps

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestGLM54FollowsZhipuNotTheBroadZCodeRule(t *testing.T) {
	// ZCode's .*glm-5.* rule offers enabled/disabled and a 200K window.
	// Anchoring stops that rule matching 5.4, and the doc rule supplies
	// the published levels.
	got := Resolve("x6-cn/zhipu/glm-5.4-discount", Input{
		X6Known: true, // the relay listed no levels
	})
	want := []string{"low", "high", "max"}
	if strings.Join(got.Efforts, ",") != strings.Join(want, ",") {
		t.Fatalf("efforts %v", got.Efforts)
	}
	if got.DefaultEffort != "max" || got.Thinking != "forced" {
		t.Fatalf("default %q thinking %q", got.DefaultEffort, got.Thinking)
	}
	if got.Context != 1000000 || got.MaxOutput != 131072 || !got.Vision || !got.Tools {
		t.Fatalf("limits %+v", got)
	}
	if got.EffortField != "reasoning_effort" {
		t.Fatalf("field %q", got.EffortField)
	}
	for _, c := range got.Conflicts {
		if c.Field == "efforts" && strings.Contains(c.Dropped, "enabled") {
			t.Fatalf("broad zcode levels still won: %+v", c)
		}
	}
}

func TestDocsOverrideX6WhenX6OmitsLevels(t *testing.T) {
	got := Resolve("glm-5.3-flash", Input{X6Known: true})
	if strings.Join(got.Efforts, ",") != "low,high,max" || got.Thinking != "forced" {
		t.Fatalf("%+v", got)
	}
}

func TestZCodeBeatsDocsWhenBothMatch(t *testing.T) {
	// ZCode's anchored glm-5.2 rule is high/max. Zhipu's guide lists a
	// wider set. ZCode is the base, so its levels win and the disagreement
	// is recorded.
	got := Resolve("glm-5.2", Input{})
	if strings.Join(got.Efforts, ",") != "high,max" {
		t.Fatalf("efforts %v", got.Efforts)
	}
	found := false
	for _, c := range got.Conflicts {
		if c.Field == "efforts" && c.Source == "zcode" && strings.Contains(c.Dropped, "minimal") {
			found = true
		}
	}
	if !found {
		t.Fatalf("docs disagreement not recorded: %+v", got.Conflicts)
	}
}

func TestX6FillsModelsZCodeDoesNotList(t *testing.T) {
	levels := []string{"low", "medium", "high"}
	for _, id := range []string{"x6-unlisted-model", "x6-unlisted-chat", "x6-unlisted-vision"} {
		got := Resolve("x6-cn/"+id+"-discount", Input{X6Efforts: levels, X6Known: true})
		if strings.Join(got.Efforts, ",") != "low,medium,high" {
			t.Fatalf("%s: %v", id, got.Efforts)
		}
		for _, s := range got.Sources {
			if s == "zcode" {
				t.Fatalf("%s matched a ZCode rule", id)
			}
		}
	}
}

func TestProbeWinsOverDocs(t *testing.T) {
	got := Resolve("glm-5.4", Input{Probe: &Fact{Efforts: []string{"high", "max"}, DefaultEffort: "high"}})
	if strings.Join(got.Efforts, ",") != "high,max" || got.DefaultEffort != "high" {
		t.Fatalf("%+v", got)
	}
	if len(got.Conflicts) == 0 {
		t.Fatal("expected a conflict record")
	}
}

func TestProbeSnapshotCoversAll43(t *testing.T) {
	b, err := os.ReadFile("probe.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Models map[string]struct {
			Changed string `json:"changed"`
			Low     struct {
				Status          any  `json:"status"`
				ReasoningTokens *int `json:"reasoning_tokens"`
			} `json:"low"`
			High struct {
				ReasoningTokens *int `json:"reasoning_tokens"`
			} `json:"high"`
			Dedicated *struct {
				LowReasoning  int `json:"low_reasoning"`
				MaxReasoning  int `json:"max_reasoning"`
				DisableStatus int `json:"disable_thinking_status"`
			} `json:"dedicated"`
		} `json:"models"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Models) != 43 {
		t.Fatalf("probed %d, want 43", len(doc.Models))
	}
	g := doc.Models["zhipu/glm-5.4-discount"]
	if g.Dedicated == nil || g.Dedicated.LowReasoning >= g.Dedicated.MaxReasoning {
		t.Fatalf("glm-5.4 effort did not change reasoning tokens: %+v", g.Dedicated)
	}
	if g.Dedicated.DisableStatus != 200 {
		t.Fatalf("disable status %d", g.Dedicated.DisableStatus)
	}
}

func TestProbeUpstreamReplacesTheRule(t *testing.T) {
	got := Resolve("gemini-4-argon", Input{Probe: &Fact{Upstream: []string{"responses"}}})
	if strings.Join(got.Upstream, ",") != "responses" {
		t.Fatalf("upstream %v", got.Upstream)
	}
}

func TestNormalizeStripsRelaySuffixes(t *testing.T) {
	if got := Normalize("x6-cn/google/gemini-4-argon-default"); got != "gemini-4-argon" {
		t.Fatalf("%s", got)
	}
	if got := Normalize("xai/grok-4.6-discount"); got != "grok-4.6" {
		t.Fatalf("%s", got)
	}
	if got := Normalize("anthropic/claude-haiku-5-5-discount[1m]"); got != "claude-haiku-5-5" {
		t.Fatalf("%s", got)
	}
	if got := Normalize("zhipu/glm-5.4-discount"); got != "glm-5.4" {
		t.Fatalf("%s", got)
	}
}

func TestUnlistedDomesticModelGetsAFallback(t *testing.T) {
	got := Resolve("qwen/brand-new-unlisted-discount", Input{})
	if len(got.Efforts) != 0 {
		t.Fatalf("invented efforts %v", got.Efforts)
	}
	if got.Context != 128000 || got.MaxOutput != 8192 || !got.Tools {
		t.Fatalf("%+v", got)
	}
	if strings.Join(got.Upstream, ",") != "chat" {
		t.Fatalf("upstream %v", got.Upstream)
	}
	body := FitDomestic("qwen/brand-new-unlisted-discount", "chat", []byte(`{"model":"qwen/brand-new-unlisted-discount","max_completion_tokens":32,"reasoning_effort":"high","messages":[{"role":"developer","content":"rules"},{"role":"user","content":"hi"}]}`))
	s := string(body)
	if strings.Contains(s, "max_completion_tokens") || strings.Contains(s, "reasoning_effort") || strings.Contains(s, `"developer"`) {
		t.Fatalf("unsupported fields stayed: %s", s)
	}
	if !strings.Contains(s, `"max_tokens":32`) || !strings.Contains(s, `"role":"system"`) {
		t.Fatalf("rewrite: %s", s)
	}
}

func TestDomesticPrefixesShareTheBareRule(t *testing.T) {
	ids := []string{
		"zhipu/glm-5.4-discount",
		"x6-cn/zhipu/glm-5.4-discount",
		"moonshot/kimi-k3.1-pro-discount",
		"deepseek/deepseek-flash-discount",
		"qwen/qwen3.8-max-discount",
		"anthropic/claude-haiku-5-5-discount[1m]",
		"openai/gpt-6.2-sol-discount",
		"google/gemini-4-argon-default",
	}
	for _, id := range ids {
		bare := Normalize(id)
		got, want := Resolve(id, Input{}), Resolve(bare, Input{})
		if strings.Join(got.Efforts, ",") != strings.Join(want.Efforts, ",") || got.Context != want.Context {
			t.Errorf("%s resolved %+v, bare %s resolved %+v", id, got, bare, want)
		}
		if len(got.Efforts) == 0 && !strings.Contains(strings.Join(got.Sources, ","), "fallback") {
			t.Errorf("%s has no efforts and no fallback: %+v", id, got)
		}
		if len(got.Upstream) == 0 {
			t.Errorf("%s has no upstream protocol", id)
		}
	}
}

func TestFitDomesticCoversEachProtocol(t *testing.T) {
	chat := string(FitDomestic("zhipu/glm-5.4-discount", "chat", []byte(`{"model":"zhipu/glm-5.4-discount","max_completion_tokens":16,"messages":[{"role":"developer","content":"rules"},{"role":"user","content":"hi"}]}`)))
	if strings.Contains(chat, "max_completion_tokens") || strings.Contains(chat, `"developer"`) || !strings.Contains(chat, `"max_tokens":16`) {
		t.Fatalf("chat: %s", chat)
	}
	openai := string(FitDomestic("openai/gpt-6.2-sol-discount", "chat", []byte(`{"model":"openai/gpt-6.2-sol-discount","max_completion_tokens":16,"messages":[{"role":"developer","content":"rules"},{"role":"user","content":"hi"}]}`)))
	if !strings.Contains(openai, "max_completion_tokens") || !strings.Contains(openai, `"developer"`) {
		t.Fatalf("openai chat changed: %s", openai)
	}
	resp := string(FitDomestic("qwen/brand-new-unlisted-discount", "responses", []byte(`{"model":"qwen/brand-new-unlisted-discount","max_tokens":16,"reasoning":{"effort":"high"},"input":[{"role":"developer","content":"rules"},{"role":"user","content":"hi"}]}`)))
	if strings.Contains(resp, `"max_tokens"`) || strings.Contains(resp, "reasoning") || strings.Contains(resp, `"developer"`) || !strings.Contains(resp, `"max_output_tokens":16`) {
		t.Fatalf("responses: %s", resp)
	}
	gem := string(FitDomestic("qwen/brand-new-unlisted-discount", "gemini", []byte(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}],"generationConfig":{"thinkingConfig":{"thinkingLevel":"high"}}}`)))
	if strings.Contains(gem, "thinkingConfig") || strings.Contains(gem, "thinkingLevel") {
		t.Fatalf("gemini kept thinking for an unlisted model: %s", gem)
	}
	anth := string(FitDomestic("anthropic/claude-haiku-5-5-discount[1m]", "anthropic", []byte(`{"model":"anthropic/claude-haiku-5-5-discount","max_completion_tokens":16,"messages":[{"role":"user","content":"hi"}]}`)))
	if strings.Contains(anth, "max_completion_tokens") || !strings.Contains(anth, `"max_tokens":16`) {
		t.Fatalf("anthropic: %s", anth)
	}
}

func TestNearestEffort(t *testing.T) {
	if got := Nearest("medium", []string{"low", "high", "max"}); got != "high" {
		t.Fatalf("medium -> %s", got)
	}
	if got := Nearest("low", []string{"low", "high", "max"}); got != "low" {
		t.Fatalf("low -> %s", got)
	}
	if !RejectedEffort(400, `{"error":"reasoning_effort is not supported"}`) {
		t.Fatal("should notice an effort 400")
	}
}
