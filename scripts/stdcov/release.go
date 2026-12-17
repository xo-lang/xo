package main

// The release Proven check (decision 0760, task #789): `go run
// ./scripts/stdcov -release` lists each std module short of Proven at this
// commit and exits 1 while any remain: every evidence kind the module needs
// is committed under std/evidence/MODULE/ with a passing result and not
// stale by decision 0820 (release_own.go; the page's fresh() reads the same
// rule since task #2192), or with -mode=hash a `source:` hash equal to the
// module's hash now (`go run ./scripts/stdproven hash MODULE`). The kinds are the page's testNeed (race,
// stress, fuzz, plus review and gotests where they apply) and perf, except
// for a helper whose perf is its users' (perfHelpers) or a module whose perf
// row is a committed bench/results file (perfRows, which has no hash).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// curHash: the module's source hash now (decision 0616 section 3). A
// variable for tests.
var curHash = func(m string) string {
	return strings.TrimSpace(strings.SplitN(sh("go", "run", "./scripts/stdproven", "hash", m), "\n", 2)[0])
}

// readHdr: the key: value header of an evidence file; ok false when the
// file is missing.
func readHdr(path string) (map[string]string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	hdr := map[string]string{}
	for _, l := range strings.Split(string(data), "\n") {
		mm := reHdr.FindStringSubmatch(l)
		if mm == nil {
			break
		}
		hdr[mm[1]] = strings.TrimSpace(strings.SplitN(mm[2], "  #", 2)[0])
	}
	return hdr, true
}

// releaseNeed: the evidence kinds module m needs to ship in a release.
func releaseNeed(m string) []string {
	need := testNeed(m)
	if _, helper := perfHelpers[m]; helper {
		return need
	}
	if _, err := os.Stat(filepath.Join(repo, "std/evidence", m, "perf.md")); err != nil {
		if _, row := perfRows[m]; row {
			return need
		}
	}
	return append(need, "perf")
}

// releaseShort: why module m is short of Proven for a release, nil when it
// is not.
func releaseShort(m string) []string {
	var why []string
	cur := ""
	for _, k := range releaseNeed(m) {
		rel := "std/evidence/" + m + "/" + k + ".md"
		hdr, ok := readHdr(filepath.Join(repo, rel))
		if !ok {
			why = append(why, "no "+rel)
			continue
		}
		if !evCounts(k, hdr) {
			why = append(why, fmt.Sprintf("%s result %q", rel, hdr["result"]))
			continue
		}
		if cur == "" {
			cur = curHash(m)
		}
		if hdr["source"] != cur {
			src := hdr["source"]
			if src == "" {
				src = "none"
			}
			why = append(why, fmt.Sprintf("%s source %s, the module's hash is %s (rerun)", rel, short(src), short(cur)))
		}
	}
	return why
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// stdModules: the std modules a release ships (std/*.xo but tests, the
// prelude and std/internal), sorted.
func stdModules() []string {
	std := filepath.Join(repo, "std")
	ents, err := os.ReadDir(std)
	if err != nil {
		die("%v", err)
	}
	var mods []string
	for _, e := range ents {
		n := e.Name()
		if !e.IsDir() && stdPublic(std, strings.TrimSuffix(n, ".xo")) && strings.HasSuffix(n, ".xo") {
			mods = append(mods, strings.TrimSuffix(n, ".xo"))
		}
		if !e.IsDir() {
			continue
		}
		// a nested module std/DIR/NAME.xo (task #2404)
		sub, err := os.ReadDir(filepath.Join(std, n))
		if err != nil {
			die("%v", err)
		}
		for _, f := range sub {
			rel := n + "/" + strings.TrimSuffix(f.Name(), ".xo")
			if !f.IsDir() && strings.HasSuffix(f.Name(), ".xo") && stdPublic(std, rel) {
				mods = append(mods, rel)
			}
		}
	}
	sort.Strings(mods)
	return mods
}

// stdPublic: compiler/check/locate.xo's std_public, the one rule for which
// paths below std/ are public modules (decision 0833): NAME for NAME.xo
// (not prelude or internal), or DIR/NAME for DIR/NAME.xo beside its parent
// module DIR.xo, DIR not native, llrt or testdata; never a test file.
func stdPublic(std, rel string) bool {
	parts := strings.Split(rel, "/")
	if rel == "" || strings.HasSuffix(rel, "_test") {
		return false
	}
	for _, p := range parts {
		if p == "" || strings.HasPrefix(p, ".") {
			return false
		}
	}
	if len(parts) > 2 || (len(parts) == 2 && (parts[0] == "native" || parts[0] == "llrt" || parts[0] == "testdata")) {
		return false
	}
	has := func(n string) bool {
		_, err := os.Stat(filepath.Join(std, n+".xo"))
		return err == nil
	}
	if !has(rel) {
		return false
	}
	if len(parts) == 1 {
		return rel != "prelude" && rel != "internal"
	}
	return has(parts[0])
}

// releaseCheck prints each module short of Proven with its reasons and
// answers how many there are.
func releaseCheck(mods []string) int {
	n := 0
	scope := sharedScopeShort(mods)
	for _, m := range mods {
		why := releaseShort(m)
		if r, ok := scope[m]; ok {
			why = append(why, r)
		}
		if len(why) == 0 {
			continue
		}
		n++
		fmt.Printf("std/%s: %s\n", m, strings.Join(why, "; "))
	}
	if n == 0 {
		fmt.Printf("release check: all %d std modules Proven (decision 0760)\n", len(mods))
	} else {
		fmt.Printf("release check: %d of %d std modules short of Proven (decision 0760): get their evidence, or the owner ships them as experimental, named in the release notes\n", n, len(mods))
	}
	return n
}
