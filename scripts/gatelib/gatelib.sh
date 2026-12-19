# gatelib.sh: shell helpers for gate scripts (bash; also works sourced
# from zsh). Source it:
#   . ~/xo-lead/agents/gatelib.sh
# (installed there by scripts/lead/install.sh; scripts/lead/gatelib.sh
# links here: scripts/gatelib/ is published and scripts/lead/ is not,
# and the public gate.yml sources this file, #1238). Both guard against the
# trap of knowledgebase/gotchas/go-test-run-matches-nothing.md: a
# `go test -run` filter that matches nothing, or only some of its names,
# passes.

# no_tests_check FILE: fails (1) when go test output in FILE says that a
# filter matched nothing ("no tests to run"). Use it after a step that
# runs go test: `go test ... > out.txt 2>&1 && no_tests_check out.txt`.
no_tests_check() {
	if grep -q 'no tests to run' "$1"; then
		echo "gatelib: $1: go test ran no tests (a -run filter that matches nothing)"
		return 1
	fi
}

# gotests PKG 'TestA|TestB/sub|TestB/other' [GO TEST FLAGS...]: runs
# exactly the named tests of PKG with -v and fails unless each name has
# its own "--- PASS: NAME" line: an alternation whose second name is
# misspelled still runs the first and never says "no tests to run". go
# test splits -run on `/` only outside parentheses, so names are grouped
# by their top level test: the plain names (and any top named on its own,
# which runs all its subtests) in one run `^(A|B)$`, each top with subtest
# names in its own `^Top$/^(a|b)$`. Spell subtests in full
# (internal/llvm: TestGolden/NAME; internal/arm64: TestGoldenRun/NAME).
# The test output goes to stdout. scripts/lead/gatelib_test.sh tests it.
gotests() {
	local pkg=$1 names=$2 n top plain="" tops="" subs out all="" rc=0
	shift 2
	# sourced from zsh (an agent's Bash tool shell): split unquoted
	# variables into words as bash does (Xo lang 5, 2026-10-21)
	if [ -n "${ZSH_VERSION:-}" ]; then
		setopt local_options sh_word_split
	fi
	# names are literal test names joined by |; a group such as
	# 'TestGoldenRun/(a|b)' is expanded to 'TestGoldenRun/a|TestGoldenRun/b'
	# (Xo Lang 2, 2026-10-21: the naive split made it an invalid regexp)
	names=$(printf '%s' "$names" | awk '{
		n = 0; cur = ""; d = 0
		for (i = 1; i <= length($0); i++) {
			c = substr($0, i, 1)
			if (c == "(") d++
			if (c == ")") d--
			if (c == "|" && d == 0) { part[++n] = cur; cur = "" } else cur = cur c
		}
		part[++n] = cur; out = ""
		for (k = 1; k <= n; k++) {
			x = part[k]
			if (match(x, /\([^()]*\)/)) {
				pre = substr(x, 1, RSTART - 1); post = substr(x, RSTART + RLENGTH)
				m = split(substr(x, RSTART + 1, RLENGTH - 2), alt, "|")
				for (j = 1; j <= m; j++) out = out (out == "" ? "" : "|") pre alt[j] post
			} else out = out (out == "" ? "" : "|") x
		}
		print out
	}')
	for n in $(printf '%s' "$names" | tr '|' ' '); do
		case "$n" in
		*/*) top=${n%%/*}
			case " $tops " in *" $top "*) ;; *) tops="$tops $top" ;; esac ;;
		*) plain="${plain:+$plain|}$n" ;;
		esac
	done
	if [ -n "$plain" ]; then
		out=$(go test -count=1 -v "$@" -run "^(${plain})\$" "$pkg" 2>&1) || rc=1
		all="$all$out
"
	fi
	for top in $tops; do
		# a top also named on its own already ran with every subtest
		case "|$plain|" in *"|$top|"*) continue ;; esac
		subs=""
		for n in $(printf '%s' "$names" | tr '|' ' '); do
			case "$n" in "$top"/*) subs="${subs:+$subs|}${n#*/}" ;; esac
		done
		out=$(go test -count=1 -v "$@" -run "^${top}\$/^(${subs})\$" "$pkg" 2>&1) || rc=1
		all="$all$out
"
	done
	printf '%s' "$all"
	[ $rc -eq 0 ] || return 1
	for n in $(printf '%s' "$names" | tr '|' ' '); do
		if ! printf '%s' "$all" | grep -q -- "--- PASS: ${n}\( \|$\)"; then
			echo "gotests: no '--- PASS: $n' line (misspelled, skipped, or not run)"
			return 1
		fi
	done
}

# The proving checks a push needs by the paths it changes (pushq.sh's
# refusal and gate.sh's runs come from these, so they cannot disagree:
# lead, 2026-11-08, a gate named `cross codegen`, ran neither and pushq
# then refused the push for cross). The names are PUSHQ_RAN's.
#
# gate_required_steps: the checks the changed files on stdin (one path a
# line; `_test.xo` files are not code) require, in gate.sh's order:
# codegen (compiler/ssa, arm64 or llvm .xo), wasm (std/native/llrt or
# std/native/rt*.xo), cross (compiler/arm64 or ssa .xo, std/native/llrt
# .xo), selfbuild and seedbuild (what compiler/xo builds from: compiler/
# but macho and wasm, std/native, std/llrt; seedbuild is the build from
# the offload host's seed, lead, 2026-11-08: db70f6030 built from the
# newest cached ancestor in its gate and failed XO_INLINE_STRICT from the
# 0.44 seed on the hosts) and fieldgen (scripts/gen, a file
# holding a generated block, or the test itself: internal/llvm
# TestFieldGeneratorsInSync; lead, 2026-11-08: 1eed70e17 edited sha3.xo's
# generated Keccak by hand and only the 8 hourly tier caught it).
gate_required_steps() {
	local all ch out="" gf light=1
	all=$(cat)
	ch=$(echo "$all" | grep -v '_test\.xo$' || true)
	# the Std Proven push rule (owner, 2026-11-15, CLAUDE.md "Std Proven
	# push"): a closure change needs selfbuild and seedbuild (and the one
	# or two tests that prove it, the agent's choice), a std module off
	# the closure needs stdfast (its own tests and stdchecks);
	# codegen, wasm, cross and xounit move to the tier on main.
	# GATE_FULL_SET=1 asks for them as before.
	[ "${GATE_FULL_SET:-0}" = 1 ] && light=0
	if [ "$light" = 0 ]; then
		echo "$ch" | grep -qE '^compiler/(ssa|arm64|llvm)/.*\.xo$' && out="$out codegen"
		echo "$ch" | grep -qE '^std/native/(llrt/|rt[^/]*\.xo$)' && out="$out wasm"
		echo "$ch" | grep -qE '^(compiler/(arm64|ssa)/.*\.xo|std/native/llrt/.*\.xo)$' && out="$out cross"
	fi
	# what compiler/xo builds from: compiler/ (but macho and wasm),
	# std/native, std/llrt, and the std files of its closure
	# (scripts/gatelib/xo-closure.txt: std/json.xo, std/http.xo...; lead,
	# owner direction 2026-11-15)
	if [ -n "$(echo "$all" | gate_closure_files)" ]; then
		out="$out selfbuild seedbuild"
	fi
	# the compiler's own xo tests (lead, 2026-11-12: 0617 A changed the
	# parser and broke compiler/parser's test, which only hourly.sh ran)
	[ "$light" = 0 ] && echo "$ch" | grep -qE '^compiler/.*\.xo$' && out="$out xounit"
	# compiler/macho and compiler/wasm are outside xo's closure, so the
	# light set asked for nothing and their gates proved nothing (#826,
	# 2026-11-23: l794's compiler/wasm archive.xo gate ran no step): their
	# own xo tests, test files included (xounit covers them in the full set)
	[ "$light" = 1 ] && echo "$all" | grep -qE '^compiler/(macho|wasm)/[^/]+\.xo$' && out="$out xounitoff"
	[ -n "$(echo "$all" | gate_stdfast_mods)$(echo "$all" | gate_corpus_dirs)" ] && out="$out stdfast"
	# an evidence program's code (task #2019): it builds, its twin vets
	[ -n "$(echo "$all" | gate_evidence_dirs)" ] && out="$out evidence"
	# a new or changed std test module runs once on wasm (#579): seven
	# added 2026-11-15 to 11-18 failed only in tier 919's stdwasm; changed
	# ones too since task #2387 (dc6238b0f4's std/term_test.xo edit broke
	# its wasm build unseen)
	[ -n "$(echo "$all" | gate_changed_std_tests)" ] && out="$out stdwasmnew"
	# a checker change checks every Xo program of the repository, test
	# files included, against the merge base's xo (gate.sh
	# prove_checkall; lead, 2026-11-15, #54: decision 0662 broke std/sql's
	# corpus tests and two testdata programs its gate never checked)
	echo "$ch" | grep -qE '^compiler/check/.*\.xo$' && out="$out checkall"
	gf=$(gate_fieldgen_files)
	if echo "$ch" | grep -qE '^(scripts/gen/|internal/llvm/fieldgen_test\.go$)' ||
		{ [ -n "$gf" ] && echo "$ch" | grep -qxF "$gf"; }; then
		out="$out fieldgen"
	fi
	# a std change removing a string a golden expects (#435), or
	# changing a module goldens use (#562, gate_module_hits: run when few,
	# xo check each when more, task #2388)
	if echo "$ch" | grep -qE '^std/(.*\.xo|rt/[^/]+\.go)$' &&
		{ gate_stale_goldens; gate_module_hits; } | grep -cE '^(\./|xocheck )' >/dev/null; then
		out="$out staleref"
	fi
	# a std interface whose methods change breaks every program that
	# implements it (task #2388: 885fc8d150's DriverStmt.describe broke
	# golden sql_prepare's FakeStmt, one of 27 sql goldens, past the
	# staleref cap): checkall checks every program against the base
	if echo "$ch" | grep -qE '^std/.*\.xo$' && [ -n "$(gate_std_iface_changed)" ]; then
		out="$out checkall"
	fi
	# the path-to-check table (#140, scripts/gatelib/gate-needs.txt)
	out="$out $(echo "$ch" | gate_table_steps "$light")"
	gate_order $out
}

