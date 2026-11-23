#!/bin/sh
# The f32simd pairs under xo bench --ab (decision 0754, task #639):
# dot_loop against dot_view, axpy_loop against axpy_buf, 3 rounds each.
# Run from the checkout with the xo to measure as XO_CLI (default
# bin/xo): sh bench/perf/f32simd/run.sh
exec </dev/null
set -u
XO=${XO_CLI:-bin/xo}
O=$(mktemp -d)
for p in dot_loop dot_view axpy_loop axpy_buf; do
  "$XO" build -o "$O/$p" "bench/perf/f32simd/$p" || exit 1
  printf '%s prints: ' "$p"
  "$O/$p"
done
uname -sm
echo "## dot_loop (A) against dot_view (B)"
"$XO" bench --ab --rounds=3 "$O/dot_loop" "$O/dot_view" 2>&1 | tail -12
echo "## axpy_loop (A) against axpy_buf (B)"
"$XO" bench --ab --rounds=3 "$O/axpy_loop" "$O/axpy_buf" 2>&1 | tail -12
rm -r "$O"
true
