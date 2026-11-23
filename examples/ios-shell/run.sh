#!/bin/bash
# Installs and starts the shell on a Simulator device against a std/ui
# App's URL: run.sh APP_DIR DEVICE URL [check]. With check, the shell's
# self test drives the page (add a todo, toggle it, call each hook) and
# run.sh exits 0 only if every part passed.
set -euo pipefail
app=${1:?usage: run.sh APP_DIR DEVICE URL [check]}
dev=${2:?device name or UDID (xcrun simctl list devices available)}
url=${3:?the App URL, such as http://127.0.0.1:8080/}
export DEVELOPER_DIR=${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}
xcrun simctl bootstatus "$dev" -b >/dev/null
xcrun simctl terminate "$dev" dev.xolang.shell >/dev/null 2>&1 || true
xcrun simctl install "$dev" "$app"
if [ "${4:-}" != check ]; then
  SIMCTL_CHILD_XO_APP_URL="$url" xcrun simctl launch "$dev" dev.xolang.shell
  exit 0
fi
SIMCTL_CHILD_XO_SHELL_SELFTEST=1 SIMCTL_CHILD_XO_APP_URL="$url" xcrun simctl launch "$dev" dev.xolang.shell >/dev/null
line=
for _ in 1 2 3 4 5 6 7 8 9 10; do
  line=$(xcrun simctl spawn "$dev" log show --last 30s --style compact --predicate 'process == "XoShell" AND eventMessage CONTAINS "xo selftest"' | grep -o 'xo selftest.*' | tail -1 || true)
  [ -n "$line" ] && break
  perl -e 'select(undef, undef, undef, 1)'
done
echo "$line"
for want in '"predicted":true' '"done":true' '"clip":true' '"haptic":1' '"unknown":"xo bridge: no hook nope"' '"wasm":true' '"native":"ios"'; do
  case "$line" in *"$want"*) ;; *) echo "FAIL: missing $want"; exit 1 ;; esac
done
echo "PASS: page drawn, Msg predicted and confirmed, bridge hooks answered"
