package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Locate turns the folder a user picked into this core's install folder. Besides
// the install itself it accepts a folder inside it (such as bin) or the folder that
// holds it, which may contain other cores too. A folder with no recognizable
// install is returned unchanged, so one that is still being set up can be chosen.
func (p Profile) Locate(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" || p.hasInstall(dir) {
		return dir, nil
	}
	if parent := filepath.Dir(filepath.Clean(dir)); p.hasInstall(parent) && isServerSubdir(dir) {
		return parent, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("cannot open install directory: %w", err)
	}
	var found []string
	for _, e := range entries {
		// Joined paths are checked with Stat, so linked folders count as well.
		if sub := filepath.Join(dir, e.Name()); p.hasInstall(sub) {
			found = append(found, sub)
		}
	}
	switch len(found) {
	case 0:
		return dir, nil
	case 1:
		return found[0], nil
	default:
		return "", fmt.Errorf("several %s installs found, choose one: %s", p.DisplayName, strings.Join(found, ", "))
	}
}

// hasInstall recognizes an install by its worldserver.conf, whose location differs
// per core. The servers are not required: they may not be built for this system yet.
func (p Profile) hasInstall(dir string) bool {
	r, err := p.Resolve(dir)
	if err != nil {
		return false
	}
	info, err := os.Stat(r.WorldConfigPath())
	return err == nil && info.Mode().IsRegular()
}

func isServerSubdir(dir string) bool {
	switch strings.ToLower(filepath.Base(filepath.Clean(dir))) {
	case "bin", "etc", "configs":
		return true
	}
	return false
}
