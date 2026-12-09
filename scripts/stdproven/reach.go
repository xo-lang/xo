package main

// reach: header of std evidence (decision 0789, accepted 2026-12-06; task
// #874): the shared runtime files (`// owner: rt` under std/native) whose
// code the evidence's program was built with. stdcov -release (reach, the
// default) marks a row of any kind stale on a change to one of
// these files, not on a change to any rt file of the module's closure: on
// 2026-12-06 one commit to llrt/bigmod.xo (7739e399aa) marked 68 rows
// stale, 62 of them in modules whose code had not changed, and most of
// whose programs hold no bigmod function.
//
// The program is the one the row runs: a race or stress row's module test
// binary (a fuzz row's too, or the test file its measure names); a scaling row's
// std/evidence/M/scaling program; an interop or invariants row's
// `xo test --std-module=SM` binary, SM the module its run.sh names
// (--std-module=), else M. It is built with XO_KEEP_ASM=1 into a private
// cache, and an rt file counts as reached when its file name appears as
// a function label prefix in the assembly (xo_f_NAME_2e..., NAME.fn). The
// label check is per file, not per function, so an inlined function of a
// reached file still counts.

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// rtFiles: every std/native file whose first line is `// owner: rt`, by
// its base name without .xo.
func rtFiles(root string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, "std", "native"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".xo") || strings.HasSuffix(p, "_test.xo") {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		line, _ := bufio.NewReader(f).ReadString('\n')
		f.Close()
		if strings.TrimSpace(line) == "// owner: rt" {
			rel, _ := filepath.Rel(root, p)
			out[strings.TrimSuffix(filepath.Base(p), ".xo")] = filepath.ToSlash(rel)
		}
		return nil
	})
	return out, err
}

var asmLabel = regexp.MustCompile(`(?m)^_?xo_f_([A-Za-z0-9]+(?:_[A-Za-z0-9]+)*?)_2e`)

// reachedRT: the rt files (sorted repository paths) whose functions the
// assembly under dir holds.
func reachedRT(dir string, rt map[string]string) ([]string, error) {
	seen := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".s") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range asmLabel.FindAllSubmatch(b, -1) {
			if f, ok := rt[string(m[1])]; ok {
				seen[f] = true
			}
		}
		return nil
	})
	var out []string
	for f := range seen {
		out = append(out, f)
	}
	sort.Strings(out)
	return out, err
}

var fuzzTestFile = regexp.MustCompile(`(?m)^measure: std/([a-z0-9_/]+)_test\.xo `)

var stdModuleFlag = regexp.MustCompile(`--std-module=([A-Za-z0-9_/]+)`)

// reachOf builds the program of module's kind row and answers its reach:
// header value (comma separated, "" for none).
func reachOf(root, xo, module, kind string) (string, error) {
	rt, err := rtFiles(root)
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "stdproven-reach-")
	if err != nil {
		return "", err
	}
	defer func() {
		filepath.WalkDir(tmp, func(p string, d fs.DirEntry, err error) error {
			if err == nil {
				os.Chmod(p, 0o755)
			}
			return nil
		})
		os.RemoveAll(tmp)
	}()
	cache := filepath.Join(tmp, "cache")
	run := func(args ...string) (string, error) {
		cmd := exec.Command(xo, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "XO_KEEP_ASM=1", "XO_CACHE_HOME="+cache, "XO_BACKEND_CACHE_DIR="+filepath.Join(cache, "backend"), "XO_TEST_CACHE=off")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	var args []string
	switch kind {
	case "scaling":
		args = []string{"build", "-o", filepath.Join(tmp, "prog"), filepath.Join("std", "evidence", module, "scaling")}
	case "race", "stress", "fuzz":
		// the module's own test binary; a fuzz row whose measure names
		// another test file (std/testing_test.xo holds Go-reference
		// properties of several modules) builds that one
		sm := module
		if kind == "fuzz" {
			if b, err := os.ReadFile(filepath.Join(root, "std", "evidence", module, "fuzz.md")); err == nil {
				if m := fuzzTestFile.FindSubmatch(b); m != nil {
					sm = string(m[1])
				}
			}
		}
		args = []string{"test", "--std-module=" + sm, "--count=1"}
	case "interop", "invariants":
		// the module the row's run.sh tests, as it writes it; else the
		// bare name, and std/NAME when xo calls the bare name ambiguous (a
		// native twin: cbor, sqlite, tls). std/NAME is not always the same
		// module (std/crypto ran 0 tests on 2026-12-06).
		sm := module
		if b, err := os.ReadFile(filepath.Join(root, "std", "evidence", module, kind, "run.sh")); err == nil {
			if m := stdModuleFlag.FindSubmatch(b); m != nil {
				sm = string(m[1])
			}
		}
		args = []string{"test", "--std-module=" + sm, "--count=1"}
	default:
		return "", fmt.Errorf("reach: no program for kind %s", kind)
	}
	out, err := run(args...)
	if err != nil && strings.Contains(out, "is ambiguous") && !strings.Contains(args[1], "/") {
		args[1] = "--std-module=std/" + module
		out, err = run(args...)
	}
	if err != nil {
		return "", fmt.Errorf("reach: xo %s: %v\n%s", strings.Join(args, " "), err, lastLines(out, 10))
	}
	if strings.Contains(out, "ok: 0 passed") {
		return "", fmt.Errorf("reach: xo %s ran no test: not the row's program", strings.Join(args, " "))
	}
	files, err := reachedRT(cache, rt)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		if n, _ := countFiles(cache, ".s"); n == 0 {
			return "", fmt.Errorf("reach: xo %s kept no assembly", strings.Join(args, " "))
		}
	}
	return strings.Join(files, ", "), nil
}

