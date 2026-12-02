package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestStdVariantKeyTouched: std's separately compiled variant keys on
// its files' contents, so touching every file with its bytes unchanged
// (a fresh checkout, a copy, an editor's save) finds the variant xo dev
// stdcache built before instead of building it again. The key held each
// file's modification time until 2026-11-07, when a tier's
// TestSepcompDefault missed the variant built seconds before.
func TestStdVariantKeyTouched(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variant")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdkey-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	copyTreeTimes(t, filepath.Join(root, "std"), std)
	stdcache := func() (string, string) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
		cmd.Env = append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"))
		var errb strings.Builder
		cmd.Stderr = &errb
		out, err := stdRun(cmd.Output)
		if err != nil {
			t.Fatalf("xo dev stdcache: %v\n%s", err, errb.String())
		}
		return strings.TrimSpace(string(out)), errb.String()
	}
	first, _ := stdcache()
	now := time.Now()
	err = filepath.WalkDir(std, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return os.Chtimes(p, now, now)
	})
	if err != nil {
		t.Fatal(err)
	}
	again, msgs := stdcache()
	if again != first {
		t.Fatalf("after a touch of std's files the variant is another:\nbefore %s\nafter  %s\n%s", first, again, msgs)
	}
	if strings.Contains(msgs, " built in ") {
		t.Fatalf("after a touch of std's files the variant was built again:\n%s", msgs)
	}
}

// TestStdVariantKeepsCache: a std variant's two builds (xo dev stdobj,
// the objects and the facts) keep their backend caches under the cache's
// stdbuild directory, so a std edit's miss reuses every function the edit
// left alone (task #299: each miss compiled all of std cold, 9.0 s on the
// Mac against about 5.6 s with the caches kept), and a variant built
// from the kept caches has the bytes of one built cold.
func TestStdVariantKeepsCache(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variant")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdkeep-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	copyTreeTimes(t, filepath.Join(root, "std"), std)
	cache := filepath.Join(work, "cache")
	stdcache := func() []string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
		cmd.Env = append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
		var errb strings.Builder
		cmd.Stderr = &errb
		out, err := stdRun(cmd.Output)
		if err != nil {
			t.Fatalf("xo dev stdcache: %v\n%s", err, errb.String())
		}
		paths := strings.Fields(string(out))
		if len(paths) != 2 {
			t.Fatalf("xo dev stdcache printed %q, want the store and the facts", out)
		}
		return paths
	}
	read := func(p string) []byte {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	cold := stdcache()
	coldStore, coldFacts := read(cold[0]), read(cold[1])
	kept := func() int {
		n := 0
		filepath.WalkDir(filepath.Join(cache, "stdbuild"), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				n++
			}
			return nil
		})
		return n
	}
	if kept() == 0 {
		t.Fatalf("no backend cache kept under %s after a variant's build", filepath.Join(cache, "stdbuild"))
	}
	// a one-message edit misses the variant and builds from the kept
	// caches
	f := filepath.Join(std, "base64.xo")
	src := read(f)
	const from, to = `fault("base64: invalid padding")`, `fault("base64: invalid padding (edited)")`
	if !strings.Contains(string(src), from) {
		t.Fatalf("%s has no %s", f, from)
	}
	if err := os.WriteFile(f, []byte(strings.Replace(string(src), from, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if edit := stdcache(); edit[0] == cold[0] {
		t.Fatalf("an edit of std kept the variant %s", edit[0])
	}
	// back to the cold build's std, its variant removed: built again from
	// the kept caches, with the cold build's bytes
	if err := os.WriteFile(f, src, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range cold {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	os.RemoveAll(cold[0] + ".parts")
	os.RemoveAll(cold[0] + ".pdb")
	warm := stdcache()
	if warm[0] != cold[0] || warm[1] != cold[1] {
		t.Fatalf("std as it was has another variant: %v against %v", warm, cold)
	}
	if string(read(warm[0])) != string(coldStore) {
		t.Fatalf("the store built from the kept caches differs from the cold build's")
	}
	if string(read(warm[1])) != string(coldFacts) {
		t.Fatalf("the facts built from the kept caches differ from the cold build's")
	}
}
