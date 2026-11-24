package main

// Decision 0769's evidence kinds (task #873): interop, scaling and
// invariants, in 0616's std/evidence/MODULE/KIND.md layout.
//
// A module newly graded Proven needs interop and scaling, and invariants
// when its spec states a security or privacy rule (invariantModules, or a
// module that has an invariants.md). The modules Proven when the kinds
// landed (proven0769, from scripts/stdcov/proven-0769.txt) keep the grade
// and backfill by the 0.57 tag: until then the page names the kinds each
// still lacks, and from the 0.57 cut (a v0.57.0 or later tag, or a
// -release -minor of v0.56.0 or later) every module needs them.

import (
	_ "embed"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// kinds0769: the evidence kinds decision 0769 adds, in page order.
var kinds0769 = []string{"interop", "scaling", "invariants"}

// invariantModules: modules whose spec states a security or privacy rule
// (0769 item 4). std/ui's "a server field never leaves the server"
// (decision 0719) is the one 0769 names; #874's backfill adds the others.
var invariantModules = set("ui")

// backfillMinor: the minor whose tag ends 0769's backfill.
const backfillMinor = 57

// releaseMinor: the -minor flag of a -release run ("" for none).
var releaseMinor string

var proven0769Set map[string]bool

// proven0769Text: scripts/stdcov/proven-0769.txt, built in so the list
// does not depend on the directory stdcov runs from.
//
//go:embed proven-0769.txt
var proven0769Text string

// proven0769: the modules Proven when the kinds landed.
func proven0769() map[string]bool {
	if proven0769Set != nil {
		return proven0769Set
	}
	proven0769Set = map[string]bool{}
	for _, l := range strings.Split(proven0769Text, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			proven0769Set[l] = true
		}
	}
	return proven0769Set
}

var reMinorNum = regexp.MustCompile(`^v0\.(\d+)\.0$`)

// minorAtLeast: whether tag is v0.N.0 with N >= n.
func minorAtLeast(tag string, n int) bool {
	m := reMinorNum.FindStringSubmatch(tag)
	if m == nil {
		return false
	}
	v, _ := strconv.Atoi(m[1])
	return v >= n
}

var backfillOverSet, backfillOverRead bool

// backfillOver: whether 0769's backfill window has closed: a v0.57.0 or
// later tag exists, or a -release run cuts 0.57 or later (its -minor is
// v0.56.0 or later).
func backfillOver() bool {
	if minorAtLeast(releaseMinor, backfillMinor-1) {
		return true
	}
	if backfillOverRead {
		return backfillOverSet
	}
	backfillOverRead = true
	for _, t := range strings.Fields(sh("git", "tag", "-l", "v0.*.0")) {
		if minorAtLeast(t, backfillMinor) {
			backfillOverSet = true
		}
	}
	return backfillOverSet
}

// need0769: the 0769 kinds module m needs (the ones it has a file for,
// too: like review.md, an existing file must pass).
func need0769(m string) []string {
	var need []string
	for _, k := range kinds0769 {
		_, err := os.Stat(filepath.Join(repo, "std/evidence", m, k+".md"))
		has := err == nil
		if k == "invariants" && !invariantModules[m] && !has {
			continue
		}
		need = append(need, k)
	}
	return need
}

// owed0769: the 0769 kinds a module in its backfill window still lacks
// (nil when none, or when the module is not in the window: then testNeed
// asks for them).
func owed0769(m string) []string {
	if backfillOver() || !proven0769()[m] {
		return nil
	}
	e := ev(m)
	var owed []string
	for _, k := range need0769(m) {
		if _, ok := e[k]; !ok {
			owed = append(owed, k)
		}
	}
	return owed
}

// grandfathered0769: whether module m's 0769 kinds are owed by the 0.57
// tag rather than needed now.
func grandfathered0769(m string) bool {
	return !backfillOver() && proven0769()[m]
}

// owedNote: "; 0769 backfill by 0.57: interop, scaling" or "".
func owedNote(m string) string {
	if o := owed0769(m); len(o) > 0 {
		return "; decision 0769 backfill by the 0.57 tag: " + strings.Join(o, ", ")
	}
	return ""
}

// evCounts0769: interop may be result: n/a (a module that ports nothing),
// with its reason in measure.
func evCounts0769(kind string, hdr map[string]string) bool {
	return kind == "interop" && hdr["result"] == "n/a" && strings.TrimSpace(hdr["measure"]) != ""
}
