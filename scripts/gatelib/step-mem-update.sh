#!/bin/bash
# step-mem-update.sh [TABLE] (task #2233, alert 620831): raises
# scripts/gatelib/step-mem.txt, gate.sh's expected peak per concurrent job,
# to what gates measured. It reads `xw gates` output on stdin (the "step
# peaks, resident MB" block: STEP RUNS P50 MAX LOG) and sets each step's
# line to its MAX plus 10%, rounded up to 100 MB, when that is above the
# line (a step with no line gets one). It never lowers a line: a gate that
# ran fewer checks (the after job runs only the checks its paths need)
# would otherwise shrink the estimate the next gate relies on.
# A line may end "since YYYYMMDD-HHMM" (lead msg #1661): the step changed
# then (corpora's -parallel cap), so a maximum from a gate before it is
# ignored; xw gates names only each step's maximum, so an older maximum
# keeps the line until it leaves the 7 day window or a newer one passes it.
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
  on && NF >= 4 && $1 ~ /^[a-z0-9-]+$/ && $4 ~ /^[0-9]+$/ {
    # the gate time of the max, from its log name (gate-NAME-YYYYMMDD-HHMMSS-PID.log)
    t = ""; if (match($5, /-20[0-9][0-9][01][0-9][0-3][0-9]-[0-2][0-9][0-5][0-9][0-5][0-9]-/)) t = substr($5, RSTART + 1, 15)
    print $1, $4, t
  }
')
[ -n "$peaks" ] || { echo "step-mem-update: no \"step peaks\" block on stdin (pipe xw gates into it)" >&2; exit 2; }
tmp=$table.tmp.$$
trap 'rm -f "$tmp"' EXIT
printf '%s\n' "$peaks" | awk -v table="$table" '
  BEGIN {
    while ((getline line < table) > 0) {
      n++; lines[n] = line
      split(line, f, /[ \t]+/)
      if (line !~ /^#/ && f[1] != "" && f[2] ~ /^[0-9]+$/) {
        at[f[1]] = n; mb[f[1]] = f[2]
        # what follows the MB (since, test, base) stays on the line
        rest[f[1]] = line; sub(/^[^ \t]+[ \t]+[^ \t]+/, "", rest[f[1]])
        if (f[3] == "since" && f[4] ~ /^20[0-9]{6}-[0-9]{4}$/) since[f[1]] = f[4]
      }
    }
  }
  {
    want = int(($2 * 11 + 999) / 1000) * 100
    # a line with "since YYYYMMDD-HHMM" (the step changed then) takes no
    # peak from a gate before it, nor one whose time is unknown
    if ($1 in since) {
      if ($3 == "" || $3 < since[$1] "00") { print $1 " kept at " mb[$1] " MB: its max (" $2 " MB, " ($3 == "" ? "no time" : $3) ") predates since " since[$1] > "/dev/stderr"; next }
    }
    if (!($1 in mb)) { n++; lines[n] = $1 " " want; at[$1] = n; mb[$1] = want; print $1 " none -> " want " MB" > "/dev/stderr"; next }
    if (want > mb[$1]) { print $1 " " mb[$1] " -> " want " MB" > "/dev/stderr"; lines[at[$1]] = $1 " " want rest[$1]; mb[$1] = want }
  }
  END { for (i = 1; i <= n; i++) print lines[i] }
' > "$tmp" 2>"$tmp.log" || { cat "$tmp.log" >&2; rm -f "$tmp.log"; exit 1; }
cat "$tmp.log"; rm -f "$tmp.log"
mv "$tmp" "$table"
trap - EXIT
