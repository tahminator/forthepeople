//go:build !darwin && !windows

package main

import (
	"errors"
	"net/http"
)

var errUnsupported = errors.New("the spot desktop app only runs on macOS and Windows")

type desktop struct{}

func newDesktop() *desktop {
	return &desktop{}
}

func (*desktop) Run(http.Handler) error {
	return errUnsupported
}

func (*desktop) OpenURL(string) error {
	return errUnsupported
}
