#!/usr/bin/env bash
# Sourced by fmt.sh and lint.sh: sets gofiles to the Go files changed against HEAD plus untracked ones
# (--all: every Go file), skipping what .golangci.yml skips. A deleted, uncommitted file is left out.
X=(':!*_templ.go' ':!internal/db/sqlc' ':!internal/web/components' ':!internal/web/utils')
if [ "${1:-}" = --all ]; then
	gofiles=$(git ls-files -co --exclude-standard -- '*.go' "${X[@]}")
else
	gofiles=$(git diff --name-only --diff-filter=d HEAD -- '*.go' "${X[@]}"; git ls-files -o --exclude-standard -- '*.go' "${X[@]}")
fi
gofiles=$(for f in $gofiles; do [ -f "$f" ] && echo "$f"; done)
