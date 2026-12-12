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

// sharedScopeShort: the modules of mods whose fuzz row comes from the
// shared harness but does not record its --run scope (run:, task #2061),
// so it cannot show which module's properties its cases covered (ds-3's
// tls row, 2026-12-12), each with its reason. Such a module is short of
// Proven in both release checks: a warning while the rows taken before
// stdproven 23bff5dcbe were re-taken, an error since the last landed
// (lead msg #499).
func sharedScopeShort(mods []string) map[string]string {
	out := map[string]string{}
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
			out[m] = fmt.Sprintf("fuzz.md is a %s row without run: (task #2061), so it cannot show it ran std/%s's properties: re-take it with stdproven at or after 23bff5dcbe", sharedHarness, m)
		}
	}
	return out
}
