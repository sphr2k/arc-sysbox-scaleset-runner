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

Then use `runs-on: sysbox-spike` in a workflow. The scale set is deleted when the controller exits.

## What the spike has to answer

- [x] Does a `dockerd` start inside a Sysbox runner container, and can the runner user use it? (CI: `sysbox-smoke`, amd64 and arm64)
- [ ] Time from queued job to running job.
- [ ] Do `services:` and `container:` jobs work?
- [ ] Do parallel Go and Bun installs share the cache without errors, and does the second run hit it?

Not in the spike: recovery after a controller restart, rootless `dockerd`, shared BuildKit, signed image publishing.