# gate_release_tag_mode: the XO_GATE_NEED_RELEASE_TAG value gate.sh runs
# TestStdChecks with. 1 (the release tag std/VERSION names must be in the
# checkout, task #1114) everywhere but public CI; there (GITHUB_ACTIONS
# true) gate.yml's XO_GATE_NEED_RELEASE_TAG=prev is kept: the mirror's sync
# pushes main without the new version's tag, which the owner pushes
# later, so the deprecate-before-remove check compares with the newest
# release tag HEAD descends from until it comes (task #2290; public run
# 49525531539 failed on "no tag v0.62.0"). Any other value is 1, so a
# private gate cannot be loosened by an exported variable.
gate_release_tag_mode() {
	if [ "${XO_GATE_NEED_RELEASE_TAG:-}" = prev ] && [ "${GITHUB_ACTIONS:-}" = true ]; then
		echo prev
	else
		echo 1
	fi
}

# GATE_PROVE_ORDER: every proving check (gate.sh prove_NAME), in the order
# gate.sh runs them serially and PUSHQ_RAN names them. A gate-needs.txt
# STEP must be one of these (gatesteps_test.sh checks).
GATE_PROVE_ORDER="codegen wasm cross selfbuild seedbuild fieldgen xounit xounitoff stdfast stdwasmnew staleref checkall clihelp goldenasm tsanmaps testheavy stdobj wasmlist vetcost evalstages cmdtests stdcov harness tracebacks record inputs targetbr pubtree evidence darwin amd64 proptests vettests"

# gate_order WORD...: the words that are proving checks, each once, in
# GATE_PROVE_ORDER
gate_order() {
	local all=" $* " out="" s
	for s in $GATE_PROVE_ORDER; do
		case "$all" in *" $s "*) out="$out $s" ;; esac
	done
	echo $out
}

# gate_added FILE: the lines a change adds to FILE (its diff from
# GATE_DIFF_BASE, else the merge base of HEAD and origin/main, to HEAD
# and the work tree), one a line without the leading +. gate_table_steps
# matches a row's ADDED against them.
gate_added() {
	local base
	base=${GATE_DIFF_BASE:-$(git merge-base HEAD origin/main 2>/dev/null)}
	[ -n "$base" ] || return 0
	git diff -U0 "$base" -- "$1" 2>/dev/null | grep '^+' | grep -v '^+++' | cut -c2-
}

# gate_lib_file ROOT NAME: ROOT/scripts/gatelib/NAME, the published home
# of gate-needs.txt and xo-closure.txt (#1238: publish.sh drops
# scripts/lead/, and the public gate.yml failed reading this file there);
# ROOT/scripts/lead/NAME for a tree from before the move, so an installed
# gatelib.sh still finds the table in an older worktree.
gate_lib_file() {
	if [ -f "$1/scripts/gatelib/$2" ] || [ ! -f "$1/scripts/lead/$2" ]; then
		echo "$1/scripts/gatelib/$2"
	else
		echo "$1/scripts/lead/$2"
	fi
}

# gate_table_steps LIGHT: the checks scripts/gatelib/gate-needs.txt's rows
# require of the changed files on stdin (no `_test.xo`), one word each;
# LIGHT 1 leaves out the full set's rows (GATELIB_NEEDS names another
# table, for tests).
gate_table_steps() {
	local light=$1 root t files step set paths added f
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	t=${GATELIB_NEEDS:-$(gate_lib_file "$root" gate-needs.txt)}
	[ -f "$t" ] || return 0
	files=$(grep -v '_test\.xo$' | grep . || true)
	[ -n "$files" ] || return 0
	grep -vE '^[[:space:]]*(#|$)' "$t" | tr -s '\t' '\t' | while IFS=$'\t' read -r step set paths added _; do
		[ "$set" = full ] && [ "$light" = 1 ] && continue
		echo "$files" | grep -qE "$paths" || continue
		if [ "$added" = - ]; then
			echo "$step"
			continue
		fi
		for f in $(echo "$files" | grep -E "$paths"); do
			if gate_added "$f" | grep -cE "$added" >/dev/null; then
				echo "$step"
				break
			fi
		done
	done
}

# gate_stale_goldens: the golden tests a std change may have made stale
# (#435, owner 2026-11-19: 31e41f6d0 changed a std/sql message and left
# the native_sql (llvm) and sql_decode (gen) goldens expecting the old one;
# the module-only gate ran neither). It reads the string literals that the
# diff from GATE_DIFF_BASE (else the merge base of HEAD and origin/main) to
# the work tree removes from std/ (.xo outside std/changes, not _test.xo;
# std/rt/*.go), cut at interpolations (${...}), format verbs (%v) and
# escapes, keeps the pieces of 8 or more characters with two words (one
# word, "deadline", matched 4 unrelated goldens in a 2026-11-19 sweep of
# 80 std commits) that no
# added line of the diff still has, and looks for each in every
# want*.txt under internal/ and test/ (GATELIB_ROOT, else the git top
# level). One "PKG TEST/NAME" line a hit, sorted: an internal/llvm golden
# is internal/llvm's TestGolden and internal/arm64's TestGoldenRun (it
# runs the same programs), an internal/llvm testgolden (an `xo test`
# golden) internal/llvm's TestGoldenXoTest; a want.txt elsewhere is printed as "- PATH" (no test to
# name; gate_required_steps ignores it). GATE_STALE_WHY=1 also writes
# each hit's file and the first removed string it expects to stderr.
# gate_module_goldens BASE: the internal/llvm goldens (one name a line)
# whose programs `use std/M` for a std module M the diff from BASE to
# the work tree changes (std/M.xo, std/M/, std/native/M.xo; not _test.xo, not
# std/changes). #561, 2026-11-20: 42418b18d changed std/yaml's decode
# errors, which spell a type name the code composes, so no removed string
# matched (gate_stale_goldens) and the llvm goldens yaml_derive and
# time_civil_codecs broke on main. GATELIB_ROOT, else the git top level.
gate_module_goldens() {
	local root m
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	gate_changed_std_mods "$1" | while read -r m; do
		grep -lE "^[[:space:]]*use std/$m([[:space:]]|\$)" "$root"/internal/llvm/testdata/golden/*/*.xo 2>/dev/null
	done | awk -F/ '{print $(NF-1)}' | sort -u
}

# gate_changed_std_mods BASE: the std modules M (std/M.xo, std/M/,
# std/native/M.xo; not _test.xo, not std/changes) the diff from BASE to
# the work tree changes, one a line. GATELIB_ROOT, else the git top level.
gate_changed_std_mods() {
	local root f m
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	git -C "$root" diff --name-only "$1" -- std/ | while read -r f; do
		case $f in
		std/changes/*|*_test.xo) continue ;;
		std/native/*.xo) m=${f#std/native/}; m=${m%.xo} ;;
		std/*/*) m=${f#std/}; m=${m%%/*} ;;
		std/*.xo) m=${f#std/}; m=${m%.xo} ;;
		*) continue ;;
		esac
		echo "$m"
	done | grep -E '^[a-z0-9_]+$' | sort -u
}

# gate_module_evals BASE: the test/release-eval programs (directory names)
# whose .xo files `use std/M` for a std module M the diff from BASE
# changes (task #2388, lead #2418: #2356's SqlErr.Server change broke
# test/release-eval/35-sql-more, found only by the 0.64.1 release eval).
gate_module_evals() {
	local root m
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	gate_changed_std_mods "$1" | while read -r m; do
		grep -lE "^[[:space:]]*use std/$m([[:space:]]|\$)" "$root"/test/release-eval/*/*.xo 2>/dev/null
	done | awk -F/ '{print $(NF-1)}' | sort -u
}

# gate_module_hits: gate_module_goldens from GATE_DIFF_BASE (else the
# merge base of HEAD and origin/main) as gate_stale_goldens prints its
# hits ("./internal/llvm TestGolden/NAME" and "./internal/arm64
# TestGoldenRun/NAME"), when there are 1 to GATE_MODULE_GOLDENS_MAX (24)
# of them (#562, 2026-11-20: 42418b18d's std/yaml message change broke 2
# of the 3 goldens that use std/yaml, and no push check ran them). More
# (std/http: 138, std/json: 62) are not run (mainsmall runs them on main
# within 2 h) but each is checked: one "xocheck
# internal/llvm/testdata/golden/NAME" line a golden, which staleref runs
# as `xo check` (task #2388: 885fc8d150 changed std/sql, which 27 goldens
# use, and broke sql_prepare's build unseen; checking the 27 takes about
# 4 s). First, an "xocheck test/release-eval/NAME" line for each
# release-eval program using a changed module (gate_module_evals).
gate_module_hits() {
	local b n g
	b=${GATE_DIFF_BASE:-$(git merge-base HEAD origin/main 2>/dev/null)}
	[ -n "$b" ] || return 0
	# every release-eval program using a changed module is checked, at any
	# count (a check is about half a second; lead #2418)
	gate_module_evals "$b" | while read -r g; do
		echo "xocheck test/release-eval/$g"
	done
	g=$(gate_module_goldens "$b")
	n=$(echo "$g" | grep -c .)
	[ "$n" -ge 1 ] || return 0
	if [ "$n" -gt "${GATE_MODULE_GOLDENS_MAX:-24}" ]; then
		echo "$g" | while read -r g; do
			echo "xocheck internal/llvm/testdata/golden/$g"
		done
		return 0
	fi
	echo "$g" | while read -r g; do
		echo "./internal/arm64 TestGoldenRun/$g"
		echo "./internal/llvm TestGolden/$g"
	done
}

