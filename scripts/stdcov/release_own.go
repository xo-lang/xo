package main

// The release Proven check's default bar (owner 2026-11-23, xw ask #335
// answer C, task #793; decision 0760 as amended): a std module ships in a
// release when each evidence kind it needs passes and either its source:
// hash is the module's hash now, or none of its own code changed between
// the evidence's commit: and HEAD; and every std module in its use closure
// ships the same way. Its own files are the files of its use closure that
// belong to no other std module (the closure never holds _test.xo files,
// testdata, std/changes or evidence); a diff only in // comments, blank
// lines or trailing space is no change. -mode=hash is #789's strict bar
// (the whole closure hash equal). -minor=TAG, at a 0.N.0 cut with TAG the
// previous minor's release tag (v0.(N-1).0): every evidence commit must also
// be one TAG does not contain, so each minor reruns all evidence.

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// closureFiles: the module's hash now and the files it covers. A variable
// for tests.
var closureFiles = func(m string) (string, []string) {
	out := strings.Split(strings.TrimSpace(sh("go", "run", "./scripts/stdproven", "hash", m)), "\n")
	var files []string
	for _, l := range out[1:] {
		files = append(files, strings.TrimSpace(l))
	}
	return strings.TrimSpace(out[0]), files
}

// ownerOf: the std module a closure file belongs to, "" for none: std/M.xo,
// std/native/M.xo and std/native/M_native.xo are M's; another std/native
// file (std/native/llrt above all) is the module its first line names,
// `// owner: M` (decision 0765 step 4a, task #829; repotest
// TestLLRTOwners keeps it on every file). `// owner: rt` is runtime every
// module shares, so it counts as the own code of each module whose closure
// holds it, as does a file with no header.
func ownerOf(p string, mods map[string]bool) string {
	b := strings.TrimSuffix(filepath.Base(p), ".xo")
	switch filepath.Dir(p) {
	case "std":
	case filepath.Join("std", "native"):
		b = strings.TrimSuffix(b, "_native")
	default:
		if !strings.HasPrefix(p, filepath.Join("std", "native")+string(filepath.Separator)) {
			return ""
		}
		b = ""
	}
	if mods[b] {
		return b
	}
	if o := headerOwner(filepath.Join(repo, p)); mods[o] {
		return o
	}
	return ""
}

// headerOwner: the M of a file's first line `// owner: M`, "" for none.
func headerOwner(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	line, _ := bufio.NewReader(f).ReadString('\n')
	o, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "// owner: ")
	if !ok {
		return ""
	}
	return o
}

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	return cmd.Output()
}

// changedSince: whether any of files differs in code between commit and
// HEAD (a diff only in // comments, blank lines or trailing space is none).
func changedSince(commit string, files []string) bool {
	if commit == "" {
		return true
	}
	if len(files) == 0 {
		return false
	}
	out, err := git(append([]string{"diff", "--name-only", commit, "HEAD", "--"}, files...)...)
	if err != nil {
		return true
	}
	for _, f := range strings.Fields(string(out)) {
		old, err1 := git("show", commit+":"+f)
		cur, err2 := git("show", "HEAD:"+f)
		if err1 != nil || err2 != nil || stripComments(string(old)) != stripComments(string(cur)) {
			return true
		}
	}
	return false
}

// apiDiff: the exit status of `xo api-diff std/M COMMIT HEAD` (decision
// 0765: 0 no change, 1 body, 2 surface, else it could not tell), with
// $XO_CLI, else the checkout's bin/xo. A variable for tests.
var apiDiff = func(m, commit string) int {
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		xo = filepath.Join(repo, "bin", "xo")
	}
	cmd := exec.Command(xo, "api-diff", "std/"+m, commit, "HEAD")
	cmd.Dir = repo
	if err := cmd.Run(); err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return e.ExitCode()
		}
		return -1
	}
	return 0
}

// ownChanged: whether module m's own code (own, its closure files no other
// module owns) changed between commit and HEAD (task #829, decision 0765
// step 4a). m's own files (std/m.xo, its std/native files and the llrt
// files whose header names it) are unchanged when xo api-diff exits 0, so
// a doc edit, a reformat or a moved declaration is no change; the shared
// files (`// owner: rt`, std/m/ helpers) go through changedSince. An
// api-diff that cannot tell (exit 3, no xo) falls back to changedSince on
// all of own.
func ownChanged(m, commit string, own []string, mods map[string]bool) bool {
	if commit == "" {
		return true
	}
	var shared []string
	for _, f := range own {
		if ownerOf(f, mods) != m {
			shared = append(shared, f)
		}
	}
	switch apiDiff(m, commit) {
	case 0:
		return changedSince(commit, shared)
	case 1, 2:
		return true
	}
	return changedSince(commit, own)
}

