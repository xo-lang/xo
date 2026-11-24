#!/bin/sh
# kcheck.sh XO_BUILT_PROGRAM (decision 0766 stage 2): the Metal kernel
# sources compiled offline by the Metal Toolchain's metal, as the shim
# compiles them at run time (language version 4.0), so an MSL error
# shows at build time with the .metal file's line (metal_src's #line).
# Finds metal through xcrun; when the active developer directory is the
# Command Line Tools (no metal), through Xcode's developer directory
# (gotchas/metal-toolchain-needs-xcode-developer-dir.md).
set -e
prog=${1:?usage: kcheck.sh PROGRAM (built from examples/llm/metal)}
metal=$(xcrun -sdk macosx -f metal 2>/dev/null || true)
if [ -z "$metal" ]; then
  for d in /Applications/Xcode.app/Contents/Developer /Applications/Xcode-beta.app/Contents/Developer; do
    [ -d "$d" ] || continue
    metal=$(DEVELOPER_DIR=$d xcrun -sdk macosx -f metal 2>/dev/null || true)
    if [ -n "$metal" ]; then
      export DEVELOPER_DIR=$d
      break
    fi
  done
fi
if [ -z "$metal" ]; then
  echo "kcheck.sh: no metal compiler: install the Metal Toolchain (xcodebuild -downloadComponent MetalToolchain) or set DEVELOPER_DIR to an Xcode with it" >&2
  exit 2
fi
out=$(mktemp -d "${TMPDIR:-/tmp}/kcheck.XXXXXX")
trap 'rm -rf "$out"' EXIT
"$prog" ksrc "$out"
bad=0
n=0
for f in "$out"/*.metal; do
  n=$((n + 1))
  if "$metal" -std=metal4.0 -c "$f" -o "$out/k.air" 2> "$out/err.txt"; then
    echo "kcheck.sh $(basename "$f" .metal): compiles"
  else
    bad=$((bad + 1))
    echo "kcheck.sh $(basename "$f" .metal): FAIL"
    grep -E 'error:' "$out/err.txt" | head -5
  fi
done
[ "$n" -gt 0 ] || { echo "kcheck.sh: $prog ksrc wrote no sources" >&2; exit 1; }
if [ "$bad" -eq 0 ]; then
  echo "KCHECK.SH PASS: $n sources"
else
  echo "KCHECK.SH FAIL: $bad of $n sources"
  exit 1
fi
