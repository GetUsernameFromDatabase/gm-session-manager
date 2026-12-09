#!/usr/bin/env bash
# The dev server loop behind task run, run:player, run:test, run:test-player and run:before (the modes are their env: in
# Taskfile.yml; task --list describes them). Task runs it in its own shell (source), so it also works from
# PowerShell: no find, sort or bash-only set flags.
# Watching modes rebuild and restart when sources change, keeping the old server if the build fails; a changed
# migration pauses reloading. touch $MARKERS/restart to force a restart (and resume), $MARKERS/stop to quit.
# A second start of a mode takes over from the first; each quits with its terminal.
# Input env: BIN (the server, unique per mode so a stray one is stopped by name) and MARKERS (restart, stop
# and run.pid live there) are required; MODE (names the change-detection state); WATCH (rebuild when sources
# change); NOREBUILD (BIN is prebuilt); SERVER_ARGS; RESTART_ARGS (added to SERVER_ARGS after the first
# start); PREPARE (a task to run once the old server is stopped).
# Ctrl+C: Task keeps the first two interrupts from this in-process loop, and msys sleep exits 0 on one, so the
# server tells it: it exits 0 only on an interrupt (a crash is 1 or 2, a kill by stop_server non-zero), and then
# writes the stop marker.
# shortcut: a Ctrl+C before the first server starts (the first build) is lost; press it three times (Task's
# forced exit) until a server is up.
set +e # Task's shell starts with errexit; the loop checks its own statuses
[ -n "${BIN:-}" ] && [ -n "${MARKERS:-}" ] || { echo "run: BIN and MARKERS are required; use task run, run:player, run:test, run:test-player or run:before"; exit 1; }
[ -z "${NOREBUILD:-}" ] || [ -f "$BIN" ] || { echo "run: no $BIN; run task before first"; exit 1; }

mkdir -p build "$MARKERS"
ext=
case $BIN in *.exe) ext=.exe ;; esac
args=${SERVER_ARGS:-} restart_args=${RESTART_ARGS:-}
started=

# On Windows a pid is probed with tasklist and the server stopped by name (kill does not always end a native
# process, and a stray from a killed loop goes too). Linux: the minimum.
if [ -n "${WINDIR:-}" ]; then
	alive() { tasklist /FI "PID eq $1" /NH | grep -qw "$1"; }
	stop_server() {
		taskkill /F /IM "${BIN##*/}" >/dev/null 2>&1
		# taskkill returns before the process is gone, and a running exe cannot be replaced: wait (up to 5 s).
		# CSV, because the table format cuts image names at 25 characters.
		for _ in 1 2 3 4 5 6 7 8 9 10; do
			tasklist /FI "IMAGENAME eq ${BIN##*/}" /NH /FO CSV | grep -qi "\"${BIN##*/}\"" || break
			sleep 0.5
		done
		started=
	}
else
	# Task's shell (mvdan.cc/sh) knows kill as a builtin but does not implement it: call the external one.
	alive() { env kill -0 "$1" 2>/dev/null; }
	# KILL: on TERM the server exits 0, which reads as Ctrl+C and would end the loop.
	stop_server() { pkill -KILL -f -- "$BIN" 2>/dev/null; started=; }
fi