// staleKey (-stale, decision 0789, accepted by the owner 2026-12-06):
// what makes evidence of any
// kind stale. "rt" is the rule of task #829: the module's own files, and
// every shared `// owner: rt` file of its closure. "api": only the
// module's own code (xo api-diff 1 or 2; when api-diff cannot tell, a code
// diff of its own files without the rt ones). "reach": api's rule, plus
// the rt files the evidence's header `reach:` lists (the runtime files its
// program was built with, recorded by stdproven) when their code changed;
// a row without a reach: header keeps "rt". reach is the default.
var staleKey = "reach"

// staleWhy: why kindStale found evidence with header hdr stale, for the
// report (task #1558, 2026-12-08: 11 rows said "own code changed since C
// (0 lines; rerun)" when the runtime functions their runs executed had
// changed and none of the module's own code had): its own code's changed
// lines when there are any, else the changed runtime functions the run
// recorded (ran:) or the changed runtime files it was built with (reach:).
func staleWhy(hdr map[string]string, own []string) string {
	commit := hdr["commit"]
	if commit != "" && ownScoped(hdr) {
		if fns := ownRanChanged(commit, parseRanHdr(hdr["ran"]), ownCode(own)); len(fns) > 0 {
			return fmt.Sprintf("own code its runs executed changed since %s (%s; rerun)", commit, firstOf(fns))
		}
	}
	n := 0
	if len(own) > 0 {
		n = codeLines(commit, own)
	}
	if n > 0 || commit == "" {
		return fmt.Sprintf("own code changed since %s (%d lines; rerun)", commit, n)
	}
	if ranRecorded(hdr) {
		if fns := ranChanged(commit, parseRanHdr(hdr["ran"]), rtPaths()); len(fns) > 0 {
			return fmt.Sprintf("runtime code its runs executed changed since %s (%s; rerun)", commit, firstOf(fns))
		}
	}
	if reach, ok := hdr["reach"]; ok {
		var files []string
		for _, f := range strings.Fields(strings.ReplaceAll(reach, ",", " ")) {
			if changedSince(commit, []string{f}) {
				files = append(files, f)
			}
		}
		if len(files) > 0 {
			return fmt.Sprintf("runtime files it was built with changed since %s (%s; rerun)", commit, strings.Join(files, ", "))
		}
	}
	return fmt.Sprintf("own code changed since %s (xo api-diff: changed; rerun)", commit)
}

// lineKinds (decision 0813, owner 2026-12-11, xw #853): the kinds whose
// rows go stale only when the module's own code changed by ownLineBar
// lines or more since the row's commit (codeLines, cumulative).
var lineKinds = map[string]bool{"fuzz": true, "scaling": true, "perf": true}

const ownLineBar = 10

// mineOf: own without the shared `// owner: rt` files.
func mineOf(own []string) []string {
	var mine []string
	for _, f := range own {
		if headerOwner(filepath.Join(repo, f)) != "rt" {
			mine = append(mine, f)
		}
	}
	return mine
}

// kindStale: whether evidence of kind k with header hdr is stale for
// module m (own: m's own closure files). Decision 0813 (owner,
// 2026-12-11, xw #852 and #853): a stress row never goes stale; fuzz,
// scaling and perf rows only on ownLineBar or more own-code lines; a race
// row only on the module's own code, never on runtime code alone; the
// other kinds under staleKey.
func kindStale(m, k string, hdr map[string]string, own []string, mods map[string]bool) bool {
	commit := hdr["commit"]
	switch {
	case k == "stress":
		return false
	case lineKinds[k]:
		return commit == "" || codeLines(commit, mineOf(own)) >= ownLineBar
	case k == "interop":
		// decision 0813's addendum (owner 2026-12-12, xw #858, task #2052):
		// only the module's own source files, never shared runtime it
		// reaches (tlsio, rt, heap, poll)
		return commit == "" || codeLines(commit, interopFiles(m, own, mods)) > 0
	case k == "race":
		if commit == "" {
			return true
		}
		if staleKey == "reach" && ownScoped(hdr) {
			return len(ownRanChanged(commit, parseRanHdr(hdr["ran"]), ownCode(own))) > 0
		}
		return ownOnlyStale(m, commit, own)
	}
	return staleRule(m, hdr, own, mods)
}

