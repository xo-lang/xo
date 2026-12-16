package main

// How std is tested (ADR 0774, task #1081): the page says what tests each
// module has at this commit instead of grading it. Proven no longer gates a
// release; std/evidence stays as history and is listed as such.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// testFacts: what tests module m has (marks, for the per module table),
// and the path of the first one for a link.
type testFact struct {
	ported, diff, tables bool
	fuzz                 []string        // fuzz harness file names
	stress               bool            // a stress program under std/evidence/m/stress
	history              []string        // "race 2026-12-01" for each passing evidence file
	fresh                map[string]bool // the kinds of history that still count (ev: decision 0820)
	diffText, tablesText string
	link                 string
	m                    string
}

func testFacts(m string) testFact {
	f := testFact{m: m}
	if corpus[m] {
		f.ported = true
		f.link = "internal/stdtest/testdata/corpus/" + m
	}
	if gd, ok := godiff[m]; ok {
		f.diff, f.diffText = true, gd.text
		if f.link == "" {
			f.link = gd.path
		}
	}
	if n := gotestsNote(m); n != "" {
		f.tables, f.tablesText = true, strings.TrimPrefix(n, "; ")
		if f.link == "" {
			f.link = "std/evidence/" + m + "/gotests.md"
		}
	}
	for _, p := range fuzz[m] {
		f.fuzz = append(f.fuzz, filepath.Base(p))
	}
	if len(f.fuzz) > 0 && f.link == "" {
		f.link = fuzz[m][0]
	}
	if st, err := os.Stat(filepath.Join(repo, "std/evidence", m, "stress", "main.xo")); err == nil && !st.IsDir() {
		f.stress = true
	}
	f.history = evHistory(m)
	f.fresh = map[string]bool{}
	for k := range ev(m) {
		f.fresh[k] = true
	}
	return f
}

// evHistory: the passing race, stress, fuzz and review evidence files of m
// with their dates, whatever the module's code did since (ADR 0774 item 4:
// history, not a grade).
func evHistory(m string) []string {
	var out []string
	for _, k := range []string{"race", "stress", "fuzz", "review"} {
		data, err := os.ReadFile(filepath.Join(repo, "std/evidence", m, k+".md"))
		if err != nil {
			continue
		}
		hdr := map[string]string{}
		for _, l := range strings.Split(string(data), "\n") {
			mm := reHdr.FindStringSubmatch(l)
			if mm == nil {
				break
			}
			hdr[mm[1]] = strings.TrimSpace(strings.SplitN(mm[2], "  #", 2)[0])
		}
		if hdr["result"] == "pass" {
			out = append(out, k+" "+hdr["date"])
		}
	}
	return out
}

// howTested: the page's "How std is tested" section: how and when std is
// tested, and the legend of the per module table's test marks with the
// number of modules (prelude included) that have each (task #2381: it was
// a list of the schedules and a table of counts).
func howTested(facts map[string]testFact, total, nmods int) string {
	var ported, diff, tables, fz, owned int
	runs := map[string]int{}
	for _, f := range facts {
		if f.ported {
			ported++
		}
		if f.diff {
			diff++
		}
		if f.tables {
			tables++
		}
		if len(f.fuzz) > 0 || strings.Contains(" "+strings.Join(f.history, " "), " fuzz ") {
			fz++
		}
		if !f.ported && !f.diff && !f.tables {
			owned++
		}
		for _, h := range f.history {
			k, _, _ := strings.Cut(h, " ")
			runs[k]++
		}
	}
	var b strings.Builder
	w := func(s string, a ...any) { fmt.Fprintf(&b, s+"\n", a...) }
	w("Std is tested the way Go's standard library is: every push runs the checks its change needs, main runs every backend's full suites, race and long tests on a schedule, a fuzz rotation runs on idle hosts, and every bug fix lands with a test that fails before it ([decision 0774](%sknowledgebase/decisions/0774-continuous-testing-replaces-proven.md)). A release ships when main is green on every target.", gh)
	w("")
	w("The table's test codes, with how many of the %d (the prelude and %d modules) have each:", total, nmods)
	w("")
	w("- **own**: the module's own tests, `xo test --std-module` (%d; %d have only these).", total, owned)
	w("- **Go**: Go's tests ported, `internal/stdtest/testdata/corpus` (%d).", ported)
	w("- **D**: a differential test against Go (%d).", diff)
	w("- **T**N: N cases of Go's test tables run through Go and the module (%d).", tables)
	w("- **R**, **S**, **V**: a recorded race, stress or review run under `std/evidence/` (%d, %d, %d). Every module also has a stress program checked against Go, run by hand.", runs["race"], runs["stress"], runs["review"])
	w("- **F**: a fuzz harness in the fuzz rotation, or a recorded fuzz run (%d).", fz)
	b.WriteString("- **\\***: after R, S, F or V, the recorded run is older than the module's code, kept as history.")
	return b.String()
}
