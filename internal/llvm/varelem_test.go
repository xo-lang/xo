package llvm

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestVarElemInPlace: a var argument or receiver that is a List element
// (or a field of one) is passed by address, not as a marked copy written
// back, which copied the element at every write in the callee
// (2026-10-23: Xo's PE linker in an xo built by the Go backend took 85.7 s
// to link 6.6 MB, put_le(bufs[k], ...) per relocation). The copying build
// took seconds; the bound is far above the in-place time and far below
// the copying one. internal/gen ran it on the Go backend until it was
// removed (decision 0746 stage 4); it runs on each native backend.
func TestVarElemInPlace(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found")
	}
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			got := buildAndRun(t, filepath.Join("testdata", "var_elem_big"), xotool.Options{Backend: bk})
			if got.exit != 0 || !strings.Contains(got.stdout, "sum ") {
				t.Fatalf("exit %d:\n%s%s", got.exit, got.stdout, got.stderr)
			}
			ms := regexp.MustCompile(`ms (\d+)`).FindAllStringSubmatch(got.stdout, -1)
			if len(ms) != 3 {
				t.Fatalf("want three times:\n%s", got.stdout)
			}
			for i, what := range []string{"a var argument List[List[Int]] element", "a var argument field of a List element", "a var receiver List element"} {
				if n, _ := strconv.Atoi(ms[i][1]); n > 2000 {
					t.Errorf("5,000 calls with %s of 1 M Ints took %d ms: the element is copied per call", what, n)
				}
			}
		})
	}
}
