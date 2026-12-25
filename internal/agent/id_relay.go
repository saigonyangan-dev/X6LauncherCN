//go:build relayonly

package agent

// magpieID is the provider id this build writes into agent configs. It is
// not "magpie", so an upstream magpie on the same machine does not treat
// this wiring as its own, and disconnecting one does not restore the other.
const magpieID = "x6-launcher-cn"

func productWord() string { return "X6 启动器（国内版）" }

func productTitle() string { return productWord() }

func commandName() string { return "X6LauncherCN" }

func actorHeader() string { return "x6-launcher-cn" }

// relayBuild says this is X6 启动器（国内版）'s build.
const relayBuild = true
