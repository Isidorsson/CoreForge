package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolvedProfile is a Profile bound to a concrete install directory. It is the
// type the managers consume; all path helpers return absolute paths inside Root.
type ResolvedProfile struct {
	Profile
	Root string `json:"root"`

	// dockerComposeAbs, when set, overrides the profile's relative compose path
	// (used when an install's DB lives outside its own tree, e.g. AC sharing TC's).
	dockerComposeAbs string

	// serverEnv holds extra KEY=value variables the servers need on this platform.
	serverEnv []string
}

// Resolve binds a profile template to an install root, validating it exists.
func (p Profile) Resolve(root string) (ResolvedProfile, error) {
	if strings.TrimSpace(root) == "" {
		return ResolvedProfile{}, fmt.Errorf("install directory is not set")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return ResolvedProfile{}, err
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil {
		return ResolvedProfile{}, fmt.Errorf("install directory %q is not accessible: %w", abs, err)
	}
	if !info.IsDir() {
		return ResolvedProfile{}, fmt.Errorf("install path %q is not a directory", abs)
	}
	r := ResolvedProfile{Profile: p, Root: canonicalRoot(abs)}
	r.adaptToPlatform()
	return r, nil
}

// ApplyDockerOverrides folds per-install Settings overrides into the resolved profile.
func (r *ResolvedProfile) ApplyDockerOverrides(composeAbs, container string) {
	if strings.TrimSpace(composeAbs) != "" {
		r.dockerComposeAbs = filepath.Clean(composeAbs)
	}
	if strings.TrimSpace(container) != "" {
		r.DockerContainer = container
	} else if _, name := composeOverlay(r.DockerComposePath()); name != "" {
		r.DockerContainer = name
	}
}

func (r ResolvedProfile) join(rel string) string {
	return filepath.Join(r.Root, filepath.FromSlash(rel))
}

func (r ResolvedProfile) AuthServerPath() string  { return r.join(r.AuthServerExe) }
func (r ResolvedProfile) WorldServerPath() string { return r.join(r.WorldServerExe) }
func (r ResolvedProfile) AuthConfigPath() string  { return r.join(r.AuthConfigRel) }
func (r ResolvedProfile) WorldConfigPath() string { return r.join(r.WorldConfigRel) }
func (r ResolvedProfile) ConfigDirPath() string   { return r.join(r.ConfigDirRel) }
func (r ResolvedProfile) CrashesPath() string     { return r.join(r.CrashesDir) }
func (r ResolvedProfile) LuaScriptsPath() string  { return r.join(r.LuaScriptsDir) }

// ModuleConfigPath returns the absolute module-config dir, or "" if the core has none.
func (r ResolvedProfile) ModuleConfigPath() string {
	if r.ModuleConfigDir == "" {
		return ""
	}
	return r.join(r.ModuleConfigDir)
}

// LogPath returns the absolute path for a log kind, and whether the core defines it.
func (r ResolvedProfile) LogPath(k LogKind) (string, bool) {
	lf, ok := r.Logs[k]
	if !ok {
		return "", false
	}
	return r.join(lf.RelPath), true
}

// DockerComposePath returns the absolute compose-file path, or "" if not configured.
func (r ResolvedProfile) DockerComposePath() string {
	if r.dockerComposeAbs != "" {
		return r.dockerComposeAbs
	}
	if r.DockerComposeRel == "" {
		return ""
	}
	return r.join(r.DockerComposeRel)
}

// ComposeFiles returns the compose file plus the platform overlay beside it, in
// the order compose must merge them.
func (r ResolvedProfile) ComposeFiles() []string {
	base := r.DockerComposePath()
	if base == "" {
		return nil
	}
	if overlay, _ := composeOverlay(base); overlay != "" {
		return []string{base, overlay}
	}
	return []string{base}
}

// ServerEnv returns extra KEY=value variables to start the servers with.
func (r ResolvedProfile) ServerEnv() []string { return r.serverEnv }

// ComposeEnv returns extra variables for compose. TC_SQL_DIR is where an overlay
// mounts the core's SQL files, so the updater can read them inside the container.
func (r ResolvedProfile) ComposeEnv() []string {
	for _, kv := range r.serverEnv {
		if name, dir, _ := strings.Cut(kv, "="); strings.HasSuffix(name, "_SOURCE_DIRECTORY") {
			return []string{"TC_SQL_DIR=" + filepath.Join(dir, "sql")}
		}
	}
	return nil
}

// Within reports whether abs lies inside the install root (case-insensitive on Windows).
func (r ResolvedProfile) Within(abs string) bool {
	root := filepath.Clean(r.Root)
	target := filepath.Clean(abs)
	if SamePath(target, root) {
		return true
	}
	return strings.HasPrefix(foldPath(target), foldPath(root)+string(os.PathSeparator))
}

// IsConfigured reports whether the profile is bound to a real install root.
func (r ResolvedProfile) IsConfigured() bool { return r.Root != "" }
