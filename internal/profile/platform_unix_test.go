//go:build !windows

package profile

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func resolve(t *testing.T, core CoreType, root string) ResolvedProfile {
	t.Helper()
	p, _ := Builtin(core)
	r, err := p.Resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	r.ApplyDockerOverrides("", "")
	return r
}

// An install shared with Windows: .exe and .conf files in the root, Linux binaries
// in bin/, and Windows paths in the .conf.
func TestSharedInstall(t *testing.T) {
	drive := t.TempDir()
	root := filepath.Join(drive, "wow", "TrinityCore")
	source := filepath.Join(drive, "wow", "Source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "worldserver.exe"), "")
	write(t, filepath.Join(root, "bin/worldserver"), "")
	write(t, filepath.Join(root, "bin/authserver"), "")
	write(t, filepath.Join(root, "docker/mysql"), "")
	write(t, filepath.Join(root, "docker/docker-compose.yml"), "services:\n  mariadb:\n    container_name: tc-mariadb\n")
	write(t, filepath.Join(root, "docker/docker-compose.linux.yml"), "services:\n  mariadb:\n    container_name: wow-database\n")
	write(t, filepath.Join(root, "worldserver.conf"),
		"SourceDirectory  = \"F:/wow/Source\"\r\nMySQLExecutable = \"F:\\\\wow\\\\mysql.cmd\"\r\n")

	r := resolve(t, TrinityCore, root)

	if got, want := r.WorldServerPath(), filepath.Join(root, "bin/worldserver"); got != want {
		t.Errorf("world server = %q, want %q", got, want)
	}
	if got, want := r.WorldConfigPath(), filepath.Join(root, "worldserver.conf"); got != want {
		t.Errorf("world config = %q, want %q", got, want)
	}
	wantEnv := []string{"TC_SOURCE_DIRECTORY=" + source, "TC_MY_SQLEXECUTABLE=" + filepath.Join(root, "docker/mysql")}
	if !slices.Equal(r.ServerEnv(), wantEnv) {
		t.Errorf("server env = %q, want %q", r.ServerEnv(), wantEnv)
	}
	if want := []string{"TC_SQL_DIR=" + source + "/sql"}; !slices.Equal(r.ComposeEnv(), want) {
		t.Errorf("compose env = %q, want %q", r.ComposeEnv(), want)
	}
	if len(r.ComposeFiles()) != 2 || r.DockerContainer != "wow-database" {
		t.Errorf("compose files = %q, container = %q", r.ComposeFiles(), r.DockerContainer)
	}
	r.ApplyDockerOverrides("", "mine")
	if r.DockerContainer != "mine" {
		t.Errorf("container override ignored: %q", r.DockerContainer)
	}
}

func TestStandardLinuxLayout(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "bin/worldserver"), "")
	write(t, filepath.Join(root, "etc/worldserver.conf"), "SourceDirectory = \"/src\"\n")

	r := resolve(t, AzerothCore, root)

	if got := r.AuthConfigPath(); got != filepath.Join(root, "etc/authserver.conf") {
		t.Errorf("auth config = %q", got)
	}
	if got := r.ModuleConfigPath(); got != filepath.Join(root, "etc/modules") {
		t.Errorf("module config = %q", got)
	}
	if len(r.ServerEnv()) != 0 {
		t.Errorf("a Linux path must not be overridden: %q", r.ServerEnv())
	}
}

func TestUserEnvironmentWins(t *testing.T) {
	drive := t.TempDir()
	root := filepath.Join(drive, "tc")
	write(t, filepath.Join(drive, "src/x"), "")
	write(t, filepath.Join(root, "worldserver.conf"), "SourceDirectory = \"F:/src\"\n")
	t.Setenv("TC_SOURCE_DIRECTORY", "/elsewhere")
	if env := resolve(t, TrinityCore, root).ServerEnv(); len(env) != 0 {
		t.Errorf("env = %q", env)
	}
}

func TestWithinIsCaseSensitive(t *testing.T) {
	r := ResolvedProfile{Root: "/srv/TC"}
	if r.Within("/srv/tc/x") || !r.Within("/srv/TC/x") || r.Within("/srv/TCother") {
		t.Error("Within must respect case and folder boundaries")
	}
}
