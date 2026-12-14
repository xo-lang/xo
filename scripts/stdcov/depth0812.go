package main

// Stress depth (decision 0812, task #1995): a stale stress row reruns in
// full (30 minutes, both backends, --check, 0717's memory bar) or short
// (5 minutes, arm64, mismatches and faults only). stressDepth classifies
// the change between the row's commit and a later one by 0812's rules:
//
//  1. no passing full row: full
//  2. the module's own code (not `// owner: rt`, not _test.xo, not
//     std/evidence) changed by more than depthLines lines, comments and
//     blank lines stripped: full
//  3. a changed line in a function that uses a net, fs, sync, proc or
//     clock effect, or spawns or uses Chan, Mutex, RwLock, Atomic, Once,
//     WaitGroup or Cond, or a function the module's interop row ran: full
//  4. the module's own stress logic changed (its cases, load shape,
//     checks, wants): full. A commit that changed depthShared or more
//     modules' stress programs at once is a shared harness edit (as
//     71cfcece3f, decision 0717's mark in every program) and does not
//     count (lead ruling, 2026-12-11, xw #339)
//  5. more than depthShorts short rows since the full row: full
//
// else short. -depth-replay SINCE runs it over every stress rerun in
// git's history since a date: the split, the host-hours a short run
// would have saved, and each rerun's reason.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// depthLines: rule 2's threshold, lines added plus deleted: decision
// 0820's staleLines, one constant for both (task #2190).
const depthLines = staleLines

// depthShared: rule 4's count of modules whose stress programs one
// commit changes at or above which it is a shared harness edit: the
// three such commits touched 90 or 91 programs, a batch of new programs
// at most 14.
const depthShared = 20

// depthShorts: rule 5's count of short rows a full row covers.
const depthShorts = 6

// fullHours and shortHours: a full stress kind's host time (the lead's
// 2 h median, 2026-12-11) and a short run's (5 minutes and its build).
const (
	fullHours  = 2.0
	shortHours = 0.15
)

var (
	// rule 3: an effect of these families in a uses clause
	depthUses = regexp.MustCompile(`\buses\b[^{]*\b(net|fs|sync|proc|clock)\b`)
	// rule 3: concurrency in the body
	depthConc = regexp.MustCompile(`\b(spawn|Chan|Mutex|RwLock|Atomic|Once|WaitGroup|Cond)\b`)
	// a function's first line, its name the last identifier before ( or [
	depthFn = regexp.MustCompile(`^(?:pub\s+)?fn\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*[\[(]`)
)

// depthVerdict: a rerun's depth and why.
type depthVerdict struct {
	full bool
	why  string
}

func (v depthVerdict) String() string {
	d := "short"
	if v.full {
		d = "full"
	}
	return d + " (" + v.why + ")"
}

// gitAt runs git in repo; a variable for tests.
var gitAt = func(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	return cmd.Output()
}

// stressDepth classifies module m's change from commit from (its last
// passing full row's, "" for none) to commit to, with shorts short rows
// since that full row; mods is every std module's name. interopRan: the
// function names m's interop row ran (its ran: header), nil for none.
func stressDepth(m, from, to string, shorts int, mods map[string]bool, interopRan map[string]bool) depthVerdict {
	return stressDepthRules(m, from, to, shorts, mods, interopRan, true)
}

