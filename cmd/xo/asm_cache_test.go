package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

// TestAsmSameWithCaches: xo asm prints the same assembly with the front
// end's caches on, cold and warm, as with them off (decision 0750: asm
// uses the std that xo build keeps; the module check cache has skipped a
// body wrongly before, so a cached run is compared with an uncached one).
func TestAsmSameWithCaches(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program six times")
	}
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module asmcache\n",
		"main.xo": `struct P {
  x: Int
  y: Int
}

fn dist(a: P, b: P) -> Int { (a.x - b.x).abs() + (a.y - b.y).abs() }

fn main(os: Os) {
  var ps: List[P] = []
  for i in 0..10 {
    ps.push(P{x: i, y: i * 2})
  }
  os.stdio.println("${dist(ps[1], ps[7])} ${ps.map(fn(p) { p.x }).len()}")
}
`,
	})
	setenv(t, "XO_BACKEND_CACHE_DIR", filepath.Join(t.TempDir(), "cache"))
	for _, backend := range []string{"arm64", "llvm"} {
		asm := func(env string) string {
			if env != "" {
				setenv(t, "XO_FE_CACHE", env)
			} else {
				setenv(t, "XO_FE_CACHE", "")
			}
			var out, errOut bytes.Buffer
			if code := run(t, []string{"asm", "--backend=" + backend, dir}, &out, &errOut); code != 0 {
				t.Fatalf("xo asm --backend=%s (XO_FE_CACHE=%q): exit %d\n%s", backend, env, code, errOut.String())
			}
			return out.String()
		}
		off := asm("off")
		if len(off) < 1000 {
			t.Fatalf("xo asm --backend=%s printed %d bytes", backend, len(off))
		}
		for i, got := range []string{asm(""), asm(""), asm("")} {
			if got != off {
				t.Errorf("xo asm --backend=%s, run %d with the caches on, differs from the caches off (%d and %d bytes)", backend, i+1, len(got), len(off))
			}
		}
	}
}