# gate_std_iface_changed: "FILE NAME" for each std interface (`interface
# NAME {` or `pub interface NAME {` in a std .xo file, not a _test.xo or
# std/changes) the diff from GATE_DIFF_BASE (else the merge base of HEAD
# and origin/main) to the work tree changes: a method (`fn` line, spaces
# folded) added, removed or changed, or the interface removed. A new
# interface breaks nothing and is not named. GATELIB_ROOT, else the git
# top level (task #2388).
gate_std_iface_changed() {
	local base root
	base=${GATE_DIFF_BASE:-$(git merge-base HEAD origin/main 2>/dev/null)}
	[ -n "$base" ] || return 0
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	git -C "$root" diff --name-only "$base" -- 'std/*.xo' ':(exclude)std/changes' ':(exclude)*_test.xo' 2>/dev/null |
		python3 -c '
import re, subprocess, sys
root, base = sys.argv[1], sys.argv[2]
start = re.compile(r"^(?:pub\s+)?interface\s+([A-Za-z_]\w*)")
def ifaces(text):
    out, cur = {}, None
    for ln in text.splitlines():
        if cur is None:
            m = start.match(ln)
            if m:
                cur = m.group(1)
                out[cur] = set()
            continue
        if ln.startswith("}"):
            cur = None
            continue
        t = ln.strip()
        if t.startswith("fn "):
            out[cur].add(re.sub(r"\s+", " ", t))
    return out
for f in sys.stdin.read().split():
    old = subprocess.run(["git", "-C", root, "show", base + ":" + f], capture_output=True, text=True)
    if old.returncode != 0:
        continue
    try:
        new = open(root + "/" + f).read()
    except OSError:
        new = ""
    a, b = ifaces(old.stdout), ifaces(new)
    for name in sorted(a):
        if a[name] != b.get(name):
            print(f + " " + name)
' "$root" "$base"
}

gate_stale_goldens() {
	local base root
	base=${GATE_DIFF_BASE:-$(git merge-base HEAD origin/main 2>/dev/null)}
	[ -n "$base" ] || return 0
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	git diff -U0 --no-color "$base" -- 'std/*.xo' 'std/rt/*.go' ':(exclude)std/changes' ':(exclude)*_test.xo' 2>/dev/null |
		python3 -c '
import os, re, subprocess, sys
root = sys.argv[1]
lit = re.compile(r"\"((?:[^\"\\\n]|\\.)*)\"")
cut = re.compile(r"\$\{[^}]*\}|%[-+# 0-9.*]*[a-zA-Z]|\\[nrt0abfv]|\\x[0-9a-fA-F]{2}|\\u\{?[0-9a-fA-F]+\}?")
def pieces(line):
    out = set()
    for m in lit.finditer(line):
        for p in cut.split(m.group(1)):
            p = p.replace("\\\"", "\"").replace("\\\\", "\\").strip()
            if len(p) >= 8 and re.search(r"[A-Za-z]{2,}\s+\S*[A-Za-z]", p):
                out.add(p)
    return out
removed, added = set(), []
# per std file, its hunks that add or remove lines: (old start, old count,
# net lines), so a golden naming std/FILE.xo:LINE past one is stale
# (22469514c1 moved region.xo by two lines; region_fault failed only in
# the 5am ctier, task #2430)
hunk = re.compile(r"^@@ -(\d+)(?:,(\d+))? \+\d+(?:,(\d+))? @@")
shifts, cur = {}, None
for l in sys.stdin:
    if l.startswith("diff --git "):
        cur = l.split(" b/", 1)[1].strip() if " b/" in l else None
        continue
    if l.startswith("---") or l.startswith("+++"):
        continue
    m = hunk.match(l)
    if m:
        a = int(m.group(1)); b = int(m.group(2) or "1"); d = int(m.group(3) or "1")
        if cur and cur.endswith(".xo") and b != d:
            shifts.setdefault(cur, []).append((a, b, d - b))
        continue
    if l.startswith("-"):
        removed |= pieces(l[1:])
    elif l.startswith("+"):
        added.append(l[1:])
alltext = "\n".join(added)
removed = sorted(p for p in removed if p not in alltext)
if not removed and not shifts:
    sys.exit(0)
posre = re.compile(r"(std/[A-Za-z0-9_/]+\.xo):(\d+):")
def moved(text):
    for m in posre.finditer(text):
        hs = shifts.get(m.group(1))
        if not hs:
            continue
        n, net = int(m.group(2)), 0
        for a, b, dl in hs:
            # a pure insertion (b == 0) after old line a; else lines a..a+b-1
            if (a + b - 1 if b else a) < n:
                net += dl
        if net:
            return "%s:%s" % (m.group(1), m.group(2))
    return None
files = subprocess.run(["git", "-C", root, "ls-files", "--", "internal/*want*.txt", "test/*want*.txt"],
                       capture_output=True, text=True).stdout.split()
hits = set()
for f in files:
    try:
        text = open(os.path.join(root, f), encoding="utf-8", errors="replace").read()
    except OSError:
        continue
    why = [p for p in removed if p in text]
    mv = moved(text) if shifts else None
    if mv:
        why.append(mv)
    if not why:
        continue
    if os.environ.get("GATE_STALE_WHY") == "1":
        sys.stderr.write("staleref: %s expects %r\n" % (f, why[0]))
    m = re.match(r"internal/llvm/testdata/(golden|testgolden)/([^/]+)/[^/]*$", f)
    if m and m.group(1) == "golden":
        hits.add("./internal/llvm TestGolden/" + m.group(2))
        hits.add("./internal/arm64 TestGoldenRun/" + m.group(2))
    elif m:
        hits.add("./internal/llvm TestGoldenXoTest/" + m.group(2))
    else:
        hits.add("- " + f)
for h in sorted(hits):
    print(h)
' "$root"
}

