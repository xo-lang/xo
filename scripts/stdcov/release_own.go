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
// (the whole closure hash equal). Decision 0820 (owner, 2026-12-14) dropped
// 0760's minor rule (-minor, every evidence commit after the previous
// minor's tag): a cut reruns only stale evidence.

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

// staleKey (-stale, decision 0789, accepted by the owner 2026-12-06):
// the code decision 0820 counts for the kinds 0813 leaves alone (gotests,
// review, invariants). "rt": every file of the module's closure, shared
// `// owner: rt` runtime too. "api": only the module's own code. "reach"
// (the default): its own code, and the runtime functions its ran: header
// lists or else the runtime files its reach: header lists; a row with
// neither counts as "rt".
var staleKey = "reach"

// lineKinds (decision 0813, owner 2026-12-11, xw #853): the kinds whose
// rows count only the module's own code, never the runtime (0813's bar of
// 10 lines became decision 0820's staleLines for every kind).
var lineKinds = map[string]bool{"fuzz": true, "scaling": true, "perf": true}

// kindStale: whether evidence of kind k with header hdr is stale for
// module m (own: m's own closure files): decision 0813's stress row never
// is; a row with no commit always is; else decision 0820's count over the
// kind's scope (staleCount) is over staleBar.
func kindStale(m, k string, hdr map[string]string, own []string, mods map[string]bool) bool {
	return staleReason(m, k, hdr, own, mods) != ""
}

// staleReason: why kindStale finds the row stale, "" when it does not;
// the report names the line count (decision 0820).
func staleReason(m, k string, hdr map[string]string, own []string, mods map[string]bool) string {
	if k == "stress" {
		return ""
	}
	commit := hdr["commit"]
	if commit == "" {
		return "no commit: header (rerun)"
	}
	n, where := staleCount(m, k, hdr, own, mods)
	if n <= staleBar {
		return ""
	}
	return staleText(commit, n, where)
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

// hasCommit: whether this clone holds commit's object. A variable for
// tests.
var hasCommit = func(commit string) bool {
	_, err := git("cat-file", "-e", commit+"^{commit}")
	return err == nil
}

// releaseOwn: the modules short of Proven, each with its reasons.
func releaseOwn(mods []string) (map[string][]string, int) {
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
				// never goes stale (no code change or missing commit
				// makes it rerun)
			case hdr["source"] != cur && hdr["commit"] != "" && !hasCommit(hdr["commit"]):
				// task #1620: a commit this clone lacks is an error to fix
				// (fetch it, or `stdproven landed` maps it to main), not a
				// code change
				why = append(why, fmt.Sprintf("%s: ERROR commit %s is not in this clone: fetch it or run go run ./scripts/stdproven landed", rel, hdr["commit"]))
			case hdr["source"] != cur && kindStale(m, k, hdr, own, set):
				why = append(why, rel+": "+staleReason(m, k, hdr, own, set))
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
func releaseOwnCheck(mods []string) int {
	short, _ := releaseOwn(mods)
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
	if n == 0 {
		fmt.Printf("release check (%s): all %d std modules Proven (decision 0760)\n", bar, len(mods))
	} else {
		fmt.Printf("release check (%s): %d of %d std modules short of Proven (decision 0760): get their evidence, or the owner ships them as experimental, named in the release notes\n", bar, n, len(mods))
	}
	return n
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