// stressDepthRules is stressDepth with rule 4 (the stress program
// changed) on or off: the replay reports both, since one commit
// (71cfcece3f, decision 0717's mark) changed every stress program.
func stressDepthRules(m, from, to string, shorts int, mods map[string]bool, interopRan map[string]bool, rule4 bool) depthVerdict {
	if from == "" {
		return depthVerdict{true, "no passing full row"}
	}
	if shorts >= depthShorts {
		return depthVerdict{true, fmt.Sprintf("%d short rows since the full row", shorts)}
	}
	out, err := gitAt("diff", "--name-only", from, to, "--", "std")
	if err != nil {
		// a commit no longer in history (a rebased branch's): full
		return depthVerdict{true, "commit " + abbrev(from) + " or " + abbrev(to) + " not in history"}
	}
	stress := filepath.ToSlash(filepath.Join("std", "evidence", m, "stress")) + "/"
	lines := 0
	var conc []string
	var files []string
	for _, f := range strings.Fields(string(out)) {
		if strings.HasPrefix(f, stress) && strings.HasSuffix(f, ".xo") {
			if rule4 && codeDiffers(from, to, f) {
				if c := ownStressCommit(from, to, stress); c != "" {
					return depthVerdict{true, "stress program changed: " + f + " (" + c + ")"}
				}
			}
			continue
		}
		if !strings.HasSuffix(f, ".xo") || strings.HasSuffix(f, "_test.xo") || strings.HasPrefix(f, "std/evidence/") {
			continue
		}
		if ownerOf(f, mods) != m || headerOwner(filepath.Join(repo, f)) == "rt" {
			continue
		}
		n, fns := ownFileChange(from, to, f, interopRan)
		if n == 0 {
			continue
		}
		lines += n
		files = append(files, fmt.Sprintf("%s %d", f, n))
		conc = append(conc, fns...)
	}
	if len(conc) > 0 {
		sort.Strings(conc)
		return depthVerdict{true, "concurrency, I/O or protocol code changed: " + firstN(dedupe(conc), 4)}
	}
	if lines > depthLines {
		return depthVerdict{true, fmt.Sprintf("own code: %d lines (%s)", lines, strings.Join(files, ", "))}
	}
	if lines > 0 {
		return depthVerdict{false, fmt.Sprintf("own code: %d lines (%s)", lines, strings.Join(files, ", "))}
	}
	return depthVerdict{false, "no own code change (runtime, dependencies or tests)"}
}

// ownStressCommit: a commit from from to to that changed dir (a
// module's stress program) and fewer than depthShared modules' stress
// programs, "" when every one was a shared harness edit.
func ownStressCommit(from, to, dir string) string {
	out, err := gitAt("log", "--format=%H", from+".."+to, "--", dir)
	if err != nil {
		return "git log failed"
	}
	for _, h := range strings.Fields(string(out)) {
		names, err := gitAt("show", "--name-only", "--format=", h)
		if err != nil {
			return abbrev(h)
		}
		mods := map[string]bool{}
		for _, f := range strings.Fields(string(names)) {
			parts := strings.Split(f, "/")
			if len(parts) > 3 && parts[0] == "std" && parts[1] == "evidence" && parts[3] == "stress" {
				mods[parts[2]] = true
			}
		}
		if len(mods) < depthShared {
			return abbrev(h)
		}
	}
	return ""
}

// codeDiffers: whether f's code (comments and blank lines stripped)
// differs between from and to.
func codeDiffers(from, to, f string) bool {
	a, _ := gitAt("show", from+":"+f)
	b, _ := gitAt("show", to+":"+f)
	return stripComments(string(a)) != stripComments(string(b))
}

// ownFileChange: f's changed code lines from from to to (added plus
// deleted, comments and blank lines stripped), and the rule 3 functions
// a changed line is in (in either version).
func ownFileChange(from, to, f string, interopRan map[string]bool) (int, []string) {
	a, _ := gitAt("show", from+":"+f)
	b, _ := gitAt("show", to+":"+f)
	old := stripComments(string(a))
	cur := stripComments(string(b))
	if old == cur {
		return 0, nil
	}
	oldRanges, newRanges, n := lineDiff(old, cur)
	var fns []string
	fns = append(fns, riskyFns(old, oldRanges, interopRan)...)
	fns = append(fns, riskyFns(cur, newRanges, interopRan)...)
	return n, fns
}

