package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunKindScript (task #873): a run.sh's exit status is the result, its
// measure line the header's measure, and a pass without a measure line
// fails; the script sees XO_CLI and MODULE.
func TestRunKindScript(t *testing.T) {
	root := t.TempDir()
	for _, c := range []struct {
		name, script, measure string
		ok                    bool
	}{
		{"pass", "echo \"x=$XO_CLI m=$MODULE\"\necho 'measure: 3 peers, both roles'\n", "3 peers, both roles", true},
		{"fail", "echo 'measure: 3 peers'\nexit 1\n", "3 peers", false},
		{"nomeasure", "echo ok\n", "", false},
	} {
		dir := filepath.Join(root, c.name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte(c.script), 0o644); err != nil {
			t.Fatal(err)
		}
		out, m, ok, err := runKindScript(root, "/bin/xo-test", dir, "zzmod")
		if err != nil {
			t.Fatal(err)
		}
		if m != c.measure || ok != c.ok {
			t.Errorf("%s: measure %q ok %v, output:\n%s", c.name, m, ok, out)
		}
		if c.name == "pass" && !strings.Contains(out, "x=/bin/xo-test m=zzmod") {
			t.Errorf("env not passed: %s", out)
		}
		if c.name == "nomeasure" && !strings.Contains(out, "no \"measure: \" line") {
			t.Errorf("no note: %s", out)
		}
	}
	if _, _, _, err := runKindScript(root, "x", filepath.Join(root, "none"), "zzmod"); err == nil || !strings.Contains(err.Error(), "no run.sh") {
		t.Errorf("missing script: %v", err)
	}
}

// TestEvidenceText: 0616's header, in order, for a 0769 kind.
func TestEvidenceText(t *testing.T) {
	got := evidenceText(evHead{"mail", "abc123", "sha256:1"}, "interop", "n/a", "darwin/arm64", "go run ./scripts/stdproven interop -na \"x\" mail", "ports nothing", "body", "2026-11-24")
	want := "kind: interop\nmodule: mail\nresult: n/a\ncommit: abc123\nsource: sha256:1\ndate: 2026-11-24\nhost: darwin/arm64\ncommand: go run ./scripts/stdproven interop -na \"x\" mail\nmeasure: ports nothing\n\nbody\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
