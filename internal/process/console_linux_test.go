//go:build linux

package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"CoreForge/internal/events"
)

func startScript(t *testing.T, body string, env []string) *managedProc {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "worldserver")
	if err := os.WriteFile(exe, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	p := newManagedProc(TargetWorld, exe, t.TempDir(), env, events.Nop{}, 100, nil)
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Stop(true) })
	return p
}

// TestReadlineConsole drives a prompt that uses GNU readline, as the cores do.
func TestReadlineConsole(t *testing.T) {
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("needs python3 for a readline prompt")
	}
	p := startScript(t, "#!"+py+` -I
import os, readline, sys
print("tty", sys.stdin.isatty(), os.environ["TC_X"], flush=True)
try:
    while True:
        print("reply to " + input("TC> "), flush=True)
except KeyboardInterrupt:
    print("saved players", flush=True)
`, []string{"TC_X=from-env"})
	waitFor(t, func() bool { return backlogHas(p, "tty True from-env") })

	if err := p.SendLine("server info"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return backlogHas(p, "reply to server info") })

	if err := p.Stop(false); err != nil {
		t.Fatal(err)
	}
	if !backlogHas(p, "saved players") {
		t.Errorf("graceful stop lost the final output: %q", p.Backlog())
	}
	if backlogHas(p, "server info") {
		t.Errorf("console echo was not filtered: %q", p.Backlog())
	}
	if s := p.Info().State; s != StateStopped {
		t.Errorf("state = %s", s)
	}
}

func TestForceStopKillsChildren(t *testing.T) {
	p := startScript(t, "#!/bin/sh\ntrap '' INT TERM\nsleep 1000 &\necho child $!\nwait\nwait\n", nil)
	waitFor(t, func() bool { return len(p.Backlog()) > 0 })
	pid := p.Info().PID
	if err := p.Stop(true); err != nil {
		t.Fatal(err)
	}
	if out, _ := exec.Command("pgrep", "-g", strconv.Itoa(pid)).Output(); len(out) != 0 {
		t.Errorf("processes left in the server's group: %s", out)
	}
}

func TestSameExeAfterRebuild(t *testing.T) {
	if !sameExe("/srv/bin/worldserver (deleted)", "/srv/bin/worldserver") || sameExe("/srv/bin/Worldserver", "/srv/bin/worldserver") {
		t.Error("sameExe mismatch")
	}
}

func TestComposeUsesEveryFileAndEnv(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "engine")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$TC_SQL_DIR|$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := containerEngine
	containerEngine = func() string { return fake }
	t.Cleanup(func() { containerEngine = old })

	d := NewDockerDB(events.Nop{})
	d.Rebind([]string{"a.yml", "b.yml"}, []string{"TC_SQL_DIR=/sql"}, "db", "mariadb")
	out, err := d.compose(t.Context(), "up", "-d")
	if err != nil || !slices.Equal([]string{out}, []string{"/sql|compose -f a.yml -f b.yml up -d\n"}) {
		t.Fatalf("out = %q, err = %v", out, err)
	}
}
