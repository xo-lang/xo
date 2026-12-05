package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// publishRemoved: the paths the public mirror leaves out (the owner's
// publish tool, xo-publish-tools/publish.sh prepare(): filter-repo's
// --path list with --invert-paths). Keep it in step with that list.
var publishRemoved = []string{
	"output/",
	"scripts/lead/",
	"bench/perf/llvm/go/llperfgo", // untracked since task #1539; history still holds it
	"internal/stdtest/grpcref/grpcref",
	"stability/harness/harness",
}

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
			for _, p := range publishRemoved {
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
	changed := "compiler/check/check.xo\nstd/json.xo\nstd/yaml.xo\nREADME.md\n"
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
