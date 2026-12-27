//go:build relayonly

package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/relayupdate"
)

// relayOnlyCLI is true in a domestic customer build.
const relayOnlyCLI = true

// relayBlockedCLI are upstream magpie commands that do not belong in the
// domestic relay-only client. GUI launch, serve, status, version, help
// and the domestic update path stay available.
var relayBlockedCLI = map[string]bool{
	"plugin": true, "plugins": true,
	"webdav": true, "dav": true,
	"backup": true, "restore": true,
	"s3": true, "github": true,
	"accounts": true, "account": true,
	"sessions":  true,
	"artifacts": true, "artifact": true,
	"library": true, "lib": true,
	"import":      true,
	"search":      true,
	"claude-code": true,
	"sync":        true,
	"tui":         true, "web": true,
}

func relayCLIGuard(cmd string) error {
	cmd = strings.ToLower(strings.TrimSpace(cmd))
	if cmd == "" || !relayBlockedCLI[cmd] {
		return nil
	}
	return fmt.Errorf("X6 启动器（国内版） does not include the %s command; use the window, serve, status, or update", cmd)
}

func relayLinkGuard(arg string) error {
	low := strings.ToLower(arg)
	if strings.HasPrefix(low, "magpie:") || strings.HasPrefix(low, "ccswitch:") {
		return fmt.Errorf("X6 启动器（国内版） does not open upstream magpie links")
	}
	return nil
}

// relayUpdateInstead routes `update` to the signed domestic manifest.
// It never calls upstream magpie's updater.
func relayUpdateInstead(args []string) (bool, error) {
	return true, relayUpdateCmd(args)
}

func relayUpdateCmd(args []string) error {
	if len(args) > 1 {
		switch args[1] {
		case "check", "status", "info":
		default:
			return fmt.Errorf("X6 启动器（国内版） update takes check, status or info; install a newer version from the window or from https://github.com/saigonyangan-dev/X6LauncherCN/releases")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	m, err := relayupdate.Fetch(ctx)
	current := relayupdate.Plain(version)
	if err != nil {
		return fmt.Errorf("X6 启动器（国内版） could not read the signed domestic update manifest: %w", err)
	}
	latest := relayupdate.Plain(m.Version)
	if relayupdate.Newer(m.Version, version) {
		fmt.Printf("X6 启动器（国内版） %s is out (you have %s). Open the window and click Update and restart, or download it from https://github.com/saigonyangan-dev/X6LauncherCN/releases\n", latest, current)
		return nil
	}
	fmt.Printf("X6 启动器（国内版） %s is the latest signed domestic release\n", current)
	return nil
}

func relayServeUpdateRefuse() bool { return true }
