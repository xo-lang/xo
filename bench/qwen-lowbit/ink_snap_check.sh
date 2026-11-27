#!/bin/sh
# ink_snap_check.sh BIN MODEL_DIR IDS OUT_DIR K [N] (task #1045 step D): the model-level check that a snapshot
# file means the same state whatever the type of the engine's key and value caches. BIN is the metal example's
# binary, MODEL_DIR the oQ4e build, IDS a file of comma separated prompt ids (several thousand, so the windowed
# steps' rings wrap), K the positions a snapshot holds (fewer than the prompt), N the tokens generated (24).
# For float32 caches (XO_INK_KVH=0) and bfloat16 caches (3): a plain run, a run that writes the snapshot at K,
# and a run that restores the OTHER setting's snapshot; each must give its setting's plain tokens. (Until
# 2026-11-27 `metal ink` set the caches' type after the restore, so a float32 snapshot restored into 16 bit
# caches gave other tokens from the 5th on; no unit test reaches it, since it needs the model.) The snapshot
# files (about 0.3 MB a position) are written under OUT_DIR and removed at the end. Through guard.sh, one run
# at a time; exit 1 when tokens differ. Not a timing run.
exec </dev/null
B=${1:?binary}; M=${2:?model dir}; IDS=${3:?ids file}; O=${4:?out dir}; K=${5:?snapshot positions}; N=${6:-24}
[ -x "$B" ] || { echo "no binary"; exit 1; }
[ -f "$IDS" ] || { echo "no ids file"; exit 1; }
mkdir -p "$O" || exit 1
if [ "$(ps -axo comm | grep -c '/qserve[0-9]*$')" != "0" ]; then echo "the owner's server is up: not running"; exit 1; fi
. "$(dirname "$0")/guard.sh"
GUARD_NAMES='g5[0-9a-z]*mg|maya-metal|ds[0-9a-z]*mg|[a-z]*[0-9]+[a-z]*mg|llama-server|llama-cli|qserve[0-9]*'
GUARD_MIN_FREE_GB=17
GUARD_MAX_SWAP_MB=1024
GUARD_MIN_RSS_PCT=0
POS=$(( $(tr ',' '\n' < "$IDS" | wc -l) + N + 100 ))
bad=0
for kv in 0 3; do
  guard_run "ink-snap-plain$kv" "$O/plain$kv.txt" 900 env XO_INK_POS=$POS XO_INK_KVH=$kv "$B" ink "$M" "$(cat "$IDS")" "$N" > /dev/null
  [ -f "$O/snap$kv.bin" ] && { echo "$O/snap$kv.bin exists: use an empty OUT_DIR"; exit 1; }
  guard_run "ink-snap-save$kv" "$O/save$kv.txt" 900 env XO_INK_POS=$POS XO_INK_KVH=$kv XO_INK_SNAP="$O/snap$kv.bin" XO_INK_SNAP_N=$K "$B" ink "$M" "$(cat "$IDS")" "$N" > /dev/null
  [ -f "$O/snap$kv.bin" ] || { echo "KVH=$kv: NO SNAPSHOT WRITTEN"; bad=1; }
  [ "$(grep '^OUT' "$O/save$kv.txt")" = "$(grep '^OUT' "$O/plain$kv.txt")" ] && echo "KVH=$kv: the saving run's tokens equal the plain run's" || { echo "KVH=$kv: SAVING RUN'S TOKENS DIFFER"; bad=1; }
done
for kv in 0 3; do
  other=$((3 - kv))
  guard_run "ink-snap-load$kv" "$O/load$other-in$kv.txt" 900 env XO_INK_POS=$POS XO_INK_KVH=$kv XO_INK_SNAP="$O/snap$other.bin" XO_INK_SNAP_N=$K "$B" ink "$M" "$(cat "$IDS")" "$N" > /dev/null
  [ "$(grep '^OUT' "$O/load$other-in$kv.txt")" = "$(grep '^OUT' "$O/plain$kv.txt")" ] && echo "KVH=$other's snapshot restored with KVH=$kv: tokens equal plain KVH=$kv" || { echo "KVH=$other's snapshot restored with KVH=$kv: TOKENS DIFFER"; bad=1; }
done
for kv in 0 3; do
  f="$O/snap$kv.bin"
  [ -f "$f" ] && rm -f "$f"
done
exit $bad
