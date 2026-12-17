# arc-sysbox-scaleset-runner

**Spike.** Ephemeral GitHub Actions runners as [Sysbox](https://github.com/nestybox/sysbox) system containers on one host, driven by [`actions/scaleset`](https://github.com/actions/scaleset): ARC without Kubernetes. Context: [ADR 001](https://github.com/sphr2k/homelab-incus/blob/main/docs/adr/001-oci-runner-host.md), epic sphr2k/homelab-incus#523.

The controller is the SDK's [`examples/dockerscaleset`](https://github.com/actions/scaleset/tree/v0.5.0/examples/dockerscaleset) (MIT) with these changes:

- Runner containers use `--runtime=sysbox-runc` and get their own `dockerd` (no host Docker socket).
- `--cache-dir` (shared by all runners) is mounted at `/cache`. The runner image points Go, Bun and pnpm there via env vars, so workflows need no `actions/cache`.
- `--work-dir/<runner>` is the job workspace and is removed after the job.
- CPU and memory limit per runner (`--cpus`, `--memory-mib`).

## Try it on a Linux host with Docker and Sysbox

```sh
docker build -t arc-sysbox-runner runner/
mise run build
sudo ./bin/arc-sysbox-scaleset-runner \
  --url https://github.com/<owner>/<repo> --name sysbox-spike \
  --app-client-id <id> --app-installation-id <id> --app-private-key "$(cat key.pem)" \
  --runner-image arc-sysbox-runner --max-runners 2
```

Then use `runs-on: sysbox-spike` in a workflow. The controller reuses an existing scale set of the same name and leaves it in place on exit, so jobs queued during a restart are not lost.

`--url` is repeatable (or comma-separated): one scale set per repository, all with the same `--name`. `--max-runners` is a global limit across all repositories.

## What the spike found

Measured by `sysbox-smoke` on GitHub-hosted runners (Sysbox 0.7.2, Ubuntu 24.04), run 50025953492:

| Question | amd64 | arm64 |
| --- | --- | --- |
| `dockerd` inside a Sysbox runner, usable by the runner user | yes | yes |
| Container start + `dockerd` ready + 2 nested `docker run` | 3.3 s | 3.6 s |
| Service container with a published port (`services:`-style) | yes | yes |
| Two parallel cold runs (`go build` + `bun install`) on one shared cache | 13.0 s, no errors | 10.2 s, no errors |
| One warm run afterwards on the same cache | 1.2 s | 0.9 s |

Through a real scale set (`e2e.yml`, GitHub App from Doppler, controller on a GitHub-hosted arm64 runner with Sysbox), run 50049847218:

| Round | Queue → start | Job | `go build` | `bun install` | Cache |
| --- | --- | --- | --- | --- | --- |
| cold | 6 s | 28 s | 8.4 s | 0.2 s | 85 MB |
| warm | 4 s | 18 s | 0.5 s | 0.0 s | 86 MB |

Scale-set registration, JIT runners, job assignment and a `services:` container all work.

Not in the spike: recovery after a controller restart, rootless `dockerd`, shared BuildKit, signed image publishing.
