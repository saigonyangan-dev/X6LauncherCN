//go:build relayonly

package applog

import "testing"

func TestRelayLogNamesTheLauncher(t *testing.T) {
	if startedName() != "X6 启动器（国内版）" {
		t.Fatal(startedName())
	}
}
