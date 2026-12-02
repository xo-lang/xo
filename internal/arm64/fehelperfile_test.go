package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestFrontCacheLinelessHelperFile: a body that reads a Map helper
// (xo.map.scan[T] and the like, made from types alone, with no source
// line) that a body of another file made first is stored in the front end
// cache and replays. Before (task #299, 2026-12-02), the entry was
// skipped (fe skip.made.file) because the helper's file was the other
// body's, so the body was lowered again on every build: 1,762 of
// compiler/xo's 9,513 bodies. The entry now records the helper in the
// reading body's file, where a build without the cache makes it when
// nothing made it before; the replayed build equals a build without the
// cache.
func TestFrontCacheLinelessHelperFile(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fehelperfile-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	src := filepath.Join(work, "src")
	files := map[string]string{
		"xo.mod":  "module example.com/p\n",
		"main.xo": "fn main(os: Os) {\n  os.stdio.println(\"${a_count(\"x\")} ${b_count(\"y\")}\")\n}\n",
		"a.xo":    "fn a_count(k: Str) -> Int {\n  let m: Map[Str, Int] = {\"x\": 1, \"z\": 3}\n  m.get(k) ?? 0\n}\n",
		"b.xo":    "fn b_count(k: Str) -> Int {\n  let m: Map[Str, Int] = {\"y\": 2}\n  (m.get(k) ?? 0) + 10\n}\n",
	}
	for p, s := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(src, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := filepath.Join(work, "cache")
	// one file name for every build: a Mach-O binary holds its own
	build := func(dir string, env ...string) ([]byte, string) {
		out := filepath.Join(work, dir, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = src
		cmd.Env = append(warmSeqEnv(), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", dir, err, log)
		}
		bin, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return bin, string(log)
	}
	on := []string{"XO_BACKEND_CACHE_DIR=" + cache, "XO_FE_STATS=1"}
	build("first", on...)
	warm, log := build("warm", on...)
	for _, l := range strings.Split(log, "\n") {
		if strings.HasPrefix(l, "fe skip.made.file ") {
			t.Errorf("a body that read a Map helper another file's body made was kept out of the front end cache: %s", l)
		}
	}
	cold, _ := build("cold", "XO_BACKEND_CACHE=off", "XO_FE_CACHE=off", "XO_CHK_CACHE=off", "XO_BIN_CACHE=off",
		"XO_SEPCOMP=0", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cold-cache"))
	if !bytes.Equal(warm, cold) {
		t.Errorf("the replayed build differs from its build without the cache: %s", warmDiff(warm, cold))
	}
}
