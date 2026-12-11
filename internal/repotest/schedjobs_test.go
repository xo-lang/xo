package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSchedJobScripts runs the shell tests of xw's scheduled jobs in
// scripts/lead: golden-freecheck.sh's trap lines (task #350) and
// mainsmall.sh's trap lines and its skip of an unmoved main (task #436),
// macload.sh's overload and panic events with fake probes (task #595),
// maindarwin.sh's run, state and trap (task #549, the Mac only), and
// freebsdsched.sh's run, goldens, state and trap (task #1116, the Mac only), and
// winarmsched.sh's run, goldens, state and traps (task #1118), and
// mirrorsync.sh's prepare, push, dispatch, collect and lock (task #1565), and
// sqldiff.sh's weekly gate, state, container cleanup and trap (the Mac only), and
// ghissues.sh's new item trap, seen list and gh failure (task #1755) and
// its untracked and fixed-on-main-but-open issue traps (task #1953).
func TestSchedJobScripts(t *testing.T) {
	needLeadScripts(t)
	root := filepath.Join("..", "..")
	for _, s := range []string{"golden_freecheck_test.sh", "mainsmall_test.sh", "macload_test.sh", "maindarwin_test.sh", "freebsdsched_test.sh", "winarmsched_test.sh", "windebugsched_test.sh", "mirrorsync_test.sh", "sqldiff_test.sh", "ghissues_test.sh"} {
		t.Run(s, func(t *testing.T) {
			out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", s)).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", s, err, out)
			}
		})
	}
	// #553: a setup step that fails names itself and the paths that vanished
	t.Run("golden_freecheck_test.sh setup report", func(t *testing.T) {
		cmd := exec.Command("bash", filepath.Join(root, "scripts", "lead", "golden_freecheck_test.sh"))
		cmd.Env = append(os.Environ(), "FREECHECK_TEST_VANISH=up.git")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("passed with up.git removed:\n%s", out)
		}
		for _, want := range []string{"FAIL setup checkout clone", "vanished: ", "/up.git\n", "present: "} {
			if !strings.Contains(string(out), want) {
				t.Errorf("the report lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(string(out), "FAIL missing rev") {
			t.Errorf("went on after the failed setup:\n%s", out)
		}
	})
	// #931: a clone that fails once is retried, its first error printed,
	// and the test passes
	t.Run("golden_freecheck_test.sh clone retry", func(t *testing.T) {
		cmd := exec.Command("bash", filepath.Join(root, "scripts", "lead", "golden_freecheck_test.sh"))
		cmd.Env = append(os.Environ(), "FREECHECK_TEST_FAILONCE=checkout clone")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("one failed clone failed the test (%v):\n%s", err, out)
		}
		if !strings.Contains(string(out), "RETRY setup checkout clone (exit 1): injected failure") {
			t.Errorf("no RETRY line for the failed clone:\n%s", out)
		}
	})
}
