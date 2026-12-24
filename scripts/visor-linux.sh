#!/bin/sh
# visor-linux.sh: run a command in an ephemeral airgapped linux/arm64 Visor
# sandbox (Debian with clang, lld, llvm, binutils, make, file, procps) on this
# Mac, replacing Docker Desktop for Linux checks.
#
#   scripts/visor-linux.sh WORKDIR [--] COMMAND...
#
# WORKDIR is a host directory mounted at /workspace and bound to /work, the
# command's working directory (a symlink would put /workspace in the paths
# cmake and clang record). The Visor saved image `xo-linux-test` is built
# once from Visor's cached `debian` base image on first use and APFS-CoW-cloned
# per run, then discarded when the command exits. XO_VISOR_IMAGE=xo-linux-build
# is the release builds' image (scripts/visor-linux-image.sh, built once too).
# A WORKDIR/xo directory is also the guest's /xo, where docker-linux.sh mounts
# the checkout.
set -eu
if [ $# -lt 2 ]; then
  echo "usage: scripts/visor-linux.sh WORKDIR [--] COMMAND..." >&2
  exit 2
fi
work=$1
shift
if [ "${1:-}" = "--" ]; then
  shift
fi

VISOR="${VISOR_BIN:-}"
if [ -z "$VISOR" ]; then
  if [ -x "$HOME/xo-lead/visor/bin/visor" ]; then
    VISOR="$HOME/xo-lead/visor/bin/visor"
  elif command -v visor >/dev/null 2>&1; then
    VISOR="$(command -v visor)"
  else
    echo "visor-linux.sh: visor binary not found (set VISOR_BIN or install ~/xo-lead/visor/bin/visor)" >&2
    exit 2
  fi
fi
[ -x "$VISOR" ] || { echo "visor-linux.sh: $VISOR is not executable" >&2; exit 2; }

mkdir -p "$work"
work=$(cd "$work" && pwd)

image=${XO_VISOR_IMAGE:-xo-linux-test}
ram_mb=${XO_VISOR_RAM_MB:-4096}
cpus=${XO_VISOR_CPUS:-4}
net=${XO_VISOR_NET:-none}

if [ "$image" = xo-linux-build ] && ! "$VISOR" sandbox images 2>/dev/null | grep -q "[[:space:]]${image}[[:space:]]"; then
  echo "visor-linux.sh: building Visor image $image (one-time, about 3 minutes)..." >&2
  "$VISOR" sandbox images build "$image" --from debian --net nat --disk-gb 12 \
    --run-file "$(cd "$(dirname "$0")" && pwd)/visor-linux-image.sh" >&2
elif ! "$VISOR" sandbox images 2>/dev/null | grep -q "[[:space:]]${image}[[:space:]]"; then
  echo "visor-linux.sh: building Visor image $image (one-time)..." >&2
  "$VISOR" sandbox images build "$image" \
    --from debian \
    --net nat \
    --ram-mb "$ram_mb" \
    --cpus "$cpus" \
    --run "apt-get update && apt-get install -y --no-install-recommends curl gnupg ca-certificates make file binutils procps && curl -fsSL https://apt.llvm.org/llvm-snapshot.gpg.key | gpg --dearmor -o /usr/share/keyrings/llvm.gpg && echo 'deb [signed-by=/usr/share/keyrings/llvm.gpg] https://apt.llvm.org/bookworm/ llvm-toolchain-bookworm-19 main' > /etc/apt/sources.list.d/llvm19.list && apt-get update && apt-get install -y --no-install-recommends clang-19 lld-19 llvm-19 && ln -sf /usr/bin/clang-19 /usr/bin/clang && ln -sf /usr/bin/clang++-19 /usr/bin/clang++ && ln -sf /usr/bin/ld.lld-19 /usr/bin/ld.lld && ln -sf /usr/bin/lld-19 /usr/bin/lld && ln -sf /usr/bin/llvm-ar-19 /usr/bin/llvm-ar && ln -sf /usr/bin/opt-19 /usr/bin/opt && ln -sf /usr/bin/llc-19 /usr/bin/llc && rm -rf /var/lib/apt/lists/*" >&2
fi

cmd="$*"
exec "$VISOR" sandbox \
  --image "$image" \
  --dir "$work" \
  --net "$net" \
  --ram-mb "$ram_mb" \
  --cpus "$cpus" \
  -- /bin/bash -c "mkdir -p /work && mount --bind /workspace /work && { [ ! -d /work/xo ] || { mkdir -p /xo && mount --bind /work/xo /xo; }; } && mkdir -p /work/home && export HOME=/work/home && cd /work && $cmd"
