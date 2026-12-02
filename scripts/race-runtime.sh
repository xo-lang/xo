#!/bin/bash
# race-runtime.sh: builds ThreadSanitizer's runtime for native --race
# (decision 0273 part 3) from LLVM compiler-rt at the pinned release, for
# the release archive and the seeds; a maintainer step, never run on
# users' machines.
#
#   scripts/race-runtime.sh WORKDIR OUTDIR [linux-arm64|linux-amd64|darwin-amd64|windows-amd64|freebsd-amd64|freebsd-arm64]
#
# Downloads the pinned sources into WORKDIR (checked against the pinned
# SHA-256 sums), builds with clang, cmake, and ninja (cmake and ninja from
# PATH, else a Python virtual environment in WORKDIR), and writes
# OUTDIR/lib/xo/race/GOOS-GOARCH/ (the dylib on darwin) and
# OUTDIR/lib/xo/race/LICENSE.TXT, compiler-rt's license (Apache 2.0 with
# LLVM exceptions; THIRD_PARTY_NOTICES names it). The host's platform only:
# darwin/arm64 (the dylib) and linux/arm64 (the static archive
# libclang_rt.tsan-aarch64.a, which Xo's ELF linker links in; on the Mac
# run it in Docker: scripts/docker-linux.sh arm64 WORK -- bash
# /xo/scripts/race-runtime.sh /work/w /work/out, which installs clang,
# cmake, and ninja when missing). On the Mac, linux-arm64 as the third
# argument does that itself: the script copied into WORKDIR, run there in
# Docker as root, the archive and the license copied to OUTDIR/lib/xo/race
# (seed-cut.sh's linux-arm64 seed; before release.sh, OUTDIR the checkout).
# linux-amd64 does the same in Docker linux/amd64 (libclang_rt.tsan-x86_64.a
# for the amd64 backend's --race), and darwin-amd64 on an arm64 Mac builds
# the x86_64 dylib (lib/xo/race/darwin-amd64). windows-amd64 builds
# ThreadSanitizer's Go flavor (compiler-rt lib/tsan/go, as Go's
# race_windows_amd64.syso; decision 0273's windows addendum) with MinGW-w64
# g++ in Docker linux/arm64: one COFF object, race_windows_amd64.syso, with
# scripts/race-windows.cpp's additions, which Xo's PE linker links.
set -euo pipefail

# 23.1.3: 21.1.8's runtime crashed at start on macOS 27 (a null atomic
# load in its initialization, a C program too;
# gotchas/tsan-runtime-macos-version.md); since LLVM 22 a release has only
# the whole llvm-project source
LLVM_VERSION=23.1.3
SUM_LLVM_PROJECT=c44186a7762ed28954be72e5ff6df9808e0779d4f1bf014ecc4e7e211d31ee34
URL=https://github.com/llvm/llvm-project/releases/download/llvmorg-$LLVM_VERSION

# fetch DEST: the pinned llvm-project source at DEST, checked against its
# SHA-256. A copy verified once is kept in a cache shared by every WORKDIR
# and seed cut ($XO_RACE_SRC_CACHE, else the user cache's xo/race-src), so a
# seed cut downloads it at most once, and curl retries a 5xx (a GitHub 504
# failed the 0.44.0 seed cut, gotchas/seed-cut-environment-failures.md).
# Inside Docker the host has already put the file at DEST.
fetch() {
  local dest=$1 name=llvm-project-$LLVM_VERSION.src.tar.xz sum cache
  if command -v shasum >/dev/null; then sum="shasum -a 256"; else sum=sha256sum; fi
  ok() { echo "$SUM_LLVM_PROJECT  $1" | $sum -c - >/dev/null 2>&1; }
  mkdir -p "$(dirname "$dest")"
  if [ -f "$dest" ] && ok "$dest"; then return 0; fi
  if [ "$(uname -s)" = Darwin ]; then cache=$HOME/Library/Caches; else cache=${XDG_CACHE_HOME:-$HOME/.cache}; fi
  cache=${XO_RACE_SRC_CACHE:-$cache/xo/race-src}
  mkdir -p "$cache"
  if ! { [ -f "$cache/$name" ] && ok "$cache/$name"; }; then
    rm -f "$cache/$name.part"
    curl -fsSL --retry 5 --retry-delay 15 -o "$cache/$name.part" "$URL/$name" ||
      { echo "race-runtime.sh: downloading $URL/$name failed (5 retries)" >&2; exit 1; }
    ok "$cache/$name.part" || { echo "race-runtime.sh: $URL/$name: SHA-256 mismatch" >&2; rm -f "$cache/$name.part"; exit 1; }
    mv "$cache/$name.part" "$cache/$name"
  fi
  cp "$cache/$name" "$dest"
}

