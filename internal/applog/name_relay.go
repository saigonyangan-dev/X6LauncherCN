//go:build relayonly

package applog

// startedName is the first word of the startup line. Customers read the
// log; it names this program, not the upstream project.
func startedName() string { return "X6 启动器（国内版）" }
