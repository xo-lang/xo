package main

// The race and long test rotation (ADR 0774 item 2, task #1108): the
// units scripts/lead/racelong.sh runs in turn on hosts 2 and 3 (and a
// daily slice on the linux/amd64 host), each unit one name without
// spaces, so it travels to the host as one argument:
//
//	race:std:MODULE     xo test --race of MODULE's tests (raceRuns: the
//	                    std/native and std test files and its corpus)
//	race:compiler:DIR   xo test --race of compiler/DIR's _test.xo files
//	long:PKG:K          go test, without -short, of the K-th chunk of
//	                    PKG's tests that skip under -short
//
// A long unit names its chunk by number; the host lists the chunk again
// at the same commit, so no test pattern crosses ssh.

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// longChunk is how many short-skipped tests one long unit runs at most.
const longChunk = 6

// Long units by duration (task #1983, lead 2026-12-11: six chunks of
// internal/llvm, internal/devgoldens and internal/stdtest timed out at 25
// minutes on a busy host, with no test stuck, because a chunk of six held
// six slow tests). longTimesFile lists each short-skipped test's measured
// seconds ("PKG TEST SECONDS", tab separated; scripts/stdproven
// longtimes LOG... rebuilds it from racelong logs, whose long units run
// go test -v). A chunk takes tests in name order until the next would pass
// longBudget, at most longChunk of them; a test with no row counts as
// longBudget / longChunk, so with no rows every chunk is six tests, as
// before.
const longTimesFile = "scripts/stdproven/testdata/longtimes.tsv"

// longBudget is a chunk's measured time at most, a third of the
// rotation's 25-minute timeout so a host under load still fits it.
const longBudget = 8 * time.Minute

// longTimes reads longTimesFile under root: package, then test, then
// its seconds. A missing file is no rows.
func longTimes(root string) (map[string]map[string]float64, error) {
	out := map[string]map[string]float64{}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(longTimesFile)))
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("%s:%d: want PKG, TEST and SECONDS, tab separated", longTimesFile, i+1)
		}
		s, err := strconv.ParseFloat(f[2], 64)
		if err != nil || s < 0 {
			return nil, fmt.Errorf("%s:%d: seconds %q", longTimesFile, i+1, f[2])
		}
		if out[f[0]] == nil {
			out[f[0]] = map[string]float64{}
		}
		out[f[0]][f[1]] = s
	}
	return out, nil
}

// longRoots are the trees whose Go test packages the long units cover.
var longRoots = []string{"cmd", "internal", "mod", "scripts"}

var testFuncRe = regexp.MustCompile(`^func (Test[A-Za-z0-9_]*)\(`)

// shortTests maps each Go package directory under root's longRoots
// (slash separated, relative to root) to the sorted top-level tests that
// call testing.Short.
func shortTests(root string) (map[string][]string, error) {
	pk := map[string]map[string]bool{}
	for _, r := range longRoots {
		err := filepath.Walk(filepath.Join(root, r), func(p string, fi os.FileInfo, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if fi.IsDir() {
				if n := fi.Name(); n == "testdata" || strings.HasPrefix(n, ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, "_test.go") {
				return nil
			}
			f, err := os.Open(p)
			if err != nil {
				return err
			}
			defer f.Close()
			rel, _ := filepath.Rel(root, filepath.Dir(p))
			rel = filepath.ToSlash(rel)
			cur := ""
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				line := sc.Text()
				if strings.HasPrefix(line, "func ") {
					cur = ""
					if m := testFuncRe.FindStringSubmatch(line); m != nil {
						cur = m[1]
					}
				}
				if cur != "" && strings.Contains(line, "testing.Short()") {
					if pk[rel] == nil {
						pk[rel] = map[string]bool{}
					}
					pk[rel][cur] = true
				}
			}
			return sc.Err()
		})
		if err != nil {
			return nil, err
		}
	}
	out := map[string][]string{}
	for d, set := range pk {
		var names []string
		for n := range set {
			names = append(names, n)
		}
		sort.Strings(names)
		out[d] = names
	}
	return out, nil
}

