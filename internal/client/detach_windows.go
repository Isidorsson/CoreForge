//go:build windows

package client

import "os/exec"

// detach: a Windows process already outlives the one that started it.
func detach(*exec.Cmd) {}
