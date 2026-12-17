package main

import (
	"path/filepath"

	"github.com/moby/moby/api/types/container"
)

// RunnerConfig describes the container each runner gets.
type RunnerConfig struct {
	Image     string
	Runtime   string
	CacheDir  string
	WorkDir   string
	CPUs      float64
	MemoryMiB int64
}

// runnerContainer builds the Docker config for one ephemeral runner of repo
// ("owner/name"): a Sysbox system container with the shared cache at /cache
// and its own workspace.
func runnerContainer(r RunnerConfig, repo, name, jitConfig string) (*container.Config, *container.HostConfig) {
	return &container.Config{
		Image: r.Image,
		Env:   []string{"ACTIONS_RUNNER_INPUT_JITCONFIG=" + jitConfig},
		Labels: map[string]string{
			"arc-sysbox-scaleset-runner":      name,
			"arc-sysbox-scaleset-runner/repo": repo,
		},
	}, &container.HostConfig{
		Runtime: r.Runtime,
		Binds: []string{
			r.CacheDir + ":/cache",
			filepath.Join(r.WorkDir, name) + ":/home/runner/_work",
		},
		Resources: container.Resources{
			NanoCPUs: int64(r.CPUs * 1e9),
			Memory:   r.MemoryMiB << 20,
		},
	}
}
