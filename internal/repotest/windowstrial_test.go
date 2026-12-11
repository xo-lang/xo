package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestWindowsTrialStdModuleNames runs scripts/ci/windows-trial.sh with a
// stub xo that refuses a bare --std-module NAME as xo test does when
// both std/NAME and native/NAME have tests: http, sqlite and tls ran as
// bare names and exited 2 on Windows run 48899852407 (task #2002). The
// script must run each side by its qualified name.
func TestWindowsTrialStdModuleNames(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	tmp := t.TempDir()
	calls := filepath.Join(tmp, "calls")
	stub := `#!/bin/sh
echo "$*" >> "` + calls + `"
case "$1" in version) echo "xo stub"; exit 0 ;; build) exit 0 ;; esac
for a in "$@"; do
  case "$a" in
  --std-module=*/*) exit 0 ;;
  --std-module=*) echo "xo test: ${a#--std-module=} is ambiguous" >&2; exit 2 ;;
  esac
done
exit 0
`
	xo := filepath.Join(tmp, "xo")
	if err := os.WriteFile(xo, []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "out")
	cmd := exec.Command("bash", "scripts/ci/windows-trial.sh", xo)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "WINDOWS_TRIAL_OUT="+out, "WINDOWS_TRIAL_MODULES=http dns")
	log, _ := cmd.CombinedOutput() // the golden checks fail with the stub
	sum, err := os.ReadFile(filepath.Join(out, "summary.md"))
	if err != nil {
		t.Fatalf("no summary: %v\n%s", err, log)
	}
	for _, want := range []string{
		"| std std/http --real | pass |",
		"| std native/http --real | pass |",
		"| std std/dns --real | pass |",
	} {
		if !strings.Contains(string(sum), want) {
			t.Errorf("summary lacks %q:\n%s", want, sum)
		}
	}
	if strings.Contains(string(sum), "std native/dns") {
		t.Errorf("native/dns has no tests but ran:\n%s", sum)
	}
}

// TestWindowsYmlCheckoutLF: windows.yml's trial job turns core.autocrlf
// off before its checkout, so the goldens' want.txt keeps LF (run
// 48899852407: two goldens failed on \r alone, task #2002).
func TestWindowsYmlCheckoutLF(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "windows.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\n  trial:\n")
	if i < 0 {
		t.Fatal("windows.yml: no trial job")
	}
	job := s[i:]
	crlf := strings.Index(job, "git config --global core.autocrlf false")
	co := strings.Index(job, "uses: actions/checkout@")
	if crlf < 0 || co < 0 || crlf > co {
		t.Errorf("windows.yml trial job: core.autocrlf false at %d, checkout at %d; want it before the checkout", crlf, co)
	}
}