func countFiles(dir, suffix string) (int, error) {
	n := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, suffix) {
			n++
		}
		return err
	})
	return n, err
}

// setReach puts `reach: VALUE` into an evidence file's header (setHeader).
func setReach(text, value string) (string, error) { return setHeader(text, "reach", value) }

// headerOrder: the lines a recorded header goes after, in order: reach:
// after host:, ran: after reach: (or host: when there is none), ran-scope:
// after ran: (decision 0807).
var headerOrder = []string{"host", "reach", "ran", "ran-scope"}

// setHeader puts `KEY: VALUE` into an evidence file's header after host:
// and the recorded lines before KEY in headerOrder, replacing an earlier
// KEY: line.
func setHeader(text, key, value string) (string, error) {
	head, body, ok := strings.Cut(text, "\n\n")
	if !ok {
		return "", fmt.Errorf("no blank line after the header")
	}
	before := map[string]bool{}
	for _, k := range headerOrder {
		if k == key {
			break
		}
		before[k] = true
	}
	var out []string
	at := -1
	for _, l := range strings.Split(head, "\n") {
		k, _, _ := strings.Cut(l, ":")
		if k == key {
			continue
		}
		out = append(out, l)
		if before[k] {
			at = len(out)
		}
	}
	if at < 0 {
		return "", fmt.Errorf("no host: line in the header")
	}
	line := strings.TrimRight(key+": "+value, " ")
	out = append(out[:at], append([]string{line}, out[at:]...)...)
	return strings.Join(out, "\n") + "\n\n" + body, nil
}

// recordReach adds the reach: header to std/evidence/MODULE/KIND.md; a
// reach it cannot compute is reported and leaves the file without one
// (stdcov then keeps the rt rule for the row).
func recordReach(root, xo, module, kind string) error {
	p := filepath.Join(root, "std", "evidence", module, kind+".md")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	v, err := reachOf(root, xo, module, kind)
	if err != nil {
		return err
	}
	text, err := setReach(string(b), v)
	if err != nil {
		return fmt.Errorf("%s: %v", p, err)
	}
	return os.WriteFile(p, []byte(text), 0o644)
}

// reachCmd: `stdproven reach MODULE KIND...`, the reach: header of
// existing evidence (a backfill: the program is built at HEAD).
func reachCmd(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: stdproven reach MODULE KIND...")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		xo = filepath.Join(root, "bin", "xo")
	}
	for _, k := range args[1:] {
		if err := recordReach(root, xo, args[0], k); err != nil {
			return err
		}
		fmt.Printf("std/evidence/%s/%s.md: reach recorded\n", args[0], k)
	}
	return nil
}
