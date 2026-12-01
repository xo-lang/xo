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

// testFacts: what tests module m has, short (for the per module table) and
// long (for its note), and the path of the first one for a link.
type testFact struct {
	ported, diff, tables bool
	fuzz                 []string // fuzz harness file names
	stress               bool     // a stress program under std/evidence/m/stress
	history              []string // "race 2026-12-01" for each passing evidence file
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

func (f testFact) short() string {
	var s []string
	if f.ported {
		s = append(s, "Go's tests")
	} else if f.diff || f.tables {
		s = append(s, "Go differential")
	} else {
		s = append(s, "own tests")
	}
	if len(f.fuzz) > 0 {
		s = append(s, "fuzz")
	}
	return strings.Join(s, ", ") // every module has a stress program; the note says so
}

func (f testFact) long() string {
	s := []string{"its own tests (`xo test --std-module`)"}
	if f.ported {
		s = append(s, "Go's tests ported")
	}
	if f.diff {
		s = append(s, "a Go differential ("+f.diffText+")")
	}
	if f.tables {
		s = append(s, "Go's test tables run through Go and the module ("+strings.TrimPrefix(f.tablesText, "Go test tables: ")+")")
	}
	if len(f.fuzz) > 0 {
		q := make([]string, len(f.fuzz))
		for i, n := range f.fuzz {
			q[i] = "`" + n + "`"
		}
		s = append(s, "fuzz harnesses in the fuzz rotation ("+strings.Join(q, ", ")+")")
	}
	if f.stress {
		s = append(s, "a stress program checked against Go (`std/evidence/"+f.m+"/stress`), run by hand")
	}
	t := strings.Join(s, "; ")
	if len(f.history) > 0 {
		t += ". Earlier evidence runs, kept as history: " + strings.Join(f.history, ", ")
	}
	return t
}

// howTested: the page's "How std is tested" section, with counts of the
// modules (prelude included) that have each kind of test at this commit.
func howTested(facts map[string]testFact, total, nmods int) string {
	var ported, diff, fz, stress, owned int
	for _, f := range facts {
		if f.ported {
			ported++
		}
		if f.diff || f.tables {
			diff++
		}
		if len(f.fuzz) > 0 {
			fz++
		}
		if f.stress {
			stress++
		}
		if !f.ported && !f.diff && !f.tables {
			owned++
		}
	}
	var b strings.Builder
	w := func(s string, a ...any) { fmt.Fprintf(&b, s+"\n", a...) }
	w("Std is tested the way Go's standard library is: continuously, on every change and on a schedule, rather than by certifying modules one by one ([decision 0774](%sknowledgebase/decisions/0774-continuous-testing-replaces-proven.md)). A release ships when main is green on every target.", gh)
	w("")
	w("- **Every push** runs the checks its change needs: an xo build with the change, the module's own tests and the std checks, and the tests that prove the change.")
	w("- **On main, on a schedule**: the full test suites on every backend, and race and long tests across targets.")
	w("- **Fuzzing** runs as a rotation over the std fuzz harnesses on idle host time; a crash is filed as a bug and its input becomes a regression test.")
	w("- **Stress** runs by hand when a flake or concurrency bug is suspected, and for a new concurrency heavy module, with the module's stress program checking every result against Go's answer.")
	w("- **Every bug fix** lands with a test that fails before the fix and passes after it.")
	w("")
	w("What the %d (the prelude and %d modules) have at this commit:", total, nmods)
	w("")
	w("| Tests | Modules |")
	w("|---|---|")
	w("| Own tests (`xo test --std-module`) | %d |", total)
	w("| Go's tests ported (`internal/stdtest/testdata/corpus`) | %d |", ported)
	w("| A Go differential, or Go's test tables run through Go and the module | %d |", diff)
	w("| Own tests only | %d |", owned)
	w("| Fuzz harnesses | %d |", fz)
	w("| A stress program checked against Go | %d |", stress)
	w("")
	b.WriteString("Earlier releases graded each module Early, Solid or Proven from committed race, stress, fuzz and review runs (decisions 0461, 0616 and 0760). Those grades no longer gate a release; the runs stay under `std/evidence/` as history and are listed in each module's note.")
	return b.String()
}
