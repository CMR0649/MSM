//go:build windows

package winproc

import (
	"os/exec"
	"syscall"
)

// Hide prevents console windows from being created for child processes.
func Hide(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}
