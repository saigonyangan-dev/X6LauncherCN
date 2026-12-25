//go:build relayonly

package gui

// productName is the name a customer build shows. Its files live in
// x6-launcher-cn, and the Windows installer ships X6LauncherCN.exe.
func productName() string { return "X6 启动器（国内版）" }

// updatesOff: a relay build must not take upstream magpie's feed. Accepting
// that update would replace this program with stock magpie.
func updatesOff() bool { return true }

// relayTrayClickRestores: Close hides the window and leaves the gateway
// running. A click on the tray icon brings that window back. Quit is the
// tray menu, not the window's Close.
func relayTrayClickRestores() bool { return true }

// learnMoreURL is empty: the Help menu does not open usemagpie.ai.
// The About line on the main screen is the attribution.
func learnMoreURL() string { return "" }
