//go:build relayonly

package shortcut

// Name is what the shortcut and the Installed apps entry are called.
const Name = "X6 启动器（国内版）"

// legacyName is the Start menu shortcut a previous build wrote.
const legacyName = "Magpie"

const publisher = "X6"

const aboutURL = "https://x6.huibuluo.com"

const defaultUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\X6LauncherCN`

const defaultAppPath = `Software\Microsoft\Windows\CurrentVersion\App Paths\X6LauncherCN.exe`

const legacyUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\magpie`

const legacyAppPath = `Software\Microsoft\Windows\CurrentVersion\App Paths\magpie.exe`
