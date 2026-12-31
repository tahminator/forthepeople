//go:build !darwin && !windows

package main

import (
	"context"
	"errors"
	"net/http"
)

var errUnsupported = errors.New("the spot desktop app only runs on macOS and Windows")

type desktop struct{}

func newDesktop(updateConfig) *desktop {
	return &desktop{}
}

func (*desktop) Run(http.Handler) error {
	return errUnsupported
}

func (*desktop) OpenURL(string) error {
	return errUnsupported
}

func (*desktop) Check(context.Context) (string, error) {
	return "", errUnsupported
}

func (*desktop) Install(context.Context) error {
	return errUnsupported
}
