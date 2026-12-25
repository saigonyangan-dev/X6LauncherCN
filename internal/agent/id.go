//go:build !relayonly

package agent

// magpieID is the provider id agents know the gateway by.
const magpieID = "magpie"

func productWord() string { return "magpie" }

// productTitle is the name written into an agent's provider list.
// Untagged builds keep the historical "Magpie"; the domestic build uses
// the product name so a connected agent does not show another launcher.
func productTitle() string { return "Magpie" }

func commandName() string { return "magpie" }

func actorHeader() string { return "magpie" }

// relayBuild says this is X6 启动器（国内版）'s build.
const relayBuild = false
