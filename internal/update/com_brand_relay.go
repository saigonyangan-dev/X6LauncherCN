//go:build relayonly

package update

import (
	"path/filepath"
	"strings"
)

const ComEnv = "RELAY_LAUNCHER_COM"
const comName = "X6LauncherCN.com"
const comMagic = "\x00x6-launcher-cn-com-target"

func comLabel() string { return "X6 启动器（国内版）" }
func comTemp() string  { return ".relay-com-*" }

func comOwner(exe string) bool {
	return strings.EqualFold(filepath.Base(exe), "X6LauncherCN.exe")
}
