package main

import (
	"slices"
	"testing"
)

func TestRunnerContainer(t *testing.T) {
	r := RunnerConfig{Image: "img", Runtime: "sysbox-runc", CacheDir: "/data/cache", WorkDir: "/data/work", CPUs: 2, MemoryMiB: 8192}
	cfg, host := runnerContainer(r, "owner/repo", "runner-1", "jit")

	if host.Runtime != "sysbox-runc" {
		t.Errorf("runtime = %q", host.Runtime)
	}
	want := []string{"/data/cache:/cache", "/data/work/runner-1:/home/runner/_work"}
	if !slices.Equal(host.Binds, want) {
		t.Errorf("binds = %v, want %v", host.Binds, want)
	}
	if host.NanoCPUs != 2e9 || host.Memory != 8<<30 {
		t.Errorf("resources = %d cpu, %d mem", host.NanoCPUs, host.Memory)
	}
	if !slices.Contains(cfg.Env, "ACTIONS_RUNNER_INPUT_JITCONFIG=jit") {
		t.Errorf("env = %v", cfg.Env)
	}
	if got := cfg.Labels["arc-sysbox-scaleset-runner/repo"]; got != "owner/repo" {
		t.Errorf("repo label = %q, want owner/repo", got)
	}
	if got := cfg.Labels["arc-sysbox-scaleset-runner"]; got != "runner-1" {
		t.Errorf("runner label = %q, want runner-1", got)
	}
}
