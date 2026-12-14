package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// fullCheckScript is the shell of full.yml's check step: the lines under
// its "run: |" indented deeper than the "run:" key.
func fullCheckScript(t *testing.T) string {
	t.Helper()
	return workflowStepScript(t, "full.yml", "- name: the sha input is empty or 40 hex characters")
}

// workflowStepScript: the run block of the step NAME line in workflow WF.
func workflowStepScript(t *testing.T, wf, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", wf))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	step := -1
	for i, l := range lines {
		if strings.Contains(l, name) {
			step = i
			break
		}
	}
	if step < 0 {
		t.Fatalf("%s: no step %q", wf, name)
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
	t.Fatalf("%s: the step %q has no run block", wf, name)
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

// TestWorkflowShaOnRepo: full.yml's and windows.yml's step "the sha is on
// this repository" refuses a sha the repository does not have (task
// #2013: run 48870594582 was dispatched at a private commit before the
// mirror's sync, and every job's checkout failed "not our ref"); gh is a
// stub that answers by its exit code.
func TestWorkflowShaOnRepo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	bin := t.TempDir()
	stub := "#!/bin/sh\ncase \"$2\" in *repos/o/r/commits/aaaa*) exit 0 ;; esac\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, wf := range []string{"full.yml", "windows.yml", "repro.yml"} {
		script := workflowStepScript(t, wf, "- name: the sha is on this repository")
		for _, c := range []struct {
			sha string
			ok  bool
		}{
			{"", true},
			{"aaaa", true},
			{"bbbb", false},
		} {
			cmd := exec.Command("bash", "-e", "-c", script)
			cmd.Env = append(os.Environ(), "SHA="+c.sha, "REPO=o/r", "PATH="+bin+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if (err == nil) != c.ok {
				t.Errorf("%s: sha %q: passed=%v, want %v\n%s", wf, c.sha, err == nil, c.ok, out)
			}
			if !c.ok && !strings.Contains(string(out), "is not on o/r yet") {
				t.Errorf("%s: sha %q: the error does not say the repository lacks it:\n%s", wf, c.sha, out)
			}
		}
	}
}

// TestReproYmlGoTestInsideJob: repro.yml's go test runs (the run path's
// -timeout and the gate.sh path's XO_GATE_TIMEOUT) end before the job's
// timeout-minutes, so a slow unit fails with go test's goroutine dump,
// not a cancelled job; without XO_GATE_TIMEOUT, gate.sh's 120m budget for
// internal/arm64 ended 16 of 20 whole-rest copies of run 49176415129
// (task #2157)
func TestReproYmlGoTestInsideJob(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "repro.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	job := regexp.MustCompile(`(?m)^    timeout-minutes: (\d+)$`).FindAllStringSubmatch(s, -1)
	if len(job) == 0 {
		t.Fatal("repro.yml: no job timeout-minutes")
	}
	jobMin, _ := strconv.Atoi(job[len(job)-1][1])
	for _, c := range []struct{ what, re string }{
		{"the run path's go test -timeout", `go test \./internal/arm64 -run "\$RUN" [^\n]*-timeout (\d+)m`},
		{"the gate.sh path's XO_GATE_TIMEOUT", `XO_GATE_TIMEOUT=(\d+)m[^\n]*\\\n\s*bash scripts/gate\.sh`},
	} {
		m := regexp.MustCompile(c.re).FindStringSubmatch(s)
		if m == nil {
			t.Errorf("repro.yml: %s is not set", c.what)
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n <= 0 || n+10 > jobMin {
			t.Errorf("repro.yml: %s is %dm, want under the job's %d minutes less 10", c.what, n, jobMin)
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
