//go:build !darwin

package main

import (
	"errors"
	"net/http"
)

var errMacOnly = errors.New("the spot desktop app only runs on macOS")

type desktop struct{}

func newDesktop() *desktop {
	return &desktop{}
}

func (*desktop) Run(http.Handler) error {
	return errMacOnly
}

func (*desktop) OpenURL(string) error {
	return errMacOnly
}
