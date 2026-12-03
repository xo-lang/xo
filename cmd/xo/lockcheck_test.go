package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestLockcheckBuild: xo builds a program natively under XO_LOCKCHECK=1
// with no lock or heap region window held across an await (task #1182).
// The parse prefetch awaited its parse tasks inside check_program's heap
// region window (decision 0633), so whenever a task was still running
// elsewhere the main fiber switched away in the window and lockcheck
// stopped xo with "lock held" (rc 70; 1 to 9 builds in 12 of
// `xo dev build-each --backend=llvm`). The runtime now faults at the
// await itself under XO_LOCKCHECK=1 (pool.xo await_check), so the build
// below fails every time while a window awaits, not only when the await
// parks.
func TestLockcheckBuild(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := writeFiles(t, map[string]string{
		"app/xo.mod": "module app\n",
		"app/main.xo": `use std/json

fn main(os: Os) {
  let parts = "a b c".split(" ")
  os.stdio.println(json.encode(parts).to_str_lossy())
}
`,
	})
	app := filepath.Join(dir, "app")
	cache := t.TempDir()
	env := []string{
		"XO_LOCKCHECK=1",
		"XO_BACKEND_CACHE_DIR=" + filepath.Join(cache, "bc"),
		"XO_CACHE_HOME=" + filepath.Join(cache, "home"),
		"XO_BUILD_DIR=" + filepath.Join(cache, "build"),
	}
	for _, be := range nativeBackends(t) {
		var out, errOut bytes.Buffer
		bin := filepath.Join(t.TempDir(), "app")
		code := runEnv(t, env, []string{"build", "--backend=" + be, "-o", bin, app}, &out, &errOut)
		if code != 0 || strings.Contains(errOut.String(), "lock held") {
			t.Fatalf("%s: XO_LOCKCHECK=1 xo build: exit %d\n%s%s", be, code, out.String(), errOut.String())
		}
	}
}
