package main

// xo cover --func and --html (decision 0808, task #1875): a block profile
// and a func profile of testdata/cover's program (the block profile is
// what xo build --cover=block wrote for it on linux/arm64, 2026-12-09),
// each as the table and the page, against goldens; a profile naming a
// file that is not there is XO1533 with no output written.

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateCover = flag.Bool("update-cover", false, "rewrite testdata/cover's goldens from the shipped xo")

func coverGolden(t *testing.T, name, got string) {
	t.Helper()
	p, _ := filepath.Abs(filepath.Join("testdata", "cover", name))
	if *updateCover {
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v (run with -update-cover)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from the golden (run with -update-cover to see it):\ngot:\n%s", name, got)
	}
}

func TestCoverUI(t *testing.T) {
	src, _ := filepath.Abs(filepath.Join("testdata", "cover"))
	for _, mode := range []string{"block", "func"} {
		t.Run(mode, func(t *testing.T) {
			prof := filepath.Join(src, mode+".cov")
			var out, errb bytes.Buffer
			if code := run(t, []string{"cover", "--func=" + prof, "--dir=" + src}, &out, &errb); code != 0 {
				t.Fatalf("xo cover --func: exit %d\n%s", code, errb.String())
			}
			coverGolden(t, mode+".func.txt", out.String())
			html := filepath.Join(t.TempDir(), "c.html")
			errb.Reset()
			if code := run(t, []string{"cover", "--html=" + prof, "--dir=" + src, "-o", html}, &out, &errb); code != 0 {
				t.Fatalf("xo cover --html: exit %d\n%s", code, errb.String())
			}
			b, err := os.ReadFile(html)
			if err != nil {
				t.Fatal(err)
			}
			// the title names the profile by its path, which is this
			// checkout's (task #1890: the golden held host 2's /work path
			// and failed on every other machine, the public CI's included)
			page := strings.ReplaceAll(string(b), src, "TESTDATA")
			// self-contained: nothing loaded from elsewhere
			for _, bad := range []string{"<link", "src=", "http://", "https://", "@import"} {
				if strings.Contains(page, bad) {
					t.Errorf("the page loads something from outside it (%q)", bad)
				}
			}
			coverGolden(t, mode+".html", page)
		})
	}
	// the table's numbers, said outright: classify runs 4 of its 5
	// statements (the n < 0 branch never), never 0 of 2, main 4 of 4;
	// 8 of 11 in all
	var out bytes.Buffer
	run(t, []string{"cover", "--func=" + filepath.Join(src, "block.cov"), "--dir=" + src}, &out, &out)
	var rows []string
	for _, l := range strings.Split(out.String(), "\n") {
		rows = append(rows, strings.Join(strings.Fields(l), " "))
	}
	got := strings.Join(rows, "\n")
	for _, want := range []string{"main.xo:1: classify 80.0%", "main.xo:11: never 0.0%", "main.xo:16: main 100.0%", "total: (statements) 72.7%"} {
		if !strings.Contains(got, want) {
			t.Errorf("--func lacks %q:\n%s", want, out.String())
		}
	}
}

// TestCoverPositionalDir (task #2300): xo cover takes the module root as
// a positional DIR as other xo commands take a directory, the same as
// --dir=DIR; giving the directory both ways (or twice) is a usage error.
func TestCoverPositionalDir(t *testing.T) {
	src, _ := filepath.Abs(filepath.Join("testdata", "cover"))
	prof := filepath.Join(src, "block.cov")
	var want, got, errb bytes.Buffer
	if code := run(t, []string{"cover", "--func=" + prof, "--dir=" + src}, &want, &errb); code != 0 {
		t.Fatalf("--dir: exit %d\n%s", code, errb.String())
	}
	errb.Reset()
	if code := run(t, []string{"cover", "--func=" + prof, src}, &got, &errb); code != 0 {
		t.Fatalf("positional DIR: exit %d\n%s", code, errb.String())
	}
	if got.String() != want.String() {
		t.Errorf("positional DIR output differs from --dir:\ngot:\n%s\nwant:\n%s", got.String(), want.String())
	}
	// the directory may come before the flags, and --html takes it too
	html := filepath.Join(t.TempDir(), "p.html")
	var out bytes.Buffer
	errb.Reset()
	if code := run(t, []string{"cover", src, "--html=" + filepath.Join(src, "func.cov"), "-o", html}, &out, &errb); code != 0 {
		t.Fatalf("--html with positional DIR: exit %d\n%s", code, errb.String())
	}
	if b, err := os.ReadFile(html); err != nil || len(b) == 0 {
		t.Errorf("--html with positional DIR wrote no page: %v", err)
	}
	for _, args := range [][]string{
		{"cover", "--func=" + prof, "--dir=" + src, src},
		{"cover", "--func=" + prof, src, src},
		{"cover", "--func=" + prof, "--dir=" + src, "--dir=" + src},
	} {
		errb.Reset()
		out.Reset()
		if code := run(t, args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "give the directory once") {
			t.Errorf("%v: exit %d, want 2 with 'give the directory once':\n%s", args, code, errb.String())
		}
	}
}

func TestCoverUIMissingFile(t *testing.T) {
	src, _ := filepath.Abs(filepath.Join("testdata", "cover"))
	html := filepath.Join(t.TempDir(), "c.html")
	var out, errb bytes.Buffer
	code := run(t, []string{"cover", "--html=" + filepath.Join(src, "missing.cov"), "--dir=" + src, "-o", html}, &out, &errb)
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "XO1533") || !strings.Contains(errb.String(), "gone.xo") {
		t.Errorf("want XO1533 naming gone.xo, got:\n%s", errb.String())
	}
	if _, err := os.Stat(html); err == nil {
		t.Errorf("a page was written for a profile with a missing file")
	}
	// the wrong root: every file of a good profile is missing
	errb.Reset()
	if code := run(t, []string{"cover", "--func=" + filepath.Join(src, "block.cov"), "--dir=" + t.TempDir()}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "XO1533") {
		t.Errorf("--dir elsewhere: exit %d, want 1 with XO1533:\n%s", code, errb.String())
	}
}
