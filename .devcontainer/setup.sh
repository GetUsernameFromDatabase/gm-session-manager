#!/usr/bin/env bash
# Runs once when the Codespace is created: the demo (assets, a first build, the sample campaign) first,
# then the developer tools, so a failed tool download never leaves the demo without an app.
set -euo pipefail

# socat relays the player port; procps gives run.sh its pkill.
sudo apt-get update
sudo apt-get install -y socat procps

go install github.com/go-task/task/v3/cmd/task@latest
task setup

# The app refuses to start without an admin login; it is only reachable from this Codespace.
if [ ! -f .env ]; then
  printf 'ADMIN_USERNAME=gm\nADMIN_PASSWORD=%s\n' "$(openssl rand -hex 16)" > .env
fi

# One build now, so the first start is quick (a cold build takes minutes). run:test's binary name, so
# `task run:test` stops this server and takes over the GM tab.
go build -tags=nomsgpack -o build/gm-session-manager-test ./cmd/gm-session-manager

# A network hiccup must not break creating the Codespace.
task seed -- --data data/test || echo "seed failed: the app starts empty"

# Developer tools: code generation (sqlc), the lint behind the pre-commit hook, Tailwind (no node).
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b "$(go env GOPATH)/bin"
sudo curl -sSfL -o /usr/local/bin/tailwindcss \
  https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-linux-x64
sudo chmod +x /usr/local/bin/tailwindcss
