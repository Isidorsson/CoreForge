//go:build !windows

package client

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitForFile(t *testing.T, path, want string) string {
	t.Helper()
	var b []byte
	for range 200 {
		if b, _ = os.ReadFile(path); strings.Contains(string(b), want) {
			return string(b)
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("%s = %q, want it to contain %q", path, b, want)
	return ""
}

func TestLocate(t *testing.T) {
	dir := t.TempDir()
	if _, err := Locate(dir); err == nil {
		t.Error("a folder without a client was accepted")
	}
	x64 := write(t, filepath.Join(dir, "Wow64.exe"), "")
	if got, err := Locate(dir); err != nil || got != x64 {
		t.Errorf("got %q, %v", got, err)
	}
	x86 := write(t, filepath.Join(dir, "WoW.exe"), "")
	if got, _ := Locate(dir); got != x86 {
		t.Errorf("got %q, want the standard client first", got)
	}
	if got, _ := Locate(x64); got != x64 {
		t.Errorf("a chosen file must be kept, got %q", got)
	}
	if got, err := Locate(" "); err != nil || got != "" {
		t.Errorf("clearing: %q, %v", got, err)
	}
}

func TestLaunchThroughWine(t *testing.T) {
	bin, game := t.TempDir(), filepath.Join(t.TempDir(), "My Game")
	if err := os.Mkdir(game, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(bin, "wine"), "#!/bin/sh\nprintf '%s\\n' \"$PWD\" \"$WINEPREFIX\" \"$@\" end\n")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	exe := write(t, filepath.Join(game, "Wow.exe"), "")
	prefix, log := filepath.Join(t.TempDir(), "new", "prefix"), filepath.Join(t.TempDir(), "log")

	if err := Launch(Config{Path: exe, WinePrefix: prefix, Args: `-windowed "two words"`}, log, nil); err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(waitForFile(t, log, "end")), "\n")
	if want := []string{game, prefix, exe, "-windowed", "two words", "end"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestScriptRunsDirectlyAndEarlyFailureIsReported(t *testing.T) {
	script := write(t, filepath.Join(t.TempDir(), "start.sh"), "#!/bin/sh\necho drive missing >&2\nexit 1\n")
	failed := make(chan error, 1)
	if err := Launch(Config{Path: script}, filepath.Join(t.TempDir(), "log"), func(err error) { failed <- err }); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-failed:
		if !strings.Contains(err.Error(), "drive missing") {
			t.Errorf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("failure was not reported")
	}
}

func TestLaunchErrors(t *testing.T) {
	if err := Launch(Config{}, "", nil); err != ErrNotConfigured {
		t.Errorf("err = %v", err)
	}
	if _, err := splitArgs(`-a "b`); err == nil {
		t.Error("unclosed quote accepted")
	}
}
