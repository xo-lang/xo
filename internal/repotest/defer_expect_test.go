package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The gate's proof of task #2339 on the offload hosts (the same case as
// cmd/xo TestFailedExpectRunsDefers): a failed expect runs the test's
// defer blocks on arm64, llvm and (where node runs it) wasm.
func TestFailedExpectRunsDefersGated(t *testing.T) {
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		t.Skip("needs XO_CLI")
	}
	root, _ := filepath.Abs("../..")
	dir := t.TempDir()
	src := "use std/log\n\ntest \"expect failure runs its defer\" {\n  defer { log.info(\"defer ran on expect\") }\n  expect(1) == 2\n}\n\ntest \"fault runs its defer\" {\n  defer { log.info(\"defer ran on fault\") }\n  fault(\"boom\")\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module example.com/lpdefer\nedition preview\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "defer_test.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	backends := []string{"arm64", "llvm"}
	if _, err := exec.LookPath("node"); err == nil {
		runner := filepath.Join(root, "compiler", "wasm", "run.mjs")
		if _, err := os.Stat(runner); err == nil {
			backends = append(backends, "wasm")
		}
	}
	for _, be := range backends {
		cmd := exec.Command(xo, "test", "--count=1", "--backend="+be, dir)
		env := append(os.Environ(), "XO_NO_SERVE=1")
		if be == "wasm" {
			env = append(env, "XO_TEST_EXEC=node --no-warnings "+filepath.Join(root, "compiler", "wasm", "run.mjs"))
		}
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		ee, _ := err.(*exec.ExitError)
		if ee == nil || ee.ExitCode() != 1 {
			t.Errorf("xo test --backend=%s: err %v, want exit 1\n%s", be, err, out)
			continue
		}
		for _, want := range []string{"expect failed: expect(1) == 2", "fault: boom", "defer ran on expect", "defer ran on fault"} {
			if !strings.Contains(string(out), want) {
				t.Errorf("xo test --backend=%s output lacks %q:\n%s", be, want, out)
			}
		}
	}
}
