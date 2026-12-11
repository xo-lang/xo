package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// depthRepo: a scratch git repository as repo, with commit writing files
// (path to content, "" deletes) and answering the new commit's hash.
func depthRepo(t *testing.T) func(files map[string]string) string {
	t.Helper()
	old := repo
	t.Cleanup(func() { repo = old })
	repo = t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	return func(files map[string]string) string {
		for p, c := range files {
			full := filepath.Join(repo, p)
			if c == "" {
				os.Remove(full)
				continue
			}
			os.MkdirAll(filepath.Dir(full), 0o755)
			if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		run("add", "-A")
		run("commit", "-q", "--allow-empty", "-m", "c")
		return run("rev-parse", "HEAD")
	}
}

// plain: n lines of a function with no effect or concurrency.
func plain(name string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "fn %s(x: Int) -> Int {\n", name)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "  let v%d = x + %d\n", i, i)
	}
	b.WriteString("  x\n}\n")
	return b.String()
}

// TestStressDepth: decision 0812's rules 1 to 5 on a scratch repository
// (task #1995).
func TestStressDepth(t *testing.T) {
	commit := depthRepo(t)
	mods := map[string]bool{"foo": true, "bar": true}
	base := commit(map[string]string{
		"std/foo.xo":                       plain("a", 5) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n",
		"std/native/foo.xo":                "fn lock(m: Mutex) {\n  m.lock()\n}\n",
		"std/bar.xo":                       plain("b", 5),
		"std/native/rtx.xo":                "// owner: rt\nfn r() {}\n",
		"std/foo_test.xo":                  "test \"t\" {}\n",
		"std/evidence/foo/stress/main.xo":  "fn main() {}\n",
		"std/evidence/foo/interop/main.xo": "fn main() {}\n",
	})
	cases := []struct {
		name   string
		files  map[string]string
		from   string // "" no full row; "base" the base commit
		shorts int
		full   bool
		why    string
	}{
		{"rule 1: no full row", nil, "", 0, true, "no passing full row"},
		{"rule 5: six shorts", nil, "base", 6, true, "6 short rows"},
		{"no change: short", nil, "base", 0, false, "no own code change"},
		{"runtime only: short", map[string]string{"std/native/rtx.xo": "// owner: rt\nfn r() { let x = 1 }\n"}, "base", 0, false, "no own code change"},
		{"dependency only: short", map[string]string{"std/bar.xo": plain("b", 80)}, "base", 0, false, "no own code change"},
		{"test only: short", map[string]string{"std/foo_test.xo": "test \"t\" { expect(1) == 1 }\n"}, "base", 0, false, "no own code change"},
		{"comments only: short", map[string]string{"std/foo.xo": "// a note\n" + plain("a", 5) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n"}, "base", 0, false, "no own code change"},
		{"small edit: short", map[string]string{"std/foo.xo": plain("a", 15) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n"}, "base", 0, false, "own code: 10 lines"},
		{"rule 2: large edit", map[string]string{"std/foo.xo": plain("a", 60) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n"}, "base", 0, true, "own code: 55 lines"},
		{"rule 3: a net function", map[string]string{"std/foo.xo": plain("a", 5) + "\nfn serve(c: Conn) uses net.dial {\n  c.flush()\n  c.close()\n}\n"}, "base", 0, true, "serve: net effect"},
		{"rule 3: a Mutex in std/native", map[string]string{"std/native/foo.xo": "fn lock(m: Mutex) {\n  m.lock()\n  m.unlock()\n}\n"}, "base", 0, true, "lock: Mutex"},
		{"rule 3: an effect added", map[string]string{"std/foo.xo": strings.Replace(plain("a", 5), "-> Int {", "-> Int uses fs.read {", 1) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n"}, "base", 0, true, "a: fs effect"},
		{"rule 4: the stress program", map[string]string{"std/evidence/foo/stress/main.xo": "fn main() { let x = 1 }\n"}, "base", 0, true, "stress program changed"},
		{"rule 4: its comments only", map[string]string{"std/evidence/foo/stress/main.xo": "// note\nfn main() {}\n"}, "base", 0, false, "no own code change"},
	}
	for _, c := range cases {
		to := commit(c.files)
		from := c.from
		if from == "base" {
			from = base
		}
		v := stressDepth("foo", from, to, c.shorts, mods, nil)
		if v.full != c.full || !strings.Contains(v.why, c.why) {
			t.Errorf("%s: got %s, want full=%v with %q", c.name, v, c.full, c.why)
		}
		// back to the base for the next case
		commit(map[string]string{
			"std/foo.xo":                      plain("a", 5) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n",
			"std/native/foo.xo":               "fn lock(m: Mutex) {\n  m.lock()\n}\n",
			"std/bar.xo":                      plain("b", 5),
			"std/native/rtx.xo":               "// owner: rt\nfn r() {}\n",
			"std/foo_test.xo":                 "test \"t\" {}\n",
			"std/evidence/foo/stress/main.xo": "fn main() {}\n",
		})
	}
	// rule 4: one commit changing depthShared modules' stress programs is
	// a shared harness edit and does not count; a later own edit does
	// a fresh base: the loop's own edits to foo's program are behind it
	base = commit(nil)
	shared := map[string]string{}
	for i := 0; i < depthShared; i++ {
		shared[fmt.Sprintf("std/evidence/m%d/stress/main.xo", i)] = "fn main() { let x = 2 }\n"
	}
	shared["std/evidence/foo/stress/main.xo"] = "fn main() { let x = 2 }\n"
	to0 := commit(shared)
	if v := stressDepth("foo", base, to0, 0, mods, nil); v.full {
		t.Errorf("a shared harness edit: got %s, want short", v)
	}
	to1 := commit(map[string]string{"std/evidence/foo/stress/main.xo": "fn main() { let x = 3 }\n"})
	if v := stressDepth("foo", base, to1, 0, mods, nil); !v.full || !strings.Contains(v.why, "stress program changed") {
		t.Errorf("an own edit after a shared one: got %s, want full", v)
	}
	// an interop-reached function is protocol code (rule 3)
	to := commit(map[string]string{"std/foo.xo": plain("a", 6) + "\nfn serve(c: Conn) uses net.dial {\n  c.close()\n}\n"})
	if v := stressDepth("foo", to1, to, 0, mods, map[string]bool{"a": true}); !v.full || !strings.Contains(v.why, "a: interop") {
		t.Errorf("interop: got %s, want full for a: interop", v)
	}
	// a commit gone from history (a rebased branch's) is full
	if v := stressDepth("foo", "0123456789abcdef0123456789abcdef01234567", to, 0, mods, nil); !v.full || !strings.Contains(v.why, "not in history") {
		t.Errorf("missing commit: got %s", v)
	}
}

// TestDepthFunctions: function bounds in stripped code.
func TestDepthFunctions(t *testing.T) {
	src := "use std/x\n\nfn a() -> Int { 1 }\nfn (s: S) b[T](x: T) uses net {\n  x\n}\npub fn c(y: Int) {\n  if y > 0 {\n    y\n  }\n}"
	got := functions(strings.Split(src, "\n"))
	want := []depthFunc{{"a", 3, 3}, {"b", 4, 6}, {"c", 7, 11}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if fns := riskyFns(src, [][2]int{{5, 5}}, nil); len(fns) != 1 || fns[0] != "b: net effect" {
		t.Errorf("riskyFns: %v", fns)
	}
	if fns := riskyFns(src, [][2]int{{1, 1}}, nil); len(fns) != 0 {
		t.Errorf("a use line is in no function: %v", fns)
	}
}

// TestParseHunks: -U0 hunk headers, a count of 0 for a pure insert or
// delete side.
func TestParseHunks(t *testing.T) {
	out := []byte("@@ -3 +3,2 @@\n-x\n+y\n+z\n@@ -10,2 +11,0 @@\n-a\n-b\n@@ -20,0 +21 @@\n+c\n")
	olds, news, n := parseHunks(out)
	if fmt.Sprint(olds) != "[[3 3] [10 11]]" || fmt.Sprint(news) != "[[3 4] [21 21]]" || n != 6 {
		t.Errorf("got %v %v %d", olds, news, n)
	}
}
