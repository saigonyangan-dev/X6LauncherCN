//go:build relayonly

package update

import "runtime"

func cliFileNames() []string {
	if runtime.GOOS == "windows" {
		return []string{"X6LauncherCN.com", "X6LauncherCN.exe", "X6LauncherCN.cmd"}
	}
	return []string{"X6LauncherCN"}
}

const shimName = "X6LauncherCN.cmd"

func shimBody(name string) string {
	return "@echo off\r\nrem added by X6 启动器（国内版） (Settings > Command line): X6LauncherCN runs " + name + " in this folder\r\n\"%~dp0" + name + "\" %*\r\n"
}
