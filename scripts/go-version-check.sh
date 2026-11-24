#!/bin/sh
# go-version-check.sh: run the repository's Go version sensitive tests with
# another Go toolchain (decision 0176, toolchain.md "Go versions").
#
#   GOTOOLCHAIN=go1.27rc1 scripts/go-version-check.sh [--download] [--keep] [-n] [step...]
#
# GOTOOLCHAIN names the Go to test (default: the go command on PATH,
# GOTOOLCHAIN=local). Nothing is downloaded unless --download is given:
# without it GOPROXY=off, so the go command uses a toolchain that is
# already in the module cache (golang.org/toolchain@v0.0.1-goX.Y.Z...)
# and fails with "toolchain not available" otherwise.
#
# Steps (default: all, in this order):
#   version  the go command's version and GOROOT
#   unit     go test -short over the repo (runs/ excluded)
#   goldens  internal/build's Go toolchain checks (the Go timers link,
#            the minimum Go, the Xo Go cache) at the toolchain's own
#            language version (XO_GO_LINE)
#
# The Go backend's steps (rt-min, gen-min and its goldens) went with it
# (decision 0746 stage 4).
#
# Builds use a Go cache, an Xo Go cache, and a binding cache under a
# temporary directory that is removed at the end (--keep keeps it), so
# a new toolchain does not grow the user's caches. -n prints the
# commands without running them.
set -u

download=0 keep=0 dry=0 steps=""
for a in "$@"; do
	case "$a" in
	--download) download=1 ;;
	--keep) keep=1 ;;
	-n) dry=1 ;;
	-h | --help)
		sed -n '2,33p' "$0"
		exit 0
		;;
	-*)
		echo "unknown flag $a" >&2
		exit 2
		;;
	*) steps="$steps $a" ;;
	esac
done
[ -n "$steps" ] || steps="version unit goldens"

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root" || exit 1
: "${GOTOOLCHAIN:=local}"
export GOTOOLCHAIN
[ "$download" = 1 ] || export GOPROXY=off
work=$(mktemp -d "${TMPDIR:-/tmp}/xo-go-version-check.XXXXXX") || exit 1
if [ "$keep" = 0 ]; then
	trap 'rm -rf "$work"' EXIT
fi
export GOCACHE="$work/go-build" XO_GOCACHE="$work/xo-gocache" XO_GOBIND_DIR="$work/gobind"
export GOWORK=off GOMAXPROCS=${GOMAXPROCS:-4}

fail=0

run() {
	echo "+ $*"
	[ "$dry" = 1 ] && return 0
	"$@" || {
		echo "FAIL: $*" >&2
		fail=1
	}
}

# lang is the toolchain's language version (1.27 for go1.27rc1).
lang() {
	go env GOVERSION | sed -n 's/^\(devel \)\{0,1\}go\([0-9]*\.[0-9]*\).*/\2/p'
}

for s in $steps; do
	echo "== $s (GOTOOLCHAIN=$GOTOOLCHAIN)"
	case "$s" in
	version)
		run go version
		run go env GOVERSION GOROOT
		;;
	unit)
		pkgs=$(go list ./... | grep -v /runs/)
		run go test -short -count=1 -p 2 -parallel 2 $pkgs
		;;
	goldens)
		l=$(lang)
		run env XO_GO_LINE="$l" go test -count=1 ./internal/build -run 'GoTimers|TestGoTooOld|TestGoCommandsUseXoCache'
		;;
	*)
		echo "unknown step $s" >&2
		fail=1
		;;
	esac
done
[ "$keep" = 1 ] && echo "caches kept in $work"
if [ "$fail" = 0 ]; then echo "PASS"; else echo "FAIL"; fi
exit $fail
