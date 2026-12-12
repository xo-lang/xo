package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// sharedHarness is the test file many modules' fuzz properties share
// (scripts/stdproven's sharedHarness).
const sharedHarness = "std/testing_test.xo"

// sharedScopeIsError: whether a shared-harness fuzz row without run:
// counts against Proven. A warning until the rows taken before task #2061
// (stdproven 23bff5dcbe, 2026-12-12) are re-taken (lead msg #499); the
// push that re-takes the last flips it.
const sharedScopeIsError = false

// sharedScopeWarnings: each fuzz row of mods from the shared harness
// that does not record its --run scope (run:, task #2061), so it cannot
// show which module's properties its cases covered (ds-3's tls row,
// 2026-12-12).
func sharedScopeWarnings(mods []string) []string {
	var out []string
	for _, m := range mods {
		p := filepath.Join(repo, "std", "evidence", m, "fuzz.md")
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		shared, scoped := false, false
		for _, l := range strings.Split(string(b), "\n") {
			if strings.TrimSpace(l) == "" {
				break // the header ends at the first blank line
			}
			if strings.HasPrefix(l, "measure:") && strings.Contains(l, sharedHarness) {
				shared = true
			}
			if strings.HasPrefix(l, "run:") {
				scoped = true
			}
		}
		if shared && !scoped {
			out = append(out, fmt.Sprintf("std/evidence/%s/fuzz.md: a %s row without run: (task #2061): it cannot show it ran std/%s's properties; re-take it with stdproven at or after 23bff5dcbe", m, sharedHarness, m))
		}
	}
	return out
}

// printSharedScope prints sharedScopeWarnings as warnings (or, once
// sharedScopeIsError, errors) after a release check's modules.
func printSharedScope(mods []string) {
	w := sharedScopeWarnings(mods)
	if len(w) == 0 {
		return
	}
	kind := "warning"
	if sharedScopeIsError {
		kind = "error"
	}
	for _, l := range w {
		fmt.Printf("%s: %s\n", kind, l)
	}
	fmt.Printf("%s: %d shared-harness fuzz rows without run: (task #2061)\n", kind, len(w))
}
