package progen_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/progen"
	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// sharedCacheKinds are the generators whose programs share one cache in
// TestSharedCacheProperty.
var sharedCacheKinds = []struct {
	name string
	gen  func(int64) (map[string]string, string)
}{
	{"flow", progen.Flow},
	{"aggregate", progen.Aggregate},
	{"checked", progen.Checked},
	{"text", progen.Text},
	{"float", progen.Float},
	{"tasks", progen.Tasks},
	{"generics", progen.Generics},
	{"collections", progen.Collections},
	{"bytes", progen.Bytes},
	{"mixed", progen.Mixed},
}

// TestSharedCacheProperty builds many programs into one back-end cache.
// Each must give the output its generator's model wants, and each is then
// built again with XO_BACKEND_CACHE=verify, which generates every function
// anew and fails when it differs from its cache entry. A cache key that
// leaves something out lets one program take another's code: the cleanup
// cache's key did not say which captures a closure borrows, so a correct
// program crashed or hung after another had been built (gotcha
// cln-cache-key-left-out-borrowed-captures.md).
//
//	XO_SHC_SEEDS=N    the number of seeds of each kind (default 4)
//	XO_SHC_FIRST=S    the first seed (default 1)
//	XO_SHC_LIST=...   these programs instead, in this order, one at a time:
//	                  flow/10906,flow/12993
func TestSharedCacheProperty(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("prepares std in a cache of its own")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sharedcache-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	// XO_SEPCOMP_BG=0: no detached build of std that outlives the test
	env := append(os.Environ(), "XO_SEPCOMP_BG=0", "XO_BIN_CACHE=off",
		"XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"))
	run := func(dir string, env []string, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		cmd := testtmp.Guard(exec.CommandContext(ctx, xo, args...))
		cmd.Dir, cmd.Env = dir, env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	// std's variants first: the keys differ with and without them
	for _, c := range []string{"--conc=0", "--conc=1"} {
		if out, err := run(work, env, "dev", "stdcache", c); err != nil {
			t.Fatalf("xo dev stdcache %s: %v\n%s", c, err, out)
		}
	}
	// Xo's own backend, which keeps the cache (xotool.NativeBackend is llvm
	// on amd64)
	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		t.Skip("no backend of Xo's own for " + runtime.GOARCH)
	}
	backend := "--backend=" + runtime.GOARCH
	one := func(t *testing.T, name string, gen func(int64) (map[string]string, string), seed int64) {
		files, want := gen(seed)
		dir := filepath.Join(work, fmt.Sprintf("%s-%d", name, seed))
		for f, text := range files {
			p := filepath.Join(dir, f)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		defer os.RemoveAll(dir)
		bin := filepath.Join(dir, "prog")
		if out, err := run(dir, env, "build", backend, "-o", bin, "."); err != nil {
			t.Fatalf("%s seed %d: the build failed: %v\n%s", name, seed, err, out)
		}
		if got := runProp(t, bin, dir); got != "exit 0\n"+want+"--- stderr\n" {
			t.Errorf("%s seed %d: the program differs from the model with a shared cache; alone: XO_SHC_LIST=%s/%d\n%s",
				name, seed, name, seed, got[max(0, len(got)-1000):])
		}
		if out, err := run(dir, append(env[:len(env):len(env)], "XO_BACKEND_CACHE=verify"), "build", backend, "-o", bin, "."); err != nil {
			t.Errorf("%s seed %d: XO_BACKEND_CACHE=verify: %v\n%s", name, seed, err, out)
		}
	}
	if list := os.Getenv("XO_SHC_LIST"); list != "" {
		for _, item := range strings.Split(list, ",") {
			name, num, _ := strings.Cut(item, "/")
			seed, err := strconv.ParseInt(num, 10, 64)
			found := false
			for _, k := range sharedCacheKinds {
				if k.name == name && err == nil {
					found = true
					t.Run(item, func(t *testing.T) { one(t, k.name, k.gen, seed) })
				}
			}
			if !found {
				t.Fatalf("XO_SHC_LIST: %q is not KIND/SEED", item)
			}
		}
		return
	}
	num := func(name string, def int64) int64 {
		v := os.Getenv(name)
		if v == "" {
			return def
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("%s=%q: %v", name, v, err)
		}
		return n
	}
	first, n := num("XO_SHC_FIRST", 1), num("XO_SHC_SEEDS", 4)
	for seed := first; seed < first+n; seed++ {
		for _, k := range sharedCacheKinds {
			t.Run(fmt.Sprintf("%s/%d", k.name, seed), func(t *testing.T) {
				t.Parallel()
				one(t, k.name, k.gen, seed)
			})
		}
	}
}
