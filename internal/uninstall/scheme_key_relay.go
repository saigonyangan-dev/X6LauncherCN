//go:build relayonly && windows

package uninstall

const schemeKey = `Software\Classes\x6-launcher-cn`

func extraSchemeKeys() []string { return []string{`Software\Classes\magpie`} }