# gate_closure_files: the changed files on stdin that compiler/xo builds
# from, one a line: compiler/ (but macho, wasm and _test.xo files),
# std/native, std/llrt, and the std files of scripts/gatelib/xo-closure.txt
# (under GATELIB_ROOT, else the git top level). The selfbuild rule above
# and pushq's closure holds (xw hold closure, #64) both read it.
gate_closure_files() {
	local root cl
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	cl=$(gate_lib_file "$root" xo-closure.txt)
	grep -v '_test\.xo$' | grep . | while IFS= read -r f; do
		case $f in
		compiler/macho/* | compiler/wasm/*) ;;
		compiler/* | std/native/* | std/llrt/*) echo "$f" ;;
		*) [ -f "$cl" ] && grep '^std/' "$cl" | grep -qxF "$f" && echo "$f" ;;
		esac
	done
	return 0
}

# gate_stdfast_test_mod NAME: the --std-module argument of `xo test` for
# the std module NAME. Qualified, since a bare name is ambiguous once
# std/native has a module of the same name (the cbor gate, 2026-11-15:
# "--std-module=cbor is ambiguous: native/cbor or std/cbor").
gate_stdfast_test_mod() {
	echo "std/$1"
}

# gate_stdfast_native_test M: "native/M" when std/native/M_test.xo exists
# (in the work tree at GATELIB_ROOT or the current directory). Those tests
# are module native/M's, which `xo test --std-module=std/M` does not run:
# before task #1317 stdfast ran std/http's (none) for a change to
# std/native/http_test.xo, and std/cbor's 16 but never native/cbor's 3.
gate_stdfast_native_test() {
	[ -f "${GATELIB_ROOT:-.}/std/native/$1_test.xo" ] && echo "native/$1"
	return 0
}

# gate_stdfast_check OS ARCH: the --check flag of stdfast's second pass
# (task #350, class guard 1 of notes/lead/class-guards-2026-11-18.md:
# about 30 past fixes were a use after free, an early release or an
# overrun): the module's tests again under --check=free,guard where the
# native backend runs them (decision 0638: not wasm, the Go backend or
# LLVM); nothing elsewhere, or with XO_GATE_STDFAST_CHECK=0
gate_stdfast_check() {
	[ "${XO_GATE_STDFAST_CHECK:-1}" = 0 ] && return 0
	case "$1/$2" in
	linux/arm64|linux/aarch64|darwin/arm64|linux/amd64|linux/x86_64|darwin/amd64|darwin/x86_64) echo "--check=free,guard" ;;
	esac
}

# gate_stdfast_tests M SFB LOGS: stdfast's runs of std module M's own
# tests with $XO_CLI, one line each on stdout, logs in LOGS; status 1 on
# a failure. --since=SFB (decision 0701, #251): only the tests the change
# reaches, and a module whose inputs are unchanged replays its stored run
# (no --count=1, which bypassed xo's run cache). A test that declares
# `uses` is skipped without --real, so when the plain run skipped any
# (gate_stdfast_real) a second run with --real runs them: before task
# #750 every std/pty, proc and clock test was skipped on the pass/fail
# host (21 of 21 in #739's gate), and a read that failed EBADF after a
# close in another task, 3 of 3 by hand with --real, passed the gate
# (gotchas/stdfast-skips-real-tests.md). Then the same tests under
# --check=free,guard (gate_stdfast_check, task #350; with --real when
# the real run ran): a use after free or an overrun the plain run
# survives faults there.
gate_stdfast_tests() {
	local m=$1 sfb=$2 logs=$3 tm r t
	tm=${4:-$(gate_stdfast_test_mod "$m")}
	# a native pass (TM native/M) logs and prints under its own name, a
	# nested module (term/vt) under its name with a dash (#2407)
	if [ -n "${4:-}" ]; then m=$(echo "$tm" | tr / -); else m=$(gate_stdfast_log_name "$m"); fi
	if "$XO_CLI" test --since="$sfb" --std-module="$tm" >"$logs/stdfast-$m.txt" 2>&1; then
		echo "stdfast $m: $(tail -1 "$logs/stdfast-$m.txt")"
	else
		echo "stdfast $m: FAIL ($logs/stdfast-$m.txt: $(grep -m1 -- '--- FAIL' "$logs/stdfast-$m.txt"))"
		return 1
	fi
	r=$(gate_stdfast_real "$logs/stdfast-$m.txt")
	if [ -n "$r" ]; then
		if "$XO_CLI" test --since="$sfb" "$r" --std-module="$tm" >"$logs/stdfast-real-$m.txt" 2>&1; then
			echo "stdfast $m $r: $(tail -1 "$logs/stdfast-real-$m.txt")"
		else
			echo "stdfast $m $r: FAIL ($logs/stdfast-real-$m.txt: $(grep -m1 -- '--- FAIL' "$logs/stdfast-real-$m.txt"))"
			return 1
		fi
	fi
	t=$(gate_stdfast_check "$(uname -s | tr A-Z a-z)" "$(uname -m)")
	[ -n "$t" ] || return 0
	if "$XO_CLI" test --since="$sfb" "$t" ${r:+"$r"} --std-module="$tm" >"$logs/stdfast-check-$m.txt" 2>&1; then
		echo "stdfast $m $t${r:+ $r}: $(tail -1 "$logs/stdfast-check-$m.txt")"
	else
		echo "stdfast $m $t${r:+ $r}: FAIL ($logs/stdfast-check-$m.txt: $(grep -m1 -E -- '--- FAIL|^fault: |xo leakcheck' "$logs/stdfast-check-$m.txt"))"
		return 1
	fi
}

# gate_stdfast_real LOG: "--real" when the xo test run that wrote LOG
# skipped tests that declare `uses` (its summary: "N uses clock, proc:
# run with --real"); XO_GATE_STDFAST_REAL=0 turns it off
gate_stdfast_real() {
	[ "${XO_GATE_STDFAST_REAL:-1}" = 0 ] && return 0
	grep -qE '[0-9]+ uses [^:]*: run with --real' "$1" 2>/dev/null && echo "--real"
	return 0
}

# gate_evidence_dirs: the evidence program directories the changed files
# on stdin touch (std/evidence/MODULE/{stress,scaling,interop}), one a
# line, for gate step evidence (task #2019: ds-1's grpc scaling twin, a
# main.go, a go.mod and a marker in main.xo, got no step from --needs, so
# offload-gate refused "no steps" and --docs refused the code). A row's
# .md is not code and names none.
gate_evidence_dirs() {
	# a nested module's too: std/evidence/term/vt/stress (#2407)
	sed -nE 's#^(std/evidence/([^/]+/)?[^/]+/(stress|scaling|interop))/.*#\1#p' | sort -u
}

# gate_stdfast_mods: the std modules the changed files on stdin touch
# (std/NAME.xo, std/NAME_test.xo, std/NAME/...), one a line, for `xo test
# --std-module=NAME` (gate step stdfast), on compiler/xo's closure or off
# it: before task #1269 a closure module was left out, so a push of
# std/netip_test.xo alone (#1263, b0c45ba17a) ran no netip test in its
# gate (a closure file still adds selfbuild and seedbuild). A file under
# std/native or std/native/llrt counts for the modules it serves
# (gate_stdfast_native_mods) off the closure only: before task #752 a
# change to std/native/llrt/ptyos.xo alone (#739) ran no std/pty test in
# any gate. std/llrt, std/rt, the change logs and the evidence count for
# none.
# gate_corpus_dirs: the internal/stdtest corpus directories the changed
# files on stdin add or edit, one name a line. Their files are all
# _test.xo, so gate_stdfast_mods never named them and a corpus-only change
# required no step: the gate needed OFFGATE_EXTRA to run TestStdCorpora
# (task #1618, ds-2's report, lead 2026-12-06). stdfast runs them.
gate_corpus_dirs() {
	sed -n 's#^internal/stdtest/testdata/corpus/\([^/][^/]*\)/.*#\1#p' | sort -u
}

gate_stdfast_mods() {
	local f root cl n
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	cl=$(gate_lib_file "$root" xo-closure.txt)
	while read -r f; do
		case $f in
		std/native/*.xo)
			# a module a native file names is skipped on the closure
			# (selfbuild covers it), but not for a test file: before
			# task #1317 a change to std/native/http_test.xo alone
			# (#1316, 2437841fa5) ran no http test in any gate
			case $f in
			*_test.xo) gate_stdfast_native_mods "$root" "$f" ;;
			*)
				gate_stdfast_native_mods "$root" "$f" | while read -r f; do
					[ -f "$cl" ] && grep -qxF "std/$f.xo" "$cl" && continue
					echo "$f"
				done
				;;
			esac
			continue
			;;
		std/native/* | std/llrt/* | std/rt/* | std/changes/* | std/evidence/*) continue ;;
		std/*.xo | std/*/*) ;;
		*) continue ;;
		esac
		f=${f#std/}
		# a nested module std/DIR/NAME.xo beside its parent std/DIR.xo
		# (check's std_module_path, term/vt) is its own module (#2407)
		case $f in
		*/*/*) ;;
		*/*.xo)
			n=${f%.xo}; n=${n%_test}
			if [ -f "$root/std/$n.xo" ] && [ -f "$root/std/${n%%/*}.xo" ]; then
				echo "$n"
				continue
			fi
			;;
		esac
		f=${f%%/*}; f=${f%.xo}; f=${f%_test}
		echo "$f"
	done | sort -u
}

# gate_stdfast_log_name M: module M's name in stdfast's log files, a
# nested module's slash a dash (term/vt: stdfast-term-vt.txt, #2407)
gate_stdfast_log_name() {
	echo "$1" | tr / -
}

# gate_stdfast_native_mods ROOT FILE: the std modules a std/native file
# serves. std/native/NAME.xo (or NAME_native.xo, NAME_test.xo) is std
# module NAME's native side when std/NAME.xo exists; std/native/rt*.xo,
# sys_*.xo and prelude are everyone's and name none. A runtime file
# std/native/llrt/X.xo serves the modules whose std/NAME.xo or
# std/native/NAME.xo says `use native/llrt/X` (llrt files that only other
# llrt files use name none), and none when more than
# GATE_STDFAST_LLRT_MAX (4) do: raw, sysio, poll and pool reach a third of
# std, which the tier on main runs.
gate_stdfast_native_mods() {
	local root=$1 f=$2 n imp m out=""
	case $f in
	std/native/llrt/*/*) return 0 ;;
	std/native/llrt/*.xo)
		n=${f#std/native/llrt/}; n=${n%.xo}
		for imp in $(grep -lE "^use native/llrt/$n\$" "$root"/std/*.xo "$root"/std/native/*.xo 2>/dev/null); do
			m=$(gate_stdfast_native_name "$root" "${imp#"$root"/}")
			[ -n "$m" ] && out="$out$m
"
		done
		out=$(printf '%s' "$out" | sort -u)
		[ -n "$out" ] || return 0
		[ "$(printf '%s\n' "$out" | wc -l)" -le "${GATE_STDFAST_LLRT_MAX:-4}" ] && printf '%s\n' "$out"
		return 0
		;;
	esac
	gate_stdfast_native_name "$root" "$f"
}

# gate_stdfast_native_name ROOT FILE: the std module NAME a file
# std/NAME.xo or std/native/NAME.xo is part of ("" for a shared one)
gate_stdfast_native_name() {
	local n
	case $2 in
	std/native/*/*) return 0 ;;
	std/native/*.xo) n=${2#std/native/} ;;
	std/*/*) return 0 ;;
	std/*.xo) n=${2#std/} ;;
	*) return 0 ;;
	esac
	n=${n%.xo}; n=${n%_test}; n=${n%_native}
	case $n in rt | rt?* | sys_* | prelude) return 0 ;; esac
	[ -f "$1/std/$n.xo" ] && echo "$n"
	return 0
}

# gate_changed_std_tests: the std test files (std/**/*_test.xo) on stdin,
# the changed paths of a push, that the work tree has, one a line: each
# runs once on wasm (gate step stdwasmnew, #579). New ones only until task
# #2387: an edited test file (dc6238b0f4's std/term_test.xo, the first
# test calling hold_input) broke its module's wasm build and reached main;
# only the changed modules run, so the cost stays the push's own
gate_changed_std_tests() {
	local f root
	# a path is the checkout's (GATELIB_ROOT, else the git top level), not
	# the caller's directory: TestGateStepsShared runs from internal/repotest
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	while read -r f; do
		case $f in std/*_test.xo) ;; *) continue ;; esac
		[ -f "${root:-.}/$f" ] || continue
		echo "$f"
	done
}

# gate_seed_check SEED WT LOG: the seed's check of WT's compiler/xo with
# WT's std, as internal/xotool CheckXo runs it before every build of xo
# from a seed (and the seed cut's -short with it): `XO_STD=WT/std SEED
# check WT/compiler/xo`, output to LOG, its exit status. It reads all of
# std/native, where gate.sh's seedbuild builds only compiler/xo's import
# closure: b66a5e133's `uses sync` in std/native passed seedbuild and
# broke main's build from the 0.51.1 seed (lead, 2026-11-15, #57).
gate_seed_check() {
	(cd "$2" && XO_STD="$2/std" "$1" check "$2/compiler/xo") >"$3" 2>&1
}

# gate_vetcost_new JSON STD ALLOW: the cost notes in `xo vet --json
# --cost --std-module=M`'s output JSON that ALLOW
# (cmd/xo/testdata/vetcost-std-allow.txt) does not list, one a line as
# "FILE:LINE: CODE (to allow it: KEY<TAB><reason>)"; exit 1 when there
# is one or the module had check errors (vet then lowers nothing, so it
# notes nothing), 2 when JSON does not parse. TestVetCostStd's rule (owner,
# 2026-11-15, the stdfast push set): codes XO0913, XO0914, XO0915, an
# allowed note keyed by FILE<TAB>CODE<TAB>its source line trimmed (STD
# is the std root the line is read from). Stale allow lines are left to
# TestVetCostStd, which sees every module.
gate_vetcost_new() {
	python3 - "$1" "$2" "$3" <<'EOF'
import json, os, sys
js, std, allow = sys.argv[1:]
try:
    with open(js) as f:
        res = json.load(f)
except (OSError, ValueError) as e:
    print("gate_vetcost_new: %s: %s" % (js, e))
    sys.exit(2)
keys = set()
with open(allow) as f:
    for l in f:
        l = l.rstrip("\n")
        if l.strip() and not l.startswith("#"):
            keys.add("\t".join(l.split("\t")[:3]))
def line(path, n):
    try:
        with open(path, encoding="utf-8", errors="replace") as f:
            ls = f.read().split("\n")
    except OSError:
        return ""
    return ls[n - 1].strip() if 1 <= n <= len(ls) else ""
bad, seen = [], set()
if res.get("check_errors"):
    bad.append("%d check errors: vet --cost lowered nothing (xo check the module)" % res["check_errors"])
for d in res.get("diagnostics") or []:
    if d.get("code") not in ("XO0913", "XO0914", "XO0915"):
        continue
    sp = d.get("span") or {}
    f, n = sp.get("file", ""), sp.get("line", 0)
    if not f.startswith("std/"):
        continue
    key = "%s\t%s\t%s" % (f, d["code"], line(os.path.join(std, f[len("std/"):]), n))
    if key in keys or key in seen:
        continue
    seen.add(key)
    bad.append("%s:%d: %s (to allow it: %s\t<reason>)" % (f, n, d["code"], key))
for b in bad:
    print(b)
sys.exit(1 if bad else 0)
EOF
}

# gate_stdfast_ok FILES: true when every changed file (one a line on
# stdin) is in the std fast lane: std/ outside std/native, std/llrt and
# std/rt, and off compiler/xo's closure, or a file that makes nothing
# (Markdown, knowledgebase/, std/changes/); prints the first that is not
gate_stdfast_ok() {
	local f root cl any=0
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	cl=$(gate_lib_file "$root" xo-closure.txt)
	while read -r f; do
		[ -n "$f" ] || continue
		case $f in
		*.md | knowledgebase/* | std/changes/*) continue ;;
		std/native/* | std/llrt/* | std/rt/*) echo "$f"; return 1 ;;
		std/*)
			if [ -f "$cl" ] && grep -qxF "$f" "$cl"; then echo "$f (compiler/xo reads it)"; return 1; fi
			any=1 ;;
		*) echo "$f"; return 1 ;;
		esac
	done
	[ "$any" = 1 ] || { echo "(no std file changed)"; return 1; }
}

# gate_fieldgen_files: the files holding a generated block, one a line,
# read from TestFieldGeneratorsInSync's table ({"GEN", "FILE"} entries of
# internal/llvm/fieldgen_test.go, under GATELIB_ROOT, else the git top
# level of the current directory), so a new generator needs no edit here.
gate_fieldgen_files() {
	local root t
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	t=$root/internal/llvm/fieldgen_test.go
	[ -f "$t" ] || return 0
	sed -nE 's/^[[:space:]]*\{"[A-Za-z0-9_]+", "([^"]+)"\},?[[:space:]]*$/\1/p' "$t"
}

# gate_plan REQUIRED NAMED...: the proving checks a gate runs: the
# required ones (gate_required_steps' words, one argument) and every
# named one among them, each once, in the order codegen wasm cross
# selfbuild seedbuild fieldgen. A named check always runs, required or not.
gate_plan() {
	gate_order "$@"
}

# gate_missing RAN: the checks the changed files on stdin require that
# RAN (PUSHQ_RAN's words; commas, semicolons and parentheses separate
# them too) does not name.
gate_missing() {
	local ran need="" s
	ran=" $(echo "$1" | tr ',;()' '    ') "
	for s in $(gate_required_steps); do
		case "$ran" in *" $s "*) ;; *) need="$need $s" ;; esac
	done
	echo $need
}

# --- pushq.sh's content rules (#140): checks of what a change says, not
# only the paths it touches. Each prints what it refuses, nothing when
# the change passes.

# gate_adr_proposed REV: the decisions the commit messages on stdin cite
# ("decision NNNN", "decisions NNNN", "ADR NNNN") whose file in REV's tree
# says Status: Proposed (lead, 2026-11-16: code landed before its ADR was
# accepted, 0667 on 2026-11-15 and 0679's readers). One "NNNN" a line.
gate_adr_proposed() {
	local rev=$1 n f st
	grep -oiE '\b(decisions?|ADR)[[:space:]]+[0-9]{4}\b' | grep -oE '[0-9]{4}' | sort -u | while read -r n; do
		f=$(git ls-tree --name-only "$rev" knowledgebase/decisions/ 2>/dev/null | grep -E "/$n-[^/]*\.md$" | head -1)
		[ -n "$f" ] || continue
		st=$(git show "$rev:$f" 2>/dev/null | grep -m1 -iE '^(\*\*)?status' || true)
		echo "$st" | grep -qiE 'proposed' && ! echo "$st" | grep -qiE 'accepted' && echo "$n"
	done
	return 0
}

# gate_changelog_frozen BASE REV: the released sections of CHANGELOG.md
# ("## vX.Y.Z" headings) whose text differs between BASE and REV, one
# heading a line (lead, 2026-11-13: c50c071c1 rewrote the v0.51.0 line;
# a later change gets a new Unreleased line). A REV that adds a release
# heading (a release cut moves Unreleased under it) is not checked.
gate_changelog_frozen() {
	python3 - "$1" "$2" <<'EOF'
import re, subprocess, sys
def text(rev):
    r = subprocess.run(["git", "show", rev + ":CHANGELOG.md"], capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""
def sections(t):
    out, cur = {}, None
    for l in t.split("\n"):
        if l.startswith("## "):
            cur = l.strip()
            out[cur] = []
        elif cur:
            out[cur].append(l)
    return {k: "\n".join(v).strip() for k, v in out.items() if re.match(r"## v\d", k)}
a, b = sections(text(sys.argv[1])), sections(text(sys.argv[2]))
if set(b) - set(a):
    sys.exit(0)
for k in a:
    if b.get(k) != a[k]:
        print(k)
EOF
}

# gate_breaking_unlogged BASE REV: the std change logs whose added lines
# mark a change Breaking while CHANGELOG.md gains no Breaking line (owner
# rule, CLAUDE.md; 86d7e28fa, 2026-11-11, landed with only its std log
# entry). One std/changes path a line.
gate_breaking_unlogged() {
	local f
	git diff -U0 "$1" "$2" -- CHANGELOG.md | grep '^+' | grep -v '^+++' | grep -c 'Breaking' >/dev/null && return 0
	git diff --name-only "$1" "$2" -- 'std/changes/*.md' | while read -r f; do
		git diff -U0 "$1" "$2" -- "$f" | grep '^+' | grep -v '^+++' | grep -q 'Breaking' && echo "$f"
	done
	return 0
}

# gate_std_unlogged BASE REV: the change logs a std change between BASE
# and REV leaves out (ADR 0765 step 4b, task #830). For each std module
# whose own files change (std/M.xo, std/M/, std/native/M.xo and
# M_native.xo; not tests, testdata, std/changes or std/evidence),
# `xo api-diff std/M BASE REV` (GATE_XO, default bin/xo): exit 1 (a
# body) or 2 (the surface) asks for an added line in std/changes/M.md
# (decision 0276), and a surface line that removes a declaration, takes
# its pub away or changes its signature asks for an added CHANGELOG.md
# line too. A module new in REV asks for its std/changes file. An
# api-diff that fails (exit 3, or an xo without api-diff) asks nothing.
# Prints "std/changes/M.md" or "CHANGELOG.md std/M: WHAT", one a line.
gate_std_unlogged() {
	local base=$1 rev=$2 xo=${GATE_XO:-bin/xo} m out rc cl
	git diff -U0 "$base" "$rev" -- CHANGELOG.md | grep '^+' | grep -cv '^+++' >/dev/null && cl=1 || cl=
	git diff --name-only "$base" "$rev" -- std | while read -r f; do
		case $f in
		std/changes/* | std/evidence/* | std/rt/* | std/llrt/* | std/native/llrt/* | *_test.xo | */testdata/*) continue ;;
		std/native/*_native.xo) f=${f#std/native/}; echo "${f%_native.xo}" ;;
		std/native/*.xo) f=${f#std/native/}; echo "${f%.xo}" ;;
		std/*.xo) f=${f#std/}; echo "${f%.xo}" ;;
		std/*/*) f=${f#std/}; echo "${f%%/*}" ;;
		esac
	done | sort -u | while read -r m; do
		# std/native/rt*.xo, sys_*.xo and the prelude serve no one module
		git cat-file -e "$rev:std/$m.xo" 2>/dev/null || git cat-file -e "$base:std/$m.xo" 2>/dev/null || continue
		git diff -U0 "$base" "$rev" -- "std/changes/$m.md" | grep '^+' | grep -cv '^+++' >/dev/null && logged=1 || logged=
		if ! git cat-file -e "$base:std/$m.xo" 2>/dev/null; then
			[ -n "$logged" ] || echo "std/changes/$m.md"
			continue
		fi
		out=$("$xo" api-diff "std/$m" "$base" "$rev" 2>/dev/null)
		rc=$?
		case $rc in
		1 | 2) [ -n "$logged" ] || echo "std/changes/$m.md" ;;
		*) continue ;;
		esac
		[ "$rc" = 2 ] && [ -z "$cl" ] && echo "$out" | grep -E '^surface .*: (removed|no longer pub|signature changed)$' | head -1 | sed "s|^surface |CHANGELOG.md std/$m: |"
	done
	return 0
}

