//go:build !windows

package profile

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// composeOverlayName is the optional compose file next to docker-compose.yml that
// adjusts it for Linux (rootless podman, other container name, SQL mount).
const composeOverlayName = "docker-compose.linux.yml"

// adaptToPlatform turns the Windows-shaped profile into the layout found on disk.
// A Linux build installs to bin/ and etc/, but an install shared with Windows
// usually keeps its .conf files where Windows has them, so each is looked up.
func (r *ResolvedProfile) adaptToPlatform() {
	r.AuthServerExe = r.firstFile(unixExeCandidates(r.AuthServerExe))
	r.WorldServerExe = r.firstFile(unixExeCandidates(r.WorldServerExe))

	if !r.isFile(r.WorldConfigRel) && r.isFile("etc/worldserver.conf") {
		r.ConfigDirRel = "etc"
		r.WorldConfigRel = "etc/worldserver.conf"
		r.AuthConfigRel = "etc/authserver.conf"
		if r.ModuleConfigDir != "" {
			r.ModuleConfigDir = "etc/modules"
		}
	}
	r.serverEnv = r.deriveServerEnv()
}

func unixExeCandidates(exe string) []string {
	name := strings.TrimSuffix(exe, ".exe")
	return []string{path.Join("bin", name), name}
}

// firstFile returns the first candidate that exists, else the first one, so a
// missing server is reported by the path it is expected at.
func (r ResolvedProfile) firstFile(rels []string) string {
	for _, rel := range rels {
		if r.isFile(rel) {
			return rel
		}
	}
	return rels[0]
}

func (r ResolvedProfile) isFile(rel string) bool { return isRegular(r.join(rel)) }

func isRegular(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular()
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

var (
	confPathLine  = regexp.MustCompile(`(?m)^[ \t]*(SourceDirectory|MySQLExecutable)[ \t]*=[ \t]*"([^"\r\n]*)"`)
	windowsPath   = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	containerName = regexp.MustCompile(`(?m)^[ \t]+container_name:[ \t]*["']?([A-Za-z0-9][A-Za-z0-9_.-]*)`)
)

// deriveServerEnv replaces Windows paths in worldserver.conf that the updater
// needs. The cores let environment variables override any .conf value, so the
// file itself stays valid for Windows. Variables the user set are left alone.
func (r ResolvedProfile) deriveServerEnv() []string {
	prefix := map[CoreType]string{TrinityCore: "TC_", AzerothCore: "AC_"}[r.Type]
	body, err := os.ReadFile(r.WorldConfigPath())
	if prefix == "" || err != nil {
		return nil
	}
	conf := map[string]string{}
	for _, m := range confPathLine.FindAllStringSubmatch(string(body), -1) {
		conf[m[1]] = m[2]
	}

	var env []string
	set := func(name, value string) {
		if _, taken := os.LookupEnv(name); !taken && value != "" {
			env = append(env, name+"="+value)
		}
	}
	if windowsPath.MatchString(conf["SourceDirectory"]) {
		set(prefix+"SOURCE_DIRECTORY", r.mapWindowsDir(conf["SourceDirectory"]))
	}
	if windowsPath.MatchString(conf["MySQLExecutable"]) {
		if wrapper := r.join("docker/mysql"); isRegular(wrapper) {
			set(prefix+"MY_SQLEXECUTABLE", wrapper)
		}
	}
	return env
}

// mapWindowsDir finds the local folder for a Windows path on the same drive as the
// install. The drive's mount point is one of the install's parent folders, so
// F:/wow/Source is looked up as <parent>/wow/Source for each of them.
func (r ResolvedProfile) mapWindowsDir(win string) string {
	rel := filepath.FromSlash(strings.ReplaceAll(win[3:], `\`, "/"))
	if strings.Trim(rel, "/") == "" {
		return ""
	}
	for dir := r.Root; ; dir = filepath.Dir(dir) {
		if p := filepath.Join(dir, rel); isDir(p) {
			return p
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}

// composeOverlay returns the Linux overlay beside the compose file and the
// container name it sets, or empty strings.
func composeOverlay(compose string) (file, container string) {
	if compose == "" {
		return "", ""
	}
	file = filepath.Join(filepath.Dir(compose), composeOverlayName)
	body, err := os.ReadFile(file)
	if err != nil || file == filepath.Clean(compose) {
		return "", ""
	}
	if m := containerName.FindSubmatch(body); m != nil {
		container = string(m[1])
	}
	return file, container
}

// canonicalRoot resolves symlinks: the kernel reports a process's real executable
// path, which must match when looking for running servers.
func canonicalRoot(abs string) string {
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

// SamePath compares cleaned paths; names are case-sensitive here.
func SamePath(a, b string) bool { return a == b }

func foldPath(p string) string { return p }
