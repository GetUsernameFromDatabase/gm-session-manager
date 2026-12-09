#!/usr/bin/env bash
# task fmt [-- --all]: golangci-lint fmt on Go files changed against HEAD (--all: every Go file). golines
# is slow: the whole tree takes ~35s, the changed files about a second (measured 2026-12-09).
# Task runs it in its own shell (source), so it also works from PowerShell.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
source ./scripts/gofiles.sh "$@"
[ -z "$gofiles" ] || golangci-lint fmt $gofiles
