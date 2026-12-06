// Command stdcoverage prints the std API that no corpus or golden reaches
// (internal/stdcoverage): every top level function and method std/*.xo and
// std/native/prelude.xo declare, marked against the calls the generated
// corpora and the program goldens make, so a new declaration can be given
// a corpus before it lands. The name scan also counts std's own _test.xo
// files (StdTestsText, task #1606): a module's tests reach its API too,
// while the resolved -sweep keeps to the corpora and goldens.
//
//	go run ./scripts/stdcoverage
//	go run ./scripts/stdcoverage -check   # exit 1 when allow.txt is not enough
//	go run ./scripts/stdcoverage -programs > dirs.txt   # the sweep's list
//	go run ./scripts/stdcoverage -edges=OUT -dirs=dirs.txt  # resolution vs scan
//	XO_CLI=bin/xo go run ./scripts/stdcoverage -sweep [-check]  # resolved, as the test
//
// -sweep counts a declaration only when a call resolves to it
// (stdcoverage.Sweep over `xo dev edges`), as internal/repotest's
// TestStdAPICovered does in gate.sh's stdcov step; without it the list is
// the name scan's, which over-claims a method whose name some other call
// has.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/xo-lang/xo/internal/stdcoverage"
	"github.com/xo-lang/xo/internal/xotool"
)

func main() {
	check := flag.Bool("check", false, "exit 1 when an uncovered declaration is not in allow.txt")
	edgesDir := flag.String("edges", "", "a directory of `xo dev edges` output: report the resolution's coverage and its difference from the name scan")
	dirsFile := flag.String("dirs", "", "a file of program directories (one per line, relative to the root): the name scan reads only those, so the comparison is like with like")
	programs := flag.Bool("programs", false, "print the program directories a `xo dev edges` sweep runs over, one per line: the file -dirs reads")
	sweep := flag.Bool("sweep", false, "the resolved coverage: run `xo dev edges` ($XO_CLI) over every program directory, as TestStdAPICovered does, instead of the name scan")
	listDir := flag.String("list", "", "with -edges: write `uncovered.txt`, `over.txt` and `under.txt` in this directory, one `module.symbol (kind)` an entry, `[impl]` on a method whose name a covered interface method has (so a sharded audit's lists can be merged)")
	since := flag.String("since", "", "the check of a change (task #259): the std modules a change since this git revision edits, and those its edited programs used, each declaration needing a resolved call from a program whose build reads the module ($XO_CLI lists inputs and sweeps only those) or an allow.txt line; exit 1 when one has neither")
	flag.Parse()
	root, err := xotool.Root()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage:", err)
		os.Exit(1)
	}
	if *since != "" {
		os.Exit(checkSince(root, *since))
	}
	if *programs {
		dirs, err := stdcoverage.ProgramDirs(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
		for _, d := range dirs {
			fmt.Println(filepath.ToSlash(d))
		}
		return
	}
	var entries []stdcoverage.Entry
	var total int
	if *sweep {
		xo := os.Getenv("XO_CLI")
		if xo == "" {
			fmt.Fprintln(os.Stderr, "stdcoverage: -sweep needs XO_CLI, the xo to run")
			os.Exit(2)
		}
		work, err := os.MkdirTemp("", "stdcoverage-sweep")
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
		defer os.RemoveAll(work)
		edges, failed, err := stdcoverage.Sweep(root, xo, work, stdcoverage.Jobs())
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
		for _, f := range failed {
			fmt.Fprintln(os.Stderr, "stdcoverage: not counted:", f)
		}
		entries, total, _, err = stdcoverage.UncoveredResolved(root, edges)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
		if report(entries, total) && *check {
			os.RemoveAll(work)
			os.Exit(1)
		}
		return
	}
	if *dirsFile != "" {
		dirs, err := readDirs(*dirsFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
		text, err := stdcoverage.CorpusTextIn(root, dirs)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
		entries, total, err = stdcoverage.UncoveredIn(root, text)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
	} else {
		entries, total, err = stdcoverage.Uncovered(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcoverage:", err)
			os.Exit(1)
		}
	}
	if *edgesDir != "" {
		resolved(os.Stdout, root, *edgesDir, *listDir, entries, total)
		return
	}
	if report(entries, total) && *check {
		os.Exit(1)
	}
}

// report prints the uncovered declarations by module and those allow.txt
// does not name, and says whether there are any of the latter.
func report(entries []stdcoverage.Entry, total int) bool {
	rules, err := stdcoverage.Allow()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage:", err)
		os.Exit(1)
	}
	allowed := func(e stdcoverage.Entry) bool {
		for _, r := range rules {
			if r.Match(e) {
				return true
			}
		}
		return false
	}
	byModule := map[string][]stdcoverage.Entry{}
	var open []stdcoverage.Entry
	for _, e := range entries {
		byModule[e.Module] = append(byModule[e.Module], e)
		if !allowed(e) {
			open = append(open, e)
		}
	}
	fmt.Printf("%d declarations, %d uncovered, %d of those in allow.txt\n", total, len(entries), len(entries)-len(open))
	mods := make([]string, 0, len(byModule))
	for m := range byModule {
		mods = append(mods, m)
	}
	sort.Strings(mods)
	for _, m := range mods {
		fmt.Printf("== %s (%d)\n", m, len(byModule[m]))
		for _, e := range byModule[m] {
			fmt.Printf("  %s\n", e.Symbol)
		}
	}
	if len(open) > 0 {
		fmt.Printf("\nnot in allow.txt (%d):\n", len(open))
		for _, e := range open {
			fmt.Printf("  %s.%s (%s)\n", e.Module, e.Symbol, e.Kind)
		}
	}
	return len(open) > 0
}

