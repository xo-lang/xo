#!/bin/bash
# optnone.sh FILE.ll [BLOCKS]: marks each function of FILE.ll with more
# than BLOCKS labelled blocks (default $XO_TRACE_OPTNONE_BLOCKS, else 4000)
# noinline optnone, in place, and prints the names it marked, one a line.
#
# trace.sh's clang wrapper runs it on each module of the instrumented xo
# (task #1093): InstCombine spent 583 of 917 s on the module holding
# x.build_native (compiler/xo/main.xo, 7,276 blocks; the next largest has
# 1,055), the one clang that set the build's length, and with that
# function optnone the module compiled in 85 s and the build in 845 s
# instead of 1351 s (host 2, 2026-12-01, notes/xo-lang-2/l1093-p1.log).
# The trace stays sound: guards go in per function (-fsanitize-coverage=
# func), and a function not optimized inlines nothing, so its callees keep
# their own guards and are traced, never missed.
#
# A block is counted as split.xo's ir_fn_size counts one: a line of a
# body that is not indented, not a comment and not its closing brace.
# A function whose attribute group holds alwaysinline (noinline would
# contradict it) or optnone already is left as it is.
set -u
f=${1:?usage: optnone.sh FILE.ll [BLOCKS]}
min=${2:-${XO_TRACE_OPTNONE_BLOCKS:-4000}}
t=$f.optnone.$$
awk -v min="$min" -v marked="$t.names" '
	# pass 1: the attribute groups that rule noinline out, and each
	# function body'"'"'s blocks
	FNR == NR {
		if ($0 ~ /^attributes #[0-9]+ = \{/ && ($0 ~ /alwaysinline/ || $0 ~ /optnone/)) {
			g = $2; skip[g] = 1
		}
		if (n < 0 || n == "") {
			if ($0 ~ /^define /) { n = 0; d = FNR }
		} else if ($0 ~ /^}/) {
			blocks[d] = n; n = -1
		} else if ($0 != "" && $0 !~ /^ / && $0 !~ /^;/) {
			n++
		}
		next
	}
	# pass 2: the define lines of the large ones, marked
	FNR in blocks && blocks[FNR] > min && $0 !~ /optnone/ && $0 !~ /alwaysinline/ {
		if (match($0, /\) #[0-9]+ /)) {
			g = substr($0, RSTART + 2, RLENGTH - 3)
			if (!(g in skip)) {
				name = $0; sub(/^[^@]*@/, "@", name); sub(/\(.*/, "", name)
				$0 = substr($0, 1, RSTART) " noinline optnone " substr($0, RSTART + 2)
				print name >marked
			}
		}
	}
	{ print }
' "$f" "$f" >"$t" || { rm -f "$t" "$t.names"; exit 1; }
mv "$t" "$f"
[ -f "$t.names" ] && cat "$t.names" && rm -f "$t.names"
exit 0
