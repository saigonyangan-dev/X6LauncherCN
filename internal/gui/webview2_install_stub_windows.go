//go:build windows && !nogui && !relayonly

package gui

import "errors"

// Stock magpie does not embed Microsoft's bootstrapper. X6 启动器（国内版） does,
// in webview2_install_windows.go.
func webView2AutoInstall() error {
	return errors.New("WebView2 bootstrapper is not bundled")
}

func webView2UpgradeOld(string) {}