// lineDiff: the changed line ranges (1-based, inclusive) of a and b and
// the lines added plus deleted, by git diff --no-index -U0.
func lineDiff(a, b string) ([][2]int, [][2]int, int) {
	dir, err := os.MkdirTemp("", "stdcov-depth")
	if err != nil {
		return nil, nil, 0
	}
	defer os.RemoveAll(dir)
	pa, pb := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	os.WriteFile(pa, []byte(a), 0o644)
	os.WriteFile(pb, []byte(b), 0o644)
	cmd := exec.Command("git", "diff", "--no-index", "-U0", "--no-color", pa, pb)
	out, _ := cmd.Output() // exit 1 when they differ
	return parseHunks(out)
}

var hunkRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// parseHunks: the old and new ranges of a -U0 diff's hunks and their
// line count.
func parseHunks(out []byte) ([][2]int, [][2]int, int) {
	var olds, news [][2]int
	n := 0
	for _, l := range bytes.Split(out, []byte("\n")) {
		mm := hunkRe.FindSubmatch(l)
		if mm == nil {
			continue
		}
		num := func(s []byte, def int) int {
			if len(s) == 0 {
				return def
			}
			v, _ := strconv.Atoi(string(s))
			return v
		}
		o0, oc := num(mm[1], 0), num(mm[2], 1)
		ns, nc := num(mm[3], 0), num(mm[4], 1)
		n += oc + nc
		if oc > 0 {
			olds = append(olds, [2]int{o0, o0 + oc - 1})
		}
		if nc > 0 {
			news = append(news, [2]int{ns, ns + nc - 1})
		}
	}
	return olds, news, n
}

