//go:build server

package main

import (
	"errors"

	"github.com/CMR0649/MSM/internal/server"
)

func runDesktop(_ *server.App, _ string) error {
	return errors.New("此构建不包含桌面窗口，请使用 --web")
}