# One generate-and-build at a time across loops (task run and task run:player in two terminals share the
# generated files): mkdir either takes the lock or fails. A lock whose holder died, or that has had no pid for
# 10 checks (5 s, about 8 on Windows; its holder died right after mkdir), is taken over.
lockdir=build/.gen.lock locked=
pidfile=$MARKERS/run.pid
# This loop was taken over by a newer run of its mode, or its terminal closed (Windows sends no signal).
superseded() {
	! alive "$PPID" || [ "$(cat "$pidfile" 2>/dev/null)" != "$$" ]
}
# Writes this loop's pid into the lock whole (temp file, then mv), so a reader never sees half of it.
claim() {
	echo $$ >"$lockdir.$$" && mv "$lockdir.$$" "$lockdir/pid" && return
	rm -f "$lockdir.$$" # the lock was released meanwhile
	return 1
}
lock() {
	nopid=0
	# Task's Windows mkdir reports an existing dir on stderr but exits 0, so success is "no output".
	until [ -z "$(mkdir "$lockdir" 2>&1)" ]; do
		# Waiting can take a whole build of the other loop: notice a takeover meanwhile.
		superseded && exit 0
		holder=$(cat "$lockdir/pid" 2>/dev/null)
		if [ -n "$holder" ] && alive "$holder"; then
			nopid=0
		elif [ -n "$holder" ] || [ "$nopid" -ge 10 ]; then
			# Take over by replacing the pid, not the dir. Another waiter that saw the same dead holder replaces
			# it within its alive check (well under 1 s): the last pid standing after 1 s holds the lock. The
			# re-read skips a lock released and taken by a new loop during the alive check.
			nopid=0
			[ "$(cat "$lockdir/pid" 2>/dev/null)" = "$holder" ] && claim && sleep 1
			if [ "$(cat "$lockdir/pid" 2>/dev/null)" = "$$" ]; then
				locked=1
				return
			fi
		else
			nopid=$((nopid + 1))
		fi
		sleep 0.5
	done
	claim
	locked=1
}
unlock() {
	[ -n "$locked" ] && rm -rf "$lockdir"
	locked=
}

# Task keeps when each change task last ran under TASK_TEMP_DIR: one per mode, so modes do not share state.
unchanged() { TASK_TEMP_DIR=build/.task/$MODE task -s --status "$1" >/dev/null 2>&1; }

# Build first and swap only on success, so a broken build leaves the old server running.
start_server() {
	if [ -n "${WATCH:-}" ]; then
		# Before generating and building, so an edit saved meanwhile counts as the next change.
		TASK_TEMP_DIR=build/.task/$MODE task -s dev:changed dev:migrations
	fi
	if [ -z "${NOREBUILD:-}" ]; then
		new=${BIN%"$ext"}-new$ext
		lock
		task dev:build OUT="$new"
		built=$?
		unlock
		superseded && exit 0 # taken over during the build: the newer loop starts the server
		if [ "$built" != 0 ]; then
			echo "run: build failed${started:+; the old server keeps running}. Fix it (or touch $MARKERS/restart)"
			return 0
		fi
	fi
	stop_server
	if [ -z "${NOREBUILD:-}" ]; then
		mv "$new" "$BIN" || echo "run: could not replace $BIN; the old build runs. touch $MARKERS/restart to retry"
	fi
	# Exit 0 is an interrupt (see the header): quit the loop at its next tick.
	{ "$BIN" $args && touch "$MARKERS/stop"; } &
	started=1
	args="$args $restart_args" restart_args=
}

rm -f "$MARKERS/restart" "$MARKERS/stop"
# One loop at a time: a newer run takes over (an older one waits for every marker).
old=$(cat "$pidfile" 2>/dev/null)
echo $$ >"$pidfile"
for _ in 1 2 3 4 5; do
	[ -n "$old" ] && alive "$old" || break
	sleep 1
done
stop_server
# After the old server is stopped: on Windows it holds its files open.
[ -z "${PREPARE:-}" ] || task -s "$PREPARE" || exit 1
trap 'unlock; stop_server' EXIT

start=1 paused=
while :; do
	superseded && exit 0
	if [ -e "$MARKERS/stop" ]; then
		rm -f "$MARKERS/stop"
		exit 0
	fi
	if [ -e "$MARKERS/restart" ]; then
		rm -f "$MARKERS/restart"
		start=1 paused=
	fi
	if [ -n "${WATCH:-}" ] && [ -z "$paused" ] && [ -z "$start" ] && ! unchanged dev:changed; then
		# A migration from half-finished work would change the real DB: wait for the user.
		if ! unchanged dev:migrations; then
			paused=1
			echo "run: migrations changed; not restarting. touch $MARKERS/restart when ready"
		else
			start=1
		fi
	fi
	if [ -n "$start" ]; then
		start=
		start_server
	fi
	sleep 2
done
