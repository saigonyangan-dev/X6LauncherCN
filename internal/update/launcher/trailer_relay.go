//go:build relayonly

package main

func fileMagic() string { return "\x00x6-launcher-cn-com-target" }

func schemePrefix() string { return "x6-launcher-cn:" }

func companionEnv() string { return "RELAY_LAUNCHER_COM=1" }
