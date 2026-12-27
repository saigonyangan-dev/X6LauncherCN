//go:build relayonly

package plugin

import (
	"context"
	"testing"
)

func TestRelayOnlyCommunityPluginAutoUpdateOff(t *testing.T) {
	e := Entry{Spec: "@magpie-community/opencode-cursor-auth@latest"}
	if AutoUpdates(e) {
		t.Fatal("community npm plugin auto-update ran under relayonly")
	}
	u, err := CheckUpdates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(u.Updated) != 0 {
		t.Fatalf("CheckUpdates installed updates under relayonly: %+v", u)
	}
}
