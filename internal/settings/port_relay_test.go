//go:build relayonly

package settings

import "testing"

func TestRelayPortStaysOffMagpie(t *testing.T) {
	if DefaultPort != 3427 {
		t.Fatal(DefaultPort)
	}
	t.Setenv("MAGPIE_ADDR", "127.0.0.1:3425")
	t.Setenv("RELAY_LAUNCHER_ADDR", "127.0.0.1:3426")
	t.Setenv("X6_LAUNCHER_CN_ADDR", "")
	if got := GatewayAddr(); got != "127.0.0.1:3427" {
		t.Fatalf("other launchers moved the gateway: %s", got)
	}
	t.Setenv("X6_LAUNCHER_CN_ADDR", "127.0.0.1:3499")
	if got := GatewayAddr(); got != "127.0.0.1:3499" {
		t.Fatal(got)
	}
	if GatewayAddrEnv() != "X6_LAUNCHER_CN_ADDR" {
		t.Fatal(GatewayAddrEnv())
	}
}
