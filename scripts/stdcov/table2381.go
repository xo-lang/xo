package main

// The condensed per module table (task #2381, owner 2026-12-16: "it all
// just says the same thing and may be best in a table"): one row per
// module with compact marks, the open gaps named in a list under it, and a
// note only for a module that differs from the pattern. It replaced a
// note per module (about 860 lines repeating the same sentences).

import (
	"fmt"
	"regexp"
	"strings"
)

var reFirstNum = regexp.MustCompile(`\d+`)

// marks: the table's test codes (the legend in howTested; lead, task
// #2381: one short cell): own, Go (Go's tests ported), D (a Go
// differential), T150 (150 cases of Go's test tables), then the recorded
// runs R (race), S (stress), F (fuzz: a recorded run or a harness in the
// rotation) and V (review), a run older than the module's code (no longer
// counted by decision 0820's rule, ev) marked with an asterisk.
func (f testFact) marks() string {
	s := []string{"own"}
	if f.ported {
		s = append(s, "Go")
	}
	if f.diff {
		s = append(s, "D")
	}
	if f.tables {
		s = append(s, "T"+reFirstNum.FindString(f.tablesText))
	}
	code := map[string]string{"race": "R", "stress": "S", "fuzz": "F", "review": "V"}
	fuzzed := len(f.fuzz) > 0
	for _, h := range f.history {
		k, d, _ := strings.Cut(h, " ")
		if k == "fuzz" && fuzzed {
			continue
		}
		c := code[k]
		if c == "" {
			continue
		}
		if !f.fresh[k] && d != "" {
			c += "*"
		}
		s = append(s, c)
	}
	if fuzzed {
		s = append(s, "F")
	}
	return strings.Join(s, " ")
}

// rePlainFeat: a features text that is the pattern (every mapped row done,
// the open gaps listed under the table); anything else gets a note, in
// the page's words (no "mapped Go rows": lead, task #2381).
var (
	rePlainFeat   = regexp.MustCompile(`^all \d+ mapped Go rows done, (no open stdaudit gap|\d+ open stdaudit gaps \(.*\))$`)
	reNPFeat      = regexp.MustCompile(`^all \d+ mapped Go rows done, no open stdaudit gap \((\d+) not planned by category, decision 0655 rule 8\)$`)
	rePartialFeat = regexp.MustCompile(`^\d+ of (\d+) mapped Go rows done, (\d+) partial`)
	reOutsideFeat = regexp.MustCompile(`^all \d+ mapped rows done, (\d+) outside Go's standard library without a symbol audit yet`)
)

// featNote: the note a module's features text needs, or "".
func featNote(f mark) string {
	t := f.text
	switch {
	case rePlainFeat.MatchString(t):
		return ""
	case reNPFeat.MatchString(t):
		return reNPFeat.ReplaceAllString(t, "$1 Go symbols not planned by category (rule 8)")
	case rePartialFeat.MatchString(t):
		m := rePartialFeat.FindStringSubmatch(t)
		return fmt.Sprintf("%s of the %s Go packages it covers are partial (the repository's coverage table says what is missing)", m[2], m[1])
	case reOutsideFeat.MatchString(t):
		m := reOutsideFeat.FindStringSubmatch(t)
		return fmt.Sprintf("%s of its rows are outside Go's standard library with no symbol audit yet (decision 0655)", m[1])
	}
	return t
}

// relShort: "v0.52.0" as "0.52.0"; the prelude's go-compiler-final tag
// (the first Xo compiler) as "first".
func relShort(rel string) string {
	if rel == "go-compiler-final" {
		return "first"
	}
	return strings.TrimPrefix(rel, "v")
}

// shortTime: shortPerf's "0.91 to 1.62x" as "0.91-1.62x", "no row" as
// "none", for a narrow cell.
func shortTime(t string) string {
	if t == "no row" {
		return "none"
	}
	return strings.Replace(t, " to ", "-", 1)
}

// modRow: what the condensed table shows of one module.
type modRow struct {
	m     string
	f, p  mark
	facts testFact
	rel   string
}

// writeModules writes the per module table, its open gaps and its notes.
func writeModules(w func(string, ...any), rows []modRow) {
	name := func(m string) string {
		if m == "prelude" {
			return "prelude"
		}
		return "std/" + m
	}
	w("| Module | Status | Gaps | Tests | vs Go | Added |")
	w("|---|---|---|---|---|---|")
	var gapped []string
	for _, r := range rows {
		gaps := "0"
		if gs := auditGaps(r.m); len(gs) > 0 {
			gaps = fmt.Sprintf("[%d](#gaps-%s)", len(gs), r.m)
			gapped = append(gapped, r.m)
		}
		// the bare name: "std/" made the phone's table scroll (the
		// intro says the rows are std modules)
		w(`| {{< anchor "mod-%s" >}}`+"`%s`"+` | %s | %s | %s | %s | %s |`,
			r.m, r.m, r.f.level, gaps, r.facts.marks(), shortTime(shortPerf(r.p)), relShort(r.rel))
	}
	// the site's CSS narrows this table on a phone (hides Added) by its
	// class, a goldmark block attribute (hugo.toml parser.attribute.block)
	w("{.stdcov}")
	w("")
	if len(gapped) > 0 {
		w("### Open gaps")
		w("")
		w("The Go symbols each module does not have yet, from the field audit ([scripts/stdaudit/map.txt](%sscripts/stdaudit/map.txt), which says what each one is).", gh)
		w("")
		for _, m := range gapped {
			gs := auditGaps(m)
			q := make([]string, len(gs))
			for i, g := range gs {
				q[i] = "`" + g + "`"
			}
			w(`- {{< anchor "gaps-%s" >}}`+"[`%s`](#mod-%s): %s", m, name(m), m, strings.Join(q, ", "))
		}
		w("")
	}
	type note struct{ m, text string }
	var notes []note
	for _, r := range rows {
		var parts []string
		if t := featNote(r.f); t != "" {
			parts = append(parts, strings.ToUpper(t[:1])+t[1:])
		}
		if shortPerf(r.p) == "see notes" {
			parts = append(parts, "Time against Go: "+r.p.text)
		}
		if len(parts) > 0 {
			notes = append(notes, note{r.m, strings.Join(parts, ". ")})
		}
	}
	if len(notes) > 0 {
		w("### Notes")
		w("")
		w("Only the modules that differ from the table's pattern: partial packages, symbols not planned by category (decision 0655 rule 8), a feature audit of a module no Go package maps to.")
		w("")
		for _, n := range notes {
			w(`- {{< anchor "note-%s" >}}`+"[`%s`](#mod-%s): %s.", n.m, name(n.m), n.m, strings.TrimSuffix(n.text, "."))
		}
		w("")
	}
}