work=${1:?WORKDIR}
out=${2:?OUTDIR}
mkdir -p "$work" "$out"
work=$(cd "$work" && pwd)
out=$(cd "$out" && pwd)

if [ "${3:-}" = windows-amd64 ]; then
  here=$(cd "$(dirname "$0")" && pwd)
  if [ "$(uname -s)" = Darwin ]; then
    cp "$0" "$work/race-runtime.sh"
    cp "$here/race-windows.cpp" "$work/race-windows.cpp"
    fetch "$work/w/dl/llvm-project-$LLVM_VERSION.src.tar.xz"
    XO_DOCKER_ROOT=1 nice -n 10 "$here/docker-linux.sh" arm64 "$work" -- bash /work/race-runtime.sh /work/w /work/out windows-amd64
    o="$work/out/lib/xo/race/windows-amd64/race_windows_amd64.syso"
    [ -s "$o" ] || { echo "race-runtime.sh: Docker build wrote no $o" >&2; exit 1; }
    mkdir -p "$out/lib/xo/race"
    rm -rf "${out:?}/lib/xo/race/windows-amd64"
    cp -R "$work/out/lib/xo/race/windows-amd64" "$out/lib/xo/race/"
    cp "$work/out/lib/xo/race/LICENSE.TXT" "$out/lib/xo/race/"
    echo "$out/lib/xo/race/windows-amd64/race_windows_amd64.syso"
    exit 0
  fi
  command -v x86_64-w64-mingw32-g++ >/dev/null || (apt-get update -qq && apt-get install -y -qq g++-mingw-w64-x86-64 xz-utils curl) >/dev/null 2>&1
  tarball="$work/dl/llvm-project-$LLVM_VERSION.src.tar.xz"
  fetch "$tarball"
  top="llvm-project-$LLVM_VERSION.src"
  rm -rf "${work:?}/src"
  mkdir -p "$work/src"
  tar -C "$work/src" -xf "$tarball" "$top/compiler-rt"
  g="$work/src/$top/compiler-rt/lib/tsan/go"
  cp "$here/race-windows.cpp" "$g/xo_race_windows.cpp"
  # Go's build.bat flags (Windows 7 APIs, SSE3 only), no C runtime
  # imports (_CRTIMP empty: race-windows.cpp defines _errno and exit), no
  # test program (it needs a POSIX C library)
  (cd "$g" && GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-g++ SKIP_TEST=1 DEPENDS_ON_LIBC=1 \
    ADD_SRCS=xo_race_windows.cpp \
    EXTRA_CFLAGS="-ffile-prefix-map=$work=. -fdebug-prefix-map=$work=. -DWINVER=0x0600 -D_WIN32_WINNT=0x0600 -DGetProcessMemoryInfo=K32GetProcessMemoryInfo -DSANITIZER_WINDOWS=1 -D_CRTIMP= -msse3 -Wno-format -Wno-maybe-uninitialized" \
    ./buildgo.sh >"$work/build.txt" 2>&1) || true
  [ -s "$g/race_windows_amd64.syso" ] || { tail -30 "$work/build.txt"; exit 1; }
  dest="$out/lib/xo/race/windows-amd64"
  mkdir -p "$dest"
  cp "$g/race_windows_amd64.syso" "$dest/"
  cp "$work/src/$top/compiler-rt/LICENSE.TXT" "$out/lib/xo/race/LICENSE.TXT"
  echo "$dest/race_windows_amd64.syso"
  exit 0
fi

