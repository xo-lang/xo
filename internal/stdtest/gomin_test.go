package stdtest

import (
	"go/version"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

// x509Go is the Go whose crypto/x509 answers the x509 corpora record:
// std/x509 names read attribute values as Go 1.27.4's readASN1Any (task
// #871), which the repo's Go 1.26 does not (task #1065). scripts/stdcorpus
// minGo names the same release.
const x509Go = "go1.27.4"

// goOlder reports whether Go release have is older than need; a
// development Go is not.
func goOlder(have, need string) bool {
	return version.IsValid(have) && version.Compare(have, need) < 0
}

// rerunWithGo runs the calling test again under GOTOOLCHAIN=need when this
// Go is older, and reports whether it did (the caller then returns). The
// rerun's failure fails t with its output. A toolchain the go command
// cannot fetch or find (an offline host) skips t, naming the command.
func rerunWithGo(t *testing.T, need string) bool {
	t.Helper()
	if !goOlder(runtime.Version(), need) {
		return false
	}
	env := append(os.Environ(), "GOTOOLCHAIN="+need)
	probe := exec.Command("go", "version")
	probe.Env = env
	if out, err := probe.CombinedOutput(); err != nil {
		t.Skipf("%s follows %s (this is %s), which the go command cannot run here: %v\n%s", t.Name(), need, runtime.Version(), err, out)
	}
	args := []string{"test", "-count=1", "-run", "^" + t.Name() + "$"}
	if testing.Short() {
		args = append(args, "-short")
	}
	cmd := exec.Command("go", append(args, ".")...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s under %s (GOTOOLCHAIN=%s go test -run '^%s$' ./internal/stdtest): %v\n%s", t.Name(), need, need, t.Name(), err, out)
	}
	t.Logf("%s passed under %s", t.Name(), need)
	return true
}

// TestGoOlder: releases compare by version; a development Go is new.
func TestGoOlder(t *testing.T) {
	for _, c := range []struct {
		have string
		want bool
	}{
		{"go1.26.11", true},
		{"go1.27.3", true},
		{"go1.27.4", false},
		{"go1.28", false},
		{"devel go1.28-abc", false},
	} {
		if got := goOlder(c.have, x509Go); got != c.want {
			t.Errorf("goOlder(%q, %q) = %v, want %v", c.have, x509Go, got, c.want)
		}
	}
}
