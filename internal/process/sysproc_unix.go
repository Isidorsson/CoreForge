//go:build !windows

package process

import (
	"os/exec"
	"slices"
	"syscall"

	gops "github.com/shirou/gopsutil/v4/process"
)

// configureSysProcAttr is a no-op here: only Windows opens console windows.
func configureSysProcAttr(cmd *exec.Cmd) {}

// terminate signals a server: SIGTERM, which the cores treat as a clean shutdown,
// or SIGKILL when forced. A process that leads its own group (every server
// CoreForge starts) takes its children along; otherwise only the process itself is
// signalled, because the group also holds the script or terminal that started it.
func terminate(pid int, force bool) error {
	if pid <= 1 {
		return nil
	}
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}
	if pgid, err := syscall.Getpgid(pid); err == nil && pgid == pid {
		return syscall.Kill(-pid, sig)
	}
	return syscall.Kill(pid, sig)
}

// isZombie reports whether a process has exited but was not yet reaped by its parent.
func isZombie(pid int) bool {
	p, err := gops.NewProcess(int32(pid))
	if err != nil {
		return false
	}
	status, err := p.Status()
	return err == nil && slices.Contains(status, gops.Zombie)
}
