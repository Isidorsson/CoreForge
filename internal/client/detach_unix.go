//go:build !windows

package client

import (
	"os/exec"
	"syscall"
)

// detach gives the client its own session, so signals to CoreForge do not reach it.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
