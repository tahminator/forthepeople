package main

import "github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/startup"

func (*desktop) followMovedApp() error {
	return startup.Registry{}.FollowMovedApp()
}

func (*desktop) LaunchesAtStartup() (bool, error) {
	return startup.Registry{}.Enabled()
}

func (*desktop) SetLaunchAtStartup(enabled bool) error {
	return startup.Registry{}.SetEnabled(enabled)
}
