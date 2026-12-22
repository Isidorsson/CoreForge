// Package client finds and launches the user's WoW game client.
package client

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Config is the user's game client. Path is the client's .exe, or a script or
// program that starts it.
type Config struct {
	Path string `json:"path"`
	// WinePrefix is only used where the client runs through Wine; empty means
	// Wine's own default.
	WinePrefix string `json:"winePrefix,omitempty"`
	Args       string `json:"args,omitempty"`
}

// ErrNotConfigured means no game client has been added yet.
var ErrNotConfigured = errors.New("no game client added — choose one in Settings")

// earlyExit is how soon after launching a failing exit counts as "did not start".
const earlyExit = 20 * time.Second

// clientNames are the usual names of the client, in order of preference.
var clientNames = []string{"wow.exe", "wow64.exe", "wow-64.exe"}

// Locate turns the file or folder the user picked into the file to launch.
func Locate(path string) (string, error) {
	path = expandHome(strings.TrimSpace(path))
	if path == "" {
		return "", nil
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("game client not found: %w", err)
	}
	if !info.IsDir() {
		return path, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", err
	}
	for _, name := range clientNames {
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), name) {
				return filepath.Join(path, e.Name()), nil
			}
		}
	}
	return "", fmt.Errorf("no Wow.exe in %s; choose the client's file instead", path)
}

// Launch starts the client on its own, so it keeps running when CoreForge closes.
// Its output goes to logPath. onFail is called if it exits with an error right away.
func Launch(c Config, logPath string, onFail func(error)) error {
	if strings.TrimSpace(c.Path) == "" {
		return ErrNotConfigured
	}
	if _, err := os.Stat(c.Path); err != nil {
		return fmt.Errorf("game client not found (is its drive mounted?): %w", err)
	}
	cmd, err := command(c)
	if err != nil {
		return err
	}
	// The client reads Data, WTF and Interface from its working directory.
	cmd.Dir = filepath.Dir(c.Path)
	detach(cmd)

	// A file, not a pipe: a pipe would break when CoreForge closes before the client.
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("client log: %w", err)
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log

	started := time.Now()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start the game client: %w", err)
	}
	go func() {
		if err := cmd.Wait(); err != nil && time.Since(started) < earlyExit && onFail != nil {
			onFail(fmt.Errorf("the game client closed right away (%w)%s", err, lastLines(logPath)))
		}
	}()
	return nil
}

func command(c Config) (*exec.Cmd, error) {
	args, err := splitArgs(c.Args)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "windows" || !strings.EqualFold(filepath.Ext(c.Path), ".exe") {
		return exec.Command(c.Path, args...), nil
	}
	wine, err := exec.LookPath("wine")
	if err != nil {
		return nil, errors.New("Wine is needed to run the game client, but it is not installed")
	}
	cmd := exec.Command(wine, append([]string{c.Path}, args...)...)
	cmd.Env = os.Environ()
	setDefault := func(name, value string) {
		if _, ok := os.LookupEnv(name); !ok {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
	}
	// The client needs neither .NET nor HTML; without this a new prefix asks to
	// download both.
	setDefault("WINEDLLOVERRIDES", "mscoree,mshtml=")
	setDefault("WINEDEBUG", "-all")
	if prefix := expandHome(strings.TrimSpace(c.WinePrefix)); prefix != "" {
		if !filepath.IsAbs(prefix) {
			return nil, fmt.Errorf("the Wine prefix must be a full path: %s", prefix)
		}
		// Wine creates the prefix itself, but not the folders above it.
		if err := os.MkdirAll(filepath.Dir(prefix), 0o755); err != nil {
			return nil, err
		}
		cmd.Env = append(cmd.Env, "WINEPREFIX="+prefix)
	}
	return cmd, nil
}

// splitArgs splits launch options on spaces, keeping "quoted parts" together.
func splitArgs(s string) ([]string, error) {
	var args []string
	var cur strings.Builder
	quoted, started := false, false
	for _, r := range s {
		switch {
		case r == '"':
			quoted, started = !quoted, true
		case !quoted && (r == ' ' || r == '\t'):
			if started {
				args = append(args, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
			started = true
		}
	}
	if quoted {
		return nil, errors.New("launch options have an unclosed quote")
	}
	if started {
		args = append(args, cur.String())
	}
	return args, nil
}

func expandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, p[1:])
}

func lastLines(path string) string {
	b, err := os.ReadFile(path)
	text := strings.TrimSpace(string(b))
	if err != nil || text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	return ": " + strings.Join(lines[max(0, len(lines)-3):], "\n")
}