// longChunks splits a package's tests, in name order, into chunks of at
// most longChunk tests whose measured seconds (secs; a test without one
// counts longBudget / longChunk) stay within longBudget; a test over the
// budget alone is a chunk of its own.
func longChunks(names []string, secs map[string]float64) [][]string {
	unknown := longBudget.Seconds() / longChunk
	var cs [][]string
	var cur []string
	sum := 0.0
	for _, n := range names {
		s, ok := secs[n]
		if !ok {
			s = unknown
		}
		if len(cur) > 0 && (len(cur) == longChunk || sum+s > longBudget.Seconds()+1e-9) {
			cs = append(cs, cur)
			cur, sum = nil, 0
		}
		cur = append(cur, n)
		sum += s
	}
	if len(cur) > 0 {
		cs = append(cs, cur)
	}
	return cs
}

// raceStdModules: the std modules with a race run (raceRuns), sorted.
func raceStdModules(root string) []string {
	seen := map[string]bool{}
	for _, g := range []string{"std/*_test.xo", "std/native/*_test.xo"} {
		fs, _ := filepath.Glob(filepath.Join(root, g))
		for _, f := range fs {
			seen[strings.TrimSuffix(filepath.Base(f), "_test.xo")] = true
		}
	}
	var mods []string
	for m := range seen {
		if len(raceRuns(root, m)) > 0 {
			mods = append(mods, m)
		}
	}
	sort.Strings(mods)
	return mods
}