# linux-amd64 on a linux/amd64 machine instead of Docker's emulation
# ($XO_RACE_REMOTE_LINUX_AMD64: a command run as CMD SCRIPT OUTDIR that
# builds there with SCRIPT, this file, and leaves OUTDIR/lib/xo/race/
# linux-amd64/libclang_rt.tsan-x86_64.a and OUTDIR/lib/xo/race/LICENSE.TXT;
# the lead's race-remote.sh over the amd64 offload host. Docker Desktop's
# amd64 emulation failed with "exec format error" on 2026-11-10,
# gotchas/docker-amd64-emulation-exec-format.md)
if [ "${3:-}" = linux-amd64 ] && [ "$(uname -s)" = Darwin ] && [ -n "${XO_RACE_REMOTE_LINUX_AMD64:-}" ]; then
  rm -rf "${work:?}/remote"
  mkdir -p "$work/remote"
  $XO_RACE_REMOTE_LINUX_AMD64 "$0" "$work/remote"
  a="$work/remote/lib/xo/race/linux-amd64/libclang_rt.tsan-x86_64.a"
  [ -s "$a" ] && [ -s "$work/remote/lib/xo/race/LICENSE.TXT" ] || { echo "race-runtime.sh: $XO_RACE_REMOTE_LINUX_AMD64 wrote no $a" >&2; exit 1; }
  mkdir -p "$out/lib/xo/race"
  rm -rf "${out:?}/lib/xo/race/linux-amd64"
  cp -R "$work/remote/lib/xo/race/linux-amd64" "$out/lib/xo/race/"
  cp "$work/remote/lib/xo/race/LICENSE.TXT" "$out/lib/xo/race/"
  echo "$out/lib/xo/race/linux-amd64/libclang_rt.tsan-x86_64.a"
  exit 0
fi

if [ "${3:-}" = linux-arm64 ] || [ "${3:-}" = linux-amd64 ]; then
  if [ "$(uname -s)" = Darwin ]; then
    here=$(cd "$(dirname "$0")" && pwd)
    da=${3#linux-}
    an=$([ "$da" = arm64 ] && echo aarch64 || echo x86_64)
    cp "$0" "$work/race-runtime.sh"
    fetch "$work/w/dl/llvm-project-$LLVM_VERSION.src.tar.xz"
    XO_DOCKER_ROOT=1 nice -n 10 "$here/docker-linux.sh" "$da" "$work" -- bash /work/race-runtime.sh /work/w /work/out
    a="$work/out/lib/xo/race/$3/libclang_rt.tsan-$an.a"
    [ -s "$a" ] || { echo "race-runtime.sh: Docker build wrote no $a" >&2; exit 1; }
    mkdir -p "$out/lib/xo/race"
    rm -rf "${out:?}/lib/xo/race/$3"
    cp -R "$work/out/lib/xo/race/$3" "$out/lib/xo/race/"
    cp "$work/out/lib/xo/race/LICENSE.TXT" "$out/lib/xo/race/"
    echo "$out/lib/xo/race/$3/libclang_rt.tsan-$an.a"
    exit 0
  fi
fi

# freebsd-amd64 and freebsd-arm64 (ADR 0573 addendum 2026-12-02, task
# #641): cross compiled with clang for FreeBSD 14 against a FreeBSD
# sysroot's headers ($XO_FREEBSDSYSROOT, scripts/freebsd-sysroot.sh ARCH
# DIR), as a static archive Xo's ELF linker links into a --race program
# that links FreeBSD's C library dynamically. Nothing is linked here, so
# no FreeBSD machine is needed. On the Mac it runs in Docker linux/arm64
# (Apple's toolchain has no llvm-ar for ELF archives) with the sysroot's
# usr/include copied into WORKDIR.
fbsd=""
case "${3:-}" in freebsd-amd64|freebsd-arm64) fbsd=${3#freebsd-} ;; esac
if [ -n "$fbsd" ]; then
  an=$([ "$fbsd" = arm64 ] && echo aarch64 || echo x86_64)
  if [ "$(uname -s)" = Darwin ]; then
    here=$(cd "$(dirname "$0")" && pwd)
    sr=${XO_FREEBSDSYSROOT:?race-runtime.sh: freebsd-$fbsd needs XO_FREEBSDSYSROOT (scripts/freebsd-sysroot.sh $fbsd DIR)}
    [ -f "$sr/usr/include/pthread.h" ] || { echo "race-runtime.sh: $sr/usr/include/pthread.h missing: not a FreeBSD sysroot" >&2; exit 1; }
    cp "$0" "$work/race-runtime.sh"
    rm -rf "${work:?}/sysroot"
    mkdir -p "$work/sysroot/usr"
    cp -R "$sr/usr/include" "$work/sysroot/usr/"
    fetch "$work/w/dl/llvm-project-$LLVM_VERSION.src.tar.xz"
    XO_DOCKER_ROOT=1 nice -n 10 "$here/docker-linux.sh" arm64 "$work" -- env XO_FREEBSDSYSROOT=/work/sysroot bash /work/race-runtime.sh /work/w /work/out "$3"
    a="$work/out/lib/xo/race/$3/libclang_rt.tsan-$an.a"
    [ -s "$a" ] || { echo "race-runtime.sh: Docker build wrote no $a" >&2; exit 1; }
    mkdir -p "$out/lib/xo/race"
    rm -rf "${out:?}/lib/xo/race/$3"
    cp -R "$work/out/lib/xo/race/$3" "$out/lib/xo/race/"
    cp "$work/out/lib/xo/race/LICENSE.TXT" "$out/lib/xo/race/"
    echo "$out/lib/xo/race/$3/libclang_rt.tsan-$an.a"
    exit 0
  fi
  sr=${XO_FREEBSDSYSROOT:?race-runtime.sh: freebsd-$fbsd needs XO_FREEBSDSYSROOT}
  fmiss=""
  for t in clang llvm-ar cmake ninja xz curl; do command -v $t >/dev/null || fmiss="$fmiss $t"; done
  if [ -n "$fmiss" ] && [ "$(id -u)" = 0 ]; then
    (apt-get update -qq && apt-get install -y -qq clang llvm cmake ninja-build python3 python3-venv xz-utils curl) >/dev/null 2>&1
  fi
  for t in clang llvm-ar xz; do command -v $t >/dev/null || { echo "race-runtime.sh: freebsd-$fbsd needs $t" >&2; exit 1; }; done
  goos=freebsd goarch=$fbsd lib=libclang_rt.tsan-$an.a target=clang_rt.tsan-$an libdir=freebsd
else
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) goos=darwin goarch=arm64 lib=libclang_rt.tsan_osx_dynamic.dylib target=clang_rt.tsan_osx_dynamic libdir=darwin ;;
  Linux-aarch64) goos=linux goarch=arm64 lib=libclang_rt.tsan-aarch64.a target=clang_rt.tsan-aarch64 libdir=linux ;;
  Linux-x86_64) goos=linux goarch=amd64 lib=libclang_rt.tsan-x86_64.a target=clang_rt.tsan-x86_64 libdir=linux ;;
  *) echo "race-runtime.sh: darwin and linux, arm64 and x86_64 hosts only (decision 0273)" >&2; exit 2 ;;
