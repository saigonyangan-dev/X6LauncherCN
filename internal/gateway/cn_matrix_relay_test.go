//go:build relayonly

package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/provider"
)

// Representative domestic ids, one from each protocol family the station
// returns, plus a [1m] mark and an id the rules do not name.
var cnMatrixModels = []string{
	"zhipu/glm-5.4-discount",
	"moonshot/kimi-k3.1-pro-discount",
	"deepseek/deepseek-flash-discount",
	"qwen/qwen3.8-max-discount",
	"anthropic/claude-haiku-5-5-discount",
	"anthropic/claude-haiku-5-5-discount[1m]",
	"openai/gpt-6.2-sol-discount",
	"google/gemini-4-argon-default",
	"qwen/brand-new-unlisted-discount",
}

func TestDomesticAgentModelMatrix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")

	type seen struct {
		path, body, model string
	}
	var last seen
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		last = seen{path: r.URL.Path, body: string(b)}
		var m struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(b, &m)
		last.model = m.Model
		stream := strings.Contains(string(b), `"stream":true`) || strings.Contains(r.URL.Path, "streamGenerateContent")
		switch {
		case strings.Contains(r.URL.Path, "/messages"):
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"m\",\"type\":\"message\",\"role\":\"assistant\",\"model\":\"" + m.Model + "\",\"content\":[],\"usage\":{\"input_tokens\":1,\"output_tokens\":1}}}\n\nevent: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\nevent: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"ok\"}}\n\nevent: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\nevent: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":1}}\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"m","type":"message","role":"assistant","model":"` + m.Model + `","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
		case strings.Contains(r.URL.Path, "/responses"):
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"type\":\"response.created\",\"response\":{\"id\":\"r\",\"object\":\"response\",\"status\":\"in_progress\",\"model\":\"" + m.Model + "\"}}\n\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"ok\"}\n\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"r\",\"object\":\"response\",\"model\":\"" + m.Model + "\",\"status\":\"completed\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"ok\"}]}]}}\n\ndata: [DONE]\n\n"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"r","object":"response","model":"` + m.Model + `","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}]}`))
		case strings.Contains(r.URL.Path, "streamGenerateContent"):
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"ok\"}]}}]}\n\n"))
		case strings.Contains(r.URL.Path, "generateContent") || strings.Contains(r.URL.Path, "/v1beta"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]}}]}`))
		default:
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"id\":\"c\",\"choices\":[{\"delta\":{\"role\":\"assistant\",\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"c","choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
		}
	}))
	defer up.Close()

	models := append([]string(nil), cnMatrixModels...)
	if err := provider.Save(provider.Provider{
		ID: "x6-cn", Name: "X6", Key: "k", Preset: "x6-cn",
		Chat: up.URL + "/v1", Responses: up.URL + "/v1", Anthropic: up.URL, Gemini: up.URL + "/v1beta",
		Models: models,
	}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()

	agents := caps.Agents()
	if len(agents) < 19 {
		t.Fatalf("signed rules list %d agents", len(agents))
	}
	for _, ag := range agents {
		for _, model := range cnMatrixModels {
			for _, stream := range []bool{false, true} {
				path, body, ua := agentRequest(ag, model, stream)
				last = seen{}
				req, err := http.NewRequest(http.MethodPost, gw.URL+path, strings.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+TokenFor(ag.ID))
				req.Header.Set("User-Agent", ua)
				if ag.Protocol == "anthropic" {
					req.Header.Set("anthropic-version", "2023-06-01")
					req.Header.Set("x-api-key", TokenFor(ag.ID))
				}
				if ag.Protocol == "gemini" {
					req.Header.Set("x-goog-api-key", TokenFor(ag.ID))
				}
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatalf("%s %s stream=%v: %v", ag.ID, model, stream, err)
				}
				raw, _ := io.ReadAll(res.Body)
				res.Body.Close()
				if res.StatusCode != 200 {
					t.Errorf("%s %s stream=%v %s: status %d upstream %s body %s reply %s", ag.ID, model, stream, path, res.StatusCode, last.path, last.body, raw)
					continue
				}
				if strings.Contains(last.path, "[1m]") || strings.Contains(last.body, "[1m]") || strings.Contains(last.model, "[1m]") {
					t.Errorf("%s %s: [1m] reached upstream path %s model %q body %s", ag.ID, model, last.path, last.model, last.body)
				}
				want := strings.TrimSuffix(model, "[1m]")
				if !strings.Contains(last.model, want) && !strings.Contains(last.body, want) && !strings.Contains(last.path, want) {
					t.Errorf("%s %s: upstream model %q path %s body %s", ag.ID, model, last.model, last.path, last.body)
				}
				if !strings.Contains(model, "openai/") && strings.Contains(last.body, `"role":"developer"`) {
					t.Errorf("%s %s: developer role reached a non-OpenAI upstream: %s", ag.ID, model, last.body)
				}
				if strings.Contains(model, "unlisted") {
					for _, field := range []string{"reasoning_effort", `"reasoning"`, "thinkingLevel", "max_completion_tokens"} {
						if strings.Contains(last.body, field) {
							t.Errorf("%s unlisted model kept %s: %s", ag.ID, field, last.body)
						}
					}
				}
				if strings.Contains(model, "glm-5.4") && ag.Protocol != "gemini" && ag.Protocol != "anthropic" {
					if !strings.Contains(last.body, "reasoning") {
						t.Errorf("%s %s dropped reasoning for a model that publishes efforts: %s", ag.ID, model, last.body)
					}
				}
				if strings.Contains(body, `"tools"`) && strings.Contains(model, "glm-5.4") && !toolReached(last.body) {
					t.Errorf("%s %s dropped tools: %s", ag.ID, model, last.body)
				}
			}
		}
	}
}

func toolReached(body string) bool {
	return strings.Contains(body, `"tools"`) || strings.Contains(body, "functionDeclarations") || strings.Contains(body, `"name":"ping"`) || strings.Contains(body, `"ping"`)
}

func TestDomesticGatewayKeepsStreamingAndTools(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	var gotPath, gotBody string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"c\",\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n"))
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{
		ID: "x6-cn", Name: "X6", Key: "k",
		Chat: up.URL + "/v1", Responses: up.URL + "/v1", Anthropic: up.URL,
		Models: []string{"zhipu/glm-5.4-discount"},
	}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()
	body := `{"model":"x6-cn/zhipu/glm-5.4-discount","stream":true,"max_completion_tokens":16,"tools":[{"type":"function","function":{"name":"ping","parameters":{"type":"object"}}}],"messages":[{"role":"developer","content":"rules"},{"role":"assistant","content":""},{"role":"user","content":"hi"}]}`
	req, err := http.NewRequest(http.MethodPost, gw.URL+"/v1/chat/completions", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+TokenFor("opencode"))
	req.Header.Set("User-Agent", "opencode/1.0.0")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("status %d %s upstream %s %s", res.StatusCode, raw, gotPath, gotBody)
	}
	if !strings.Contains(gotBody, "zhipu/glm-5.4-discount") {
		t.Fatalf("model id not kept: %s", gotBody)
	}
	if !strings.Contains(gotBody, `"name":"ping"`) && !strings.Contains(gotBody, `"ping"`) {
		t.Fatalf("tools dropped: %s", gotBody)
	}
	if strings.Contains(gotBody, `"role":"developer"`) {
		t.Fatalf("developer role stayed: %s", gotBody)
	}
	if strings.Contains(gotBody, "max_completion_tokens") {
		t.Fatalf("max_completion_tokens stayed on a Zhipu model: %s", gotBody)
	}
}

func agentRequest(ag caps.AgentRule, model string, stream bool) (path, body, ua string) {
	id := "x6-cn/" + model
	ua = ag.ID + "/1.0"
	streamField := ""
	if stream {
		streamField = `,"stream":true`
	}
	switch ag.Protocol {
	case "anthropic":
		return "/v1/messages", `{"model":"` + id + `","max_tokens":32` + streamField + `,"tools":[{"name":"ping","input_schema":{"type":"object"}}],"messages":[{"role":"user","content":"ping"},{"role":"assistant","content":""},{"role":"user","content":"again"}]}`, "claude-cli/2.1.0"
	case "responses":
		return "/v1/responses", `{"model":"` + id + `","max_output_tokens":32` + streamField + `,"reasoning":{"effort":"medium"},"tools":[{"type":"function","name":"ping","parameters":{"type":"object"}}],"input":[{"role":"developer","content":"rules"},{"role":"user","content":"ping"}]}`, "codex_cli_rs/0.1"
	case "gemini":
		method := "generateContent"
		if stream {
			method = "streamGenerateContent"
		}
		return "/v1beta/models/" + id + ":" + method, `{"contents":[{"role":"user","parts":[{"text":"ping"}]}],"tools":[{"functionDeclarations":[{"name":"ping"}]}],"generationConfig":{"maxOutputTokens":32,"thinkingConfig":{"thinkingLevel":"high"}}}`, "google-gemini-cli/1.0"
	default:
		return "/v1/chat/completions", `{"model":"` + id + `","max_completion_tokens":32` + streamField + `,"reasoning_effort":"medium","tools":[{"type":"function","function":{"name":"ping","parameters":{"type":"object"}}}],"messages":[{"role":"developer","content":"rules"},{"role":"assistant","content":""},{"role":"user","content":"ping"}]}`, ua
	}
}
