#!/bin/sh
# docker-linux.sh: run a command in a Linux container (Debian with clang,
# lld, make, and compiler-rt's sanitizer runtimes where the release has
# libclang-rt-dev: trixie, clang 19, by default; and yara; $XO_DOCKER_BASE picks
# another image, such as debian:bookworm-slim for clang 14) on this Mac's
# Docker, natively for linux/arm64 and
# emulated for linux/amd64 (knowledgebase/infrastructure/toolchain.md
# "Linux in Docker on the Mac").
#
#   scripts/docker-linux.sh ARCH WORK [--] COMMAND...
#
# ARCH is arm64 or amd64. WORK is a host directory mounted at /work (the
# command's working directory); the checkout is mounted read only at
# /xo. The image xo-linux-test:ARCH-BASE is built once from the Dockerfile
# below (docker build caches it). The container is started with --rm, so
# it is removed when the command ends; nothing else is started or
# stopped. The command runs under sh -c as the host's uid and gid
# (XO_DOCKER_ROOT=1: as root); its exit status is the script's.
#
# An arm64 run as root that reads nothing of /xo, or finds it in WORK/xo,
# runs in a Visor sandbox instead (scripts/visor-linux.sh, image
# xo-linux-build: the same compilers) where Visor is installed: the
# release builds (race-runtime.sh, sqlite-prebuilt.sh) need no Docker
# (owner, 2026-12-23). XO_LINUX_BACKEND=docker keeps Docker.
set -eu
if [ $# -lt 3 ]; then
  echo "usage: scripts/docker-linux.sh arm64|amd64 WORKDIR [--] COMMAND..." >&2
  exit 2
fi
arch=$1
work=$2
shift 2
if [ "${1:-}" = "--" ]; then
  shift
fi
case $arch in
arm64 | amd64) ;;
*)
  echo "docker-linux.sh: ARCH must be arm64 or amd64, not $arch" >&2
  exit 2
  ;;
esac
repo=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$work"
work=$(cd "$work" && pwd)
if [ "$arch" = arm64 ] && [ "${XO_DOCKER_ROOT:-}" = 1 ] && [ "${XO_LINUX_BACKEND:-}" != docker ] && [ -z "${XO_DOCKER_BASE:-}" ] &&
  [ -x "$repo/scripts/visor-linux.sh" ] && { [ -x "${VISOR_BIN:-$HOME/xo-lead/visor/bin/visor}" ] || command -v visor >/dev/null 2>&1; }; then
  case "$*" in
  */xo/*) [ -d "$work/xo" ] && visor=1 || visor=0 ;;
  *) visor=1 ;;
  esac
  if [ "$visor" = 1 ]; then
    export XO_VISOR_IMAGE="${XO_VISOR_IMAGE:-xo-linux-build}" XO_VISOR_RAM_MB="${XO_VISOR_RAM_MB:-8192}" XO_VISOR_CPUS="${XO_VISOR_CPUS:-8}"
    exec "$repo/scripts/visor-linux.sh" "$work" -- "$*"
  fi
fi
base=${XO_DOCKER_BASE:-debian:trixie-slim}
# the -3: the Dockerfile below changed (-2: compiler-rt's sanitizer
# runtimes; -3: yara, for internal/arm64 TestXProtectRules; -4: GNU time,
# for xo bench)
image=xo-linux-test:$arch-$(echo "$base" | tr ':/' '--')-4
if ! docker image inspect "$image" >/dev/null 2>&1; then
  docker build --platform "linux/$arch" --build-arg BASE="$base" -t "$image" - >&2 <<'DOCKERFILE'
ARG BASE=debian:trixie-slim
FROM $BASE
RUN apt-get update && apt-get install -y --no-install-recommends \
    clang lld llvm make file binutils ca-certificates procps yara time \
  && (apt-get install -y --no-install-recommends libclang-rt-dev || true) \
  && rm -rf /var/lib/apt/lists/*
DOCKERFILE
fi
# as the host's user, not root (root writes a read only file, which
# fs_ops_edges checks is refused); XO_DOCKER_ROOT=1 for root (apt-get)
user="--user=$(id -u):$(id -g)"
if [ "${XO_DOCKER_ROOT:-}" = 1 ]; then
  user="--user=0:0"
fi
# XO_DOCKER_RW=1 mounts the checkout read write: the Go tests run golden
# programs in their directories, and some write files there
ro=":ro"
if [ "${XO_DOCKER_RW:-}" = 1 ]; then
  ro=""
fi
# the docker lane (decision 0451 stage 5): one container run at a time
# on this Mac, in heavyd's queue (heavy.sh --status); with no daemon
# (exit 75), or XO_DOCKER_NO_LANE=1, it runs at once as before
hd=${XO_LEAD_DIR:-$HOME/xo-lead}/agents/heavyd
# XO_DOCKER_NAME names the container, so a caller that stops this run
# (hourly.sh's step_limit, task #514) removes that container and no other
name=()
[ -n "${XO_DOCKER_NAME:-}" ] && name=(--name "$XO_DOCKER_NAME")
run=(docker run --rm ${name[@]+"${name[@]}"} --platform "linux/$arch" "$user" -v "$repo:/xo$ro" -v "$work:/work" -w /work \
  -e HOME=/work/home "$image" sh -c "mkdir -p /work/home && $*")
if [ -x "$hd" ] && [ -z "${HEAVY_LANE:-}" ] && [ -z "${XO_DOCKER_NO_LANE:-}" ]; then
  rc=0; "$hd" lease "-name=docker $arch" docker -- "${run[@]}" || rc=$?
  [ "$rc" = 75 ] || [ "$rc" = 76 ] || exit "$rc"
fi
exec "${run[@]}"
