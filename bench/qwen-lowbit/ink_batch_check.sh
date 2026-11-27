#!/bin/sh
# ink_batch_check.sh BIN MODEL_DIR IDS OUT_DIR [N] (task #1012): the model-level check that the Inkling engine's
# batched prompt read gives the tokens of its token at a time read. BIN is the metal example's binary, MODEL_DIR
# the oQ4e build, IDS a file of comma separated prompt ids (use one of several thousand tokens, so the windowed
# steps' rings wrap), N the tokens generated (24). Runs the prompt with XO_INK_BATCH=1 and then with 2048 (the default since xw #506), 1024 (the default from
# 2026-11-27, XO_INK_BX), 512 (the default of task #1020's matmul2d products before it), 64 and 16 positions a batch, without the per-step dump, so the prompt's last token sits inside a batch: that is the
# case the head once read the wrong position's states in (fixed in 4d6098cc1f; no unit test reaches it, since
# it needs the model). Then once with XO_INK_BX=512 (every buffer sized for that batch). Through guard.sh, one run at a time; exit 1 when the tokens differ. Not a timing run.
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
for b in 1 2048 1024 512 64 16; do
  guard_run "ink-batch-$b" "$O/batch-$b.txt" 900 env XO_INK_POS=$POS XO_INK_BATCH=$b "$B" ink "$M" "$(cat "$IDS")" "$N" > /dev/null
  echo "batch $b: $(grep -E '^prompt' "$O/batch-$b.txt" | cut -c1-70)"
  if [ $b != 1 ]; then
    [ "$(grep '^OUT' "$O/batch-$b.txt")" = "$(grep '^OUT' "$O/batch-1.txt")" ] && echo "batch $b: tokens equal a token at a time" || { echo "batch $b: TOKENS DIFFER"; bad=1; }
  fi
done
# (XO_INK_BX=512: the buffers and rings sized for the batch of before 2026-11-27; the tokens must not change)
guard_run "ink-batch-bx512" "$O/batch-bx512.txt" 900 env XO_INK_POS=$POS XO_INK_BX=512 "$B" ink "$M" "$(cat "$IDS")" "$N" > /dev/null
echo "XO_INK_BX=512: $(grep -E '^prompt' "$O/batch-bx512.txt" | cut -c1-70)"
[ "$(grep '^OUT' "$O/batch-bx512.txt")" = "$(grep '^OUT' "$O/batch-1.txt")" ] && echo "XO_INK_BX=512: tokens equal a token at a time" || { echo "XO_INK_BX=512: TOKENS DIFFER"; bad=1; }
exit $bad
