//go:build relayonly

package plugin

// communityAutoUpdateAllowed is off in the domestic relay-only build:
// community npm plugins must not update themselves.
func communityAutoUpdateAllowed() bool { return false }
