package main

// Decision 0820 (owner, 2026-12-14, xw #885, task #2190): a std evidence
// record goes stale only when the code its run executed changed by more
// than staleLines lines since the record's commit: lines added plus
// deleted, comments, blank lines and whitespace left out, counted over
// every commit since (one diff from the record's commit to HEAD). The code
// its run executed: the module's own functions its ran: header lists
// (decision 0807's scoping; every own file when the row records none), and
// the runtime functions its ran: header lists, or the runtime files its
// reach: header lists. Each kind keeps the narrower scope 0813 gave it:
// stress never goes stale, race, fuzz, scaling and perf count own code
// only, interop its own source files only. 0812's full-or-short split
// (stressDepth) keeps its rule 2 at the same constant (depthLines).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// staleLines: decision 0820's threshold, and 0812's rule 2 (depthLines).
const staleLines = 40

// staleBar: staleLines; a variable so a test of which code counts can set
// 0 (any changed line).
var staleBar = staleLines

// execChange: the changed code lines since commit in files, and the files
// that hold them ("PATH N", most first). ran: the functions the row's runs
// executed by path; scoped: count only lines of those functions, and the
// other top-level code (types, constants, test blocks) of a file one of
// them is in; a file the runs executed nothing of counts nothing. Unscoped,
// every code line of files counts.
func execChange(commit string, files []string, ran map[string]map[string]bool, scoped bool) (int, []string) {
	if len(files) == 0 {
		return 0, nil
	}
	out, err := git(append([]string{"diff", "--name-only", commit, "HEAD", "--"}, files...)...)
	if err != nil {
		return 0, nil
	}
	type fc struct {
		f string
		n int
	}
	var per []fc
	total := 0
	for _, f := range strings.Fields(string(out)) {
		if !strings.HasSuffix(f, ".xo") {
			continue
		}
		n := fileExecLines(commit, f, ran, scoped, files)
		if n > 0 {
			per = append(per, fc{f, n})
			total += n
		}
	}
	sort.Slice(per, func(i, j int) bool { return per[i].n > per[j].n || per[i].n == per[j].n && per[i].f < per[j].f })
	var names []string
	for _, p := range per {
		names = append(names, fmt.Sprintf("%s %d", p.f, p.n))
	}
	return total, names
}

// fileExecLines: f's changed code lines from commit to HEAD (comments,
// blank lines and whitespace left out), never a `use` line. Scoped, a line
// counts when it is in a function ran lists; a constant's line when a
// function ran lists uses it (in f, or as BASE.NAME in another of files);
// any other top-level line (a type, a test block) when ran lists a
// function of f.
func fileExecLines(commit, f string, ran map[string]map[string]bool, scoped bool, files []string) int {
	a, _ := git("show", commit+":"+f)
	b, _ := git("show", "HEAD:"+f)
	old, cur := stripComments(string(a)), stripComments(string(b))
	if old == cur {
		return 0
	}
	olds, news := diffRangesW(old, cur)
	oldS, newS := strings.Split(old, "\n"), strings.Split(cur, "\n")
	n := 0
	count := func(src []string, rs [][2]int) {
		for _, r := range rs {
			for ln := r[0]; ln <= r[1]; ln++ {
				i := ln - 1
				if i < 0 || i >= len(src) {
					continue
				}
				if importLine.MatchString(strings.TrimSpace(src[i])) {
					continue
				}
				if !scoped {
					n++
					continue
				}
				if c := constDef.FindStringSubmatch(src[i]); c != nil {
					if constRan(f, c[1], newS, ran, files) {
						n++
					}
					continue
				}
				name, decl := enclosingDecl(src, i)
				if decl == "fn" && name != "" && !topDecl.MatchString(src[i]) {
					if ran[f][name] {
						n++
					}
					continue
				}
				if len(ran[f]) > 0 {
					n++
				}
			}
		}
	}
	count(oldS, olds)
	count(newS, news)
	return n
}

// constRan: whether a function ran lists uses constant name of f: in f's
// text src, or as BASE.NAME in another of files at HEAD.
func constRan(f, name string, src []string, ran map[string]map[string]bool, files []string) bool {
	for _, u := range usersOf(src, name) {
		if ran[f][u] {
			return true
		}
	}
	base := strings.TrimSuffix(filepath.Base(f), ".xo")
	for _, o := range files {
		if o == f || len(ran[o]) == 0 {
			continue
		}
		if b, err := git("show", "HEAD:"+o); err == nil {
			for _, u := range usersOf(strings.Split(string(b), "\n"), base+"."+name) {
				if ran[o][u] {
					return true
				}
			}
		}
	}
	return false
}

// diffRangesW: the changed line ranges (1-based, inclusive) of a and b,
// whitespace ignored (git diff -w).
func diffRangesW(a, b string) ([][2]int, [][2]int) {
	dir, err := os.MkdirTemp("", "stdcov-stale")
	if err != nil {
		return nil, nil
	}
	defer os.RemoveAll(dir)
	pa, pb := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	os.WriteFile(pa, []byte(a), 0o644)
	os.WriteFile(pb, []byte(b), 0o644)
	out, _ := exec.Command("git", "diff", "--no-index", "-w", "-U0", "--no-color", pa, pb).Output()
	olds, news, _ := parseHunks(out)
	return olds, news
}

// staleScope: the code a record of kind k for module m counts (decision
// 0820 with 0813's narrower kinds): the own files, the runtime files, and
// whether each counts only what the runs executed.
type staleScope struct {
	own       []string
	ownScoped bool
	rt        []string
	rtScoped  bool
}

func scopeOf(m, k string, hdr map[string]string, own []string, mods map[string]bool) staleScope {
	sc := staleScope{own: ownCode(own), ownScoped: ownScoped(hdr)}
	switch {
	case k == "interop":
		sc.own = interopFiles(m, own, mods)
		return sc
	case k == "race" || lineKinds[k]:
		return sc
	}
	reach, hasReach := hdr["reach"]
	switch {
	case staleKey == "api":
	case staleKey == "rt" || (!hasReach && !ranRecorded(hdr)):
		// no record of what the run reached: every file of its closure
		sc.own, sc.ownScoped = own, false
	case ranRecorded(hdr):
		sc.rt, sc.rtScoped = rtPaths(), true
	default:
		sc.rt = strings.Fields(strings.ReplaceAll(reach, ",", " "))
	}
	return sc
}

// staleCount: the changed lines of the code a record counts, and where.
func staleCount(m, k string, hdr map[string]string, own []string, mods map[string]bool) (int, []string) {
	commit := hdr["commit"]
	sc := scopeOf(m, k, hdr, own, mods)
	ran := parseRanHdr(hdr["ran"])
	n, where := execChange(commit, sc.own, ran, sc.ownScoped)
	if len(sc.rt) > 0 {
		n2, w2 := execChange(commit, sc.rt, ran, sc.rtScoped)
		n += n2
		where = append(where, w2...)
	}
	return n, where
}

// staleText: decision 0820's reason for a stale record.
func staleText(commit string, n int, where []string) string {
	return fmt.Sprintf("executed code changed since %s: %d lines, over %d (%s; rerun)", commit, n, staleBar, firstN(where, 3))
}
