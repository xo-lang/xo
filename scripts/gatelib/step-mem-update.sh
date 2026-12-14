#!/bin/bash
# step-mem-update.sh [TABLE] (task #2233, alert 620831): raises
# scripts/gatelib/step-mem.txt, gate.sh's expected peak per concurrent job,
# to what gates measured. It reads `xw gates` output on stdin (the "step
# peaks, resident MB" block: STEP RUNS P50 MAX LOG) and sets each step's
# line to its MAX plus 10%, rounded up to 100 MB, when that is above the
# line (a step with no line gets one). It never lowers a line: a gate that
# ran fewer checks (the after job runs only the checks its paths need)
# would otherwise shrink the estimate the next gate relies on.
#
#   ~/xo-lead/xw/bin/xw gates --since 7d | bash scripts/gatelib/step-mem-update.sh
#
# Prints each changed line ("STEP OLD -> NEW MB").
set -euo pipefail
table=${1:-$(dirname "$0")/step-mem.txt}
[ -f "$table" ] || { echo "step-mem-update: no table $table" >&2; exit 2; }
peaks=$(awk '
  /^step peaks, resident MB/ { on = 1; next }
  on && /^[^ ]/ { on = 0 }
  on && NF >= 4 && $1 ~ /^[a-z0-9-]+$/ && $4 ~ /^[0-9]+$/ { print $1, $4 }
')
[ -n "$peaks" ] || { echo "step-mem-update: no \"step peaks\" block on stdin (pipe xw gates into it)" >&2; exit 2; }
tmp=$table.tmp.$$
trap 'rm -f "$tmp"' EXIT
printf '%s\n' "$peaks" | awk -v table="$table" '
  BEGIN {
    while ((getline line < table) > 0) {
      n++; lines[n] = line
      split(line, f, /[ \t]+/)
      if (line !~ /^#/ && f[1] != "" && f[2] ~ /^[0-9]+$/) { at[f[1]] = n; mb[f[1]] = f[2] }
    }
  }
  {
    want = int(($2 * 11 + 999) / 1000) * 100
    if (!($1 in mb)) { n++; lines[n] = $1 " " want; at[$1] = n; mb[$1] = want; print $1 " none -> " want " MB" > "/dev/stderr"; next }
    if (want > mb[$1]) { print $1 " " mb[$1] " -> " want " MB" > "/dev/stderr"; lines[at[$1]] = $1 " " want; mb[$1] = want }
  }
  END { for (i = 1; i <= n; i++) print lines[i] }
' > "$tmp" 2>"$tmp.log" || { cat "$tmp.log" >&2; rm -f "$tmp.log"; exit 1; }
cat "$tmp.log"; rm -f "$tmp.log"
mv "$tmp" "$table"
trap - EXIT
