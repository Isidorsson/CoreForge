//go:build !windows

package process

import (
	"context"
	"os"
	"os/exec"
	"sync"
	"time"
)

const engineUnavailable = "neither podman nor docker is available"

// engineEnv lets the user pick the container engine: "podman" or "docker".
const engineEnv = "COREFORGE_CONTAINER_ENGINE"

// containerEngine returns the CLI that runs the database. Docker is used when this
// user can reach its daemon; an installed Docker often cannot be used without
// being in the docker group, and then rootless podman is the one that works.
var containerEngine = sync.OnceValue(func() string {
	if e := os.Getenv(engineEnv); e != "" {
		return e
	}
	if _, err := exec.LookPath("podman"); err != nil {
		return "docker"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if exec.CommandContext(ctx, "docker", "version", "--format", "{{.Server.Version}}").Run() == nil {
		return "docker"
	}
	return "podman"
})

// prepareCompose starts podman's API socket, which compose talks to. Best effort:
// without it compose reports its own error.
func prepareCompose(ctx context.Context) {
	if containerEngine() == "podman" {
		_ = exec.CommandContext(ctx, "systemctl", "--user", "start", "podman.socket").Run()
	}
}
