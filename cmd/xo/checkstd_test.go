package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestCheckStdRecord covers the std declaration record under `xo check`
// (decision 0388 stage 1a-ii, used by xo check since 2026-11-08): the
// first check stores it, a second check over an unchanged std loads it
// and skips std, and an edit of a std file fails its header, so the next
// check reads std again and sees the edit.
func TestCheckStdRecord(t *testing.T) {
	t.Parallel()
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "std")
	mod := probeModule(t, src)
	std := filepath.Join(t.TempDir(), "std")
	err = filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if e.IsDir() {
			if e.Name() == "testdata" || rel == "rt" || e.Name() == ".xo" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(std, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(std, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module example.com/app\nedition preview\n",
		"main.xo": "use std/" + mod + "\n\nfn main(os: Os) {\n  os.stdio.println(\"${" + mod + ".zz_probe()}\")\n}\n",
	})
	setenv(t, "XO_STD", std)
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_FE_CACHE", "")
	setenv(t, "XO_CHK_CACHE", "")
	setenv(t, "XO_STD_EXPORT", "")
	setenv(t, "XO_CACHE_STATS", "1")
	check := func() (int, string) {
		var out, errOut bytes.Buffer
		code := run(t, []string{"check", dir}, &out, &errOut)
		return code, out.String() + errOut.String()
	}
	code, got := check()
	if code == 0 || !strings.Contains(got, "zz_probe") || !strings.Contains(got, "cache stdx no entry") {
		t.Fatalf("first check (%s has no zz_probe, no record yet): exit %d\n%s", mod, code, got)
	}
	code, got = check()
	if code == 0 || !strings.Contains(got, "cache stdx record loaded") {
		t.Fatalf("second check over an unchanged std did not load the record: exit %d\n%s", code, got)
	}
	appendTo := func(rel, text string) {
		f, err := os.OpenFile(filepath.Join(std, rel), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(text); err != nil {
			t.Fatal(err)
		}
	}
	appendTo(mod+".xo", "/// A test probe.\nfn zz_probe() -> Int\n")
	appendTo(filepath.Join("native", mod+".xo"), "\nfn zz_probe() -> Int { 1 }\n")
	code, got = check()
	if code != 0 || !strings.Contains(got, "cache stdx header failed") {
		t.Fatalf("check after a std edit (zz_probe added): exit %d\n%s", code, got)
	}
	code, got = check()
	if code != 0 || !strings.Contains(got, "cache stdx record loaded") {
		t.Fatalf("check after the edit's record was stored: exit %d\n%s", code, got)
	}
}

// probeModule picks, from the tree at run time, the first std module (by
// name) declared in std/M.xo and implemented in std/native/M.xo and not
// merged (std/merged.txt, decision 0588): a bodyless probe in its
// declaration file and a body in its native file. Picked rather than
// named, since modules move between those shapes (adler32 became a merged
// checksum with std/native/adler32_native.xo in 8659c2c2a and broke this
// test).
func probeModule(t *testing.T, src string) string {
	t.Helper()
	merged := map[string]bool{}
	if b, err := os.ReadFile(filepath.Join(src, "merged.txt")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if m, ok := strings.CutPrefix(strings.TrimSpace(l), "std/"); ok {
				merged[m] = true
			}
		}
	}
	es, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		m, ok := strings.CutSuffix(e.Name(), ".xo")
		if !ok || e.IsDir() || strings.HasSuffix(m, "_test") || m == "prelude" || merged[m] {
			continue
		}
		if _, err := os.Stat(filepath.Join(src, "native", m+".xo")); err == nil {
			return m
		}
	}
	t.Fatal("no std module with a declaration file and a native file")
	return ""
}

// TestStdRecordKeepsCBinding (task #1623): a build that makes std's
// modules from the std record (decision 0388, XO_STD_EXPORT=1, as every
// build does once std's facts are ready) builds a program using
// std/sqlite, whose module std/native/sqlite binds C (`use c`, module
// xo_sqlite). The record left out the binding module's C fields, so from
// the second build on each call into it was lowered as a std function's:
// 72 XO1201 "not available on the native backends" (v0.59.0 included).
func TestStdRecordKeepsCBinding(t *testing.T) {
	t.Parallel()
	setenv(t, "XO_CACHE_HOME", t.TempDir())
	setenv(t, "XO_STD_EXPORT", "1")
	setenv(t, "XO_CACHE_STATS", "1")
	setenv(t, "XO_BIN_CACHE", "off")
	// std's variants: separate compilation's default, whatever a gate
	// exports (sepcompDefault)
	sepcompDefault(t)
	// std's variants need the backend cache: on, in the test's own
	// directory, whatever the run's environment says (the ctier runs
	// with XO_BACKEND_CACHE=off, and stdcache then refused)
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	// the bindings in a directory of the test's own (hermetic: xotool's
	// shared test-cbind is every go test process's on the machine)
	cbind := t.TempDir()
	setenv(t, "XO_CBIND_DIR", cbind)
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module sq\n",
		"main.xo": "use std/sql\nuse std/sqlite\n\nfn main(os: Os) ! {\n" +
			"  let db = sql.open_driver(os.net, sqlite.driver(os.fs), \":memory:\", max_open: 1)?\n" +
			"  db.exec(\"CREATE TABLE t (n INTEGER)\", [])?\n" +
			"  let r = db.exec(\"INSERT INTO t (n) VALUES ($1)\", [sql.int(7)])?\n" +
			"  os.stdio.println(\"rows ${r.rows_affected}\")\n}\n",
	})
	// bind the header first, with no record (a binding written during a
	// build is newer than its start, so that build's record has no header)
	setenv(t, "XO_STD_EXPORT", "")
	var wout, werr bytes.Buffer
	if code := run(t, []string{"build", "-o", filepath.Join(t.TempDir(), "sq"), dir}, &wout, &werr); code != 0 {
		t.Fatalf("binding build: exit %d\n%s%s", code, wout.String(), werr.String())
	}
	setenv(t, "XO_STD_EXPORT", "1")
	for i, want := range []string{"cache stdx no entry", "cache stdx record loaded", "cache stdx record loaded"} {
		if i == 2 {
			// another build binds another header into the same cache: the
			// record holds, its header stamps the binding file it uses, not
			// the directory (task #1650: "header failed (dir .../test-cbind)"
			// in the 0.59.1 recut)
			for _, n := range []string{"c_other_0123abcd.xo", "c_other_0123abcd.c"} {
				if err := os.WriteFile(filepath.Join(cbind, n), []byte("// another binding\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
		bin := filepath.Join(t.TempDir(), "sq")
		var out, errOut bytes.Buffer
		code := run(t, []string{"build", "-o", bin, dir}, &out, &errOut)
		got := out.String() + errOut.String()
		if code != 0 {
			t.Fatalf("build %d: exit %d\n%s", i+1, code, got)
		}
		if !strings.Contains(got, want) {
			t.Fatalf("build %d: want %q in its output:\n%s", i+1, want, got)
		}
		if o, err := exec.Command(bin).Output(); err != nil || string(o) != "rows 1\n" {
			t.Fatalf("build %d: run: %v stdout %q", i+1, err, o)
		}
	}
}
