package xotool

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/xo-lang/xo/internal/testtmp"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testSeed is a seed name as the bucket has them (seeds/latest.txt of
// 2026-10-13): a version and a commit.
const testSeed = "0.9.0-9b6cd014"

// seedDir writes a seed location (seeds/latest.txt and the host's
// tarball of seed name v holding files) into a new directory, laid out
// as the bucket, and points XO_SEED_URL at it and the cache at a new
// directory.
func seedDir(t *testing.T, v string, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XO_SEED_URL", "file://"+dir)
	t.Setenv("XO_CHECKOUT_CACHE", t.TempDir())
	addSeed(t, dir, v, files)
	if err := os.WriteFile(filepath.Join(dir, "seeds", "latest.txt"), []byte(v+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// addSeed writes seed v (its tarball of files and .sha256) under the
// local seed location dir, leaving latest.txt as it is.
func addSeed(t *testing.T, dir, v string, files map[string]string) {
	t.Helper()
	vd := filepath.Join(dir, "seeds", v)
	if err := os.MkdirAll(vd, 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range files {
		mode := int64(0o644)
		if strings.Contains(name, "bin/") {
			mode = 0o755
		}
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	tw.Close()
	zw.Close()
	plat := HostPlatform()
	if err := os.WriteFile(filepath.Join(vd, plat+".tar.gz"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(buf.Bytes())
	if err := os.WriteFile(filepath.Join(vd, plat+".tar.gz.sha256"), []byte(hex.EncodeToString(sum[:])+"  "+plat+".tar.gz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func seedFiles() map[string]string {
	return map[string]string{
		"xo/bin/" + seedExe(): "#!/bin/sh\necho xo 0.9.0\n",
		"xo/std/prelude.xo":   "// prelude\n",
	}
}

// seedBin is where FetchSeed unpacks seed v's xo.
func seedBin(v string) string {
	base, _ := cacheBase()
	return filepath.Join(base, "seeds", v, HostPlatform(), "tree", "xo", "bin", seedExe())
}

// TestFetchSeedLocal: the newest seed of a local location is checked,
// unpacked into the cache keyed by its name, and reused from there.
func TestFetchSeedLocal(t *testing.T) {
	dir := seedDir(t, testSeed, seedFiles())
	var log bytes.Buffer
	bin, err := FetchSeed(&log)
	if err != nil {
		t.Fatalf("FetchSeed: %v\n%s", err, log.String())
	}
	if want := seedBin(testSeed); bin != want {
		t.Errorf("bin %s, want %s", bin, want)
	}
	if b, _ := os.ReadFile(bin); !strings.Contains(string(b), "xo 0.9.0") {
		t.Errorf("xo/bin/xo is %q", b)
	}
	if fi, err := os.Stat(bin); err != nil || runtime.GOOS != "windows" && fi.Mode()&0o111 == 0 {
		t.Errorf("xo/bin/xo not executable: %v %v", fi.Mode(), err)
	}
	if !isFile(filepath.Join(filepath.Dir(filepath.Dir(bin)), "std", "prelude.xo")) {
		t.Error("xo/std/prelude.xo not unpacked beside bin")
	}
	// the cache serves it once the tarball is gone, and the newest
	// unpacked seed serves when latest.txt cannot be read
	if err := os.RemoveAll(filepath.Join(dir, "seeds", testSeed)); err != nil {
		t.Fatal(err)
	}
	if b2, err := FetchSeed(io.Discard); err != nil || b2 != bin {
		t.Errorf("cached FetchSeed = %s, %v", b2, err)
	}
	os.Remove(filepath.Join(dir, "seeds", "latest.txt"))
	if b3, err := FetchSeed(io.Discard); err != nil || b3 != bin {
		t.Errorf("FetchSeed without latest.txt = %s, %v", b3, err)
	}
}

// TestFetchSeedRejects: a wrong sha256, a missing platform, a name
// outside the tree, and a bad latest.txt fail, and nothing is left
// unpacked.
func TestFetchSeedRejects(t *testing.T) {
	t.Run("sha256", func(t *testing.T) {
		dir := seedDir(t, testSeed, seedFiles())
		p := filepath.Join(dir, "seeds", testSeed, HostPlatform()+".tar.gz.sha256")
		os.WriteFile(p, []byte(strings.Repeat("0", 64)+"  x.tar.gz\n"), 0o644)
		if _, err := FetchSeed(io.Discard); err == nil || !strings.Contains(err.Error(), "sha256") {
			t.Errorf("err = %v, want a sha256 mismatch", err)
		}
		if isFile(seedBin(testSeed)) {
			t.Error("a seed with a wrong sha256 was unpacked")
		}
	})
	t.Run("platform", func(t *testing.T) {
		dir := seedDir(t, testSeed, seedFiles())
		os.Remove(filepath.Join(dir, "seeds", testSeed, HostPlatform()+".tar.gz.sha256"))
		if _, err := FetchSeed(io.Discard); err == nil || !strings.Contains(err.Error(), "no seed "+testSeed+" for "+HostPlatform()) {
			t.Errorf("err = %v, want no seed for the host", err)
		}
	})
	t.Run("outside", func(t *testing.T) {
		f := seedFiles()
		f["../evil"] = "x"
		seedDir(t, testSeed, f)
		if _, err := FetchSeed(io.Discard); err == nil || !strings.Contains(err.Error(), "outside the tree") {
			t.Errorf("err = %v, want a name outside the tree", err)
		}
	})
	t.Run("latest", func(t *testing.T) {
		dir := seedDir(t, testSeed, seedFiles())
		os.WriteFile(filepath.Join(dir, "seeds", "latest.txt"), []byte("../x\n"), 0o644)
		if _, err := FetchSeed(io.Discard); err == nil || !strings.Contains(err.Error(), "not a seed name") {
			t.Errorf("err = %v, want not a seed name", err)
		}
	})
}

// TestSeedOrder: the prebuilt seed comes after the local candidates;
// the go-compiler-final root only with XO_SEED_FALLBACK=chain (last) or
// from-source (alone); XO_SEED_URL=off drops the prebuilt seed.
func TestSeedOrder(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XO_CHECKOUT_CACHE", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	seed := filepath.Join(t.TempDir(), "xo")
	os.WriteFile(seed, []byte("x"), 0o755)
	t.Setenv("XO_SEED", seed)
	t.Setenv("XO_SEED_URL", "")
	t.Setenv("XO_SEED_BUCKET", "")
	t.Setenv("XO_SEED_FALLBACK", "")
	home := t.TempDir() // the user config dir, without this machine's seed-bucket file
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("AppData", home)
	if ss, _ := Seeds(root); len(ss) != 1 || SeedURL() != "off" {
		t.Errorf("no XO_SEED_URL, XO_SEED_BUCKET or seed-bucket file: SeedURL %s, seeds %+v", SeedURL(), ss)
	}
	f := SeedBucketFile()
	os.MkdirAll(filepath.Dir(f), 0o755)
	os.WriteFile(f, []byte(" filebucket/pre/ \nignored\n"), 0o644)
	if u := SeedURL(); u != "s3://filebucket/pre" {
		t.Errorf("seed-bucket file: SeedURL %s", u)
	}
	t.Setenv("XO_SEED_BUCKET", "b")
	if u := SeedURL(); u != "s3://b" {
		t.Errorf("XO_SEED_BUCKET over the seed-bucket file: SeedURL %s", u)
	}
	ss, _ := Seeds(root)
	if len(ss) != 2 || ss[0].Path != seed || !strings.Contains(ss[1].Why, "s3://b") {
		t.Fatalf("seeds %+v", ss)
	}
	t.Setenv("XO_SEED_FALLBACK", "chain")
	if ss, _ := Seeds(root); len(ss) != 3 || !strings.Contains(ss[2].Why, SeedTag) {
		t.Errorf("XO_SEED_FALLBACK=chain: seeds %+v", ss)
	}
	t.Setenv("XO_SEED_FALLBACK", "from-source")
	if ss, _ := Seeds(root); len(ss) != 1 || !strings.Contains(ss[0].Why, SeedTag) {
		t.Errorf("XO_SEED_FALLBACK=from-source: seeds %+v", ss)
	}
	t.Setenv("XO_SEED_FALLBACK", "yes")
	if _, err := Seeds(root); err == nil {
		t.Error("XO_SEED_FALLBACK=yes: no error")
	}
	t.Setenv("XO_SEED_FALLBACK", "")
	t.Setenv("XO_SEED_URL", "off")
	if ss, _ := Seeds(root); len(ss) != 1 {
		t.Errorf("XO_SEED_URL=off: seeds %+v", ss)
	}
	t.Setenv("XO_SEED_URL", "")
	t.Setenv("XO_SEED_BUCKET", "b/p")
	if u := SeedURL(); u != "s3://b/p" {
		t.Errorf("SeedURL %s", u)
	}
}

// TestFetchFailNoChain: with no local xo and a seed location without
// the host's seed, the build fails with an error naming the location and
// the opt in, and never starts the go-compiler-final root or the chain
// (owner, 2026-10-13).
func TestFetchFailNoChain(t *testing.T) {
	root := t.TempDir()
	loc := t.TempDir()
	os.MkdirAll(filepath.Join(loc, "seeds"), 0o755)
	os.WriteFile(filepath.Join(loc, "seeds", "latest.txt"), []byte(testSeed+"\n"), 0o644)
	t.Setenv("XO_SEED_URL", loc)
	t.Setenv("XO_CHECKOUT_CACHE", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	t.Setenv("XO_SEED", "")
	t.Setenv("XO_SEED_FALLBACK", "")
	var log bytes.Buffer
	err := buildLocked(root, filepath.Join(t.TempDir(), "xo"), &log)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"opt in", loc + "/seeds/", "XO_SEED_FALLBACK=chain", "no seed " + testSeed + " for " + HostPlatform()} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
	if strings.Contains(log.String(), "seed-chain") || strings.Contains(log.String(), "building the "+SeedTag) {
		t.Errorf("the chain started:\n%s", log.String())
	}
	base, _ := cacheBase()
	if _, err := os.Stat(filepath.Join(base, "seed")); err == nil {
		t.Error("the root seed directory was created")
	}
}

func TestVersionLess(t *testing.T) {
	for _, c := range []struct {
		a, b string
		less bool
	}{
		{"0.9.0", "0.10.0", true}, {"0.10.0", "0.9.0", false}, {"0.10.0", "0.10.1", true},
		{"1.0.0", "0.99.0", false}, {"0.10.0", "0.10.0", false},
		{"0.9.0-9b6cd014", "0.10.0-0123abcd", true}, {"0.10.0-0123abcd", "0.9.0-9b6cd014", false},
	} {
		if got := versionLess(c.a, c.b); got != c.less {
			t.Errorf("versionLess(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

// TestSeedPackHello: scripts/seed-pack.sh packs a built xo, FetchSeed
// unpacks it, and the unpacked xo/bin/xo, with no XO_STD and a working
// directory with no std, finds its own xo/std and runs hello with the
// host's native backend. It needs a built xo: $XO_CLI, else the
// checkout's bin/xo (`go run ./scripts/xobuild`); skipped without one.
func TestSeedPackHello(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("seed-pack.sh is a bash script; Windows seeds are not packed yet")
	}
	root := repoRoot(t)
	xo := filepath.Join(root, "bin", "xo")
	if f := strings.Fields(os.Getenv("XO_CLI")); len(f) > 0 {
		xo = f[0]
	}
	if !isFile(xo) {
		t.Skipf("no built xo (%s): go run ./scripts/xobuild, or set XO_CLI", xo)
	}
	if os.Getenv("XO_CLI") == "" {
		// the checkout's bin/xo runs the checkout's std: one built from
		// other sources may not compile it (a module it does not know,
		// a literal it does not support), which is not the pack's fault
		key, err := Key(root)
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(root, "bin", "xo.key")); strings.TrimSpace(string(b)) != key {
			t.Skipf("bin/xo was built from other sources than the checkout's (bin/xo.key is not %s): go run ./scripts/xobuild", key)
		}
	}
	loc := t.TempDir()
	out := filepath.Join(loc, "seeds", "pack")
	cmd := exec.Command("bash", filepath.Join(root, "scripts", "seed-pack.sh"), xo, out)
	// the level does not matter here; nor does how xo was built: a
	// checkout's bin/xo is separately compiled once the cache holds std's
	// object (decision 0388), which seed-pack.sh refuses for a real seed
	// (bf72a99ab; seed-cut.sh builds whole program ones), so the test
	// skips that check (2026-11-12: hourly -short failed on main with
	// "defines 1465 local symbols twice")
	cmd.Env = append(os.Environ(), "XO_SEED_ALLOW_DIRTY=1", "XO_SEED_GZIP_LEVEL=1", "XO_SEED_ALLOW_SEPCOMP=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	o, err := cmd.Output()
	if err != nil {
		t.Fatalf("seed-pack.sh: %v\n%s%s", err, o, stderr.String())
	}
	name := strings.TrimSpace(string(o))
	man, err := os.ReadFile(filepath.Join(out, "manifest.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"version ", "commit ", "commit_full ", "date ", "layout ", HostPlatform() + " "} {
		if !strings.Contains(string(man), "\n"+want) && !strings.HasPrefix(string(man), want) {
			t.Errorf("manifest.txt has no %q line:\n%s", want, man)
		}
	}
	if !seedNameRE.MatchString(name) {
		t.Fatalf("seed-pack.sh printed %q, want a seed name", name)
	}
	if err := os.Rename(out, filepath.Join(loc, "seeds", name)); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(loc, "seeds", "latest.txt"), []byte(name+"\n"), 0o644)
	t.Setenv("XO_SEED_URL", loc)
	t.Setenv("XO_CHECKOUT_CACHE", t.TempDir())
	t0 := time.Now()
	bin, err := FetchSeed(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("fetch: %s", time.Since(t0))
	work := t.TempDir()
	os.MkdirAll(filepath.Join(work, "hello"), 0o755)
	os.WriteFile(filepath.Join(work, "hello", "main.xo"), []byte("fn main(os: Os) uses (stdio) {\n  os.stdio.println(\"hello from the seed\")\n}\n"), 0o644)
	backend, env := hostBackend()
	run := testtmp.Guard(exec.Command(bin, "run", "--backend="+backend, "./hello"))
	run.Dir = work
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "XO_STD=") && !strings.HasPrefix(e, "XO_RTPACK=") && !strings.HasPrefix(e, "PWD=") {
			run.Env = append(run.Env, e)
		}
	}
	run.Env = append(append(run.Env, "PWD="+work), env...)
	o, err = run.CombinedOutput()
	if err != nil || !strings.Contains(string(o), "hello from the seed") {
		t.Fatalf("unpacked seed running hello: %v\n%s", err, o)
	}
}

// TestAncestorBuild: the newest earlier build is used as a seed only
// when its recorded commit is an ancestor of the checkout's HEAD; a
// newer build of another branch (its xo can need runtime exports this
// checkout's std lacks, run 38632539643) and a build with no record are
// skipped.
func TestAncestorBuild(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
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
	git("commit", "-q", "--allow-empty", "-m", "a")
	a := git("rev-parse", "HEAD")
	git("checkout", "-q", "-b", "other")
	git("commit", "-q", "--allow-empty", "-m", "b")
	b := git("rev-parse", "HEAD")
	git("checkout", "-q", "main")
	git("commit", "-q", "--allow-empty", "-m", "c")
	cache := t.TempDir()
	build := func(name, commit string) string {
		d := filepath.Join(cache, name)
		os.MkdirAll(d, 0o755)
		p := filepath.Join(d, exeName("xo"))
		os.WriteFile(p, []byte("x"), 0o755)
		if commit != "" {
			os.WriteFile(filepath.Join(d, "commit"), []byte(commit+"\n"), 0o644)
			os.WriteFile(filepath.Join(d, "clean"), nil, 0o644)
		}
		return p
	}
	norecord := build("k0", "")
	// a build recorded before the clean file (or by an older xotool): its
	// commit is an ancestor, but it may have come from a dirty tree
	unmarked := build("k3", a)
	os.Remove(filepath.Join(cache, "k3", "clean"))
	if got := ancestorBuild(root, []string{unmarked}); got != "" {
		t.Errorf("a build with no clean file: ancestorBuild = %q", got)
	}
	other := build("k1", b)
	mine := build("k2", a)
	if got := ancestorBuild(root, []string{norecord, other, mine}); got != mine {
		t.Errorf("ancestorBuild = %q, want the main ancestor %q", got, mine)
	}
	// the nearest ancestor, not the most recently written: a newer build of
	// an older commit (a worktree detached at a, 2026-10-22) loses to a
	// build of c
	git("commit", "-q", "--allow-empty", "-m", "d")
	c := git("rev-parse", "HEAD~1")
	near := build("k4", c)
	if got := ancestorBuild(root, []string{mine, near}); got != near {
		t.Errorf("ancestorBuild = %q, want the nearest ancestor %q", got, near)
	}
	if got := ancestorBuild(root, []string{norecord, other}); got != "" {
		t.Errorf("no ancestor: ancestorBuild = %q", got)
	}
	if got := ancestorBuild(t.TempDir(), []string{mine}); got != "" {
		t.Errorf("outside git: ancestorBuild = %q", got)
	}
	// task #2133: a SIGKILL reads as memory, not as a broken seed
	if s := summary(errors.New("signal: killed")); !strings.HasPrefix(s, "signal: killed (likely memory") {
		t.Errorf("summary of a SIGKILL: %q", s)
	}
	if s := summary(errors.New("exit status 1\nld: one\nld: two")); s != "exit status 1\n\tld: one\n\tld: two" {
		t.Errorf("summary %q", s)
	}
	long := "exit status 70"
	for i := 0; i < 12; i++ {
		long += fmt.Sprintf("\nline %d", i)
	}
	if s := summary(errors.New(long)); !strings.HasPrefix(s, "exit status 70; 4 earlier lines not shown\n\tline 4\n") || !strings.HasSuffix(s, "\tline 11") {
		t.Errorf("summary of 13 lines %q", s)
	}
}

// TestRecordCommitDirty: a build from a tree with uncommitted changes
// under compiler/ or std/ records no commit, so ancestorBuild never offers
// it to another checkout (2026-10-16: a dirty build recorded under its
// HEAD was picked for another checkout, whose xo then called a runtime
// export its std lacked); a clean tree's build is recorded and found.
func TestRecordCommitDirty(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	os.MkdirAll(filepath.Join(root, "std"), 0o755)
	os.MkdirAll(filepath.Join(root, "compiler"), 0o755)
	os.WriteFile(filepath.Join(root, "std", "a.xo"), []byte("a"), 0o644)
	git("add", "-A")
	git("commit", "-q", "-m", "a")
	cache := t.TempDir()
	dir := func(name string) (string, string) {
		d := filepath.Join(cache, name)
		os.MkdirAll(d, 0o755)
		p := filepath.Join(d, exeName("xo"))
		os.WriteFile(p, []byte("x"), 0o755)
		return d, p
	}
	// clean: recorded, and offered
	cd, cp := dir("clean")
	recordCommit(root, cd)
	if got := ancestorBuild(root, []string{cp}); got != cp {
		t.Fatalf("a clean build: ancestorBuild = %q, want %q", got, cp)
	}
	// a modified std file, then an untracked compiler file: not recorded
	for _, change := range []func(){
		func() { os.WriteFile(filepath.Join(root, "std", "a.xo"), []byte("changed"), 0o644) },
		func() { os.WriteFile(filepath.Join(root, "compiler", "new.xo"), []byte("new"), 0o644) },
	} {
		change()
		dd, dp := dir("dirty")
		recordCommit(root, dd)
		if _, err := os.Stat(filepath.Join(dd, "commit")); err == nil {
			t.Fatal("a dirty build recorded a commit")
		}
		if got := ancestorBuild(root, []string{dp}); got != "" {
			t.Fatalf("a dirty build: ancestorBuild = %q", got)
		}
	}
	// a change outside compiler/ and std/ does not count
	git("checkout", "-q", "--", "std")
	os.Remove(filepath.Join(root, "compiler", "new.xo"))
	os.WriteFile(filepath.Join(root, "README.md"), []byte("x"), 0o644)
	od, op := dir("other")
	recordCommit(root, od)
	if got := ancestorBuild(root, []string{op}); got != op {
		t.Fatalf("a change outside compiler/ and std/: ancestorBuild = %q, want %q", got, op)
	}
}

// TestFetchSeedForAncestor: building a commit older than the newest
// seed's (a bisect step) uses the newest seed cut from an ancestor of
// HEAD, and skips a bin/xo built from a commit that is not an ancestor
// (2026-10-22: seed 0.24.0 and a newer bin/xo built an xo of d33656fda
// that called _xo_x_preempt, which its std did not have yet).
// TestReleaseFilesCoverBumps: every file seed-cut.sh's and
// seed-patch-bump.sh's version commit may change (the list each checks
// its `git diff --name-only` against) is in releaseFiles, so the seed it
// cuts off main counts as placed (task #2158)
func TestReleaseFilesCoverBumps(t *testing.T) {
	for _, sc := range []string{"scripts/seed-cut.sh", "scripts/seed-patch-bump.sh"} {
		b, err := os.ReadFile(filepath.Join("..", "..", sc))
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, l := range strings.Split(string(b), "\n") {
			if !strings.Contains(l, "git diff --name-only") || !strings.Contains(l, "\" = \"") {
				continue
			}
			const eq = "\" = \""
			list := l[strings.Index(l, eq)+len(eq):]
			list = list[:strings.Index(list, "\"")]
			for _, f := range strings.Fields(list) {
				n++
				if !releaseFiles[f] {
					t.Errorf("%s's version commit changes %s, which releaseFiles lacks: its seed off main would not count as placed", sc, f)
				}
			}
		}
		if n == 0 {
			t.Errorf("%s (%d bytes): no `[ \"$(git diff --name-only ...)\" = \"FILES \" ]` check found", sc, len(b))
		}
	}
}

func TestFetchSeedForAncestor(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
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
	git("commit", "-q", "--allow-empty", "-m", "a")
	a := git("rev-parse", "HEAD")
	git("commit", "-q", "--allow-empty", "-m", "old")
	old := git("rev-parse", "HEAD")
	git("commit", "-q", "--allow-empty", "-m", "b")
	b := git("rev-parse", "HEAD")
	va, vb := "0.9.0-"+a[:8], "0.10.0-"+b[:8]
	dir := seedDir(t, vb, seedFiles())
	addSeed(t, dir, va, seedFiles())
	var log bytes.Buffer
	if got, err := FetchSeedFor(root, &log); err != nil || got != seedBin(vb) {
		t.Fatalf("at the newest seed's commit: FetchSeedFor = %q, %v; want %q\n%s", got, err, seedBin(vb), log.String())
	}
	git("checkout", "-q", "--detach", old)
	if got, err := FetchSeedFor(root, &log); err != nil || got != seedBin(va) {
		t.Fatalf("before the newest seed's commit: FetchSeedFor = %q, %v; want %q\n%s", got, err, seedBin(va), log.String())
	}
	if !strings.Contains(log.String(), "using seed "+va) {
		t.Errorf("no note of the older seed:\n%s", log.String())
	}
	// a release commit off main (only release files changed, on an
	// ancestor) is placed; a code commit there is not
	git("checkout", "-q", "--detach", b)
	os.MkdirAll(filepath.Join(root, "std"), 0o755)
	os.WriteFile(filepath.Join(root, "std", "VERSION"), []byte("0.11.0\n"), 0o644)
	git("add", "std/VERSION")
	git("commit", "-q", "-m", "Version 0.11.0")
	rel := git("rev-parse", "HEAD")
	os.WriteFile(filepath.Join(root, "code.xo"), []byte("x\n"), 0o644)
	git("add", "code.xo")
	git("commit", "-q", "-m", "code")
	code := git("rev-parse", "HEAD")
	git("checkout", "-q", "main")
	git("commit", "-q", "--allow-empty", "-m", "c")
	vr, vc := "0.11.0-"+rel[:8], "0.12.0-"+code[:8]
	addSeed(t, dir, vr, seedFiles())
	latest := func(v string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "seeds", "latest.txt"), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	latest(vr)
	if !seedPlaced(root, rel) || seedPlaced(root, code) {
		t.Errorf("seedPlaced: release commit %v, code commit %v; want true, false", seedPlaced(root, rel), seedPlaced(root, code))
	}
	// a patch release commit as seed-patch-bump.sh makes it (0.60.1,
	// 0.60.2): the CI seed pins and the Windows import list change too
	// (task #2158: placed, or main falls back to an older seed)
	git("checkout", "-q", "--detach", b)
	for _, f := range []string{".github/actions/xo-setup/action.yml", ".github/workflows/full.yml", "scripts/win-imports-seed.txt", "std/VERSION"} {
		os.MkdirAll(filepath.Join(root, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(root, f), []byte("0.11.1\n"), 0o644)
		git("add", f)
	}
	git("commit", "-q", "-m", "Version 0.11.1")
	patch := git("rev-parse", "HEAD")
	git("checkout", "-q", "main")
	if !seedPlaced(root, patch) {
		t.Errorf("seedPlaced: a patch release commit with the CI seed pins and win-imports-seed.txt = false, want true")
	}
	// a release file in compiler/ placed only when the version constant is
	// all that changed
	cli := filepath.Join(root, "compiler", "cli", "core", "cli.xo")
	os.MkdirAll(filepath.Dir(cli), 0o755)
	git("checkout", "-q", "--detach", b)
	os.WriteFile(cli, []byte("pub const VERSION = \"0.10.0\"\nfn f() {}\n"), 0o644)
	git("add", "compiler")
	git("commit", "-q", "-m", "cli")
	base := git("rev-parse", "HEAD")
	for _, c := range []struct {
		text string
		want bool
	}{{"pub const VERSION = \"0.11.0\"\nfn f() {}\n", true}, {"pub const VERSION = \"0.11.0\"\nfn f() { g() }\n", false}} {
		git("checkout", "-q", "--detach", base)
		os.WriteFile(cli, []byte(c.text), 0o644)
		git("commit", "-q", "-am", "bump")
		r := git("rev-parse", "HEAD")
		git("checkout", "-q", "--detach", base)
		if got := seedPlaced(root, r); got != c.want {
			t.Errorf("seedPlaced of a cli.xo change %q = %v, want %v", c.text, got, c.want)
		}
	}
	// a release commit on a testdata or docs fix made off main (0.44.0 on
	// 43f0e8e70, 2026-11-09) is placed, counting from the fix's parent; on
	// a code fix it is not
	for _, c := range []struct {
		file string
		want bool
	}{{"cmd/xo/testdata/clihelp/build.txt", true}, {"x_test.go", true}, {"knowledgebase/a.md", true}, {"compiler/xo/main.xo", false}} {
		git("checkout", "-q", "--detach", b)
		os.MkdirAll(filepath.Join(root, filepath.Dir(c.file)), 0o755)
		os.WriteFile(filepath.Join(root, c.file), []byte("fix\n"), 0o644)
		git("add", c.file)
		git("commit", "-q", "-m", "fix")
		os.MkdirAll(filepath.Join(root, "std"), 0o755)
		os.WriteFile(filepath.Join(root, "std", "VERSION"), []byte("0.13.0\n"), 0o644)
		git("add", "std/VERSION")
		git("commit", "-q", "-m", "Version 0.13.0")
		r := git("rev-parse", "HEAD")
		git("checkout", "-q", "main")
		got, base := seedPlaced(root, r), seedBase(root, r)
		if got != c.want || c.want && base != r+"^^" {
			t.Errorf("release commit on a fix to %s: seedPlaced = %v, seedBase = %q; want %v, %q", c.file, got, base, c.want, r+"^^")
		}
	}
	git("checkout", "-q", "main")
	if got, err := FetchSeedFor(root, &log); err != nil || got != seedBin(vr) {
		t.Errorf("release seed off main: FetchSeedFor = %q, %v; want %q\n%s", got, err, seedBin(vr), log.String())
	}
	addSeed(t, dir, vc, seedFiles())
	latest(vc)
	if got, err := FetchSeedFor(root, &log); err != nil || got != seedBin(vr) {
		t.Errorf("code seed off main: FetchSeedFor = %q, %v; want %q\n%s", got, err, seedBin(vr), log.String())
	}
	git("checkout", "-q", "--detach", old)

	// a seed whose commit the repository lacks (a shallow clone) is used
	t.Setenv("XO_SEED_URL", "file://"+seedDir(t, "0.11.0-0123abcd", seedFiles()))
	if got, err := FetchSeedFor(root, &log); err != nil || got != seedBin("0.11.0-0123abcd") {
		t.Errorf("unknown seed commit: FetchSeedFor = %q, %v", got, err)
	}

	// bin/xo of a newer commit is no seed; of an ancestor (or with no
	// record) it is
	t.Setenv("XO_SEED", "")
	t.Setenv("XO_SEED_URL", "off")
	t.Setenv("XO_SEED_BUCKET", "")
	t.Setenv("XO_SEED_FALLBACK", "")
	t.Setenv("PATH", t.TempDir()+string(os.PathListSeparator)+filepath.Dir(must(exec.LookPath("git"))))
	git("checkout", "-q", "--detach", old)
	bin := filepath.Join(root, "bin", exeName("xo"))
	os.MkdirAll(filepath.Dir(bin), 0o755)
	os.WriteFile(bin, []byte("x"), 0o755)
	for _, c := range []struct {
		commit string
		want   bool
	}{{b, false}, {a, true}, {"", true}} {
		os.WriteFile(filepath.Join(root, "bin", "xo.commit"), []byte(c.commit+"\n"), 0o644)
		seeds, err := Seeds(root)
		if err != nil {
			t.Fatal(err)
		}
		got := len(seeds) > 0 && seeds[0].Path == bin
		if got != c.want {
			t.Errorf("bin/xo of %q: a seed %v, want %v", c.commit, got, c.want)
		}
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// TestSecondHop: an xo built by a builder far behind HEAD (or one that
// records no commit) builds compiler/xo again, as the bootstrap's second
// stage (Windows CI 39772751654: a cached build 214 commits back made an
// xo that refused std/native with XO1201); a near builder's is kept.
func TestSecondHop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script builders")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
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
	git("commit", "-q", "--allow-empty", "-m", "old")
	old := git("rev-parse", "HEAD")
	for i := 0; i < HopMax+1; i++ {
		git("commit", "-q", "--allow-empty", "-m", "c"+strconv.Itoa(i))
	}
	near := git("rev-parse", "HEAD~1")
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	// a fake xo: `version --json` reports COMMIT; `build ... -o OUT ...`
	// logs who built compiler/xo and writes a fake xo of HEAD's commit at
	// OUT
	fake := func(name, commit string) string {
		p := filepath.Join(dir, name)
		src := "#!/bin/sh\n" +
			"if [ \"$1\" = version ]; then echo '{\"version\":\"0.0.0\",\"commit\":\"" + commit + "\"}'; exit 0; fi\n" +
			"if [ \"$1\" = build ]; then out=; prev=; for a in \"$@\"; do [ \"$prev\" = -o ] && out=$a; prev=$a; done\n" +
			// only builds of compiler/xo count (SmokeXo's builds a program)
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
		hops         int
	}{
		{"far", old, 1},
		{"unknown", "", 1},
		{"near", near, 0},
	} {
		os.Remove(calls)
		seed := fake("seed-"+c.name, c.commit)
		out := filepath.Join(dir, c.name, exeName("xo"))
		os.MkdirAll(filepath.Dir(out), 0o755)
		// the first hop, as Ensure's BuildXo
		if err := BuildXo(root, seed, out); err != nil {
			t.Fatalf("%s: first hop: %v", c.name, err)
		}
		var log strings.Builder
		if err := SecondHop(root, seed, c.name, out, &log); err != nil {
			t.Fatalf("%s: SecondHop: %v\n%s", c.name, err, log.String())
		}
		b, _ := os.ReadFile(calls)
		if got := strings.Count(string(b), "\n") - 1; got != c.hops {
			t.Errorf("%s builder: %d second hops, want %d (calls %q, log %q)", c.name, got, c.hops, b, log.String())
		}
		if !isFile(out) {
			t.Errorf("%s: no xo at %s after SecondHop", c.name, out)
		}
		if isFile(filepath.Join(filepath.Dir(out), exeName("xo-hop1"))) {
			t.Errorf("%s: the first hop's xo was left behind", c.name)
		}
	}
}

// TestSmokeXo: a built xo builds the small program SmokeXo writes, with
// the checkout's std and the native backend; a fake that fails does not
// pass.
// TestNeedHeadBuild: an edit builds HEAD first (headBuilder) only when no
// clean build within HopMax commits of HEAD is cached, so a pull far past
// the cached builds gives the edits that follow a stable builder instead
// of a second hop each (2026-11-05, the edit loop).
func TestNeedHeadBuild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script builders")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	t.Setenv("XO_SEED", "")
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
	git("commit", "-q", "--allow-empty", "-m", "old")
	old := git("rev-parse", "HEAD")
	for i := 0; i < HopMax+1; i++ {
		git("commit", "-q", "--allow-empty", "-m", "c"+strconv.Itoa(i))
	}
	near := git("rev-parse", "HEAD~1")
	base := t.TempDir()
	build := func(name, commit string) {
		d := filepath.Join(base, "checkout", name)
		os.MkdirAll(d, 0o755)
		src := "#!/bin/sh\nif [ \"$1\" = version ]; then echo '{\"version\":\"0.0.0\",\"commit\":\"" + commit + "\"}'; exit 0; fi\nexit 2\n"
		os.WriteFile(filepath.Join(d, exeName("xo")), []byte(src), 0o755)
		os.WriteFile(filepath.Join(d, "commit"), []byte(commit+"\n"), 0o644)
		os.WriteFile(filepath.Join(d, "clean"), nil, 0o644)
	}
	if !needHeadBuild(root, base) {
		t.Errorf("no cached build: needHeadBuild = false")
	}
	build("kfar", old)
	if !needHeadBuild(root, base) {
		t.Errorf("a build %d commits behind: needHeadBuild = false", HopMax+1)
	}
	build("knear", near)
	if needHeadBuild(root, base) {
		t.Errorf("a build 1 commit behind: needHeadBuild = true")
	}
	// an xo that writes to standard error too (XO_PROF's note at exit)
	// is still 1 commit behind, not an unknown number
	noisy := filepath.Join(t.TempDir(), exeName("xo"))
	os.WriteFile(noisy, []byte("#!/bin/sh\nif [ \"$1\" = version ]; then echo '{\"version\":\"0.0.0\",\"commit\":\""+near+"\"}'; echo 'xo profile: 1 samples' >&2; exit 0; fi\nexit 2\n"), 0o755)
	if n := commitsBehind(root, noisy); n != 1 {
		t.Errorf("commitsBehind of an xo that also writes to stderr = %d, want 1", n)
	}
	os.RemoveAll(filepath.Join(base, "checkout", "knear"))
	t.Setenv("XO_SEED", "/x/xo")
	if needHeadBuild(root, base) {
		t.Errorf("with $XO_SEED: needHeadBuild = true")
	}
	if needHeadBuild(t.TempDir(), base) {
		t.Errorf("outside git: needHeadBuild = true")
	}
}

func TestSmokeXo(t *testing.T) {
	cli := os.Getenv("XO_CLI")
	if cli == "" {
		t.Skip("XO_CLI not set (a built xo)")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := SmokeXo(root, cli); err != nil {
		t.Errorf("SmokeXo(%s): %v", cli, err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	bad := filepath.Join(t.TempDir(), "xo")
	os.WriteFile(bad, []byte("#!/bin/sh\necho 'x.xo:1:1: error XO1201: refused' >&2\nexit 1\n"), 0o755)
	if err := SmokeXo(root, bad); err == nil || !strings.Contains(err.Error(), "XO1201") {
		t.Errorf("SmokeXo of a failing xo: %v, want its XO1201 error", err)
	}
}

// TestBadBuilder: a cached build that faults building compiler/xo (exit
// status 70, as its memory budget stops it) is marked bad and never
// offered as a builder again, and every builder but a release seed or an
// explicit $XO_SEED builds under XO_BUILDER_MAX_MEM (12G by default): the
// cached builds of 11a08a448 to c1605f3ab's parent looped in inline.apply
// past 22 GB, and each one ran into heavy.sh's 16 GB guard before the
// next seed was tried (2026-11-06).
func TestBadBuilder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script builders")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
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
	git("commit", "-q", "--allow-empty", "-m", "a")
	head := git("rev-parse", "HEAD")
	base := t.TempDir()
	t.Setenv("XO_CHECKOUT_CACHE", base)
	t.Setenv("XO_SEED", "")
	t.Setenv("XO_BUILDER_MAX_MEM", "")
	t.Setenv("XO_MAX_MEM", "")
	// a builder that fails as a budget does when XO_MAX_MEM is set, and
	// otherwise logs the budget it was given
	seen := filepath.Join(t.TempDir(), "maxmem")
	planted := "#!/bin/sh\n" +
		// debuggerArgs asks `build -h` on darwin; only builds count
		"[ \"$1\" = build ] && [ \"$2\" != -h ] || exit 1\n" +
		"echo \"max=$XO_MAX_MEM\" >> " + seen + "\n" +
		"if [ -n \"$XO_MAX_MEM\" ]; then echo 'fatal error: memory budget exceeded: 8192 MB mapped, more than XO_MAX_MEM (8192 MB)'; echo '  while: building, past phase inline.read'; exit 70; fi\n" +
		"exit 1\n"
	entry := func(dir string) string {
		d := filepath.Join(base, dir)
		os.MkdirAll(d, 0o755)
		p := filepath.Join(d, exeName("xo"))
		if err := os.WriteFile(p, []byte(planted), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(d, "commit"), []byte(head+"\n"), 0o644)
		os.WriteFile(filepath.Join(d, "clean"), nil, 0o644)
		return p
	}
	cached := entry(filepath.Join("checkout", "k1"))
	release := entry(filepath.Join("seeds", "0.0.0-x", "tree", "xo", "bin"))
	if got := ancestorBuild(root, []string{cached}); got != cached {
		t.Fatalf("before the fault: ancestorBuild = %q, want %q", got, cached)
	}
	out := filepath.Join(t.TempDir(), exeName("xo"))
	err := BuildXo(root, cached, out)
	if err == nil || !strings.HasPrefix(err.Error(), "exit status 70") {
		t.Fatalf("the cached builder under its budget: %v", err)
	}
	if s := summary(err); !strings.Contains(s, "memory budget exceeded") {
		t.Errorf("summary hides the fault: %q", s)
	}
	if !markBad(cached, err) {
		t.Fatal("a cached builder that exited 70 was not marked bad")
	}
	if got := ancestorBuild(root, []string{cached}); got != "" {
		t.Errorf("a bad builder offered again: ancestorBuild = %q", got)
	}
	// a release seed keeps xo's own budget, and is never marked
	if err := BuildXo(root, release, out); err == nil || strings.HasPrefix(err.Error(), "exit status 70") {
		t.Errorf("the release seed ran under a budget: %v", err)
	}
	if markBad(release, errors.New("exit status 70")) {
		t.Error("a release seed was marked bad")
	}
	// another failure marks nothing
	if markBad(entry(filepath.Join("checkout", "k2")), errors.New("exit status 1")) {
		t.Error("exit status 1 marked a builder bad")
	}
	// XO_BUILDER_MAX_MEM sets the budget, off removes it
	t.Setenv("XO_BUILDER_MAX_MEM", "10G")
	BuildXo(root, cached, out)
	t.Setenv("XO_BUILDER_MAX_MEM", "off")
	BuildXo(root, cached, out)
	b, _ := os.ReadFile(seen)
	if got, want := string(b), "max=12G\nmax=\nmax=10G\nmax=\n"; got != want {
		t.Errorf("budgets seen by the builders:\n%s\nwant:\n%s", got, want)
	}
}

// TestFirstSeedFailureLast: when $XO_SEED cannot build a small program
// and an older seed then fails on the sources, the output says it falls
// back and ends with the first failure, not the older seed's (task
// #1921: #1915's seed failed its smoke build on an undefined symbol
// GetConsoleOutputCP, the newest earlier build then failed with XO0702
// unknown effect caller, and that error, last, cost two diagnoses).
func TestFirstSeedFailureLast(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script seeds")
	}
	root := t.TempDir()
	bin := t.TempDir()
	seed := filepath.Join(bin, "seed")
	os.WriteFile(seed, []byte("#!/bin/sh\n[ \"$1\" = check ] && exit 0\necho 'xo: prog-windows.20.obj: undefined symbol GetConsoleOutputCP' >&2\nexit 1\n"), 0o755)
	old := filepath.Join(bin, "xo")
	os.WriteFile(old, []byte("#!/bin/sh\nfor i in 1 2 3 4 5 6 7 8 9 10 11 12; do echo \"compiler/xo/x.xo:$i:5: error XO0702: unknown effect caller\" >&2; done\nexit 1\n"), 0o755)
	loc := t.TempDir()
	t.Setenv("XO_SEED_URL", loc)
	t.Setenv("XO_CHECKOUT_CACHE", t.TempDir())
	t.Setenv("PATH", bin)
	t.Setenv("XO_SEED", seed)
	t.Setenv("XO_SEED_FALLBACK", "")
	var log bytes.Buffer
	err := buildLocked(root, filepath.Join(t.TempDir(), "xo"), &log)
	if err == nil {
		t.Fatal("no error")
	}
	if !strings.Contains(log.String(), "$XO_SEED cannot build a small program") || !strings.Contains(log.String(), "falling back to the next seed") {
		t.Errorf("the log does not say $XO_SEED's smoke build failed and it falls back:\n%s", log.String())
	}
	if !strings.Contains(err.Error(), "XO0702") {
		t.Errorf("the older seed's error is not in the error:\n%v", err)
	}
	msg := strings.TrimRight(err.Error(), "\n")
	last := msg[strings.LastIndex(msg, "\n")+1:]
	if !strings.Contains(last, "first failure") || !strings.Contains(last, "$XO_SEED's smoke build") || !strings.Contains(last, "GetConsoleOutputCP") {
		t.Errorf("the error's last line is not the first failure:\n%s\n(whole error:\n%v)", last, err)
	}
}