esac
# darwin-amd64 on an arm64 Mac: the x86_64 dylib, cross built
darch=arm64
if [ "$goos" = darwin ] && [ "${3:-}" = darwin-amd64 ]; then
  goarch=amd64 darch=x86_64
fi
if [ -n "${3:-}" ] && [ "$3" != "$goos-$goarch" ]; then
  echo "race-runtime.sh: cannot build $3 on this host ($goos-$goarch)" >&2; exit 2
fi
fi
missing=""
for t in clang cmake ninja curl xz; do command -v $t >/dev/null || missing=1; done
if [ "$goos" = linux ] && [ -n "$missing" ] && [ "$(id -u)" = 0 ]; then
  # the Docker image (scripts/docker-linux.sh, as root); elsewhere (a
  # user's shell on a Linux host) cmake and ninja come from the venv below
  (apt-get update -qq && apt-get install -y -qq clang cmake ninja-build python3 xz-utils curl) >/dev/null 2>&1
fi

tarball="$work/dl/llvm-project-$LLVM_VERSION.src.tar.xz"
fetch "$tarball"

# compiler-rt, the shared cmake modules, and llvm's (compiler-rt's
# standalone build reads them)
top="llvm-project-$LLVM_VERSION.src"
src="$work/src/$top"
rm -rf "${work:?}/src"
mkdir -p "$work/src"
tar -C "$work/src" -xf "$tarball" "$top/compiler-rt" "$top/cmake" "$top/llvm/cmake"
# The C flavor's trace parts at Go's size, 128 KB instead of 256 KB
# (decision 0616 section 2a, 2026-11-13): every finished task leaves its
# parts in a recycle pool that grew to about 1.8 GB on linux/arm64 before
# it was reused (Go's flavor, built from the same source at 128 KB, holds
# half). kByteSize sets only the events per part (kSize) and a
# static_assert; the 0xff0 alignment mask and kMaxFrames < kSize / 2 hold
# at 128 KB. A release whose race runtimes predate this change rebuilds
# and re-signs them (darwin and linux; windows-amd64 is the Go flavor,
# 128 KB already). The patch fails loudly when an LLVM bump moves the line.
trace_h="$src/compiler-rt/lib/tsan/rtl/tsan_trace.h"
grep -q 'kByteSize = (SANITIZER_GO ? 128 : 256) << 10;' "$trace_h" ||
  { echo "race-runtime.sh: $trace_h has no 'kByteSize = (SANITIZER_GO ? 128 : 256) << 10;' to patch (LLVM $LLVM_VERSION): see decision 0616 section 2a" >&2; exit 1; }
