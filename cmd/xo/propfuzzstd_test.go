package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestPropertyFuzzStdModule checks decision 0764 item 3 for a std module:
// `xo test --std-module=M --fuzz` saves a failure beside the module, in
// the std sources' testdata/fuzz/NAME (XO_STD here), and a plain
// `xo test --std-module=M` replays it from there. A std module's test
// runs in the working directory, which got the file before (task #816
// stage E: std/debug's first failure was saved to ./testdata/fuzz).
func TestPropertyFuzzStdModule(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs a std module's test binary")
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "std")
	std := filepath.Join(t.TempDir(), "std")
	err = filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if e.IsDir() {
			if e.Name() == "testdata" || rel == "rt" || e.Name() == ".xo" || rel == "evidence" || rel == "changes" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(std, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if rel == "adler32_test.xo" {
			b = append(b, "\ntest \"zz fuzz big\" for g: testing.Gen {\n  let n = g.int_in(0, 99999)\n  if n >= 50000 {\n    fault(\"big ${n}\")\n  }\n}\n"...)
		}
		return os.WriteFile(filepath.Join(std, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	wd := t.TempDir()
	chdir(t, wd)
	setenv(t, "XO_STD", std)
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	sum := sha256.Sum256([]byte("50000"))
	rel := "testdata/fuzz/zz_fuzz_big/" + hex.EncodeToString(sum[:])[:16]
	code, out := xoTest(t, "--std-module=adler32", "--fuzz=zz", "--cases=100000")
	if w := "    saved to " + rel + ": plain `xo test` replays it\n"; code != 1 || !strings.Contains(out, w) {
		t.Fatalf("fuzz: exit %d, want 1 and %q in\n%s", code, w, out)
	}
	if b, err := os.ReadFile(filepath.Join(std, filepath.FromSlash(rel))); err != nil || string(b) != "xo fuzz v1\n50000\n" {
		t.Errorf("%s in the std sources: %q, %v", rel, b, err)
	}
	if _, err := os.Stat(filepath.Join(wd, "testdata")); err == nil {
		t.Errorf("the working directory got a testdata directory")
	}
	code, out = xoTest(t, "--std-module=adler32", "--run=zz")
	if w := "property failed on " + rel + " with\n"; code != 1 || !strings.Contains(out, w) {
		t.Errorf("plain run: exit %d, no %q in\n%s", code, w, out)
	}
}
