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

// longChunk is how many short-skipped tests one long unit runs.
const longChunk = 6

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

// longChunks splits a package's tests into chunks of longChunk.
func longChunks(names []string) [][]string {
	var cs [][]string
	for i := 0; i < len(names); i += longChunk {
		j := i + longChunk
		if j > len(names) {
			j = len(names)
		}
		cs = append(cs, names[i:j])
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
	for _, p := range pkgs {
		for k := range longChunks(st[p]) {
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
	cs := longChunks(st[pkg])
	if k < 0 || k >= len(cs) {
		return nil, fmt.Errorf("unit %s: %s has %d chunk(s) of short-skipped tests at this commit", unit, pkg, len(cs))
	}
	return [][]string{{"go", "test", "-count=1", "-timeout=" + timeout, "-run", "^(" + strings.Join(cs[k], "|") + ")$", "./" + pkg}}, nil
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
