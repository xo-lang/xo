package main

// Decision 0769's evidence kinds (task #873): interop, scaling and
// invariants, in 0616's std/evidence/MODULE/KIND.md layout.
//
// A Proven module needs interop and scaling, and invariants when its spec
// states a security or privacy rule (invariantModules, or a module that
// has an invariants.md). The backfill window for the modules Proven when
// the kinds landed closed with the v0.57.0 tag; decision 0820 (owner,
// 2026-12-14) removed it, with 0760's -minor flag it read: every module
// needs them.

import (
	"os"
	"path/filepath"
	"strings"
)

// kinds0769: the evidence kinds decision 0769 adds, in page order.
var kinds0769 = []string{"interop", "scaling", "invariants"}

// invariantModules: modules whose spec states a security or privacy rule
// (0769 item 4). std/ui's "a server field never leaves the server"
// (decision 0719) is the one 0769 names; #874's backfill adds the others.
var invariantModules = set("ui")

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

// evCounts0769: interop may be result: n/a (a module that ports nothing),
// with its reason in measure.
func evCounts0769(kind string, hdr map[string]string) bool {
	return kind == "interop" && hdr["result"] == "n/a" && strings.TrimSpace(hdr["measure"]) != ""
}
