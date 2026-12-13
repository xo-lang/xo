package llvm

import (
	"errors"
	"testing"
)

// TestMatchesOnRerun (task #2122): TestDebugInfoSameOutputLLVM's -s run
// failed public CI run 49064990728 on fair_pairs' timing line under load,
// so a mismatch reruns the binary once. A rerun that matches passes; one
// that differs again, or does not run, still fails.
func TestMatchesOnRerun(t *testing.T) {
	want := runResult{stdout: "median wake under 300 ms late: true\n"}
	same := func(r runResult) bool { return r == want }
	late := runResult{stdout: "median wake under 300 ms late: false\n"}
	cases := []struct {
		name  string
		rerun func() (runResult, error)
		ok    bool
	}{
		{"the rerun matches", func() (runResult, error) { return want, nil }, true},
		{"the rerun differs again", func() (runResult, error) { return late, nil }, false},
		{"the rerun does not run", func() (runResult, error) { return runResult{}, errors.New("exec: no such file") }, false},
	}
	for _, c := range cases {
		if got := matchesOnRerun(c.rerun, same); got != c.ok {
			t.Errorf("%s: matchesOnRerun = %v, want %v", c.name, got, c.ok)
		}
	}
}
