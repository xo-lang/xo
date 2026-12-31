package repotest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// publicCIFiles: the files public CI reads: the workflows, the local
// actions they use, and the scripts those run (bash scripts/X, . scripts/X).
func publicCIFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, g := range []string{".github/workflows/*.yml", ".github/workflows/*.yaml", ".github/actions/*/action.yml"} {
		m, _ := filepath.Glob(filepath.Join(root, g))
		files = append(files, m...)
	}
	if len(files) == 0 {
		t.Fatal("no .github workflows")
	}
	run := regexp.MustCompile(`(?:\bbash|(?:^|[\s;(&|])\.)\s+"?(scripts/[A-Za-z0-9_./-]+\.sh)`)
	seen := map[string]bool{}
	for _, f := range files {
		seen[f] = true
	}
	for i := 0; i < len(files); i++ {
		b, err := os.ReadFile(files[i])
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "#") {
				continue
			}
			for _, m := range run.FindAllStringSubmatch(l, -1) {
				p := filepath.Join(root, m[1])
				if !seen[p] && !strings.HasPrefix(m[1], "scripts/lead/") {
					seen[p] = true
					files = append(files, p)
				}
			}
		}
	}
	return files
}

// TestPublicGateNoRemovedPath: public CI never names a path the mirror
// leaves out (task #1238, 2026-12-03: the first public gate.yml run,
// 47209279545, failed in its needs job on `. scripts/lead/gatelib.sh`,
// which publish.sh removes). A workflow or action may not name one at
// all outside comments; a script they run may not source one.
func TestPublicGateNoRemovedPath(t *testing.T) {
	src := regexp.MustCompile(`^\s*(?:\.|source)\s+"?([^\s"|;&]+)`)
	for _, f := range publicCIFiles(t) {
		rel, _ := filepath.Rel(root, f)
		rel = filepath.ToSlash(rel)
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		yml := strings.HasPrefix(rel, ".github/")
		for n, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "#") {
				continue
			}
			check := l
			if !yml {
				m := src.FindStringSubmatch(l)
				if m == nil {
					continue
				}
				check = m[1]
			}
			for _, p := range publishRemoved(t) {
				if strings.Contains(check, p) {
					t.Errorf("%s:%d names %s, which the public mirror leaves out (publish.sh): %s", rel, n+1, p, strings.TrimSpace(l))
				}
			}
		}
	}
}

// TestPublicGateNeedsRuns: gate.yml's needs step works in a tree holding
// only scripts/gatelib/ (no scripts/lead/), and gives the steps it gives
// here.
func TestPublicGateNeedsRuns(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	wf, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "gate.yml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`s=\$\((\. [^<]*) <`).FindSubmatch(wf)
	if m == nil {
		t.Fatal(`gate.yml: no "s=$(. LIB && FUNC < changed)" line`)
	}
	cmd := string(m[1])
	d := t.TempDir()
	if err := os.CopyFS(filepath.Join(d, "scripts", "gatelib"), os.DirFS(filepath.Join(root, "scripts", "gatelib"))); err != nil {
		t.Fatal(err)
	}
	for _, a := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "t"}} {
		c := exec.Command("git", a...)
		c.Dir = d
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
	changed := "compiler/check/check.xo\nstd/json.xo\nstd/base64.xo\nREADME.md\n"
	steps := func(dir string) string {
		c := exec.Command("bash", "-c", cmd)
		c.Dir = dir
		c.Stdin = strings.NewReader(changed)
		// GATE_DIFF_BASE=HEAD: staleref's golden scan diffs against the
		// merge base with origin/main, which the copy lacks, so a branch
		// changing a std string a golden uses gave staleref only here
		// (the #1249 gate, 2026-12-03)
		c.Env = append(os.Environ(), "GATELIB_ROOT=", "GATE_FULL_SET=", "GATELIB_NEEDS=", "GATE_DIFF_BASE=HEAD")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("in %s: %s: %v\n%s", dir, cmd, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	pub, here := steps(d), steps(root)
	if pub != here {
		t.Errorf("published tree gives %q, this tree %q", pub, here)
	}
	for _, s := range []string{"selfbuild", "checkall", "stdfast"} {
		if !strings.Contains(" "+pub+" ", " "+s+" ") {
			t.Errorf("published tree gives %q, want %s in it", pub, s)
		}
	}
}

// TestGateFailedTestsScript (task #1813): scripts/gate-failed-tests.py,
// which public gate.yml runs after a failed gate, prints each failing test's
// own lines from a step's go test -json log: the deepest failing subtest,
// not its parent; nothing for a passing test; a package that failed with no
// failing test gets its .err tail.
func TestGateFailedTestsScript(t *testing.T) {
	dir := t.TempDir()
	ev := func(action, test, out string) string {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": "p", "Test": test, "Output": out})
		return string(b) + "\n"
	}
	step := ev("output", "TestOK", "    ok_test.go:1: PASSING-LINE\n") + ev("pass", "TestOK", "") +
		ev("output", "TestBad/sub", "=== RUN   TestBad/sub\n") +
		ev("output", "TestBad/sub", "    bad_test.go:9: the reason PLANTED\n") +
		ev("output", "TestBad/sub", "--- FAIL: TestBad/sub (0.00s)\n") + ev("fail", "TestBad/sub", "") +
		ev("output", "TestBad", "--- FAIL: TestBad (0.00s)\n") + ev("fail", "TestBad", "") + ev("fail", "", "")
	if err := os.WriteFile(filepath.Join(dir, "targetbr.json"), []byte(step), 0o644); err != nil {
		t.Fatal(err)
	}
	build := `{"Action":"output","Package":"p","Output":"FAIL p [build failed]\n"}` + "\n" + `{"Action":"fail","Package":"p"}` + "\n"
	os.WriteFile(filepath.Join(dir, "cmd.json"), []byte(build), 0o644)
	os.WriteFile(filepath.Join(dir, "cmd.err"), []byte("x.go:1:1: undefined: y\n"), 0o644)
	// a step log whose lines are JSON but not go test events (public gate
	// run 48770162770: stdfast-check-dns.json; the script stopped on
	// AttributeError: 'str' object has no attribute 'get' and printed no
	// failing test)
	os.WriteFile(filepath.Join(dir, "stdfast-check-dns.json"), []byte("\"a string\"\n[1, 2]\n42\nnull\n"+ev("output", "TestDns", "    dns_test.go:3: DNS-REASON\n")+ev("fail", "TestDns", "")), 0o644)
	out, err := exec.Command("python3", "-I", filepath.Join(root, "scripts/gate-failed-tests.py"), dir).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got := string(out)
	for _, want := range []string{"== targetbr: TestBad/sub\n", "the reason PLANTED", "== cmd: the package failed with no failing test\n", "undefined: y", "== stdfast-check-dns: TestDns\n", "DNS-REASON"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	for _, not := range []string{"TestOK", "PASSING-LINE", "== targetbr: TestBad\n", "=== RUN"} {
		if strings.Contains(got, not) {
			t.Errorf("output has %q:\n%s", not, got)
		}
	}
}