// riskyFns: the functions of src (stripped code) holding a line of
// ranges that rule 3 names, each "name: reason".
func riskyFns(src string, ranges [][2]int, interopRan map[string]bool) []string {
	if len(ranges) == 0 {
		return nil
	}
	lines := strings.Split(src, "\n")
	var out []string
	for _, fn := range functions(lines) {
		hit := false
		for _, r := range ranges {
			if r[0] <= fn.end && r[1] >= fn.start {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		body := strings.Join(lines[fn.start-1:fn.end], "\n")
		switch {
		case depthUses.MatchString(body):
			out = append(out, fn.name+": "+depthUses.FindStringSubmatch(body)[1]+" effect")
		case depthConc.MatchString(body):
			out = append(out, fn.name+": "+depthConc.FindStringSubmatch(body)[1])
		case interopRan[fn.name]:
			out = append(out, fn.name+": interop")
		}
	}
	return out
}

// depthFunc: a top-level function's name and lines (1-based, inclusive).
type depthFunc struct {
	name       string
	start, end int
}

// functions: the top-level functions of stripped code: a line starting
// fn (or pub fn) to the next line that is `}` at column 0, or the line
// itself for a one-line function.
func functions(lines []string) []depthFunc {
	var out []depthFunc
	for i := 0; i < len(lines); i++ {
		mm := depthFn.FindStringSubmatch(lines[i])
		if mm == nil {
			continue
		}
		end := i
		if !strings.HasSuffix(strings.TrimSpace(lines[i]), "}") {
			for j := i + 1; j < len(lines); j++ {
				if lines[j] == "}" {
					end = j
					break
				}
			}
		}
		out = append(out, depthFunc{mm[1], i + 1, end + 1})
		i = end
	}
	return out
}

func dedupe(s []string) []string {
	var out []string
	for i, x := range s {
		if i == 0 || x != s[i-1] {
			out = append(out, x)
		}
	}
	return out
}

func firstN(s []string, n int) string {
	if len(s) <= n {
		return strings.Join(s, ", ")
	}
	return strings.Join(s[:n], ", ") + fmt.Sprintf(" and %d more", len(s)-n)
}

// ---- replay

// stressRow: one version of a module's stress.md in git's history.
type stressRow struct {
	commit, date, result string
	depth                string // "short" for a 0812 short row, else full
	ranInterop           map[string]bool
}

// headerOf: a stress.md's header fields (key: value lines).
func headerOf(text string) map[string]string {
	h := map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(l, ": ")
		if ok && !strings.Contains(k, " ") && h[k] == "" {
			h[k] = strings.TrimSpace(v)
		}
	}
	return h
}

// stressRows: module m's stress rows in order, one per distinct commit
// header, from git's history of std/evidence/m/stress.md.
func stressRows(m string) []stressRow {
	p := "std/evidence/" + m + "/stress.md"
	out, err := gitAt("log", "--format=%H", "--reverse", "--", p)
	if err != nil {
		return nil
	}
	var rows []stressRow
	for _, h := range strings.Fields(string(out)) {
		b, err := gitAt("show", h+":"+p)
		if err != nil {
			continue
		}
		hd := headerOf(string(b))
		if hd["commit"] == "" || (len(rows) > 0 && rows[len(rows)-1].commit == hd["commit"]) {
			continue
		}
		r := stressRow{commit: hd["commit"], date: hd["date"], result: hd["result"], depth: hd["depth"]}
		if ib, err := gitAt("show", h+":std/evidence/"+m+"/interop.md"); err == nil {
			r.ranInterop = ranNames(headerOf(string(ib))["ran"])
		}
		rows = append(rows, r)
	}
	return rows
}

// ranNames: the function names of a ran: header (`PATH: fn, fn; PATH: fn`).
func ranNames(ran string) map[string]bool {
	if ran == "" {
		return nil
	}
	out := map[string]bool{}
	for _, part := range strings.Split(ran, ";") {
		_, fns, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		for _, f := range strings.Split(fns, ",") {
			if f = strings.TrimSpace(f); f != "" {
				out[f] = true
			}
		}
	}
	return out
}

// depthReplay prints every stress rerun since since (YYYY-MM-DD) with
// its 0812 depth, then the split and the host-hours short runs would
// have saved. A rerun is a row after a passing row of the same module.
func depthReplay(mods []string, since string) {
	set := map[string]bool{}
	for _, m := range mods {
		set[m] = true
	}
	var nFull, nShort, nFull3 int
	for _, m := range mods {
		rows := stressRows(m)
		lastFull := ""
		shorts := 0
		var interop map[string]bool
		for i, r := range rows {
			if i > 0 && r.date >= since && rows[i-1].result == "pass" {
				v := stressDepth(m, lastFull, r.commit, shorts, set, interop)
				if v.full {
					nFull++
				} else {
					nShort++
				}
				w := stressDepthRules(m, lastFull, r.commit, shorts, set, interop, false)
				if w.full {
					nFull3++
				}
				aside := ""
				if v.full != w.full {
					aside = "; rule 4 aside: " + w.String()
				}
				fmt.Printf("%s %s %s..%s %s%s\n", m, r.date, abbrev(lastFull), abbrev(r.commit), v, aside)
			}
			if r.result == "pass" {
				if r.depth == "short" {
					shorts++
				} else {
					lastFull, shorts = r.commit, 0
				}
			}
			interop = r.ranInterop
		}
	}
	saved := float64(nShort) * (fullHours - shortHours)
	n := nFull + nShort
	fmt.Printf("depth-replay since %s: %d reruns, %d full, %d short; short runs save about %.0f host-hours (%.1f h a full kind, %.2f h a short run)\n", since, n, nFull, nShort, saved, fullHours, shortHours)
	fmt.Printf("depth-replay with rule 4 (stress program changed) aside: %d full, %d short; about %.0f host-hours saved\n", nFull3, n-nFull3, float64(n-nFull3)*(fullHours-shortHours))
}

func abbrev(c string) string {
	if len(c) > 10 {
		return c[:10]
	}
	if c == "" {
		return "-"
	}
	return c
}
