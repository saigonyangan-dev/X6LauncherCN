//go:build relayonly

package gui

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/usage"
)

func TestRelayBrand(t *testing.T) {
	if productName() != "X6 启动器（国内版）" {
		t.Fatal(productName())
	}
	if !strings.HasPrefix(trayIdleTip("en", usage.Totals{}, "usd", 0), "X6 启动器（国内版）\n") {
		t.Fatal(trayIdleTip("en", usage.Totals{}, "usd", 0))
	}
	l := trayMenuLabels("en", "v0.1.0-relay", "", false)
	if l.open != "Open X6 启动器（国内版）" || l.quit != "Quit X6 启动器（国内版）" || l.restart != "Restart X6 启动器（国内版）" {
		t.Fatalf("%+v", l)
	}
	if got := productText(trayText("zh", "Open magpie")); got != "打开 X6 启动器（国内版）" {
		t.Fatal(got)
	}
	if learnMoreURL() != "" {
		t.Fatal(learnMoreURL())
	}
	if got := productText(trayText("en", "Quit magpie")); got != "Quit X6 启动器（国内版）" {
		t.Fatal(got)
	}
	icon, template := trayIconFor("darwin", false)
	if template || len(icon) == 0 {
		t.Fatal("the menu bar would tint the yellow tile into a solid square")
	}
}
