package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// sepcompGuard matches the calls that skip a test when every build is
// whole program (task #2134): skipWholeTier (XO_TEST_SEPCOMP=0),
// xotool.WholeOnly() (also XO_BACKEND_CACHE=off) and sepDarwinEnv.
var sepcompGuard = regexp.MustCompile(`skipWholeTier\(t\)|xotool\.WholeOnly\(\)|sepDarwinEnv\(t\)`)

// sepcompGuarded is each internal/arm64 Test function whose body calls a
// guard, by name, with the guard's helper functions left out.
func sepcompGuarded(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, "internal", "arm64", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, chunk := range strings.Split(string(b), "\nfunc ")[1:] {
			name := chunk
			if i := strings.IndexAny(name, "( "); i >= 0 {
				name = name[:i]
			}
			if !strings.HasPrefix(name, "Test") || !sepcompGuard.MatchString(chunk) {
				continue
			}
			out[name] = true
		}
	}
	return out
}

// TestSepcompTestsListed: scripts/gatelib/sepcomp-tests.txt, the tests
// gate.sh's sepcomp step runs with the backend cache on, names every
// internal/arm64 test behind a whole-program guard and no other (task
// #2134, from #2130: no gate runs them, and 9 were never in any
// schedule). A new guarded test goes into the list.
func TestSepcompTestsListed(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "scripts", "gatelib", "sepcomp-tests.txt"))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for i, l := range strings.Split(string(b), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 3 || (f[1] != "any" && f[1] != "darwin") {
			t.Errorf("sepcomp-tests.txt line %d: want TEST<tab>any|darwin<tab>GUARD, got %q", i+1, l)
			continue
		}
		listed[f[0]] = true
	}
	guarded := sepcompGuarded(t)
	var missing, extra []string
	for n := range guarded {
		if !listed[n] {
			missing = append(missing, n)
		}
	}
	for n := range listed {
		if !guarded[n] {
			extra = append(extra, n)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("internal/arm64 tests behind a whole-program guard missing from scripts/gatelib/sepcomp-tests.txt (add each with its OS and guard; no gate runs them otherwise): %s", strings.Join(missing, " "))
	}
	if len(extra) > 0 {
		t.Errorf("scripts/gatelib/sepcomp-tests.txt names tests with no whole-program guard (gone or renamed): %s", strings.Join(extra, " "))
	}
	if len(guarded) == 0 {
		t.Error("found no guarded test in internal/arm64: the guard names changed (update sepcompGuard)")
	}
}

// TestGateStepsAccepted: every step scripts/gate.sh's run_step_body runs
// is on the list of steps it accepts, which otherwise stops the gate with
// "unknown step" (task #2134: the new sepcomp step's first gate did).
func TestGateStepsAccepted(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "scripts", "gate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	label := regexp.MustCompile(`(?m)^  ([a-z0-9|-]+)\)`)
	var accepted map[string]bool
	for _, m := range label.FindAllStringSubmatch(src, -1) {
		if strings.HasPrefix(m[1], "short|arm64|") {
			accepted = map[string]bool{}
			for _, n := range strings.Split(m[1], "|") {
				accepted[n] = true
			}
		}
	}
	if accepted == nil {
		t.Fatal("gate.sh has no step list starting short|arm64| (the accepted full steps)")
	}
	i := strings.Index(src, "\nrun_step_body() {")
	if i < 0 {
		t.Fatal("gate.sh has no run_step_body")
	}
	body := src[i:]
	if j := strings.Index(body, "\n}\n"); j >= 0 {
		body = body[:j]
	}
	n := 0
	for _, m := range label.FindAllStringSubmatch(body, -1) {
		for _, s := range strings.Split(m[1], "|") {
			n++
			if !accepted[s] {
				t.Errorf("gate.sh's run_step_body runs step %s, which the accepted list (short|arm64|...) lacks: a gate naming it stops with \"unknown step\"", s)
			}
		}
	}
	if n == 0 {
		t.Error("found no step in run_step_body")
	}
}
