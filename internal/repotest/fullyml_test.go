package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fullCheckScript is the shell of full.yml's check step: the lines under
// its "run: |" indented deeper than the "run:" key.
func fullCheckScript(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "full.yml"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	step := -1
	for i, l := range lines {
		if strings.Contains(l, "- name: the sha input is empty or 40 hex characters") {
			step = i
			break
		}
	}
	if step < 0 {
		t.Fatal("full.yml: no check step")
	}
	for i := step + 1; i < len(lines); i++ {
		l := lines[i]
		if strings.TrimSpace(l) != "run: |" {
			continue
		}
		ind := len(l) - len(strings.TrimLeft(l, " "))
		var body []string
		for _, x := range lines[i+1:] {
			if strings.TrimSpace(x) != "" && len(x)-len(strings.TrimLeft(x, " ")) <= ind {
				break
			}
			body = append(body, strings.TrimPrefix(x, strings.Repeat(" ", ind+2)))
		}
		return strings.Join(body, "\n")
	}
	t.Fatal("full.yml: the check step has no run block")
	return ""
}

// TestFullYmlShaCheck runs full.yml's check step: an empty sha and a full
// 40-character one pass; a short, uppercase or non-hex one fails and
// says what to pass (run 47613419903, 2026-12-06: a short sha made
// actions/checkout look for a branch, and all 11 jobs failed).
func TestFullYmlShaCheck(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	script := fullCheckScript(t)
	for _, c := range []struct {
		sha string
		ok  bool
	}{
		{"", true},
		{"124f7738c91197da34651365c9c1c7643c843df3", true},
		{"0171c7bb9b", false},
		{"124F7738C91197DA34651365C9C1C7643C843DF3", false},
		{"124f7738c91197da34651365c9c1c7643c843df3x", false},
		{"main", false},
	} {
		cmd := exec.Command("bash", "-e", "-c", script)
		cmd.Env = append(os.Environ(), "SHA="+c.sha)
		out, err := cmd.CombinedOutput()
		if (err == nil) != c.ok {
			t.Errorf("sha %q: passed=%v, want %v\n%s", c.sha, err == nil, c.ok, out)
		}
		if !c.ok && !strings.Contains(string(out), "not a full 40-character lowercase SHA") {
			t.Errorf("sha %q: the error does not say what to pass:\n%s", c.sha, out)
		}
	}
}

// TestFullYmlUploadsStepLogs: each unit's gate.sh step logs (STEP.txt, the
// go test output behind a "STEP: FAIL" line) go to a runner directory
// that the artifact uploads (task #1563: run 47613417632's artifacts had
// only the FAIL headers, so no failure could be read)
func TestFullYmlUploadsStepLogs(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "full.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `XO_GATE_LOGS="$RUNNER_TEMP/gate-logs"`) {
		t.Error(`full.yml: gate.sh runs without XO_GATE_LOGS="$RUNNER_TEMP/gate-logs"`)
	}
	if !strings.Contains(s, "${{ runner.temp }}/gate-logs/*.txt") {
		t.Error("full.yml: the artifact leaves out ${{ runner.temp }}/gate-logs/*.txt")
	}
}
