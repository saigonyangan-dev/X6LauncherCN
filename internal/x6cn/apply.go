package x6cn

import (
	"context"
	"time"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// ApplyKey saves the domestic provider from bootstrap's base_url and key,
// then stores the model list with ids kept verbatim.
var ApplyKey = applyKey

func applyKey(apiKey, baseURL string, models []Model) (int, error) {
	checked, err := CheckBaseURL(baseURL)
	if err != nil {
		return 0, err
	}
	baseURL = checked
	p, err := provider.FromPreset("x6-cn")
	if err != nil {
		return 0, err
	}
	chat, anth, gem := Bases(baseURL)
	p.Key = apiKey
	p.Chat = chat
	p.Responses = chat
	p.Anthropic = anth
	p.Gemini = gem
	if err := provider.Save(p); err != nil {
		return 0, err
	}
	listed := catalogModels(models)
	if len(listed) == 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		got, err := p.List(ctx)
		if err != nil {
			return 0, err
		}
		listed = got
	}
	if err := catalog.SaveLive(p.ID, p.Chat, listed); err != nil {
		return len(listed), err
	}
	return len(listed), nil
}

func catalogModels(models []Model) []catalog.Model {
	out := make([]catalog.Model, 0, len(models))
	for _, m := range models {
		if m.ID == "" {
			continue
		}
		name := m.DisplayName
		if name == "" {
			name = m.ID
		}
		out = append(out, catalog.Model{ID: m.ID, Name: name, Provider: m.Vendor})
	}
	return out
}

// DropKey removes the domestic provider created for the device key.
var DropKey = func() error { return provider.Delete("x6-cn") }

// Unwire disconnects every agent this build is currently wired into.
// The GUI sets it, so this package does not import agent.
var Unwire = func() error { return nil }
