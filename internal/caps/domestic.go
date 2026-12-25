package caps

import (
	"bytes"
	"encoding/json"
	"strings"
)

// FitDomestic rewrites a relay body when the vendor list did not say
// which fields the model takes. Domestic /v1/models often omits
// supported_parameters, so this is the fallback that keeps an unlisted
// or newly published id from sending a field the station refuses.
//
// model is the id the gateway is about to send. Gemini puts that id in
// the URL, so the body alone is not enough to resolve the rule.
func FitDomestic(model, proto string, body []byte) []byte {
	if !json.Valid(body) {
		return body
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if dec.Decode(&m) != nil {
		return body
	}
	if model == "" {
		model, _ = m["model"].(string)
	}
	fact := Resolve(model, Input{})
	changed := false
	openai := openaiID(model)
	// Chat and Responses reject a developer role on every vendor but
	// OpenAI. Anthropic messages use user and assistant only; a
	// developer role that survived translation becomes a user turn's
	// system text only on the protocols that have that role.
	if !openai && (proto == "chat" || proto == "responses" || proto == "") {
		if rewriteDeveloper(m["messages"]) || rewriteDeveloper(m["input"]) {
			changed = true
		}
	}
	switch proto {
	case "responses":
		if n, ok := m["max_completion_tokens"]; ok {
			if _, has := m["max_output_tokens"]; !has {
				m["max_output_tokens"] = n
			}
			delete(m, "max_completion_tokens")
			changed = true
		}
		if n, ok := m["max_tokens"]; ok {
			if _, has := m["max_output_tokens"]; !has {
				m["max_output_tokens"] = n
			}
			delete(m, "max_tokens")
			changed = true
		}
	case "gemini":
		// Gemini's cap lives in generationConfig. A top-level max_tokens
		// is not a field that API reads.
		if n, ok := m["max_tokens"]; ok {
			gc, _ := m["generationConfig"].(map[string]any)
			if gc == nil {
				gc = map[string]any{}
			}
			if _, has := gc["maxOutputTokens"]; !has {
				gc["maxOutputTokens"] = n
			}
			m["generationConfig"] = gc
			delete(m, "max_tokens")
			changed = true
		}
		if _, ok := m["max_completion_tokens"]; ok {
			delete(m, "max_completion_tokens")
			changed = true
		}
	case "anthropic":
		if n, ok := m["max_completion_tokens"]; ok {
			if _, has := m["max_tokens"]; !has {
				m["max_tokens"] = n
			}
			delete(m, "max_completion_tokens")
			changed = true
		}
	default:
		// Chat. OpenAI models keep max_completion_tokens unless the rule
		// names max_tokens. Every other domestic vendor is sent max_tokens.
		if !openai || fact.OutputField == "max_tokens" {
			if n, ok := m["max_completion_tokens"]; ok {
				if _, has := m["max_tokens"]; !has {
					m["max_tokens"] = n
				}
				delete(m, "max_completion_tokens")
				changed = true
			}
		}
		if fact.OutputField == "max_completion_tokens" {
			if n, ok := m["max_tokens"]; ok {
				if _, has := m["max_completion_tokens"]; !has {
					m["max_completion_tokens"] = n
				}
				delete(m, "max_tokens")
				changed = true
			}
		}
	}
	if len(fact.Efforts) == 0 {
		for _, f := range []string{"reasoning_effort", "reasoning", "thinking", "enable_thinking"} {
			if _, ok := m[f]; ok {
				delete(m, f)
				changed = true
			}
		}
		if oc, _ := m["output_config"].(map[string]any); oc != nil {
			if _, ok := oc["effort"]; ok {
				delete(oc, "effort")
				changed = true
			}
		}
		if gc, _ := m["generationConfig"].(map[string]any); gc != nil {
			if _, ok := gc["thinkingConfig"]; ok {
				delete(gc, "thinkingConfig")
				changed = true
			}
		}
	}
	if !changed {
		return body
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(m) != nil {
		return body
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

func openaiID(model string) bool {
	model = strings.ToLower(model)
	return strings.Contains(model, "openai/") || strings.HasPrefix(Normalize(model), "gpt-")
}

func rewriteDeveloper(v any) bool {
	msgs, _ := v.([]any)
	changed := false
	for _, item := range msgs {
		msg, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if msg["role"] == "developer" {
			msg["role"] = "system"
			changed = true
		}
	}
	return changed
}