// interopFiles: the files an interop row of module m goes stale on
// (decision 0813's addendum, owner 2026-12-12, xw #858): those carrying
// its name, std/M*.xo, std/native/M*.xo and std/native/llrt/M*.xo, less
// test files and a file named for another module (std/sqlite.xo is not
// std/sql's), and the files of own whose `// owner: M` header names it
// (std/native/llrt/pg.xo is std/sql's driver). Shared `// owner: rt`
// runtime is never one.
func interopFiles(m string, own []string, mods map[string]bool) []string {
	seen := map[string]bool{}
	var out []string
	add := func(f string) {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, dir := range []string{"std", filepath.Join("std", "native"), filepath.Join("std", "native", "llrt")} {
		fs, _ := filepath.Glob(filepath.Join(repo, dir, m+"*.xo"))
		for _, abs := range fs {
			stem := strings.TrimSuffix(filepath.Base(abs), ".xo")
			if strings.HasSuffix(stem, "_test") {
				continue
			}
			if b := strings.TrimSuffix(stem, "_native"); b != m && mods[b] {
				continue
			}
			add(filepath.Join(dir, filepath.Base(abs)))
		}
	}
	for _, f := range own {
		if headerOwner(filepath.Join(repo, f)) == m {
			add(f)
		}
	}
	sort.Strings(out)
	return out
}

// ownOnlyStale: staleKey api's rule, the module's own code only: xo
// api-diff 1 or 2, or when it cannot tell, a code diff of own without the
// rt files.
func ownOnlyStale(m, commit string, own []string) bool {
	switch apiDiff(m, commit) {
	case 0:
		return false
	case 1, 2:
		return true
	}
	return changedSince(commit, mineOf(own))
}

// staleRule: kindStale under staleKey for the kinds 0813 leaves alone
// (interop, gotests, review and the rest).
func staleRule(m string, hdr map[string]string, own []string, mods map[string]bool) bool {
	commit := hdr["commit"]
	reach, hasReach := hdr["reach"]
	hasRan := ranRecorded(hdr)
	if staleKey == "rt" || commit == "" || (staleKey == "reach" && !hasReach && !hasRan) {
		return ownChanged(m, commit, own, mods)
	}
	if staleKey == "reach" && ownScoped(hdr) {
		// decision 0807: own code stales the row only where its runs
		// executed a changed function
		if len(ownRanChanged(commit, parseRanHdr(hdr["ran"]), ownCode(own))) > 0 {
			return true
		}
		return ranStale(commit, parseRanHdr(hdr["ran"]), rtPaths())
	}
	switch apiDiff(m, commit) {
	case 0:
	case 1, 2:
		return true
	default:
		if changedSince(commit, mineOf(own)) {
			return true
		}
	}
	if staleKey == "reach" {
		// decision 0790: the runtime functions the runs executed, when
		// recorded; else the files the program links (0789)
		if hasRan {
			return ranStale(commit, parseRanHdr(hdr["ran"]), rtPaths())
		}
		return changedSince(commit, strings.Fields(strings.ReplaceAll(reach, ",", " ")))
	}
	return false
}

// stripComments: src without // comments (outside string literals), trailing
// space and blank lines.
func stripComments(src string) string {
	var b strings.Builder
	for _, l := range strings.Split(src, "\n") {
		var q byte
		cut := len(l)
		for i := 0; i < len(l); i++ {
			c := l[i]
			switch {
			case q != 0 && c == '\\' && q != '`':
				i++
			case q != 0 && c == q:
				q = 0
			case q == 0 && (c == '"' || c == '`' || c == '\''):
				q = c
			case q == 0 && c == '/' && i+1 < len(l) && l[i+1] == '/':
				cut = i
				i = len(l)
			}
		}
		if t := strings.TrimRight(l[:cut], " \t\r"); strings.TrimSpace(t) != "" {
			b.WriteString(t)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// codeLines: lines added or removed between commit and HEAD in files,
// whitespace ignored, // comment lines and blank lines left out.
func codeLines(commit string, files []string) int {
	out, _ := git(append([]string{"diff", "-w", "-U0", commit, "HEAD", "--"}, files...)...)
	n := 0
	for _, l := range strings.Split(string(out), "\n") {
		if len(l) < 1 || (l[0] != '+' && l[0] != '-') || strings.HasPrefix(l, "+++") || strings.HasPrefix(l, "---") {
			continue
		}
		if t := strings.TrimSpace(l[1:]); t != "" && !strings.HasPrefix(t, "//") {
			n++
		}
	}
	return n
}

// hasCommit: whether this clone holds commit's object. A variable for
// tests.
var hasCommit = func(commit string) bool {
	_, err := git("cat-file", "-e", commit+"^{commit}")
	return err == nil
}

// inTag: whether tag contains commit (an evidence run before that release).
func inTag(commit, tag string) bool {
	if commit == "" {
		return true
	}
	_, err := git("merge-base", "--is-ancestor", commit, tag)
	return err == nil
}

// releaseOwn: the modules short of Proven, each with its reasons; minor is
// the previous minor's release tag at a 0.N.0 cut, else "".
func releaseOwn(mods []string, minor string) (map[string][]string, int) {
	set := map[string]bool{}
	for _, m := range mods {
		set[m] = true
	}
	type info struct{ why, uses []string }
	infos := map[string]info{}
	for _, m := range mods {
		cur, files := closureFiles(m)
		var own, uses []string
		seen := map[string]bool{}
		for _, f := range files {
			switch o := ownerOf(f, set); {
			case o == "" || o == m:
				own = append(own, f)
			case !seen[o]:
				seen[o] = true
				uses = append(uses, o)
			}
		}
		var why []string
		for _, k := range releaseNeed(m) {
			rel := "std/evidence/" + m + "/" + k + ".md"
			hdr, ok := readHdr(filepath.Join(repo, rel))
			switch {
			case !ok:
				why = append(why, "no "+rel)
			case !evCounts(k, hdr):
				why = append(why, fmt.Sprintf("%s result %q", rel, hdr["result"]))
			case k == "stress":
				// decision 0813 (owner, 2026-12-11): a passing stress row
				// never goes stale (no code change, missing commit or
				// minor cut makes it rerun)
			case hdr["source"] != cur && hdr["commit"] != "" && !hasCommit(hdr["commit"]):
				// task #1620: a commit this clone lacks is an error to fix
				// (fetch it, or `stdproven landed` maps it to main), not a
				// code change
				why = append(why, fmt.Sprintf("%s: ERROR commit %s is not in this clone: fetch it or run go run ./scripts/stdproven landed", rel, hdr["commit"]))
			case hdr["source"] != cur && kindStale(m, k, hdr, own, set):
				w := staleWhy(hdr, own)
				if lineKinds[k] && hdr["commit"] != "" {
					w = fmt.Sprintf("own code changed since %s (%d lines, at least %d; rerun)", hdr["commit"], codeLines(hdr["commit"], mineOf(own)), ownLineBar)
				}
				why = append(why, rel+": "+w)
			case minor != "" && inTag(hdr["commit"], minor):
				why = append(why, fmt.Sprintf("%s: commit %s is in %s (a minor reruns all evidence)", rel, hdr["commit"], minor))
			}
		}
		infos[m] = info{why, uses}
	}
	short := map[string][]string{}
	for _, m := range mods {
		why := append([]string(nil), infos[m].why...)
		var bad []string
		for _, u := range infos[m].uses {
			if len(infos[u].why) > 0 {
				bad = append(bad, u)
			}
		}
		if len(bad) > 0 {
			why = append(why, "uses modules short of Proven: "+strings.Join(bad, " "))
		}
		if len(why) > 0 {
			short[m] = why
		}
	}
	return short, len(short)
}

// releaseOwnCheck prints each module short of Proven and answers how many.
func releaseOwnCheck(mods []string, minor string) int {
	if minor != "" {
		if _, err := git("rev-parse", "--verify", "-q", minor+"^{commit}"); err != nil {
			die("-minor=%s: no such tag or commit", minor)
		}
	}
	short, _ := releaseOwn(mods, minor)
	for m, r := range sharedScopeShort(mods) {
		short[m] = append(short[m], r)
	}
	n := len(short)
	for _, m := range mods {
		if why, ok := short[m]; ok {
			fmt.Printf("std/%s: %s\n", m, strings.Join(why, "; "))
		}
	}
	bar := "own code"
	if minor != "" {
		bar += ", evidence after " + minor
	}
	if n == 0 {
		fmt.Printf("release check (%s): all %d std modules Proven (decision 0760)\n", bar, len(mods))
	} else {
		fmt.Printf("release check (%s): %d of %d std modules short of Proven (decision 0760): get their evidence, or the owner ships them as experimental, named in the release notes\n", bar, n, len(mods))
	}
	return n
}

// firstOf: the first three of names, then how many more.
func firstOf(names []string) string {
	if len(names) <= 3 {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:3], ", "), len(names)-3)
}

// ownCode: own without the runtime's files (`// owner: rt`), which the
// runtime rule (ranStale) covers.
func ownCode(own []string) []string {
	var out []string
	for _, f := range own {
		if headerOwner(filepath.Join(repo, f)) != "rt" {
			out = append(out, f)
		}
	}
	return out
}
