package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// seedPinDefault matches a workflow input's seed default (`default: vX.Y.Z`
// under a `seed:` input).
var seedPinRelease = regexp.MustCompile(`^## (v\d+\.\d+\.\d+) \(`)

var seedPinDefault = regexp.MustCompile(`(?m)^\s+seed:\n(?:\s+description:.*\n)?\s+default:\s*(v\d+\.\d+\.\d+)\s*$`)

// TestPublicCISeedIsLatestRelease keeps the public CI's seed on the newest
// public release (task #1803, 2026-12-08): gate.yml's xo-setup pinned
// v0.58.0 after v0.60.0 shipped, and that seed could not check main's
// compiler (XO1201 on Proc.ignore, which needs the 0.59 prelude), so every
// push was red for two days. A public release adds its `## vX.Y.Z (DATE)`
// heading to CHANGELOG.md (0.59.x, with no public archives, has none); the
// commit that adds it fails here until xo-setup's and full.yml's seed
// defaults name that release too.
func TestPublicCISeedIsLatestRelease(t *testing.T) {
	root := filepath.Join("..", "..")
	b, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	latest := ""
	for _, line := range strings.Split(string(b), "\n") {
		if m := seedPinRelease.FindStringSubmatch(line); m != nil {
			latest = m[1]
			break
		}
	}
	if latest == "" {
		t.Fatal("CHANGELOG.md has no `## vX.Y.Z` heading")
	}
	for _, f := range []string{".github/actions/xo-setup/action.yml", ".github/workflows/full.yml"} {
		y, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		m := seedPinDefault.FindSubmatch(y)
		if m == nil {
			t.Errorf("%s: no `seed:` input with a `default: vX.Y.Z`", f)
			continue
		}
		if got := string(m[1]); got != latest {
			t.Errorf("%s: the seed default is %s, but CHANGELOG.md's newest release is %s: bump the default to %s (the public CI builds main with the latest public release, decision 0216)", f, got, latest, latest)
		}
	}
}
