//go:build relayonly

package settings

// DefaultPort is this build's gateway port. Upstream magpie keeps 3425,
// so both can listen on one machine.
const DefaultPort = 3427

func gatewayAddrEnv() string { return "X6_LAUNCHER_CN_ADDR" }