// readDirs reads the program directories of -dirs: one path per line,
// blank lines and # comments skipped.
func readDirs(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		out = append(out, l)
	}
	return out, nil
}

// resolved prints the coverage the checker's resolution gives, and the
// difference from the name scan: the declarations the scan calls covered
// that no edge reaches (what it over-claims), and those the scan calls
// uncovered that an edge does reach (what it under-claims). The two lists
// are what a decision to replace the scan with edges has to answer for.
// listDir, when set, writes the three lists to files, each entry marked
// [impl] as in the printed over list, so a sweep split into shards can be
// merged (an entry is uncovered only when every shard says so, and the
// mark survives the merge).
func resolved(w io.Writer, root, dir, listDir string, scanned []stdcoverage.Entry, total int) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.tsv"))
	if err != nil || len(paths) == 0 {
		fmt.Fprintf(w, "stdcoverage: no .tsv edge files under %s\n", dir)
		os.Exit(1)
	}
	edges, err := stdcoverage.ReadEdges(paths)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage:", err)
		os.Exit(1)
	}
	got, _, impls, err := stdcoverage.UncoveredResolved(root, edges)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage:", err)
		os.Exit(1)
	}
	key := func(e stdcoverage.Entry) string { return e.Module + "." + e.Symbol + " (" + e.Kind + ")" }
	scannedSet := map[string]bool{} // declarations the name scan calls uncovered
	for _, e := range scanned {
		scannedSet[key(e)] = true
	}
	gotSet := map[string]bool{} // declarations the edges call uncovered
	for _, e := range got {
		gotSet[key(e)] = true
	}
	var over, under []string
	for k := range scannedSet {
		if !gotSet[k] {
			under = append(under, k)
		}
	}
	for k := range gotSet {
		if !scannedSet[k] {
			over = append(over, k)
		}
	}
	sort.Strings(over)
	sort.Strings(under)
	nimpl := 0
	for _, k := range over {
		if impls[k] {
			nimpl++
		}
	}
	fmt.Fprintf(w, "%d declarations, %d uncovered by the name scan, %d uncovered by %d edges\n", total, len(scanned), len(got), len(edges))
	fmt.Fprintf(w, "the scan covered, no edge reaches (%d, %d of them methods whose name a covered interface method has):\n", len(over), nimpl)
	for _, k := range over {
		mark := ""
		if impls[k] {
			mark = "  [impl]"
		}
		fmt.Fprintf(w, "  %s%s\n", k, mark)
	}
	fmt.Fprintf(w, "the scan did not cover, an edge reaches (%d):\n", len(under))
	for _, k := range under {
		fmt.Fprintf(w, "  %s\n", k)
	}
	if listDir != "" {
		var gotList []string
		for k := range gotSet {
			gotList = append(gotList, k)
		}
		sort.Strings(gotList)
		writeList(listDir, "uncovered.txt", gotList, impls)
		writeList(listDir, "over.txt", over, impls)
		writeList(listDir, "under.txt", under, impls)
	}
}

// writeList writes keys to listDir/name, one an entry, `[impl]` where the
// run's interface marking says a method's name a covered interface method
// has.
func writeList(listDir, name string, keys []string, impls map[string]bool) {
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		if impls[k] {
			b.WriteString("  [impl]")
		}
		b.WriteString("\n")
	}
	if err := os.WriteFile(filepath.Join(listDir, name), []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage:", err)
		os.Exit(1)
	}
}

// checkSince is -since: the added declarations, their check, the status.
func checkSince(root, base string) int {
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		fmt.Fprintln(os.Stderr, "stdcoverage -since needs XO_CLI, the xo to sweep with")
		return 2
	}
	work, err := os.MkdirTemp("", "stdcov-since-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage:", err)
		return 2
	}
	defer os.RemoveAll(work)
	modules, swept, open, failed, err := stdcoverage.CheckEdited(root, xo, work, base, stdcoverage.Jobs())
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcoverage -since:", err)
		return 2
	}
	fmt.Printf("stdcoverage -since=%s: %d module(s) checked (%s), %d program(s) swept\n", base, len(modules), strings.Join(modules, " "), len(swept))
	code := 0
	for _, f := range failed {
		fmt.Printf("xo dev edges failed, so its calls are not counted: %s\n", f)
		code = 1
	}
	for _, e := range open {
		fmt.Printf("%s.%s (%s) has no resolved call from a corpus or golden: add one, or a line to internal/stdcoverage/allow.txt with the reason it cannot have one\n", e.Module, e.Symbol, e.Kind)
		code = 1
	}
	return code
}