sed -i.orig 's/kByteSize = (SANITIZER_GO ? 128 : 256) << 10;/kByteSize = 128 << 10;  \/\/ xo: Go'"'"'s size (race-runtime.sh)/' "$trace_h"
grep -q 'kByteSize = 128 << 10;' "$trace_h" || { echo "race-runtime.sh: patching $trace_h failed" >&2; exit 1; }

if ! command -v cmake >/dev/null || ! command -v ninja >/dev/null; then
  if [ -x "$work/venv/bin/cmake" ] || { python3 -m venv "$work/venv" && "$work/venv/bin/pip" install -q cmake ninja; } 2>/dev/null; then
    PATH="$work/venv/bin:$PATH"
  elif [ "$goos-$goarch" = linux-amd64 ]; then
    # no venv module and no root (the linux/amd64 offload host, 2026-11-10):
    # Kitware's and ninja's release binaries at pinned SHA-256s (cmake's
    # from its release's SHA-256.txt; ninja publishes none, taken at pin time)
    tools="$work/tools"
    if [ ! -x "$tools/bin/ninja" ] || [ ! -x "$tools/cmake/bin/cmake" ]; then
      rm -rf "${tools:?}"; mkdir -p "$tools/bin"
      cv=3.31.6
      curl -fsSL --retry 5 --retry-delay 15 -o "$tools/cmake.tgz" "https://github.com/Kitware/CMake/releases/download/v$cv/cmake-$cv-linux-x86_64.tar.gz"
      echo "5a1133ff103c71eb5120e2cc3de922733e7d8a26a98ae716397e8676adb367bf  $tools/cmake.tgz" | sha256sum -c - >/dev/null
      mkdir -p "$tools/cmake" && tar -C "$tools/cmake" --strip-components=1 -xzf "$tools/cmake.tgz"
      curl -fsSL --retry 5 --retry-delay 15 -o "$tools/ninja.zip" https://github.com/ninja-build/ninja/releases/download/v1.12.1/ninja-linux.zip
      echo "6f98805688d19672bd699fbbfa2c2cf0fc054ac3df1f0e6a47664d963d530255  $tools/ninja.zip" | sha256sum -c - >/dev/null
      python3 -m zipfile -e "$tools/ninja.zip" "$tools/bin" && chmod +x "$tools/bin/ninja"
    fi
    PATH="$tools/cmake/bin:$tools/bin:$PATH"
  else
    echo "race-runtime.sh: no cmake or ninja, and no Python venv to install them" >&2; exit 1
  fi
fi

build="$work/build"
rm -rf "${build:?}"
# the build's own paths (WORKDIR, under the cutter's home directory on the
# Mac) become "." in __FILE__ strings and debug info, so no packed runtime
# names them (seed-pack.sh's XO_SEED_FORBID check; 0.29 to 0.33's darwin
# dylib held 88 of them)
pmap="-ffile-prefix-map=$work=. -fdebug-prefix-map=$work=."
cflags=$pmap
cxxflags=$pmap
platform=()
if [ "$goos" = freebsd ]; then
  # FreeBSD 14 through clang's driver, compile only (try_compile builds a
  # static library: no FreeBSD libraries to link against here); the same
  # code model as Linux's archives below
  tt=$an-unknown-freebsd14.0
  cflags="$cflags -ftls-model=initial-exec"
  cxxflags="$cxxflags -fno-threadsafe-statics -ftls-model=initial-exec"
  if [ "$goarch" = arm64 ]; then cflags="$cflags -mno-outline-atomics"; cxxflags="$cxxflags -mno-outline-atomics"; fi
  platform=(-DCMAKE_SYSTEM_NAME=FreeBSD -DCMAKE_SYSTEM_PROCESSOR=$an -DCMAKE_SYSROOT=$sr
    -DCMAKE_C_COMPILER_TARGET=$tt -DCMAKE_CXX_COMPILER_TARGET=$tt -DCMAKE_ASM_COMPILER_TARGET=$tt
    -DCMAKE_TRY_COMPILE_TARGET_TYPE=STATIC_LIBRARY -DCOMPILER_RT_DEFAULT_TARGET_ONLY=ON
    -DCMAKE_AR=$(command -v llvm-ar) -DCMAKE_RANLIB=$(command -v llvm-ranlib || command -v llvm-ar)
    -DLLVM_ENABLE_PER_TARGET_RUNTIME_DIR=OFF)
