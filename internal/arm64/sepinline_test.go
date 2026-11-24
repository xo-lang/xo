package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestSepInlineAfterDefaultBuild (decision 0762 stage 1, task #813): the
// text row built by default and then with XO_SEP_INLINE=1 in one cache.
// The default build leaves std's trees pending, so the inline build joins
// the marked functions' trees and builds again, and again for the marked
// callees the pulled bodies reach, until none is left pending: one round
// pulled 44 of the row's functions on linux/arm64 and left llrt's scan
// and raw functions extern (host 2, 2026-11-23). Both binaries run the
// row's cut_prefix case alike.
func TestSepInlineAfterDefaultBuild(t *testing.T) {
	// a whole program tier builds no separate std halves to inline from:
	// the phase counters the test reads are not printed (it failed there,
	// sep.mark_left -1, in the arm64 suite of task #713's gate)
	skipWholeTier(t)
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepinl-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	cache := filepath.Join(work, "cache")
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_FE_STATS=1")
	for _, conc := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+conc))
		cmd.Env = env
		if _, err := stdRun(cmd.Output); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v", conc, err)
		}
	}
	dir := filepath.Join("..", "..", "bench", "perf", "text")
	build := func(name string, extra ...string) (string, string) {
		t.Helper()
		out := filepath.Join(work, name+progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append([]string{}, env...), extra...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (%s): %v\n%s", name, err, log)
		}
		got, err := testtmp.Guard(exec.Command(out, "cut_prefix")).CombinedOutput()
		if err != nil {
			t.Fatalf("%s cut_prefix: %v\n%s", name, err, got)
		}
		return string(got), string(log)
	}
	stat := func(log, name string) int {
		m := regexp.MustCompile(`(?m)^fe ` + regexp.QuoteMeta(name) + ` (\d+)$`).FindStringSubmatch(log)
		if m == nil {
			return -1
		}
		n, _ := strconv.Atoi(m[1])
		return n
	}
	// the row prints its name, its checksum and its time in us: the
	// first two must match
	result := func(out string) string {
		f := strings.Fields(out)
		if len(f) < 2 {
			return out
		}
		return f[0] + " " + f[1]
	}
	def, _ := build("def")
	inl, log := build("inl", "XO_SEP_INLINE=1")
	if result(inl) != result(def) {
		t.Errorf("the XO_SEP_INLINE=1 build printed %q, the default build %q", inl, def)
	}
	if n := stat(log, "sep.mark_left"); n != 0 {
		t.Errorf("sep.mark_left %d, want 0: marked std functions left extern with their trees pending\n%s", n, log)
	}
	if n := stat(log, "sep.inline"); n < 60 {
		t.Errorf("sep.inline %d, want the row's marked chain (94 on a fresh cache, 2026-11-23)\n%s", n, log)
	}
}
