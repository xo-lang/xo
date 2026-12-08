package main

// ran: header of std evidence (decision 0790, accepted 2026-12-06; task
// #874): the runtime functions (`// owner: rt` files) the evidence's runs
// executed, from the `--cover=func` profiles its xo processes wrote. An
// evidence run sets XO_COVER=func and a private XO_COVERPROFILE (the
// environment form of `xo test --cover=func --coverprofile`, task #1627),
// then records the union here as `PATH: fn, fn; PATH: fn` groups. stdcov
// -release marks the row stale through the runtime only when one of these
// functions changed. A run whose xo writes no profile (before #1627, or a
// process killed by a signal) gets no ran: header and keeps linked reach.

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// coverKinds: the evidence kinds whose runs record ran:. Timing kinds
// (perf, serverperf, timing) are left out: a hit byte per call must not
// move a timing. race is left out until task #1700 lands: the hit byte
// is a plain store, so a --race build reports every function two tasks
// enter as a data race on .xo.cover (exit 66; safetensors' stress run,
// 2026-12-07). Put it back with #1700's relaxed atomic store.
var coverKinds = map[string]bool{"stress": true, "fuzz": true, "scaling": true, "interop": true, "invariants": true}

// coverSetup points every xo this process starts at a private profile
// directory, unless the caller set XO_COVER itself. It answers the
// directory, "" when it set nothing.
func coverSetup() (string, error) {
	if os.Getenv("XO_COVER") != "" {
		return "", nil
	}
	dir, err := os.MkdirTemp("", "stdproven-cover-")
	if err != nil {
		return "", err
	}
	os.Setenv("XO_COVER", "func")
	os.Setenv("XO_COVERPROFILE", filepath.Join(dir, "cover-%p.out"))
	return dir, nil
}

// parseRan reads `mode: func` profiles (one `PATH FUNCTION` line per
// function that ran) and answers the functions of the files in keep, by
// path, each sorted and unique. FUNCTION is a qualified name; its last
// dot-separated part is the function's name in PATH. A profile of another
// mode is an error.
func parseRan(profiles []string, keep map[string]bool) (map[string][]string, error) {
	seen := map[string]map[string]bool{}
	for _, p := range profiles {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		first := true
		for sc.Scan() {
			l := strings.TrimSpace(sc.Text())
			if first {
				first = false
				if l != "mode: func" {
					f.Close()
					return nil, fmt.Errorf("%s: first line %q, want \"mode: func\"", p, l)
				}
				continue
			}
			path, fn, ok := strings.Cut(l, " ")
			if !ok || !keep[path] {
				continue
			}
			if i := strings.LastIndex(fn, "."); i >= 0 {
				fn = fn[i+1:]
			}
			if seen[path] == nil {
				seen[path] = map[string]bool{}
			}
			seen[path][fn] = true
		}
		err = sc.Err()
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	out := map[string][]string{}
	for path, fns := range seen {
		for fn := range fns {
			out[path] = append(out[path], fn)
		}
		sort.Strings(out[path])
	}
	return out, nil
}

// ranValue: the ran: header value of parseRan's answer, files sorted.
func ranValue(ran map[string][]string) string {
	var paths []string
	for p := range ran {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var groups []string
	for _, p := range paths {
		groups = append(groups, p+": "+strings.Join(ran[p], ", "))
	}
	return strings.Join(groups, "; ")
}

// recordRan writes the ran: header of std/evidence/MODULE/KIND.md from
// the profiles in dir; no profile leaves the file as it is.
func recordRan(root, dir, module, kind string) error {
	profiles, _ := filepath.Glob(filepath.Join(dir, "*.out"))
	if len(profiles) == 0 {
		return nil
	}
	rt, err := rtFiles(root)
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	for _, p := range rt {
		keep[p] = true
	}
	ran, err := parseRan(profiles, keep)
	if err != nil {
		return err
	}
	p := filepath.Join(root, "std", "evidence", module, kind+".md")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	text, err := setHeader(string(b), "ran", ranValue(ran))
	if err != nil {
		return fmt.Errorf("%s: %v", p, err)
	}
	return os.WriteFile(p, []byte(text), 0o644)
}
