package startup

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	valueName    = "spot"
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKey  = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	disabledFlag = 1
)

type Registry struct{}

func (Registry) Enabled() (bool, error) {
	path, err := os.Executable()
	if err != nil {
		return false, err
	}

	registered, err := registeredPath()
	if err != nil || !strings.EqualFold(registered, path) {
		return false, err
	}

	turnedOff, err := turnedOffInWindows()

	return !turnedOff, err
}

func (Registry) SetEnabled(enabled bool) error {
	if !enabled {
		return errors.Join(deleteValue(runKey), deleteValue(approvedKey))
	}

	if err := deleteValue(approvedKey); err != nil {
		return err
	}

	return register()
}

func (Registry) FollowMovedApp() error {
	registered, err := registeredPath()
	if err != nil || registered == "" {
		return err
	}

	if _, err := os.Stat(registered); !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return register()
}

func register() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}

	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}

	return errors.Join(key.SetStringValue(valueName, `"`+path+`"`), key.Close())
}

func registeredPath() (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return "", ignoreMissing(err)
	}

	command, _, err := key.GetStringValue(valueName)

	return strings.Trim(command, `"`), errors.Join(ignoreMissing(err), key.Close())
}

func turnedOffInWindows() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE)
	if err != nil {
		return false, ignoreMissing(err)
	}

	state, _, err := key.GetBinaryValue(valueName)

	return len(state) > 0 && state[0]&disabledFlag != 0, errors.Join(ignoreMissing(err), key.Close())
}

func deleteValue(path string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return ignoreMissing(err)
	}

	return errors.Join(ignoreMissing(key.DeleteValue(valueName)), key.Close())
}

func ignoreMissing(err error) error {
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}

	return err
}
