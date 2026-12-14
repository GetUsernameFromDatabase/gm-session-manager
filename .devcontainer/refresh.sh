#!/usr/bin/env bash
# Runs once per Codespace, after the prebuild: a prebuild made only on configuration change lags
# behind main, so rebuild the app when the code moved. A failure keeps the prebuilt app.
cd "$(dirname "$0")/.."

# No upstream or a detached HEAD fails the pull, but GitHub may already have checked out the latest commit.
git pull --ff-only || true
[ "$(git rev-parse HEAD)" = "$(cat build/.built-commit 2>/dev/null)" ] && exit 0

# A failure must not fail postCreateCommand, or postStartCommand is skipped and nothing serves.
{ task setup && task dev:build OUT=build/gm-session-manager-test &&
  git rev-parse HEAD > build/.built-commit; } || echo "refresh failed: the prebuilt app starts" >&2