# gate_corpus_mods: the scripts/stdcorpus -check arguments for the changed
# paths on stdin (lead, 2026-11-16: 4688f695e hand-edited a generated
# corpus and -check failed on main): a corpus directory's module, a std
# module that has a corpus directory, and "all" for a generator change
# (scripts/stdcorpus: one file can feed several corpora). One word a line.
# A module is named only when scripts/stdcorpus has a generator for it: a
# hand written corpus (std/ui's ui_test.xo) has none, and `stdcorpus
# -check ui` exits 2 "no corpus for" (lead, 2026-11-16, alert #4937:
# xo-16's std/ui pushes were refused).
gate_corpus_mods() {
	local root f m gens
	root=${GATELIB_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null)}
	gens=" $(gate_corpus_generators "$root" | tr '\n' ' ') "
	while read -r f; do
		m=""
		case $f in
		internal/stdtest/testdata/corpus/*/*) m=${f#internal/stdtest/testdata/corpus/}; m=${m%%/*} ;;
		scripts/stdcorpus/*) echo all ;;
		std/native/* | std/llrt/* | std/rt/* | std/changes/*) ;;
		std/*.xo)
			m=${f#std/}; m=${m%.xo}; m=${m%_test}
			[ -d "$root/internal/stdtest/testdata/corpus/$m" ] || m="" ;;
		esac
		[ -n "$m" ] && case $gens in *" $m "*) echo "$m" ;; esac
	done | sort -u
}

# gate_corpus_generators ROOT: the modules scripts/stdcorpus has a generator
# for (the keys of main.go's `var generators` map), one a line.
gate_corpus_generators() {
	sed -n '/^var generators = map/,/^}/p' "$1/scripts/stdcorpus/main.go" 2>/dev/null | sed -nE 's/^[[:space:]]*"([a-z0-9_]+)":.*/\1/p'
}

