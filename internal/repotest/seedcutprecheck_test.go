package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSeedCutPrechecks: scripts/seed-cut.sh refuses, before step 1, a cut
// outside heavy.sh (naming the bulk command to run) and a tag message that
// publish.sh prepare would refuse after the tag, a commit hash of this
// repository (the 0.61.0 message named 11 and was tagged again), or one
// that calls a std module Proven (decision 0801; task #2170).
func TestSeedCutPrechecks(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("needs bash")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	head, err := exec.Command("git", "-C", abs, "rev-parse", "--short=10", "HEAD").Output()
	if err != nil {
		t.Skipf("no git history: %v", err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	notes := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := notes("good.txt", "Xo v9.9.0\n\nFixed: a Decompressor's peak memory.\n")
	cases := []struct {
		name, notes, slot, want string
		ok                      bool
	}{
		{"outside heavy.sh", good, "", "HEAVY_CLASS=bulk HEAVY_DARWIN=1", false},
		{"a commit hash", notes("hash.txt", "Xo v9.9.0\n\nFixed in "+strings.TrimSpace(string(head))+".\n"), "t", "names commits of this repository: " + strings.TrimSpace(string(head)), false},
		{"Proven", notes("proven.txt", "Xo v9.9.0\n\nstd/sql is Proven now.\n"), "t", "says Proven (line 3)", false},
		{"good notes", good, "t", "seed-cut: prechecks ok", true},
	}
	for _, c := range cases {
		cmd := exec.Command("bash", filepath.Join(abs, "scripts", "seed-cut.sh"), "9.9.0", c.notes, filepath.Join(dir, "work"))
		cmd.Dir = abs
		// the checks run after the site check and before the Mac, Docker
		// and step 1: a seed-cut.sh without them stops at the stand-in
		// docker, which runs no amd64 container (or on linux at the Mac
		// check), so the test never starts a cut (seed_cut_lock_test.sh's
		// stand-in, task #1488)
		env := []string{"XO_PUSH_LOCK=" + filepath.Join(dir, "lock"), "XO_SEED_PRECHECK_ONLY=1", "XO_SEED_SITE_REPO=" + abs, "PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")}
		if c.slot != "" {
			env = append(env, "XO_HEAVY_SLOT="+c.slot)
		}
		for _, e := range os.Environ() {
			k, _, _ := strings.Cut(e, "=")
			switch k {
			case "XO_HEAVY_SLOT", "XO_SEED_DRY_RUN", "XO_SEED_DRY_LOCAL", "XO_SEED_TAG", "XO_SEED_PATCH_FROM", "XO_HEAVY", "XO_SEED_SITE_REPO", "XO_SITE_REPO", "XO_RACE_REMOTE_LINUX_AMD64", "PATH":
				continue
			}
			env = append(env, e)
		}
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if (err == nil) != c.ok || !strings.Contains(string(out), c.want) {
			t.Errorf("%s: err %v, output:\n%s\nwant %q", c.name, err, out, c.want)
		}
	}
}
