package settings

// RestoresOnQuit says whether the app puts connected agents back as it
// quits: in X6 启动器（国内版） unless turned off, in magpie when turned on.
func (s Settings) RestoresOnQuit() bool {
	if RelayBuild {
		return !s.RelayKeepOnQuit
	}
	return s.RestoreOnQuit
}