# gate_corpus_blame OWN LOG [MAINLOG]: the stale corpora of a
# `stdcorpus -check` output LOG that a push is to blame for, one module a
# line. OWN is gate_corpus_mods' words for the push's own diff (its rebase
# excluded): a stale corpus of a module in OWN is the push's; with "all"
# in OWN (a generator change), every stale corpus that MAINLOG (the same
# check on origin/main) does not list. A corpus already stale on main is
# reported, never refused: lead, 2026-11-16, installing #140 while main's
# corpora were stale refused every push until 08f11df18 regenerated them.
gate_corpus_blame() {
	local own=" $(echo $1) " m
	gate_corpus_stale <"$2" | while read -r m; do
		case "$own" in
		*" $m "*) echo "$m" ;;
		*" all "*) [ -n "${3:-}" ] && ! gate_corpus_stale <"$3" | grep -qxF "$m" && echo "$m" ;;
		esac
	done
	return 0
}

# gate_stdcov_blame LOG BASE: the TestStdAPICovered failures in LOG (go
# test output) that the change from BASE to HEAD is to blame for, one a
# line, as the test printed them (lead, 2026-11-16: main's stdcov had 80
# uncovered entries, so every std push's stdcov step failed on others'
# gaps). An uncovered declaration is the change's when its declaring line
# is among the lines the change adds to std/MOD.xo or std/native/MOD.xo;
# a stale allow.txt line is the change's when the change edits allow.txt.
# Any other failure of the test (a sweep that read the wrong tree, xo dev
# edges failing) is the change's too. Empty: every failure is main's.
gate_stdcov_blame() {
	local log=$1 base=$2 l mod sym name added
	# a base that does not resolve would blame every stale allow line and
	# no declaration: say so instead
	if ! git rev-parse -q --verify "${base:-none}^{commit}" >/dev/null 2>&1; then
		echo "stdcov blame: the base '${base}' is not a commit here: cannot tell main's failures from the change's"
		return 0
	fi
	grep -E '^[[:space:]]*stdcoverage_test\.go:[0-9]+: ' "$log" | sed -E 's/^[[:space:]]*stdcoverage_test\.go:[0-9]+: //' | while IFS= read -r l; do
		case $l in
		*" has no resolved call from a corpus or golden"*)
			sym=${l%% (*}; mod=${sym%%.*}; name=${sym##*.}
			added=$(git diff -U0 "$base" HEAD -- "std/$mod.xo" "std/native/$mod.xo" 2>/dev/null | grep '^+' | grep -v '^+++')
			echo "$added" | grep -qE "^\+[[:space:]]*pub[[:space:]]+(fn|struct|enum|const|trait|type|interface)[[:space:]].*\b$name\b" && echo "$l"
			;;
		*"allow.txt's "*" matches no uncovered declaration"*)
			git diff --quiet "$base" HEAD -- internal/stdcoverage/allow.txt 2>/dev/null || echo "$l"
			;;
		*) echo "$l" ;;
		esac
	done
	return 0
}

# gate_stdcov_note STEP LOG BASE: what prove_stdcov prints for a failed
# TestStdAPICovered. STEP is full()'s output for the step, LOG the test's
# output. When gate_stdcov_blame blames nothing, STEP is printed with its
# "stdcov: FAIL (LOG)" line and the --- FAIL lines replaced by one "stdcov:
# main's only" line, and the status is 0: no FAIL ( line, so an offload
# host does not keep the log as a failed step's (lead, 2026-11-16: the
# kept log of a passing ev115sse gate misled azure-1, then the lead).
# Otherwise STEP and the change's failures, status 1.
gate_stdcov_note() {
	local step=$1 log=$2 base=$3 b n
	b=$(gate_stdcov_blame "$log" "$base")
	n=$(grep -c 'stdcoverage_test.go:' "$log")
	if [ -z "$b" ]; then
		grep -v -e '^stdcov: FAIL (' -e '^[[:space:]]*--- FAIL' "$step"
		echo "stdcov: main's only: the $n failures are main's own, none on a declaration this change adds ($log)"
		return 0
	fi
	cat "$step"
	echo "stdcov: FAIL: $(echo "$b" | wc -l | tr -d ' ') of the $n failures are this change's:"
	echo "$b" | head -10 | cut -c1-200
	return 1
}

# gate_corpus_run LOG [MOD...]: `go run ./scripts/stdcorpus -check MOD...`
# with its output in LOG and its status. On the Mac it queues in heavy.sh's
# bulk class with HEAVY_DARWIN=1 (and HEAVY_NESTED=queue, so a gate's slot
# does not run it at once as a gate job) unless it already runs in a bulk
# job: the check is darwin only (the oracles read the Mac's module cache)
# and takes about 10 minutes, and agents ran it in the gate class (lead,
# 2026-11-16, alert #4771). Elsewhere, or with no heavy.sh, it runs here.
# GATE_HEAVY and GATE_OS replace heavy.sh and uname -s (tests).
# GATE_CORPUS_CLASS=gate queues it in the gate class instead: pushq's
# check (about a minute, a push waiting on it) never waits behind long
# bulk jobs (lead, 2026-11-17: a pre-pass waited 22 minutes behind Mac
# fuzz shards)
# (through beatrun.sh beside this file: a heartbeat line every
# GATE_BEAT_S (60) seconds, so xw's hang check reads the quiet check as
# alive; #147)
# GATE_RUN_ENV=CMD (pushq.sh: pushq-env.sh, task #376) wraps the check
gate_corpus_run() {
	local log=$1 h name rc b
	shift
	h=${GATE_HEAVY:-${XO_LEAD_DIR:-$HOME/xo-lead}/agents/heavy.sh}
	b=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/beatrun.sh
	# a missing helper says so, not "a corpus differs" (#1262)
	[ -x "$b" ] || { echo "gate_corpus_run: $b is missing, so stdcorpus -check did not run" >"$log"; return 2; }
	if [ "${GATE_OS:-$(uname -s)}" != Darwin ] || [ ! -x "$h" ] || { [ "${HEAVY_CLASS:-}" = bulk ] && [ -n "${XO_HEAVY_SLOT:-}" ]; }; then
		"$b" "${GATE_BEAT_S:-60}" ${GATE_RUN_ENV:+"$GATE_RUN_ENV"} go run ./scripts/stdcorpus -check "$@" >"$log" 2>&1
		return
	fi
	name=corpuscheck-$(basename "$(pwd)")-$$-${RANDOM:-0}
	# the wait for the queued job beats too, on the caller's stderr (its
	# gate log), so the waiting gate job is not read as quiet either
	local cls=${GATE_CORPUS_CLASS:-bulk}
	HEAVY_CLASS=$cls HEAVY_DARWIN=$([ "$cls" = bulk ] && echo 1) HEAVY_NESTED=queue "$b" "${GATE_BEAT_S:-60}" "$h" "$name" "$b" "${GATE_BEAT_S:-60}" ${GATE_RUN_ENV:+"$GATE_RUN_ENV"} go run ./scripts/stdcorpus -check "$@" 2>/dev/null | grep --line-buffered '^beatrun: heartbeat' >&2
	rc=${PIPESTATUS[0]}
	# heavy.sh writes the job's output to NAME-cmd.log beside it; its own
	# lines start "=== "
	grep -v '^=== ' "$(dirname "$h")/$name-cmd.log" >"$log" 2>/dev/null
	return $rc
}

# gate_corpus_stale: the modules a `stdcorpus -check` output on stdin
# calls stale ("stdcorpus: PATH is stale: run go run ./scripts/stdcorpus M")
gate_corpus_stale() {
	sed -nE 's/^stdcorpus: .* is stale: run go run \.\/scripts\/stdcorpus ([^ ]+).*$/\1/p' | sort -u
}

