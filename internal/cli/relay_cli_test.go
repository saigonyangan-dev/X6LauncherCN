//go:build relayonly

package cli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/relayupdate"
	"github.com/yetone/magpie/internal/update"
)

func TestRelayOnlyUpdateNeverReachesUpstream(t *testing.T) {
	var magpieHits atomic.Int32
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		magpieHits.Add(1)
		http.Error(w, "upstream magpie must not be contacted", 500)
	}))
	t.Cleanup(trap.Close)
	t.Setenv("MAGPIE_UPDATE_FEED", trap.URL)

	pk, sk, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	relayupdate.SetPubForTest(pk)
	t.Cleanup(func() { relayupdate.SetPubForTest(nil) })

	body, _ := json.Marshal(relayupdate.Manifest{
		Schema:  1,
		Version: "0.1.99",
		Tag:     "relay-v0.1.99",
		Assets:  map[string]relayupdate.Asset{},
	})
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(sk, body))
	domestic := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ".sig"):
			_, _ = w.Write([]byte(sig))
		default:
			_, _ = w.Write(body)
		}
	}))
	t.Cleanup(domestic.Close)
	t.Setenv("RELAY_UPDATE_FEED", domestic.URL+"/update.json")

	was := version
	version = "v0.1.30-relay"
	t.Cleanup(func() { version = was })

	if err := updateCmd([]string{"update", "check"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"update", "check"}); err != nil {
		t.Fatal(err)
	}
	if n := magpieHits.Load(); n != 0 {
		t.Fatalf("domestic update contacted the upstream magpie feed %d times", n)
	}
}

func TestRelayOnlyServeRemoteUpdateNeverReachesUpstream(t *testing.T) {
	var latestCalls atomic.Int32
	was := serveLatest
	serveLatest = func(context.Context) (*update.Release, error) {
		latestCalls.Add(1)
		return &update.Release{Version: "9.9.9"}, nil
	}
	t.Cleanup(func() { serveLatest = was })

	got := serveUpdateAsked(&serveFollow{})("v9.9.9")
	if got.State != "unsupported" || got.Why != "domestic" {
		t.Fatalf("serve remote update: %+v", got)
	}
	if latestCalls.Load() != 0 {
		t.Fatal("serve remote update asked upstream magpie for the latest release")
	}
}

func TestRelayOnlyCLIGuard(t *testing.T) {
	for _, cmd := range []string{"plugin", "plugins", "webdav", "dav", "backup", "restore", "s3", "github", "accounts", "sessions", "library", "import"} {
		err := run([]string{cmd})
		if err == nil {
			t.Fatalf("%s was allowed under relayonly", cmd)
		}
		if !strings.Contains(err.Error(), "国内版") && !strings.Contains(err.Error(), "does not include") {
			t.Fatalf("%s: %v", cmd, err)
		}
	}
	for _, cmd := range []string{"status", "version", "help", "serve"} {
		if err := relayCLIGuard(cmd); err != nil {
			t.Fatalf("%s should stay available: %v", cmd, err)
		}
	}
	if err := relayCLIGuard("update"); err != nil {
		t.Fatalf("domestic update should stay available: %v", err)
	}
	if err := relayLinkGuard("magpie://import?x=1"); err == nil {
		t.Fatal("upstream magpie link was allowed")
	}
}
