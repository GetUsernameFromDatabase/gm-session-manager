#!/usr/bin/env bash
# Runs on every Codespace start: the app (GM, port 8443) and the relay that gives the player tab (8444)
# a LAN address, since the app treats loopback as the GM. The prebuilt binary, not a watcher loop, to save
# the 2-core machine's compute: edits show after `task run:test` (README).
set -euo pipefail
cd "$(dirname "$0")/.."

# The app refuses to start without an admin login; it is only reachable from this Codespace.
# Made here, not in setup.sh, so Codespaces from one prebuild never share a password.
if [ ! -f .env ]; then
  printf 'ADMIN_USERNAME=gm\nADMIN_PASSWORD=%s\n' "$(openssl rand -hex 16)" > .env
fi

# setsid detaches both from the lifecycle shell, which exits when this script does.
DATA_DIR=data/test PORT=8443 setsid nohup build/gm-session-manager-test > build/app.log 2>&1 &
setsid nohup socat TCP-LISTEN:8444,fork,reuseaddr \
  "TCP:$(hostname -I | cut -d' ' -f1):8443" > build/relay.log 2>&1 &

# Exiting at once killed both before setsid ran (an empty app.log, no relay.log): wait until they
# listen, which also puts a failed start in the creation log.
for port in 8443 8444; do
  timeout 30 bash -c "until ss -ltn | grep -q ':$port '; do sleep 0.5; done" || {
    echo "nothing listens on $port: see build/app.log and build/relay.log" >&2
    exit 1
  }
done
