package gui

// relayUpdateNotify sends a system notification (set once notifications
// are wired, quota_alert_notify.go). X6 启动器（国内版） uses it to say a new
// version is out while the window may be hidden in the tray.
var relayUpdateNotify func(title, body string)
