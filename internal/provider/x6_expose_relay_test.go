//go:build relayonly

package provider

import (
	"fmt"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
)

// The relay launcher serves every model the X6 list returned when the
// user has not picked a subset. The first manyModels is not that list.
func TestX6RelayServesTheWholeList(t *testing.T) {
	azureHome(t)
	const n = 43
	ms := make([]catalog.Model, n)
	for i := range ms {
		ms[i] = catalog.Model{ID: fmt.Sprintf("vendor/m%d", i)}
	}
	p := Provider{ID: "x6-cn", Name: "X6 国内站", Preset: "x6-cn", Key: "sk-x", Chat: "https://api.x6.ai/v1"}
	if err := Save(p); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive(p.ID, p.Chat, ms); err != nil {
		t.Fatal(err)
	}
	got, err := Find("x6-cn")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Exposed()) != n {
		t.Fatalf("exposed %d, want all %d", len(got.Exposed()), n)
	}
	// a pick is still a pick
	if err := SetModels("x6-cn", []string{"vendor/m2"}); err != nil {
		t.Fatal(err)
	}
	got, _ = Find("x6-cn")
	if len(got.Exposed()) != 1 || got.Exposed()[0].ID != "vendor/m2" {
		t.Fatalf("a pick was not kept: %v", got.Exposed())
	}
}
