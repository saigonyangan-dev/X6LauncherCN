//go:build relayonly

package agent

import "testing"

func TestRelayAgentMarkerIsItsOwn(t *testing.T) {
	if magpieID == "magpie" || magpieID == "" {
		t.Fatal(magpieID)
	}
	if productWord() == "magpie" || viaPhrase() == "via magpie" {
		t.Fatalf("%s %s", productWord(), viaPhrase())
	}
	if productWord() != "X6 启动器（国内版）" || viaPhrase() != "via X6 启动器（国内版）" {
		t.Fatalf("%s %s", productWord(), viaPhrase())
	}
}
