package repotest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// fixedListen matches a listen on a fixed loopback port: a literal port
// ("127.0.0.1:18737") or one built from a constant ("127.0.0.1:${PORT}").
var fixedListen = regexp.MustCompile(`listen\("(127\.0\.0\.1|localhost|\[::1\]):(\$\{[A-Za-z_]+\}|[1-9][0-9]*)"`)

// bindable: whether port (a number or a ${NAME}) can be bound; net_echo
// listens on 99999 to test the error, which binds nothing.
func bindable(port string) bool {
	n, err := strconv.Atoi(port)
	return err != nil || n <= 65535
}

// TestGoldensListenOnPortZero: no program golden listens on a fixed port.
// Two golden runs on one host (the arm64 and llvm suites, or two jobs on
// an offload host) then race for it, and the loser fails with "bind:
// address already in use": http_raw_path did on the amd64 host on
// 2026-12-13 (task #1716's repro, round 1b). Listen on 127.0.0.1:0 and
// take the address from l.addr(). Test goldens (testdata/testgolden) run
// in the test world, whose FakeNet listeners bind no real port.
func TestGoldensListenOnPortZero(t *testing.T) {
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--",
		"internal/*/testdata/golden/*.xo", "internal/*/testdata/golden/**/*.xo").Output()
	if err != nil {
		t.Skipf("git ls-files: %v", err)
	}
	n := 0
	for _, name := range bytes.Split(out, []byte{0}) {
		f := string(name)
		if f == "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		n++
		for i, line := range strings.Split(string(b), "\n") {
			if sm := fixedListen.FindStringSubmatch(line); sm != nil && bindable(sm[2]) {
				m := sm[0]
				t.Errorf("%s:%d: %s listens on a fixed port; two golden runs on one host collide on it (bind: address already in use): listen on 127.0.0.1:0 and use l.addr()", f, i+1, m)
			}
		}
	}
	if n == 0 {
		t.Fatal("no golden .xo files listed")
	}
}