elif [ "$goos" = linux ] && [ "$goarch" = amd64 ]; then
  # no thread safe statics (as arm64's below); initial exec TLS, which
  # Xo's ELF linker relaxes to local exec (sanitizer_coverage's
  # __sancov_lowest_stack was general dynamic: an R_X86_64_TLSGD and a
  # __tls_get_addr call)
  cflags="$cflags -ftls-model=initial-exec"
  cxxflags="$cxxflags -fno-threadsafe-statics -ftls-model=initial-exec"
elif [ "$goos" = linux ]; then
  # no outline atomics: the inline ARMv8.0 loops, so the archive calls no
  # libgcc __aarch64_* helper (Xo's ELF linker synthesizes only some); no
  # thread safe statics: no __cxa_guard_* from a C++ runtime Xo does not
  # link (the runtime initializes once, before threads, in __tsan_init)
  cflags="$cflags -mno-outline-atomics"
  cxxflags="$cxxflags -mno-outline-atomics -fno-threadsafe-statics"
fi
if [ "$goos" = darwin ]; then
  platform=(-DCOMPILER_RT_ENABLE_IOS=OFF -DCOMPILER_RT_ENABLE_WATCHOS=OFF -DCOMPILER_RT_ENABLE_TVOS=OFF
    -DCOMPILER_RT_ENABLE_XROS=OFF -DCMAKE_OSX_ARCHITECTURES=$darch -DDARWIN_osx_ARCHS=$darch
    "-DCMAKE_SHARED_LINKER_FLAGS=-Wl,-oso_prefix,$work/")
  # ld64 records each object's path in the dylib's debug map (N_OSO);
  # -ffile-prefix-map does not reach those, -oso_prefix does (the 0.34.0
  # seed cut's darwin pack held 100+ WORKDIR/race/build paths, 2026-10-29)
fi
cmake -G Ninja -S "$src/compiler-rt" -B "$build" \
  -DCMAKE_BUILD_TYPE=Release -DCMAKE_C_COMPILER=clang -DCMAKE_CXX_COMPILER=clang++ \
  -DCOMPILER_RT_BUILD_SANITIZERS=ON -DCOMPILER_RT_SANITIZERS_TO_BUILD=tsan \
  -DCOMPILER_RT_BUILD_BUILTINS=OFF -DCOMPILER_RT_BUILD_XRAY=OFF -DCOMPILER_RT_BUILD_LIBFUZZER=OFF \
  -DCOMPILER_RT_BUILD_PROFILE=OFF -DCOMPILER_RT_BUILD_MEMPROF=OFF -DCOMPILER_RT_BUILD_ORC=OFF \
  -DCOMPILER_RT_BUILD_CTX_PROFILE=OFF -DCOMPILER_RT_INCLUDE_TESTS=OFF \
  "-DCMAKE_C_FLAGS=$cflags" "-DCMAKE_CXX_FLAGS=$cxxflags" "-DCMAKE_ASM_FLAGS=$pmap" \
  ${platform[@]+"${platform[@]}"} \
  >"$work/configure.txt" 2>&1 || { tail -30 "$work/configure.txt"; exit 1; }
ninja -C "$build" "$target" >"$work/build.txt" 2>&1 || { tail -30 "$work/build.txt"; exit 1; }

dest="$out/lib/xo/race/$goos-$goarch"
mkdir -p "$dest"
cp "$build/lib/$libdir/$lib" "$dest/$lib"
cp "$src/compiler-rt/LICENSE.TXT" "$out/lib/xo/race/LICENSE.TXT"
echo "$dest/$lib"
