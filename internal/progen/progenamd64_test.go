package progen_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/progen"
	"github.com/xo-lang/xo/internal/xotool"
)

// The amd64 backend builds only on a linux/amd64 host, so progen runs it
// in three steps (scripts/progen-amd64.sh): TestProgenAmd64Dump writes
// the programs, builds each with the host's own native backend and runs
// it there, recording the reference run (ref.exit, ref.stdout,
// ref.stderr; the Go backend was the reference until decision 0746 stage
// 4); a linux/amd64 container builds each with --backend=amd64 and runs
// it (scripts/progen-amd64-run.sh), writing its exit status, stdout and
// stderr; TestProgenAmd64Compare compares the two runs as the property
// tests do (normStderr) and keeps a diverging program.
//
//	XO_PROGEN_AMD64=DIR XO_PROGEN_KIND=compile|arith|defer XO_PROGEN_FIRST=1 XO_PROGEN_N=250

// progenAmd64 is the configuration of both tests from the environment,
// or skips the test.
func progenAmd64(t *testing.T) (dir, kind string, first, n int) {
	dir = os.Getenv("XO_PROGEN_AMD64")
	if dir == "" {
		t.Skip("XO_PROGEN_AMD64 is not set (scripts/progen-amd64.sh)")
	}
	kind = os.Getenv("XO_PROGEN_KIND")
	if kind == "" {
		kind = "compile"
	}
	first, n = 1, 250
	if v, err := strconv.Atoi(os.Getenv("XO_PROGEN_FIRST")); err == nil && v > 0 {
		first = v
	}
	if v, err := strconv.Atoi(os.Getenv("XO_PROGEN_N")); err == nil && v > 0 {
		n = v
	}
	return dir, kind, first, n
}

// progenSource is program seed of a progen kind.
func progenSource(kind string, seed int64) (string, error) {
	switch kind {
	case "compile":
		return progen.Program(seed), nil
	case "arith":
		return progen.Arith(seed), nil
	case "defer":
		return progen.DeferFaultProgram(seed), nil
	}
	return "", fmt.Errorf("XO_PROGEN_KIND=%s: compile, arith, or defer", kind)
}

func TestProgenAmd64Dump(t *testing.T) {
	dir, kind, first, n := progenAmd64(t)
	for seed := first; seed < first+n; seed++ {
		src, err := progenSource(kind, int64(seed))
		if err != nil {
			t.Fatal(err)
		}
		d := filepath.Join(dir, fmt.Sprintf("%s-%d", kind, seed))
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(d, "xo.mod"), []byte("module example.com/prop\n"), 0o644)
		os.WriteFile(filepath.Join(d, "main.xo"), []byte(src), 0o644)
		be := xotool.NativeBackend()
		res, err := xotool.Build([]string{d}, xotool.Options{Backend: be, Out: filepath.Join(d, "prog-ref")})
		if err != nil || res.Failed {
			os.WriteFile(filepath.Join(d, "ref.build"), []byte(fmt.Sprintf("%v\n%s", err, buildText(res))), 0o644)
			continue
		}
		refRun(d, res.Binaries[xotool.Host()])
		os.Remove(res.Binaries[xotool.Host()])
	}
}

// refRun runs the reference binary bin in d as progen-amd64-run.sh runs
// the amd64 one (30 seconds, crash bundles in the temporary directory)
// and records ref.exit, ref.stdout and ref.stderr.
func refRun(d, bin string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = d
	cmd.Env = append(os.Environ(), "XO_CRASH_DIR="+os.TempDir())
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	switch {
	case ctx.Err() != nil:
		code = 124
	case errors.As(err, &ee):
		code = ee.ExitCode()
		if code < 0 { // a signal: 128+N as the shell reports it
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				code = 128 + int(ws.Signal())
			}
		}
	case err != nil:
		code = 127
	}
	os.WriteFile(filepath.Join(d, "ref.stdout"), stdout.Bytes(), 0o644)
	os.WriteFile(filepath.Join(d, "ref.stderr"), stderr.Bytes(), 0o644)
	os.WriteFile(filepath.Join(d, "ref.exit"), []byte(fmt.Sprintf("%d\n", code)), 0o644)
}

// amd64Run is one recorded run: "build failed" with xo's output, or the
// exit status, stdout and stderr the container wrote.
func amd64Run(d, name string) string {
	read := func(f string) string { b, _ := os.ReadFile(filepath.Join(d, name+"."+f)); return string(b) }
	if b := read("build"); b != "" {
		return "build failed:\n" + b
	}
	return fmt.Sprintf("exit %s\n--- stdout\n%s--- stderr\n%s", strings.TrimSpace(read("exit")), read("stdout"), normStderr(read("stderr")))
}

func TestProgenAmd64Compare(t *testing.T) {
	dir, kind, first, n := progenAmd64(t)
	var bad []int
	for seed := first; seed < first+n; seed++ {
		d := filepath.Join(dir, fmt.Sprintf("%s-%d", kind, seed))
		if _, err := os.Stat(filepath.Join(d, "ref.build")); err == nil {
			t.Errorf("seed %d: the reference build failed (%s)", seed, filepath.Join(d, "ref.build"))
			continue
		}
		if _, err := os.Stat(filepath.Join(d, "ref.exit")); err != nil {
			t.Errorf("seed %d: no run recorded in %s", seed, d)
			continue
		}
		g, a := amd64Run(d, "ref"), amd64Run(d, "amd64")
		if g != a {
			bad = append(bad, seed)
			src, _ := os.ReadFile(filepath.Join(d, "main.xo"))
			files := map[string]string{"xo.mod": "module example.com/prop\n", "main.xo": string(src)}
			os.Setenv("XO_PROP_TRIAGE", "off") // bisect and reduce need an amd64 host
			t.Errorf("seed %d: the amd64 build runs differently\n--- ref (%s)\n%s\n--- amd64\n%s\n--- program\n%s%s", seed, xotool.NativeBackend(), g, a, numbered(string(src)), triage(kind+"-amd64", int64(seed), files, "amd64", false))
		}
	}
	sort.Ints(bad)
	t.Logf("%s seeds %d..%d: %d diverge %v", kind, first, first+n-1, len(bad), bad)
}
