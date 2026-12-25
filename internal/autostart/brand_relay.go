//go:build relayonly

package autostart

const label = "x6.x6-launcher-cn"

func runName() string     { return "X6 启动器（国内版）" }
func desktopFile() string { return "x6-launcher-cn.desktop" }
func entryName() string   { return "X6 启动器（国内版）" }
func entryComment() string {
	return "one key, every model"
}
