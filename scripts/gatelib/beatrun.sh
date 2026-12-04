#!/bin/bash
# beatrun.sh SECS CMD...: runs CMD, printing "beatrun: heartbeat: CMD
# still running, N s" on stdout every SECS seconds while it runs, and
# exits with its status. For a job quiet by design: xw's hang check reads
# a fresh line naming a heartbeat in the job's log as alive (#147, lead
# 2026-11-16, alert #4808: the corpus check, mostly `go run` compiling,
# printed nothing for 16 minutes). It stops only the child it started.
set -u
every=${1:?usage: beatrun.sh SECS CMD...}; shift
"$@" &
p=$!
trap 'kill -TERM "$p" 2>/dev/null; wait "$p"; exit 143' TERM INT HUP
t0=$(date +%s) n=0
while kill -0 "$p" 2>/dev/null; do
	sleep 1
	n=$((n + 1))
	if [ "$n" -ge "$every" ] && kill -0 "$p" 2>/dev/null; then
		n=0
		echo "beatrun: heartbeat: $1 still running, $(($(date +%s) - t0)) s"
	fi
done
wait "$p"
