package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestCompilerEditNoTreesRebuild guards the class behind
// gotchas/sepcomp-task-intrinsic-trees-rebuild.md (task #1172): a
// separately compiled edit build that meets a std body its record left
// pending joins every std tree and runs the whole front end again (phase
// std_trees_rebuild), silently, with the same output. It was found three
// times in a week, each by timing an edit build (71dde6c462 task
// intrinsics, 5baa21eb29 Os literals, 41af7800c0 regexp.must), so the
// guard builds the largest std user there is, compiler/xo, the way a user
// edits it: std's caches warmed, a cold build, then two one-line body
// edits of compiler/ssa/build.xo, each of which must print no
// std_trees_rebuild and build the front end once (one phase fe.build).
func TestCompilerEditNoTreesRebuild(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds compiler/xo three times")
	}
	if !sepcompDefaultHost() {
		t.Skip("builds on this host compile the whole program; no std record")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-editguard-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "compiler")
	copyTreeTimes(t, filepath.Join(root, "compiler"), src)
	// the default build path (separate compilation with std's store and
	// facts from the user cache), in a private cache; no override the
	// caller's environment may carry
	var env []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(k, "XO_SEPCOMP") || strings.HasPrefix(k, "XO_STD_") || strings.HasPrefix(k, "XO_FE_") ||
			k == "XO_STD" || k == "XO_CACHE_HOME" || k == "XO_BACKEND_CACHE" || k == "XO_BACKEND_CACHE_DIR" || k == "XO_WHOLE_BUILD" {
			continue
		}
		env = append(env, e)
	}
	cache := filepath.Join(work, "cache")
	env = append(env, "XO_STD="+filepath.Join(root, "std"), "XO_CACHE_HOME="+cache, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(cache, "backend"))
	for _, c := range []string{"--conc=0", "--conc=1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", c))
		cmd.Env = env
		if _, err := stdRun(cmd.Output); err != nil {
			t.Fatalf("xo dev stdcache %s: %v", c, err)
		}
	}
	file := filepath.Join(src, "ssa", "build.xo")
	const mark = "no `main` function in the root module"
	build := func(edit int) string {
		if edit > 0 {
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(string(b), mark+`"`) != 1 && edit == 1 {
				t.Fatalf("compiler/ssa/build.xo no longer holds one %q string to edit; pick another body edit", mark)
			}
			prev := mark
			if edit > 1 {
				prev = mark + " " + string(rune('0'+edit-1))
			}
			next := strings.Replace(string(b), prev+`"`, mark+" "+string(rune('0'+edit))+`"`, 1)
			if next == string(b) {
				t.Fatalf("edit %d did not apply", edit)
			}
			if err := os.WriteFile(file, []byte(next), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		b := testtmp.Guard(exec.Command(xo, "build", "--phase-times", "-o", filepath.Join(work, "xo-built"), "./xo"))
		b.Dir = src
		b.Env = env
		msgs, err := b.CombinedOutput()
		if err != nil {
			t.Fatalf("build %d: %v\n%s", edit, err, tail(string(msgs), 30))
		}
		return string(msgs)
	}
	build(0)
	for edit := 1; edit <= 2; edit++ {
		msgs := build(edit)
		var first []string
		feBuilds := 0
		for _, l := range strings.Split(msgs, "\n") {
			if strings.Contains(l, "std_trees_rebuild") {
				first = append(first, l)
			}
			if strings.HasPrefix(l, "phase fe.build ") {
				feBuilds++
			}
		}
		if len(first) > 0 || feBuilds != 1 {
			t.Fatalf("edit build %d ran the front end %d times (want 1; a second is std_trees_rebuild or a dropped fe replay, gotchas/sepcomp-task-intrinsic-trees-rebuild.md):\n%s",
				edit, feBuilds, strings.Join(first, "\n"))
		}
	}
}

// tail is the last n lines of s.
func tail(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}