# gate_stale_check [DIR]: prints the gate's base (the merge-base of HEAD
# and origin/main), its age, and how far origin/main is ahead; fails (1)
# when origin/main has commits the base lacks that touch test inputs
# (anything but Markdown, knowledgebase/, docs/, scripts/lead/ and bench/)
# and the oldest of them landed GATE_STALE_MIN minutes ago or more
# (default 60: a commit that just landed is no reason to rebase). A gate
# on such a base fails on diffs main already fixed (lead, 2026-11-13,
# bottleneck 2: tier 74 and a timeperf gate failed on Go-oracle diffs
# fixed on main hours before). GATE_STALE_OK=1 gates anyway. A release or
# respin (HEAD on a rel-* or release-* branch, or with a "Version N"
# commit to std/VERSION that main lacks) is not checked.
gate_stale_check() {
	local d=${1:-.} main base now age total list n oldest lag short
	main=$(git -C "$d" rev-parse -q --verify origin/main) || return 0
	base=$(git -C "$d" merge-base HEAD "$main") || return 0
	# a release or respin gate is off main on purpose (lead, 2026-11-13:
	# rel-0510r at d039e43ba): HEAD on (or contained in) a rel-* or
	# release-* branch, or carrying a version commit main lacks
	if git -C "$d" for-each-ref --contains HEAD --format='%(refname:short)' refs/heads refs/remotes 2>/dev/null | grep -cE '(^|/)(rel|release)-' >/dev/null ||
		[ -n "$(git -C "$d" log --format=%h --grep='^Version [0-9]' "$base..HEAD" -- std/VERSION 2>/dev/null)" ]; then
		echo "release branch: stale check skipped"
		return 0
	fi
	short=$(git -C "$d" rev-parse --short "$base")
	now=$(date +%s)
	age=$(( (now - $(git -C "$d" log -1 --format=%ct "$base")) / 60 ))
	total=$(git -C "$d" rev-list --count "$base..$main")
	list=$(git -C "$d" log --format='%ct %h' "$base..$main" -- . ':(exclude)*.md' ':(exclude)knowledgebase' ':(exclude)docs' ':(exclude)scripts/lead' ':(exclude)bench')
	n=$(printf '%s' "$list" | grep -c .)
	echo "gate base: $short, committed $age min ago; origin/main is $total commits ahead ($n touching test inputs)"
	[ "$n" -gt 0 ] || return 0
	oldest=$(printf '%s\n' "$list" | awk '{print $1}' | sort -n | head -1)
	lag=$(( (now - oldest) / 60 ))
	[ "$lag" -ge "${GATE_STALE_MIN:-60}" ] || return 0
	if [ "${GATE_STALE_OK:-0}" = 1 ]; then
		echo "gate base: stale (main's oldest missing test-input commit landed $lag min ago); GATE_STALE_OK=1, gating anyway"
		return 0
	fi
	echo "gate base: STALE: origin/main has $n commits touching test inputs that $short lacks, the oldest landed $lag min ago; rebase (git rebase origin/main) and gate again, or GATE_STALE_OK=1"
	return 1
}

