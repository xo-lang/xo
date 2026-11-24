package xotool

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestBadBuilders: an xo built from a commit in a badbuilders.txt range
// is never the direct builder of a checkout that has the fix (task #913:
// the first bin/xo after #909's fix, built by a cached xo of the bad
// range, still faulted on every wasm build): the xo it builds builds
// again. A builder before the range, at the fix, or of a checkout without
// the fix builds once, as before.
func TestBadBuilders(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script builders")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	got := BadBuilders("# c\n\naaa bbb why it is\nccc - not fixed yet\nddd\n")
	if len(got) != 1 || got[0] != (BadRange{"aaa", "bbb", "why it is"}) {
		t.Errorf("BadBuilders = %+v, want one range aaa bbb", got)
	}
	if len(BadBuilders(badBuildersText)) > 0 {
		for _, r := range BadBuilders(badBuildersText) {
			if len(r.From) < 10 || len(r.Fixed) < 10 || !isHex(r.From) || !isHex(r.Fixed) {
				t.Errorf("badbuilders.txt: %+v: want FROM and FIXED as 10+ hex digit commits", r)
			}
		}
	}
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	commit := func(m string) string {
		git("commit", "-q", "--allow-empty", "-m", m)
		return git("rev-parse", "HEAD")
	}
	before := commit("before")
	from := commit("bad from")
	inside := commit("inside")
	fixed := commit("fix")
	commit("after")
	ranges := []BadRange{{From: from, Fixed: fixed, Why: "planted"}}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	// a fake xo as TestSecondHop's: `version --json` reports COMMIT;
	// `build ... -o OUT .../compiler/xo` logs who built and writes a fake
	// xo of HEAD's commit at OUT
	fake := func(name, c string) string {
		p := filepath.Join(dir, name)
		src := "#!/bin/sh\n" +
			"if [ \"$1\" = version ]; then echo '{\"version\":\"0.0.0\",\"commit\":\"" + c + "\",\"source_key\":\"" + strings.Repeat("a", 16) + "\"}'; exit 0; fi\n" +
			"if [ \"$1\" = build ]; then out=; prev=; for a in \"$@\"; do [ \"$prev\" = -o ] && out=$a; prev=$a; done\n" +
			"  case \"$prev\" in */compiler/xo) echo \"$0\" >> " + calls + ";; esac\n" +
			"  sed 's/\"commit\":\"[0-9a-f]*\"/\"commit\":\"" + git("rev-parse", "HEAD") + "\"/' \"$0\" > \"$out\"; chmod +x \"$out\"; exit 0; fi\n" +
			"exit 2\n"
		if err := os.WriteFile(p, []byte(src), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, c := range []struct {
		name, commit string
		bad          bool
	}{
		{"before", before, false},
		{"from", from, true},
		{"inside", inside, true},
		{"fixed", fixed, false},
		{"unknown", "", false},
	} {
		seed := fake("seed-"+c.name, c.commit)
		why := badBuilder(root, seed, ranges)
		if (why != "") != c.bad {
			t.Errorf("%s builder: badBuilder = %q, want bad %v", c.name, why, c.bad)
		}
		if !c.bad {
			continue
		}
		if !strings.Contains(why, "planted") {
			t.Errorf("%s builder: badBuilder = %q, want the range's reason", c.name, why)
		}
		// as Ensure: the first build, then the rehop
		os.Remove(calls)
		out := filepath.Join(dir, c.name, exeName("xo"))
		os.MkdirAll(filepath.Dir(out), 0o755)
		if err := BuildXo(root, seed, out); err != nil {
			t.Fatalf("%s: first build: %v", c.name, err)
		}
		var log strings.Builder
		if err := rehop(root, why, out, &log); err != nil {
			t.Fatalf("%s: rehop: %v\n%s", c.name, err, log.String())
		}
		b, _ := os.ReadFile(calls)
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) != 2 || lines[0] != seed || lines[1] == seed {
			t.Errorf("%s builder: builds of compiler/xo by %q, want the bad builder once and then the xo it built", c.name, lines)
		}
		if !isFile(out) || isFile(filepath.Join(filepath.Dir(out), exeName("xo-hop1"))) {
			t.Errorf("%s: want the second stage's xo at %s and no xo-hop1 left", c.name, out)
		}
	}
	// a checkout without the fix (a bisect inside the range) is not
	// flagged: the xo it builds has the bug either way
	git("checkout", "-q", inside)
	if why := badBuilder(root, fake("seed-bisect", from), ranges); why != "" {
		t.Errorf("a checkout before the fix: badBuilder = %q, want none", why)
	}
}
