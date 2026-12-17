# Runner image for Sysbox system containers: the Actions runner plus its own
# dockerd. Build it on the runner host: docker build -t arc-sysbox-runner runner/
FROM docker.io/library/ubuntu:24.04@sha256:b70dd3c4c01054b2d52f59986b17a9b070612a0a8eee1bc8a8dde885bd120e18

ARG TARGETARCH
ARG RUNNER_VERSION=2.339.1

RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl git docker.io docker-buildx iptables jq unzip xz-utils zstd \
 && rm -rf /var/lib/apt/lists/* \
 && useradd -m -u 1001 -G docker runner

WORKDIR /home/runner
RUN case "$TARGETARCH" in \
      arm64) arch=arm64 sum=e281e58381a03c67a5f4387b0323ac57c879e24872a46e14570b1ef0690f49d0 ;; \
      amd64) arch=x64 sum=54f810059f43463d2caf9d57fec2fc04fab8f57fd207c6d77be57ff7f07ba11f ;; \
      *) echo "unsupported arch $TARGETARCH" >&2; exit 1 ;; \
    esac \
 && curl -fsSL -o runner.tgz "https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/actions-runner-linux-${arch}-${RUNNER_VERSION}.tar.gz" \
 && echo "$sum  runner.tgz" | sha256sum -c - \
 && tar xzf runner.tgz && rm runner.tgz \
 && ./bin/installdependencies.sh && rm -rf /var/lib/apt/lists/* \
 && chown -R runner:runner /home/runner

# Shared host caches (mounted at /cache); workflows need no actions/cache.
ENV GOMODCACHE=/cache/go-mod \
    GOCACHE=/cache/go-build \
    GOFLAGS=-modcacherw \
    BUN_INSTALL_CACHE_DIR=/cache/bun \
    npm_config_store_dir=/cache/pnpm

COPY entrypoint.sh /usr/local/bin/entrypoint.sh
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
