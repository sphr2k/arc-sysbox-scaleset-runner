#!/bin/sh
# Root inside the Sysbox container (an unprivileged user on the host): start
# this runner's own dockerd, then run the ephemeral runner as "runner".
set -eu
chown runner:runner /home/runner/_work
dockerd >/var/log/dockerd.log 2>&1 &
i=0
until docker info >/dev/null 2>&1; do
  i=$((i + 1))
  if [ "$i" -ge 60 ]; then cat /var/log/dockerd.log >&2; exit 1; fi
  sleep 0.5
done
exec runuser -u runner -- /home/runner/run.sh
