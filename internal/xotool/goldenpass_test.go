package xotool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeTB is one golden subtest for GoldenPass.Check: its name, its result,
// and the cleanups Check registers (run by end).
type fakeTB struct {
	testing.TB
	name     string
	failed   bool
	cleanups []func()
}

func (f *fakeTB) Name() string        { return f.name }
func (f *fakeTB) Failed() bool        { return f.failed }
func (f *fakeTB) Skipped() bool       { return false }
func (f *fakeTB) Cleanup(c func())    { f.cleanups = append(f.cleanups, c) }
func (f *fakeTB) Logf(string, ...any) {}
func (f *fakeTB) Helper()             {}
func (f *fakeTB) end(failed bool) {
	f.failed = failed
	for _, c := range f.cleanups {
		c()
	}
}

func writeFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestGoldenPassSkipsOnlyPassed: decision 0737 step 2's rule that a skip
// never hides a failure. A golden is skipped only when its binary (build-info
// id masked), its directory's other files and its test name match the key
// of its last passing run; a failing run removes the key, and a run that
// only records (XO_GOLDEN_PASS_SKIP unset) never skips.
func TestGoldenPassSkipsOnlyPassed(t *testing.T) {
	root := t.TempDir()
	store := filepath.Join(root, "store")
	gdir := filepath.Join(root, "golden", "a")
	writeFile(t, filepath.Join(gdir, "main.xo"), "fn main() {}\n")
	writeFile(t, filepath.Join(gdir, "want.txt"), "exit 0\n")
	bin := filepath.Join(root, "a.bin")
	writeFile(t, bin, `code {"id":"0123456789abcdef01234567"} more`)
	binB := filepath.Join(root, "b.bin")
	writeFile(t, binB, "other code")

	// run 1, recording only: A passes, B fails
	p, err := openGoldenPass(store, false)
	if err != nil {
		t.Fatal(err)
	}
	a := &fakeTB{name: "TestGolden/a"}
	if p.Check(a, "", bin, gdir) {
		t.Fatal("run 1: skipped with no pass.json")
	}
	a.end(false)
	b := &fakeTB{name: "TestGolden/b"}
	if p.Check(b, "", binB, gdir) {
		t.Fatal("run 1: b skipped with no pass.json")
	}
	b.end(true)
	p.close()
	if s, err := MergeGoldenPass(store); err != nil || s.Passed != 1 || s.Failed != 1 {
		t.Fatalf("merge 1: %+v %v, want 1 passed 1 failed", s, err)
	}
	prev, _ := readPass(store)
	if _, ok := prev["TestGolden/b"]; ok || len(prev) != 1 {
		t.Fatalf("pass.json after run 1: %v, want only TestGolden/a", prev)
	}

	// a record-only run never skips, even with a matching key
	p, _ = openGoldenPass(store, false)
	if p.Check(&fakeTB{name: "TestGolden/a"}, "", bin, gdir) {
		t.Error("record only: skipped a matching key")
	}

	// run 2, skipping: A's binary differs only in its build-info id
	writeFile(t, bin, `code {"id":"fedcba9876543210fedcba98"} more`)
	p, _ = openGoldenPass(store, true)
	if !p.Check(&fakeTB{name: "TestGolden/a"}, "", bin, gdir) {
		t.Error("run 2: a not skipped (same binary, id masked)")
	}
	b = &fakeTB{name: "TestGolden/b"}
	if p.Check(b, "", binB, gdir) {
		t.Error("run 2: b skipped though its last run failed")
	}
	b.end(false)
	if p.Check(&fakeTB{name: "TestGolden/a"}, "", bin, gdir, "leak=false") {
		t.Error("run 2: skipped with other run settings")
	}
	if p.Check(&fakeTB{name: "TestGoldenRun/a"}, "", bin, gdir) {
		t.Error("run 2: another test's key skipped")
	}
	writeFile(t, filepath.Join(gdir, "want.txt"), "exit 1\n")
	if p.Check(&fakeTB{name: "TestGolden/a"}, "", bin, gdir) {
		t.Error("run 2: skipped after want.txt changed")
	}
	writeFile(t, filepath.Join(gdir, "want.txt"), "exit 0\n")
	writeFile(t, bin, `code {"id":"fedcba9876543210fedcba98"} more!`)
	if p.Check(&fakeTB{name: "TestGolden/a"}, "", bin, gdir) {
		t.Error("run 2: skipped a different binary")
	}
	p.close()
	if s, err := MergeGoldenPass(store); err != nil || s.Skipped != 1 || s.Passed != 1 {
		t.Fatalf("merge 2: %+v %v, want 1 skipped 1 passed", s, err)
	}

	// a run file whose writer still runs (its lock held) is left alone
	held := filepath.Join(store, "run-999999.jsonl")
	writeFile(t, held, `{"test":"TestGolden/a","key":"k","result":"fail"}`+"\n")
	release, err := lockFile(held + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	p.close()
	if s, err := MergeGoldenPass(store); err != nil || s.Failed != 0 {
		t.Fatalf("merge with a held run file: %+v %v, want it left alone", s, err)
	}
	if _, err := os.Stat(held); err != nil {
		t.Fatalf("a held run file was removed: %v", err)
	}
	release()
	os.Remove(held)
	os.Remove(held + ".lock")

	// a pass and a fail of one subtest in one merge (a rerun) drop its key
	p, _ = openGoldenPass(store, false)
	x := &fakeTB{name: "TestGolden/a"}
	p.Check(x, "", bin, gdir)
	x.end(true)
	p.close()
	p, _ = openGoldenPass(store, false)
	y := &fakeTB{name: "TestGolden/a"}
	p.Check(y, "", bin, gdir)
	y.end(false)
	p.close()
	if _, err := MergeGoldenPass(store); err != nil {
		t.Fatal(err)
	}
	if prev, _ := readPass(store); prev["TestGolden/a"].Key != "" {
		t.Error("a fail and a pass in one merge kept the key")
	}
	if m, _ := filepath.Glob(filepath.Join(store, "run-*.jsonl")); len(m) != 0 {
		t.Errorf("run files left after the merge: %v", m)
	}
}

// TestGoldenInputCachedPass (task #1836): a golden whose build inputs are
// those of its last passing run is a cached pass, naming that run and
// commit; an edit to its source or to want.txt alone builds it again, a
// failure drops the entry, a recording run never skips, and
// XO_GOLDEN_NOCACHE=1 turns cached passes off.
func TestGoldenInputCachedPass(t *testing.T) {
	if _, err := Command(); err != nil {
		t.Skipf("no xo: %v", err)
	}
	t.Setenv("XO_GOLDEN_PASS_RUN", "unit-run")
	t.Setenv("XO_GOLDEN_PASS_SHA", "abc123")
	root := t.TempDir()
	store := filepath.Join(root, "store")
	gdir := filepath.Join(root, "golden", "a")
	writeFile(t, filepath.Join(gdir, "main.xo"), "fn main(os: Os) {\n    os.stdio.println(\"hi\")\n}\n")
	writeFile(t, filepath.Join(gdir, "want.txt"), "exit 0\nstdout:\nhi\n")
	bin := filepath.Join(root, "a.bin")
	writeFile(t, bin, "code")
	const name = "TestGoldenRun/a"
	be := NativeBackend()

	// run checks inputs, then (on a miss) the binary, and ends with failed
	run := func(skip bool, failed bool) string {
		t.Helper()
		p, err := openGoldenPass(store, skip)
		if err != nil {
			t.Fatal(err)
		}
		tb := &fakeTB{name: name}
		msg, input := p.CheckInputs(tb, gdir, be)
		if msg == "" {
			if input == "" && os.Getenv("XO_GOLDEN_NOCACHE") != "1" {
				t.Fatalf("no input key for %s", gdir)
			}
			if !p.Check(tb, input, bin, gdir) {
				tb.end(failed)
			}
		}
		p.close()
		if _, err := MergeGoldenPass(store); err != nil {
			t.Fatal(err)
		}
		return msg
	}
	if m := run(false, false); m != "" {
		t.Fatalf("a recording run skipped: %s", m)
	}
	m := run(true, false)
	if !strings.Contains(m, "cached pass") || !strings.Contains(m, "unit-run") || !strings.Contains(m, "abc123") {
		t.Fatalf("unchanged inputs: got %q, want a cached pass naming unit-run at abc123", m)
	}
	t.Setenv("XO_GOLDEN_NOCACHE", "1")
	if m := run(true, false); m != "" {
		t.Fatalf("XO_GOLDEN_NOCACHE=1 still cached: %s", m)
	}
	os.Unsetenv("XO_GOLDEN_NOCACHE")
	writeFile(t, filepath.Join(gdir, "want.txt"), "exit 0\nstdout:\nhi!\n")
	if m := run(true, true); m != "" {
		t.Fatalf("a want.txt edit was cached: %s", m)
	}
	// the failure dropped the entry: the same inputs build again
	if m := run(true, false); m != "" {
		t.Fatalf("cached after a failure: %s", m)
	}
	if m := run(true, false); m == "" {
		t.Fatal("the pass after the failure was not recorded")
	}
	writeFile(t, filepath.Join(gdir, "main.xo"), "fn main(os: Os) {\n    os.stdio.println(\"hi!\")\n}\n")
	if m := run(true, false); m != "" {
		t.Fatalf("a source edit was cached: %s", m)
	}
}

// TestGoldenInputEnvScratchPaths: internal/arm64's and internal/llvm's
// TestMain set XO_BUILD_DIR and XO_CRASH_DIR to a new temporary directory
// in each process, so a key holding them matched no earlier run (task
// #1836's first proof on host 3: 0 cached passes on an unchanged rerun).
// A setting that changes the build still changes the key.
func TestGoldenInputEnvScratchPaths(t *testing.T) {
	a := goldenInputEnv([]string{"XO_BUILD_DIR=/tmp/a/build", "XO_CRASH_DIR=/tmp/a/crash", "XO_INLINE_STRICT=1", "HOME=/h", "XO_GATE_TMP=/tmp/g1"})
	b := goldenInputEnv([]string{"XO_CRASH_DIR=/tmp/b/crash", "XO_INLINE_STRICT=1", "XO_BUILD_DIR=/tmp/b/build", "HOME=/x"})
	if a != b {
		t.Errorf("scratch paths changed the key's env: %q vs %q", a, b)
	}
	if c := goldenInputEnv([]string{"XO_BUILD_DIR=/tmp/a/build", "XO_INLINE_STRICT=0"}); c == a {
		t.Errorf("XO_INLINE_STRICT did not change the key's env: %q", c)
	}
	// internal/llvm's clang cache wrapper: XO_CLANG is a new temporary
	// binary per process (proof2: 0 of 1,037 llvm goldens cached); the
	// clang it runs stays in the key
	w1 := goldenInputEnv([]string{"XO_CLANG=/tmp/xo-clangcache-1/clang", "XO_CLANG_CACHED=/usr/bin/clang"})
	w2 := goldenInputEnv([]string{"XO_CLANG=/tmp/xo-clangcache-2/clang", "XO_CLANG_CACHED=/usr/bin/clang"})
	if w1 != w2 {
		t.Errorf("the clang cache wrapper's path changed the key's env: %q vs %q", w1, w2)
	}
	if w3 := goldenInputEnv([]string{"XO_CLANG=/tmp/xo-clangcache-1/clang", "XO_CLANG_CACHED=/opt/clang19/bin/clang"}); w3 == w1 {
		t.Errorf("the cached clang did not change the key's env: %q", w3)
	}
	if u1, u2 := goldenInputEnv([]string{"XO_CLANG=/a/clang"}), goldenInputEnv([]string{"XO_CLANG=/b/clang"}); u1 == u2 {
		t.Errorf("a user's XO_CLANG did not change the key's env: %q", u1)
	}
}

// TestGoldenInputKeyGeneratedFiles: `xo build --list-inputs` names a
// derive expansion FILE.xo#derive, a file no one can read, so every
// golden with a derive had no input key and always built (task #1836's
// second proof: 48 arm64 goldens). Its content is FILE's, which an edit
// of FILE changes.
func TestGoldenInputKeyGeneratedFiles(t *testing.T) {
	if _, err := Command(); err != nil {
		t.Skipf("no xo: %v", err)
	}
	gdir := filepath.Join(t.TempDir(), "d")
	src := "struct E { n: Int } derive Eq, Debug\n\nfn main(os: Os) {\n  os.stdio.println(\"${E{n: 1} == E{n: 1}} ${E{n: 2}:?}\")\n}\n"
	writeFile(t, filepath.Join(gdir, "main.xo"), src)
	k1, why, err := GoldenInputKey("TestGoldenRun/d", gdir, NativeBackend())
	if err != nil || why != "" || k1 == "" {
		t.Fatalf("derive program: key %q, why %q, err %v", k1, why, err)
	}
	writeFile(t, filepath.Join(gdir, "main.xo"), src+"// edited\n")
	if k2, _, err := GoldenInputKey("TestGoldenRun/d", gdir, NativeBackend()); err != nil || k2 == k1 {
		t.Errorf("an edit of the derive's file kept the key (%v)", err)
	}
}

// TestGoldenInputKeyScratchDir: a build in a golden's dir leaves .xo/
// (cbind output), which must not change the key; proof3 of task #1836
// rebuilt the use_c goldens after an `xo build --list-inputs` in each dir.
func TestGoldenInputKeyScratchDir(t *testing.T) {
	if _, err := Command(); err != nil {
		t.Skipf("no xo: %v", err)
	}
	gdir := filepath.Join(t.TempDir(), "d")
	writeFile(t, filepath.Join(gdir, "main.xo"), "fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n")
	k1, why, err := GoldenInputKey("TestGoldenRun/d", gdir, NativeBackend())
	if err != nil || why != "" || k1 == "" {
		t.Fatalf("key %q, why %q, err %v", k1, why, err)
	}
	writeFile(t, filepath.Join(gdir, ".xo", "cbind", "c_x_1.c"), "#include \"/elsewhere/x.h\"\n")
	if k2, _, err := GoldenInputKey("TestGoldenRun/d", gdir, NativeBackend()); err != nil || k2 != k1 {
		t.Errorf(".xo/ scratch changed the key (%v)", err)
	}
	writeFile(t, filepath.Join(gdir, "x.h"), "int x(void);\n")
	if k3, _, err := GoldenInputKey("TestGoldenRun/d", gdir, NativeBackend()); err != nil || k3 == k1 {
		t.Errorf("a new header in the dir kept the key (%v)", err)
	}
}
