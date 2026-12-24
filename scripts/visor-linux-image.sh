#!/bin/sh
# visor-linux-image.sh: the guest side recipe of Visor's xo-linux-build
# image (scripts/visor-linux.sh, XO_VISOR_IMAGE=xo-linux-build): Visor's
# debian base moved to trixie, with the compilers of docker-linux.sh's
# image (clang 19) and what the release builds install in it (cmake,
# ninja, MinGW-w64's g++, glibc's amd64 headers), so a run needs no
# network. The race runtimes it builds are byte for byte docker-linux.sh's
# (2026-12-23: linux-arm64 and windows-amd64 of v0.66.0).
set -e
export DEBIAN_FRONTEND=noninteractive
sed -i 's/bookworm/trixie/g' /etc/apt/sources.list $(ls /etc/apt/sources.list.d/* 2>/dev/null)
apt-get update -qq
apt-get full-upgrade -y -qq --no-install-recommends
apt-get install -y -qq --no-install-recommends clang lld llvm libclang-rt-dev make file binutils ca-certificates procps yara time valgrind \
  cmake ninja-build python3 xz-utils curl g++-mingw-w64-x86-64 libc6-dev libc6-dev-amd64-cross
apt-get clean
rm -rf /var/lib/apt/lists/*
cat /etc/debian_version; clang --version | head -1; x86_64-w64-mingw32-g++ --version | head -1; df -h / | tail -1