// raceCompilerDirs: the compiler/ directories with _test.xo files,
// relative to compiler/, sorted.
func raceCompilerDirs(root string) []string {
	seen := map[string]bool{}
	filepath.Walk(filepath.Join(root, "compiler"), func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if fi.IsDir() && fi.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !fi.IsDir() && strings.HasSuffix(p, "_test.xo") {
			rel, _ := filepath.Rel(filepath.Join(root, "compiler"), filepath.Dir(p))
			seen[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	var ds []string
	for d := range seen {
		ds = append(ds, d)
	}
	sort.Strings(ds)
	return ds
}

// racelongUnits lists every unit of the rotation in its fixed order:
// the std race units, the compiler race units, then the long units.
func racelongUnits(root string) ([]string, error) {
	var us []string
	for _, m := range raceStdModules(root) {
		us = append(us, "race:std:"+m)
	}
	for _, d := range raceCompilerDirs(root) {
		us = append(us, "race:compiler:"+d)
	}
	st, err := shortTests(root)
	if err != nil {
		return nil, err
	}
	var pkgs []string
	for p := range st {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	lt, err := longTimes(root)
	if err != nil {
		return nil, err
	}
	for _, p := range pkgs {
		for k := range longChunks(st[p], lt[p]) {
			us = append(us, fmt.Sprintf("long:%s:%d", p, k))
		}
	}
	return us, nil
}

// unitCommands turns one unit into the commands that run it, from root.
func unitCommands(root, unit, backend, timeout string) ([][]string, error) {
	xo := filepath.Join(root, "bin", "xo")
	f := strings.SplitN(unit, ":", 3)
	if len(f) != 3 || f[2] == "" {
		return nil, fmt.Errorf("unit %q: want race:std:MODULE, race:compiler:DIR or long:PKG:K", unit)
	}
	switch f[0] + ":" + f[1] {
	case "race:std":
		runs := raceRuns(root, f[2])
		if len(runs) == 0 {
			return nil, fmt.Errorf("unit %s: std module %s has no race run", unit, f[2])
		}
		var cs [][]string
		for _, r := range runs {
			cs = append(cs, append([]string{xo}, raceTestArgs(backend, timeout, r)...))
		}
		return cs, nil
	case "race:compiler":
		d := filepath.Join("compiler", filepath.FromSlash(f[2]))
		if fi, err := os.Stat(filepath.Join(root, d)); err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("unit %s: no directory %s", unit, d)
		}
		return [][]string{{xo, "test", "--race", "--backend=" + backend, "--timeout=" + timeout, d}}, nil
	}
	if f[0] != "long" {
		return nil, fmt.Errorf("unit %q: unknown kind", unit)
	}
	i := strings.LastIndex(unit, ":")
	pkg, ks := unit[len("long:"):i], unit[i+1:]
	k, err := strconv.Atoi(ks)
	if err != nil {
		return nil, fmt.Errorf("unit %s: chunk %q is not a number", unit, ks)
	}
	st, err := shortTests(root)
	if err != nil {
		return nil, err
	}
	lt, err := longTimes(root)
	if err != nil {
		return nil, err
	}
	cs := longChunks(st[pkg], lt[pkg])
	if k < 0 || k >= len(cs) {
		return nil, fmt.Errorf("unit %s: %s has %d chunk(s) of short-skipped tests at this commit", unit, pkg, len(cs))
	}
	var secs float64
	for _, n := range cs[k] {
		if s, ok := lt[pkg][n]; ok {
			secs += s
		} else {
			secs += (longBudget / longChunk).Seconds()
		}
	}
	// -v: the log carries each test's time for longTimesFile (#1983)
	return [][]string{{"go", "test", "-count=1", "-v", "-timeout=" + chunkTimeout(timeout, secs), "-run", "^(" + strings.Join(cs[k], "|") + ")$", "./" + pkg}}, nil
}

// units runs the named units one after another, each command's output
// streamed, and ends each unit with a `racelong: pass|fail UNIT` line.
// Past -budget-min minutes a unit not yet started prints `racelong: skip
// UNIT` (racelong.sh runs it next time). The error names the failures.
func units(args []string) error {
	fs := flag.NewFlagSet("units", flag.ExitOnError)
	backend := fs.String("backend", "llvm", "xo backend of the race units")
	timeout := fs.String("timeout", "30m", "each command's test timeout")
	budget := fs.Int("budget-min", 0, "start no unit after this many minutes (0: no limit)")
	fs.Parse(args)
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	t0 := time.Now()
	var failed []string
	for _, u := range fs.Args() {
		if *budget > 0 && time.Since(t0) > time.Duration(*budget)*time.Minute {
			fmt.Println("racelong: skip " + u)
			continue
		}
		cmds, err := unitCommands(root, u, *backend, *timeout)
		if err != nil {
			fmt.Println("racelong: " + u + ": " + err.Error())
			fmt.Println("racelong: fail " + u)
			failed = append(failed, u)
			continue
		}
		ok := true
		for _, c := range cmds {
			fmt.Printf("racelong: %s: %s (%s)\n", u, strings.Join(c[1:], " "), time.Now().UTC().Format("15:04Z"))
			cmd := exec.Command(c[0], c[1:]...)
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"))
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stdout
			if err := cmd.Run(); err != nil {
				ok = false
				fmt.Printf("racelong: %s: %v\n", u, err)
			}
		}
		if ok {
			fmt.Println("racelong: pass " + u)
		} else {
			fmt.Println("racelong: fail " + u)
			failed = append(failed, u)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d unit(s) failed: %s", len(failed), strings.Join(failed, " "))
	}
	return nil
}

var (
	longUnitRe = regexp.MustCompile(`^racelong: long:([^:]+):\d+: test .* -run \^\(([^)]*)\)\$ `)
	testTimeRe = regexp.MustCompile(`^--- (?:PASS|FAIL|SKIP): (Test\S*) \(([0-9.]+)s\)$`)
	// go test's package line: the run's wall time
	pkgTimeRe = regexp.MustCompile(`^(?:ok|FAIL)\s+\S+\s+([0-9.]+)s$`)
	// go test -timeout's panic, then the tests still running, one a line
	timeoutRe = regexp.MustCompile(`^panic: test timed out after (\S+)$`)
	runningRe = regexp.MustCompile(`^\t\t(Test[^/\s]*)\S* \(`)
)

// parseLongTimes reads racelong logs' long units (go test -v): each
// top-level test's seconds under its package, the most of every log, into
// the map (task #1983). A test cut off by a timeout prints no line; it keeps
// what an earlier log had. A unit that ran one test also counts go test's
// wall time for it: a test whose work is in parallel subtests (the golden
// suites) reports about 0 s for itself. A test still running at a timeout
// (go's "running tests" list, its subtests' names) counts the timeout less
// the tests that finished in the unit (task #2369).
func parseLongTimes(log string, into map[string]map[string]float64) {
	pkg, only := "", ""
	// done: the seconds of the unit's finished top-level tests; left: the
	// seconds a test still running at the timeout gets, else -1
	done, left := 0.0, -1.0
	put := func(name, secs string) {
		s, err := strconv.ParseFloat(secs, 64)
		if err != nil {
			return
		}
		if into[pkg] == nil {
			into[pkg] = map[string]float64{}
		}
		if s > into[pkg][name] {
			into[pkg][name] = s
		}
	}
	for _, line := range strings.Split(log, "\n") {
		if m := longUnitRe.FindStringSubmatch(line); m != nil {
			pkg, only = m[1], ""
			done, left = 0, -1
			if !strings.Contains(m[2], "|") {
				only = m[2]
			}
			continue
		}
		if strings.HasPrefix(line, "racelong: ") {
			pkg, only = "", ""
			continue
		}
		if pkg == "" {
			continue
		}
		if m := timeoutRe.FindStringSubmatch(line); m != nil {
			if d, err := time.ParseDuration(m[1]); err == nil {
				left = d.Seconds() - done
			}
			continue
		}
		if m := runningRe.FindStringSubmatch(line); m != nil && left > 0 {
			put(m[1], strconv.FormatFloat(left, 'f', 1, 64))
			continue
		}
		if m := testTimeRe.FindStringSubmatch(line); m != nil {
			put(m[1], m[2])
			if s, err := strconv.ParseFloat(m[2], 64); err == nil {
				done += s
			}
		} else if m := pkgTimeRe.FindStringSubmatch(line); m != nil && only != "" {
			put(only, m[1])
		}
	}
}

// longtimesCmd: stdproven longtimes LOG...: writes longTimesFile from the
// rows already there and the logs' long units, the most of each test.
func longtimesCmd(args []string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	lt, err := longTimes(root)
	if err != nil {
		return err
	}
	for _, f := range args {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		parseLongTimes(string(b), lt)
	}
	var b strings.Builder
	b.WriteString("# scripts/stdproven longtimes (task #1983): PKG, TEST and the most seconds a racelong log measured, tab separated\n")
	var pkgs []string
	for p := range lt {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	n := 0
	for _, p := range pkgs {
		var ts []string
		for t := range lt[p] {
			ts = append(ts, t)
		}
		sort.Strings(ts)
		for _, t := range ts {
			fmt.Fprintf(&b, "%s\t%s\t%.1f\n", p, t, lt[p][t])
			n++
		}
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(longTimesFile)), []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("longtimes: %d tests in %d packages\n", n, len(pkgs))
	return nil
}

// chunkTimeout is a long chunk's go test timeout: the rotation's, or for a
// chunk whose measured time passes longBudget (one test alone over it, as
// devgoldens' TestBuildEachHeapFlat at 18 minutes) three times that time,
// at most longOver past the rotation's so the lease (OFF_MAX_MIN is the
// budget, the timeout and longOver) still holds it (task #1983). A timeout
// that does not parse is kept as given.
// longOver is how far past the rotation's timeout a long chunk's may go:
// 50 minutes, so the slowest measured test, llvm's TestSepcompLLVM at 57
// minutes alone on a loaded host 3 (811 s on host 4), gets 75 minutes
// at the default 25m timeout. racelong.sh's lease adds the same 50.
const longOver = 50 * time.Minute

func chunkTimeout(timeout string, secs float64) string {
	d, err := time.ParseDuration(timeout)
	if err != nil {
		return timeout
	}
	want := time.Duration(3 * secs * float64(time.Second)).Round(time.Minute)
	if secs*float64(time.Second) <= float64(longBudget) || want <= d {
		return timeout
	}
	if want > d+longOver {
		want = d + longOver
	}
	return fmt.Sprintf("%dm", int(want/time.Minute))
}
