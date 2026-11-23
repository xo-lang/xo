#!/bin/bash
# The offline cold start check (decision 0752 stage 2):
#   offline-check.sh APP_DIR DEVICE SERVER_BIN [PORT]
# starts the std/ui todo server (examples/ui-todo/server, built to
# SERVER_BIN) and drives the shell on a Simulator device through:
#   1. online: a todo is added and the page is cached;
#   2. the server stops answering (SIGSTOP, so it keeps its model) and the
#      app is started cold: the page comes from the cache, the earlier todo
#      is shown, a new todo is predicted and queued;
#   3. started cold again, still offline: the queued todo is still shown;
#      the server continues (SIGCONT) and takes it.
# Exits 0 only if every part passed. It signals only the server it started.
set -euo pipefail
app=${1:?usage: offline-check.sh APP_DIR DEVICE SERVER_BIN [PORT]}
dev=${2:?device name or UDID}
bin=${3:?the built examples/ui-todo server}
port=${4:-8761}
export DEVELOPER_DIR=${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}
url="http://127.0.0.1:$port/"
"$bin" "127.0.0.1:$port" >/dev/null 2>&1 &
srv=$!
trap 'kill -CONT "$srv" 2>/dev/null; kill "$srv" 2>/dev/null; xcrun simctl terminate "$dev" dev.xolang.shell >/dev/null 2>&1 || true' EXIT
nap() { perl -e "select(undef, undef, undef, $1)"; }
for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null "$url" && break; nap 0.3; done
xcrun simctl bootstatus "$dev" -b >/dev/null
xcrun simctl terminate "$dev" dev.xolang.shell >/dev/null 2>&1 || true
xcrun simctl uninstall "$dev" dev.xolang.shell >/dev/null 2>&1 || true
xcrun simctl install "$dev" "$app"
# start MODE: launch the shell cold and print its self test line (up to 60 s)
start() {
  local since line= i
  since=$(date '+%Y-%m-%d %H:%M:%S')
  xcrun simctl terminate "$dev" dev.xolang.shell >/dev/null 2>&1 || true
  SIMCTL_CHILD_XO_SHELL_SELFTEST="$1" SIMCTL_CHILD_XO_APP_URL="$url" xcrun simctl launch "$dev" dev.xolang.shell >/dev/null
  for i in $(seq 1 60); do
    line=$(xcrun simctl spawn "$dev" log show --start "$since" --style compact --predicate 'process == "XoShell" AND eventMessage CONTAINS "xo selftest"' | grep -o 'xo selftest.*' | tail -1 || true)
    [ -n "$line" ] && break
    [ -n "${2:-}" ] && [ "$i" = "$2" ] && kill -CONT "$srv"
    nap 1
  done
  echo "$line"
}
need() { case "$1" in *"$2"*) ;; *) echo "FAIL ($3): missing $2"; exit 1 ;; esac; }

one=$(start 1); echo "$one"
need "$one" '"predicted":true' online; need "$one" '"done":true' online; need "$one" '"pending":false' online
first=$(echo "$one" | sed -E 's/.*"title":"([^"]*)".*/\1/')
case "$one" in *'"snapshots":0'*) echo "FAIL (online): the page was not cached"; exit 1 ;; esac

kill -STOP "$srv"
two=$(start offline-add); echo "$two"
need "$two" '"offline":true' offline-add; need "$two" "$first" offline-add
need "$two" '"predicted":true' offline-add; need "$two" '"pending":true' offline-add
queued=$(echo "$two" | sed -E 's/.*"title":"([^"]*)".*/\1/')

# cold again, still offline; the server continues 8 s after the launch
three=$(start offline-resume 8); echo "$three"
need "$three" '"offline":true' offline-resume; need "$three" "\"kept\":[\"$queued\"]" offline-resume
need "$three" '"pendingAtStart":true' offline-resume; need "$three" '"pending":false' offline-resume
curl -s "$url" | grep -q "$queued" || { echo "FAIL: the server's page lacks $queued"; exit 1; }
echo "PASS: cached online, cold start offline from the cache, a Msg queued offline, kept across a second cold start and taken by the server"
