package process

import (
	"strings"

	gops "github.com/shirou/gopsutil/v4/process"

	"CoreForge/internal/profile"
)

// discoverOne returns the PID of a running process whose executable path matches
// exe, or 0 if none. Used by start/stop to reconcile a server
// CoreForge does not own (an orphan from a previous run or an external start script).
func discoverOne(exe string) int {
	if exe == "" {
		return 0
	}
	procs, err := gops.Processes()
	if err != nil {
		return 0
	}
	for _, p := range procs {
		if ex, err := p.Exe(); err == nil && sameExe(ex, exe) {
			return int(p.Pid)
		}
	}
	return 0
}

// pidAlive reports whether a PID is still present on the system.
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	ok, err := gops.PidExists(int32(pid))
	return err == nil && ok && !isZombie(pid)
}

// sameExe compares a running process's executable with an expected path. Linux
// marks the path of a server whose file was replaced by a rebuild as deleted; it
// is still the same server.
func sameExe(running, want string) bool {
	return profile.SamePath(strings.TrimSuffix(running, " (deleted)"), want)
}

// discoverRunning returns the PIDs of running processes whose executable path
// matches the given auth/world exe paths. A returned 0 means
// not found. This lets CoreForge detect servers started outside the app (e.g. via
// the user's start scripts) so it never double-spawns and can still stop them.
func discoverRunning(authExe, worldExe string) (authPID, worldPID int) {
	procs, err := gops.Processes()
	if err != nil {
		return 0, 0
	}
	for _, p := range procs {
		exe, err := p.Exe()
		if err != nil || exe == "" {
			continue
		}
		if authPID == 0 && sameExe(exe, authExe) {
			authPID = int(p.Pid)
		}
		if worldPID == 0 && sameExe(exe, worldExe) {
			worldPID = int(p.Pid)
		}
		if authPID != 0 && worldPID != 0 {
			break
		}
	}
	return authPID, worldPID
}
