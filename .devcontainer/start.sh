#!/usr/bin/env bash
# Runs on every Codespace start: the app (GM, port 8443) and the relay that gives the player tab (8444)
# a LAN address, since the app treats loopback as the GM. The prebuilt binary, not a watcher loop, to save
# the 2-core machine's compute: edits show after `task run:test` (README).
set -euo pipefail
cd "$(dirname "$0")/.."

# setsid detaches both from the lifecycle shell, which exits when this script does.
DATA_DIR=data/test PORT=8443 setsid nohup build/gm-session-manager-test > build/app.log 2>&1 &
setsid nohup socat TCP-LISTEN:8444,fork,reuseaddr \
  "TCP:$(hostname -I | cut -d' ' -f1):8443" > build/relay.log 2>&1 &
