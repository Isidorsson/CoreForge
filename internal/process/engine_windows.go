//go:build windows

package process

import "context"

const engineUnavailable = "docker is not available — is Docker Desktop running?"

func containerEngine() string { return "docker" }

func prepareCompose(context.Context) {}
