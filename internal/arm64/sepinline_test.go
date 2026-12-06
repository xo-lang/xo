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
	// the marked chain joined in one round through std's facts
	// (StdFact.marks, Builder.mark_closure; task #1575): each round is a
	// whole front end build, and one per link of the chain made the
	// build 2.3x to 3x slower (build_json 10 rounds, host 1 2026-12-06).
	// A second round is left for a callee std's optimized body no longer
	// calls.
	if n := strings.Count(log, "phase sep_inline_rebuild "); n > 2 {
		t.Errorf("%d sep_inline_rebuild rounds, want at most 2 (the marked chain joined at once)\n%s", n, log)
	}
	// built again: the first build's joined marks (its marks file in the
	// backend cache, sep_marks_path) are joined before the front end
	// builds, so it builds once
	inl2, log2 := build("inl2", "XO_SEP_INLINE=1")
	if result(inl2) != result(def) {
		t.Errorf("the second XO_SEP_INLINE=1 build printed %q, the default build %q", inl2, def)
	}
	if n := strings.Count(log2, "phase sep_inline_rebuild "); n != 0 {
		t.Errorf("the second build ran %d sep_inline_rebuild rounds, want 0 (the last build's marks joined first)\n%s", n, log2)
	}
	if n := stat(log2, "sep.mark_hint"); n < 60 {
		t.Errorf("sep.mark_hint %d, want the first build's joined chain\n%s", n, log2)
	}
	if n := stat(log2, "sep.inline"); n < 60 {
		t.Errorf("the second build's sep.inline %d, want the row's marked chain\n%s", n, log2)
	}
}
