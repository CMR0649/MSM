//go:build windows && !server

package main

import "golang.org/x/sys/windows"

var freeConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("FreeConsole")

// hideConsoleWindow detaches the GUI process from a console created when the
// executable is launched by double-clicking.
func hideConsoleWindow() {
	_, _, _ = freeConsole.Call()
}
