package main

func (*desktop) followMovedApp() error {
	return nil
}

func (d *desktop) LaunchesAtStartup() (bool, error) {
	return d.app.Autostart.IsEnabled()
}

func (d *desktop) SetLaunchAtStartup(enabled bool) error {
	if enabled {
		return d.app.Autostart.Enable()
	}

	return d.app.Autostart.Disable()
}
