//go:build !linux && !server

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func disableNativeContextMenu(_ *application.WebviewWindow) {}
