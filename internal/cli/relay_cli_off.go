//go:build !relayonly

package cli

const relayOnlyCLI = false

func relayCLIGuard(string) error { return nil }

func relayLinkGuard(string) error { return nil }

func relayUpdateInstead([]string) (bool, error) { return false, nil }

func relayUpdateCmd(args []string) error { return updateCmd(args) }

func relayServeUpdateRefuse() bool { return false }
