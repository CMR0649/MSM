//go:build !server

package main

import (
	"github.com/CMR0649/MSM/internal/server"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func runDesktop(app *server.App, url string) error {
	wailsApp := application.New(application.Options{
		Name:        "Minecraft Server Manager",
		Description: "Minecraft Java 版服务器管理器",
	})
	app.SetOpenExternal(wailsApp.Browser.OpenURL)
	window := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "main",
		Title:                      "Minecraft Server Manager",
		Width:                      1280,
		Height:                     800,
		MinWidth:                   960,
		MinHeight:                  600,
		URL:                        url,
		BackgroundColour:           application.NewRGB(243, 243, 243),
		DefaultContextMenuDisabled: true,
		EnableFileDrop:             true,
		JS:                         "window.addEventListener('contextmenu', function (event) { event.preventDefault(); }, true)",
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		target := ""
		if details := event.Context().DropTargetDetails(); details != nil {
			target = details.ElementID
		}
		wailsApp.Event.Emit("files-dropped", map[string]any{
			"files":  event.Context().DroppedFiles(),
			"target": target,
		})
	})
	disableNativeContextMenu(window)
	return wailsApp.Run()
}
