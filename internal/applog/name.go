//go:build !relayonly

package applog

// startedName is the first word of the startup line. A relay build says
// X6 启动器（国内版）.
func startedName() string { return "magpie" }