# gate_tree_kill PID: stops PID and every process under it (TERM, then
# KILL after 3 s for any left), from a `ps` snapshot of the parent links
# taken before and after the TERM (a child that went to init in between
# is in the first). Only for a PID the caller started and captured with
# $! (CLAUDE.md: never a name or a pattern, never a PID found by grep).
gate_tree_kill() {
	local root=$1 all p
	if [ -n "${ZSH_VERSION:-}" ]; then
		setopt local_options sh_word_split
	fi
	gate_tree_of() { ps -A -o pid= -o ppid= | awk -v r="$1" '
		{ par[$1] = $2 } END { want[r] = 1; n = 1
			while (n) { n = 0; for (p in par) if (!(p in want) && (par[p] in want)) { want[p] = 1; n = 1 } }
			for (p in want) print p }'; }
	all=$(gate_tree_of "$root")
	kill -TERM $all 2>/dev/null
	sleep 3
	all=$(printf '%s\n' $all $(for p in $all; do gate_tree_of "$p"; done) | sort -u)
	for p in $all; do kill -0 "$p" 2>/dev/null && kill -KILL "$p" 2>/dev/null; done
	return 0
}

# gate_wait_progress PID FILE SECS: waits for PID (a child of this shell)
# and returns its exit status, or, when FILE has not grown for SECS
# seconds while PID runs, stops PID's tree (gate_tree_kill) and returns
# 124. For a step whose output goes to FILE: a build that stalls prints
# nothing (lead, 2026-11-15, gate-failures-2026-11.md: 18 gates hit the
# offload ceiling with no xobuild line, where every finished xobuild took
# 302 s or less).
# gate_xobuild_fail FILE: the XOBUILD-FAIL line and the end of xobuild's
# output, so a log that only the job's own output reaches (the public
# gate.yml, whose artifact holds gate.log alone) shows why the build
# failed (task #1255: run 47249558773 said only "XOBUILD-FAIL (PATH)")
gate_xobuild_fail() {
	echo "XOBUILD-FAIL ($1; it ends:)"
	tail -n "${XO_GATE_XOBUILD_TAIL:-30}" "$1" 2>/dev/null | cut -c1-300 | sed 's/^/  /'
}

gate_wait_progress() {
	local pid=$1 f=$2 secs=$3 last=-1 size t
	t=$(date +%s)
	while kill -0 "$pid" 2>/dev/null; do
		size=$(wc -c <"$f" 2>/dev/null | tr -d ' ')
		if [ "${size:-0}" != "$last" ]; then last=${size:-0}; t=$(date +%s); fi
		if [ $(($(date +%s) - t)) -ge "$secs" ]; then
			gate_tree_kill "$pid"
			wait "$pid" 2>/dev/null
			return 124
		fi
		sleep 1
	done
	wait "$pid"
}

# gate_lane_pick ENV... < STATUS (#258, cost:lane-wait:pass2, 2026-11-17:
# 211 minutes of gate waits on host 2 while host 3 had room): of the host
# files given, the one whose heavyd lane has the shortest queue in
# `heavy.sh --status` (STATUS on stdin): the fewest waiting jobs less free
# slots, per slot; the first given wins a tie, so host 2 stays the default.
# Prints nothing when no given host has a lane in STATUS.
# A host that does not answer is never picked (#775, 2026-11-23 05:00:
# mainsmall picked host 4 for its empty queue while Docker was off, and
# failed sending the rev, alert 149496): candidates go best first, a lane
# STATUS marks DOWN is skipped, and the rest are probed in turn with
# GATE_LANE_PROBE ENV (default gate_lane_probe: offload.sh --has-free 1, a
# plain ssh bounded by its 10 s connect and 60 s timeouts); the first that
# exits 0 is printed, nothing when none does.
gate_lane_probe() {
	OFFLOAD_ENV=$1 "${XO_LEAD_DIR:-$HOME/xo-lead}/agents/offload.sh" --has-free 1 >/dev/null 2>&1 </dev/null
}
gate_lane_pick() {
	local st e down
	if [ -n "${ZSH_VERSION:-}" ]; then
		setopt local_options sh_word_split
	fi
	st=$(cat)
	down=" $(printf '%s\n' "$st" | gate_lanes_down | tr '\n' ' ') "
	for e in $(printf '%s\n' "$st" | gate_lane_rank "$@"); do
		case $down in *" $e "*) continue ;; esac
		"${GATE_LANE_PROBE:-gate_lane_probe}" "$e" && { echo "$e"; return 0; }
	done
	return 0
}
# gate_env_fallback ENV [ALT...] < STATUS (task #1461, 2026-12-04: the
# scheduled jobs pinned to host 2 failed while it was down from 7:30pm):
# ENV, a job's pinned host, unless STATUS (heavy.sh --status) marks its
# lane DOWN (or a VM lane stopped); then the first ALT (default the arm64
# pass hosts 2, 4 and 3) that is not ENV, not DOWN and answers
# GATE_LANE_PROBE; ENV again when none does (the job fails as before).
gate_env_fallback() {
	local pin=$1 st down e
	shift
	st=$(cat)
	down=" $(printf '%s\n' "$st" | gate_lanes_down | tr '\n' ' ') "
	case $down in *" $pin "*) ;; *)
		echo "$pin"
		return 0
		;;
	esac
	[ $# -gt 0 ] || set -- offload-arm64b.env offload-arm64d.env offload-arm64c.env
	for e in "$@"; do
		[ "$e" = "$pin" ] && continue
		case $down in *" $e "*) continue ;; esac
		"${GATE_LANE_PROBE:-gate_lane_probe}" "$e" && { echo "$e"; return 0; }
	done
	echo "$pin"
}
# gate_lane_rank ENV... < STATUS: gate_lane_pick's order, best first, one
# host file per line (no probe).
gate_lane_rank() {
	awk -v want=" $* " '
	function flush() {
		if (env != "" && index(want, " " env " ")) {
			free = slots - used
			score = (waiting - free) / slots
			if (!(env in got)) { got[env] = 1; m++; sc[m] = score; nm[m] = env }
		}
	}
	BEGIN { n = split(want, w, " "); for (i = 1; i <= n; i++) order[w[i]] = i }
	/^  [a-z0-9]+ \([0-9]+ slot/ {
		flush()
		env = ""; used = 0; waiting = 0
		slots = $2; sub(/\(/, "", slots)
		e = $NF; sub(/\)$/, "", e)
		if (e ~ /\.env$/) env = e
		next
	}
	/^    run / {
		for (i = 1; i <= NF; i++) if ($i == "slot") { s = $(i + 1); used += split(s, _, ",") }
		next
	}
	/^    wait / { waiting++ }
	END {
		flush()
		# best first; the first given wins a tie (insertion sort, few hosts)
		for (i = 2; i <= m; i++) for (j = i; j > 1 && (sc[j] < sc[j-1] || (sc[j] == sc[j-1] && order[nm[j]] < order[nm[j-1]])); j--) {
			t = sc[j]; sc[j] = sc[j-1]; sc[j-1] = t; t = nm[j]; nm[j] = nm[j-1]; nm[j-1] = t }
		for (i = 1; i <= m; i++) print nm[i]
	}
	'
}

# gate_lanes_down < STATUS (#693, 2026-11-22: l607i waited 10 minutes on
# host 2 and its reroute went to host 3, which was down, rc 2 "lost
# connection"): the host files of the lanes `heavy.sh --status` marks
# DOWN (heavyd's reach check) or stopped (an on-demand VM the lead has not
# started, #1410), one per line.
gate_lanes_down() {
	awk '
	/^  [a-z0-9]+ \([0-9]+ slot/ { e = $NF; sub(/\)$/, "", e); env = (e ~ /\.env$/) ? e : ""; next }
	/^    (DOWN |stopped \(on demand)/ { if (env != "" && !(env in seen)) { seen[env] = 1; print env } }
	'
}

# gate_lanes_held ENV... < STATUS (#345, 2026-11-18 15:25: irman waited
# 1h28m, peakfix and t326f queued behind t326's whole-lane hold of host 2
# while host 4 ran only no-lane evidence): exit 0 when the lane of every
# host file given is in `heavy.sh --status` (STATUS on stdin) and memory
# leases run on all its slots; 1 otherwise.
gate_lanes_held() {
	awk -v want=" $* " '
	function flush() {
		if (env != "" && index(want, " " env " ")) { seen[env] = 1; if (mem >= slots) held[env] = 1 }
	}
	/^  [a-z0-9]+ \([0-9]+ slot/ {
		flush()
		env = ""; mem = 0
		slots = $2; sub(/\(/, "", slots)
		e = $NF; sub(/\)$/, "", e)
		if (e ~ /\.env$/) env = e
		next
	}
	/^    run / && $3 == "memory" {
		for (i = 1; i <= NF; i++) if ($i == "slot") { s = $(i + 1); mem += split(s, _, ",") }
		next
	}
	END {
		flush()
		n = split(want, w, " ")
		if (n == 0) exit 1
		for (i = 1; i <= n; i++) if (!(w[i] in held)) exit 1
		exit 0
	}
	'
}

# gate_short STEP... (#345): exit 0 when the gate names steps and none of
# them needs the whole host or runs long (llvm, arm64, corpora-all, cmd,
# devllvm, sepcomp, riscv64, fp): selfbuild, seedbuild, a test or two, which fit one slot.
gate_short() {
	[ $# -gt 0 ] || return 1
	local s
	for s in "$@"; do
		case $s in llvm | arm64 | corpora-all | cmd | devllvm | sepcomp | riscv64 | fp) return 1 ;; esac
	done
	return 0
}

# gate_adds_pub_std BASE: exit 0 when the change since BASE adds a line
# starting `pub ` to a std source file (std/**/*.xo, not a _test.xo, not
# std/rt or testdata): a new or changed public declaration, which
# TestStdAPICovered wants a program to call (#269; the full sweep runs in
# the tier only since (private commit)). The awk reads the whole diff: an exit
# at the first match closed the pipe under git, whose SIGPIPE (141) made
# the pipeline fail under pushq's pipefail, and b6bc59ce71's four new
# std/ui functions skipped stdcoverage (#1510; 4 of 5 runs on its diff).
# A pipeline here or a caller's under pipefail never ends its reader early
# (grep -c, not grep -q, after a producer that can fill the pipe).
# An interface file (std/M.xo of a module std/merged.txt does not list)
# makes every top level declaration public with or without `pub`, as
# stdcoverage reads it: an added top level fn there counts too (4fce2696fe
# added csv.parse_bytes and Reader.read_bytes so, #1510). The awk runs
# in the C locale: macOS awk stops with rc 2 at a byte that is not UTF-8
# (4fce2696fe's diff carries \xff in a csv test), which read as no pub.
gate_adds_pub_std() {
	local merged
	merged=$(git show HEAD:std/merged.txt 2>/dev/null | sed -n 's|^[[:space:]]*std/\([^[:space:]]*\).*|\1|p' | tr '\n' ' ')
	git diff -U0 "$1" HEAD -- std 2>/dev/null | LC_ALL=C awk -v merged=" $merged " '
		/^\+\+\+ / {
			f = substr($0, 7); ok = (f ~ /^std\/.*\.xo$/ && f !~ /_test\.xo$/ && f !~ /^std\/rt\// && f !~ /\/testdata\//)
			iface = 0
			if (ok && f ~ /^std\/[^\/]+\.xo$/) { m = substr(f, 5, length(f) - 7); iface = index(merged, " " m " ") == 0 }
			next
		}
		ok && /^\+[ \t]*pub[ \t]/ { found = 1 }
		iface && /^\+fn[ \t(]/ { found = 1 }
		END { exit !found }'
}

# gate_stdcov_added LOG: the gap lines of stdcoverage -since's LOG
# ("MOD.[Type.]name (kind) has no resolved call ...") whose declaration the
# change adds: its name is a word of a `pub ` line the diff on stdin (git
# diff -U0 BASE HEAD -- std) adds to one of MOD's files. Exit 1 when one
# is printed. A gap already on main is not this push's (#272: a grpcreflect
# push was refused for 5 std/http gaps it did not touch).
gate_stdcov_added() {
	python3 -c '
import re, sys
added = {}
f = None
for l in sys.stdin:
    if l.startswith("+++ "):
        p = l[4:].strip()
        p = p[2:] if p.startswith("b/") else p
        m = re.match(r"std/(?:native/)?([A-Za-z0-9_]+)", p)
        f = m.group(1) if m and p.endswith(".xo") and not p.endswith("_test.xo") else None
        continue
    if f and re.match(r"\+\s*pub\s", l):
        added.setdefault(f, set()).update(re.findall(r"[A-Za-z_][A-Za-z0-9_]*", l))
bad = 0
for l in open(sys.argv[1], errors="replace"):
    m = re.match(r"(\S+) \(\w+\) has no resolved call", l)
    if not m:
        continue
    parts = m.group(1).split(".")
    if parts[-1] in added.get(parts[0], ()):
        print(l.rstrip("\n")); bad = 1
sys.exit(bad)
' "$1"
}
# gate_llvm_shard_goldens K N [DIR]: the comma list of DIR's goldens
# (default internal/llvm/testdata/golden) in llvm shard K of N, split by
# CRC-32 of the name; shard 0 has none (gate.sh XO_GATE_LLVM_SHARD: it
# runs the package's other tests). Shards 1..N together name every golden
# exactly once (gatelib_test.sh; task #1265, the tier's host 3 llvm).
gate_llvm_shard_goldens() {
  ls "${3:-internal/llvm/testdata/golden}" | python3 -c '
import sys, zlib
k, n = int(sys.argv[1]), int(sys.argv[2])
print(",".join(g for g in sys.stdin.read().split() if zlib.crc32(g.encode()) % n == k - 1))' "$1" "$2"
}
# gate_llvm_other_part J P [FILE]: llvm shard 0 (the package's tests that
# do not follow the golden selection) split into P parts, packed by the
# seconds FILE (default scripts/llvm-test-times.txt, "TestName SECONDS"
# lines, # comments) measured for each top-level test: the longest test
# first into the part with the least time so far. Prints "run A|B" for
# part J below P, and "skip A|B" for part P, which runs every test the
# other parts do not name, so a test missing from FILE (a new one) still
# runs. Parts 1..P together run each test once (gatelib_test.sh; task
# #1272: shard 0 alone ran past 50 minutes on host 3, over its lease).
gate_llvm_other_part() {
  python3 -c '
import sys
j, p = int(sys.argv[1]), int(sys.argv[2])
t = []
for l in open(sys.argv[3]):
    f = l.split("#", 1)[0].split()
    if len(f) == 2:
        t.append((float(f[1]), f[0]))
t.sort(key=lambda x: (-x[0], x[1]))
bins = [[0.0, []] for _ in range(p)]
for s, n in t:
    b = min(range(p), key=lambda i: (bins[i][0], i))
    bins[b][0] += s
    bins[b][1].append(n)
if j < p:
    print("run " + "|".join(sorted(bins[j - 1][1])))
else:
    print("skip " + "|".join(sorted(n for b in bins[:p - 1] for n in b[1])))
' "$1" "$2" "${3:-scripts/llvm-test-times.txt}"
}

# gate_go_fails FILE: the failures in FILE, a go test (not -json) output:
# the number of "--- FAIL" lines on the first line, then up to 20 lines
# naming them (each --- FAIL, then each "FAIL<tab>PKG" line). A package
# that failed with no --- FAIL line (a -timeout panic, a panic outside a
# test, a build failure) counts 1 and is named by its FAIL line: the short
# step counted only --- FAIL, so such a package passed it (task #1520,
# 2026-12-05: its kept log said "short fails: 4" and named none).
gate_go_fails() {
	LC_ALL=C awk '
		/^ *--- FAIL/ { n++; if (k < 20) { names[k++] = $0 } ; next }
		/^FAIL\t/ { pk++; if (k < 20) { names[k++] = $0 } ; next }
		/^FAIL[ \t]*$/ { next }
		END {
			if (n == 0 && pk > 0) { n = pk }
			print n + 0
			for (i = 0; i < k; i++) print names[i]
		}' "$1"
}

# gate_patch_id DIR REV BASE: the patch id a gate record is keyed on, the
# change from BASE to REV without its CHANGELOG.md and std/changes/*.md
# hunks (task #1635, lead 2026-12-06: ds-2's #1630 gate, patch 92a0872b,
# stopped counting when pushq rebased it onto a CHANGELOG-only commit,
# 99efb08c18, which moved the context of its CHANGELOG hunk: patch
# 468a91a1 and a 40 minute regate). Empty for a change of those files only.
gate_patch_id() {
	git -C "$1" diff "$3" "$2" -- . ':(exclude)CHANGELOG.md' ':(exclude)std/changes/*.md' | git patch-id --stable | cut -d' ' -f1
}
# gate_patch_id_full DIR REV BASE: the whole change's patch id, the key of
# records written before #1635; readers accept either
gate_patch_id_full() {
	git -C "$1" diff "$3" "$2" | git patch-id --stable | cut -d' ' -f1
}

# gate_go_parallel LINE_MB BUDGET_MB PER_MB [BASE_MB]: the go test
# -parallel for a gate step (task #2247, lead msgs #1630 and #1666): the
# tests that fit in the step's memory (its step-mem.txt line, no more than
# the budget) at PER MB each beside BASE MB (default 0). Nothing (go's
# default) without a budget or without PER; at least 1. corpora's numbers,
# measured on host 2 on 2026-12-14: about 1400 MB plus 1300 MB a test
# (-parallel 2: 3557 MB, 4: 5705 MB, 8: 10827 MB; go's default there, 18,
# near 15 GB).
gate_go_parallel() {
  local line=${1:-0} b=${2:-0} per=${3:-} base=${4:-0} cap n
  case $line in '' | *[!0-9]*) line=0 ;; esac
  case $b in '' | *[!0-9]*) b=0 ;; esac
  case $base in '' | *[!0-9]*) base=0 ;; esac
  case $per in '' | *[!0-9]* | 0) return 0 ;; esac
  [ "$b" -gt 0 ] || return 0
  cap=$line
  [ "$cap" -gt 0 ] && [ "$cap" -le "$b" ] || cap=$b
  n=$(((cap - base) / per))
  [ "$n" -ge 1 ] || n=1
  echo "$n"
}
