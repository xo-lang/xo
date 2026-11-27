#!/bin/sh
# ink_fuse_check.sh BIN MODEL_DIR IDS OUT_DIR [N] (task #1030): the model-level check that the Inkling engine's
# order-keeping fusions (XO_INK_FUSE bits 1, 2, 4, 8, 128, 256, 512, 1024, 2048, 4096, 8192, 16384, 65536, 131072, 1048576, 16777216, 67108864, 536870912 and 2147483648: fewer dispatches a token, every sum in its old order) give
# the bits of the unfused kernels. BIN is the metal example's binary, MODEL_DIR the oQ4e build, IDS a file of
# comma separated prompt ids, N the tokens generated (24). Runs the prompt with XO_INK_FUSE=0 and then with 15,
# 7, 1, 2, 4, 8, 128, 143, 399, 911, 1024, 2048, 4096, 8079, 8192, 16384, 32655, 65536, 98191, 131072, 229263, 1048576, 1277839, 16777216, 18055055, 67108864, 85163919, 536870912, 2147483648 and 2769518479 (the default: 2769518479) (128: the long softmax, used from 4,096 keys, so IDS should be longer), each writing every generated step's logits (XO_INK_LOGITS), and compares the tokens and the logits
# files byte for byte with setting 0's. inkfuse_test.xo checks each fused kernel against its chain on made-up
# data; this needs the model. Through guard.sh, one run at a time; exit 1 when a setting differs. Not a timing
# run. (Bits 16 and 32 change a sum's order on purpose and are not checked here.)
exec </dev/null
B=${1:?binary}; M=${2:?model dir}; IDS=${3:?ids file}; O=${4:?out dir}; N=${5:-24}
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
for f in 0 15 7 1 2 4 8 128 143 399 911 1024 2048 4096 8079 8192 16384 32655 65536 98191 131072 229263 1048576 1277839 16777216 18055055 67108864 85163919 536870912 2147483648 2769518479; do
  guard_run "ink-fuse-$f" "$O/fuse-$f.txt" 900 env XO_INK_POS=$POS XO_INK_FUSE=$f XO_INK_LOGITS="$O/fuse-$f.logits" "$B" ink "$M" "$(cat "$IDS")" "$N" > /dev/null
  echo "fuse $f: $(grep -E '^generation' "$O/fuse-$f.txt" | cut -c1-70)"
  if [ $f != 0 ]; then
    [ "$(grep '^OUT' "$O/fuse-$f.txt")" = "$(grep '^OUT' "$O/fuse-0.txt")" ] && echo "fuse $f: tokens equal setting 0's" || { echo "fuse $f: TOKENS DIFFER"; bad=1; }
    if [ -s "$O/fuse-0.logits" ] && cmp -s "$O/fuse-$f.logits" "$O/fuse-0.logits"; then
      echo "fuse $f: logits equal setting 0's in every byte ($(wc -c < "$O/fuse-$f.logits" | tr -d ' ') bytes)"
    else
      echo "fuse $f: LOGITS DIFFER (or setting 0 wrote none)"; bad=1
    fi
  fi
done
exit $bad
