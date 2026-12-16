package xotool

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Prebuilt seeds (decision 0216 item 1, accepted 2026-10-13): release N
// is built by release N-1. A seed is a tarball of the directory xo/
// (xo/bin/xo and xo/std; xo finds std at bin/../std), packed by
// scripts/seed-pack.sh and kept in a private S3 bucket:
//
//	seeds/latest.txt                               the newest seed, one line (0.10.0-4ab09c25)
//	seeds/<seed>/<goos>-<goarch>.tar.gz            the tree
//	seeds/<seed>/<goos>-<goarch>.tar.gz.sha256     "<hex>  <goos>-<goarch>.tar.gz"
//	seeds/<seed>/manifest.txt                      version, commit, date, sha256s
//
// A seed's name is its version and commit (<version>-<8 hex>).
// FetchSeed reads latest.txt, downloads the host's tarball with the aws
// CLI, checks its sha256, and unpacks it into
// <user cache>/xo/seeds/<seed>/<goos>-<goarch>/tree (bin: tree/xo/bin/xo).

// defaultSeedRegion is the bucket's region ($XO_SEED_REGION overrides).
const defaultSeedRegion = "us-east-1"

// SeedURL is the location seeds are fetched from: $XO_SEED_URL (an
// s3://bucket[/prefix] URL, a file:// URL, or a local directory; "off"
// turns fetching off), else s3://BUCKET (it may carry a /prefix) for
// the bucket $XO_SEED_BUCKET or SeedBucketFile names, else "off": the
// repository names no bucket (decision 0249; the owner's machines set
// one, CLAUDE.local.md). The location holds seeds/latest.txt and
// seeds/<seed>/.
func SeedURL() string {
	if u := strings.TrimSpace(os.Getenv("XO_SEED_URL")); u != "" {
		return strings.TrimRight(u, "/")
	}
	b := strings.TrimSpace(os.Getenv("XO_SEED_BUCKET"))
	if b == "" {
		if f := SeedBucketFile(); f != "" {
			if data, err := os.ReadFile(f); err == nil {
				b, _, _ = strings.Cut(string(data), "\n")
				b = strings.TrimSpace(b)
			}
		}
	}
	b = strings.Trim(b, "/")
	if b == "" {
		return "off"
	}
	return "s3://" + strings.TrimPrefix(b, "s3://")
}

// SeedBucketFile is <user config dir>/xo/seed-bucket, whose first line
// names the seed bucket when XO_SEED_BUCKET is unset. It lives outside
// every checkout, and a session whose environment was fixed before the
// owner set XO_SEED_BUCKET still reads it. "" when there is no user
// config dir.
func SeedBucketFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "xo", "seed-bucket")
}

// HostPlatform is the seed platform of this host, <goos>-<goarch>.
func HostPlatform() string { return runtime.GOOS + "-" + runtime.GOARCH }

var seedNameRE = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([.+-][0-9A-Za-z.-]+)?$`)

// seedStore reads objects under a seed location.
type seedStore struct{ loc string }

// local is the directory of a local location ("" for s3).
func (s seedStore) local() string {
	if strings.HasPrefix(s.loc, "s3://") {
		return ""
	}
	return strings.TrimPrefix(s.loc, "file://")
}

// aws runs the aws CLI with a timeout and returns its standard output.
func (s seedStore) aws(timeout time.Duration, args ...string) ([]byte, error) {
	if _, err := exec.LookPath("aws"); err != nil {
		return nil, fmt.Errorf("no aws CLI on PATH (%v)", err)
	}
	region := os.Getenv("XO_SEED_REGION")
	if region == "" {
		region = defaultSeedRegion
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args = append(args, "--region", region)
	if len(args) > 1 && args[1] == "cp" {
		// s3 cp only (s3 ls rejects it)
		args = append(args, "--only-show-errors")
	}
	cmd := exec.CommandContext(ctx, "aws", args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("aws %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.Bytes(), nil
}

// read returns the object rel (a small one).
func (s seedStore) read(rel string) ([]byte, error) {
	if d := s.local(); d != "" {
		return os.ReadFile(filepath.Join(d, filepath.FromSlash(rel)))
	}
	return s.aws(2*time.Minute, "s3", "cp", s.loc+"/"+rel, "-")
}

// list returns the names of the entries under the prefix dir.
func (s seedStore) list(dir string) ([]string, error) {
	if d := s.local(); d != "" {
		es, err := os.ReadDir(filepath.Join(d, filepath.FromSlash(dir)))
		if err != nil {
			return nil, err
		}
		var out []string
		for _, e := range es {
			if e.IsDir() {
				out = append(out, e.Name())
			}
		}
		return out, nil
	}
	b, err := s.aws(2*time.Minute, "s3", "ls", s.loc+"/"+dir+"/")
	if err != nil {
		return nil, err
	}
	// "                           PRE 0.24.0-e2a31201/"
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == "PRE" {
			out = append(out, strings.TrimSuffix(f[1], "/"))
		}
	}
	return out, nil
}

// fetch copies the object rel to the file dst.
func (s seedStore) fetch(rel, dst string) error {
	if d := s.local(); d != "" {
		return copyFile(filepath.Join(d, filepath.FromSlash(rel)), dst)
	}
	_, err := s.aws(20*time.Minute, "s3", "cp", s.loc+"/"+rel, dst)
	return err
}

// LatestSeedVersion reads seeds/latest.txt of the seed location.
func LatestSeedVersion() (string, error) {
	loc := SeedURL()
	if loc == "off" {
		return "", errors.New("seed fetching is off (XO_SEED_URL=off, or no XO_SEED_URL, XO_SEED_BUCKET, or " + SeedBucketFile() + ")")
	}
	b, err := seedStore{loc}.read("seeds/latest.txt")
	if err != nil {
		return "", fmt.Errorf("reading %s/seeds/latest.txt: %v", loc, err)
	}
	v := strings.TrimSpace(string(b))
	if !seedNameRE.MatchString(v) {
		return "", fmt.Errorf("%s/seeds/latest.txt: %q is not a seed name", loc, v)
	}
	return v, nil
}

// FetchSeed returns the xo of the newest prebuilt seed for this host,
// downloading and unpacking it the first time (progress to log). When
// latest.txt cannot be read, the newest seed already unpacked in the
// cache is used, if any.
func FetchSeed(log io.Writer) (string, error) {
	base, err := cacheBase()
	if err != nil {
		return "", err
	}
	plat := HostPlatform()
	v, err := LatestSeedVersion()
	if err != nil {
		if c := newestCachedSeed(base, plat); c != "" {
			fmt.Fprintf(log, "xotool: %v; using the seed already unpacked at %s\n", err, c)
			return c, nil
		}
		return "", err
	}
	return fetchSeedVersion(base, v, plat, log)
}

// FetchSeedFor is FetchSeed for building root: when the newest seed was
// cut from a commit that is not an ancestor of root's HEAD (a bisect step
// or an older branch), it is the newest seed whose commit is, from the
// seeds unpacked in the cache and those at the seed location. A seed
// newer than the sources emits calls into runtime exports their std does
// not have yet (`dyld: Symbol not found: _xo_x_preempt` for a commit
// before the 0.24.0 seed, 2026-10-22, gotchas/xobuild-seed-newer-than-commit.md).
// A seed whose commit this repository does not have (a shallow clone)
// cannot be placed and is not chosen over the newest.
func FetchSeedFor(root string, log io.Writer) (string, error) {
	base, err := cacheBase()
	if err != nil {
		return "", err
	}
	plat := HostPlatform()
	v, err := LatestSeedVersion()
	if err != nil {
		if c := newestCachedSeedFor(root, base, plat); c != "" {
			fmt.Fprintf(log, "xotool: %v; using the seed already unpacked at %s\n", err, c)
			return c, nil
		}
		return "", err
	}
	c := seedCommit(v)
	if c == "" || !knownCommit(root, c) || seedPlaced(root, c) {
		return fetchSeedVersion(base, v, plat, log)
	}
	names := cachedSeeds(base, plat)
	if more, err := (seedStore{SeedURL()}).list("seeds"); err == nil {
		names = append(names, more...)
	} else {
		fmt.Fprintf(log, "xotool: listing the seeds of %s: %v\n", SeedURL(), err)
	}
	if best := newestAncestorSeed(root, names); best != "" {
		fmt.Fprintf(log, "xotool: seed %s is newer than %s (its commit is not an ancestor of HEAD); using seed %s\n", v, root, best)
		return fetchSeedVersion(base, best, plat, log)
	}
	return "", fmt.Errorf("the newest seed %s was cut after %s's HEAD and no seed at %s or in %s comes from an ancestor of it", v, root, SeedURL(), filepath.Join(base, "seeds"))
}

// seedCommit is the commit part of a seed name (<version>-<8 hex>), or "".
func seedCommit(v string) string {
	i := strings.LastIndex(v, "-")
	if i < 0 {
		return ""
	}
	c := v[i+1:]
	if len(c) < 7 || strings.Trim(c, "0123456789abcdef") != "" {
		return ""
	}
	return c
}

// knownCommit reports whether root's repository has commit c.
func knownCommit(root, c string) bool {
	return exec.Command("git", "-C", root, "rev-parse", "--verify", "-q", c+"^{commit}").Run() == nil
}

// isAncestor reports whether commit c is an ancestor of root's HEAD (or
// HEAD itself).
func isAncestor(root, c string) bool {
	return exec.Command("git", "-C", root, "merge-base", "--is-ancestor", c, "HEAD").Run() == nil
}

// releaseFiles are the files a release commit changes (relcommit: the
// CHANGELOG's section, the version constants, std/VERSION and the spec
// drafts, decision 0089; seed-cut.sh and seed-patch-bump.sh also write
// the Windows import list and the public CI's two seed pins). A file the
// release scripts' bump adds goes here too (TestReleaseFilesCoverBumps):
// task #2158, the 0.60.1 and 0.60.2 patch commits changed the CI pins
// and win-imports-seed.txt, so their seeds read as code commits and a
// machine at main fell back to 0.60.0, stopping the 0.61.0 cut.
var releaseFiles = map[string]bool{
	"CHANGELOG.md":                        true,
	"compiler/cli/core/cli.xo":            true,
	"compiler/cli/servers/servers.xo":     true,
	"std/VERSION":                         true,
	"spec/core.md":                        true,
	"spec/changes.md":                     true,
	"spec/std.md":                         true,
	"scripts/win-imports-seed.txt":        true,
	".github/actions/xo-setup/action.yml": true,
	".github/workflows/full.yml":          true,
}

// seedPlaced reports whether a seed cut at commit c can build root's
// HEAD: seedBase finds the ancestor of HEAD it stands for.
func seedPlaced(root, c string) bool {
	return seedBase(root, c) != ""
}

// seedBaseMax is how many commits off HEAD's history seedBase walks.
const seedBaseMax = 20

// seedBase is the ancestor of root's HEAD whose compiler and std a seed
// cut at commit c builds as, or "": c itself when it is an ancestor, or
// else the first ancestor reached by walking c's first parents over
// commits off HEAD's history that change no compiler or std code. Such
// a commit is a release commit (its change from its first parent is
// only releaseFiles, and in compiler/ only the version constants;
// std/VERSION is the version too) or touches only tests, testdata and
// docs (testOnlyFile). A release tagged off main (0.39.0, 0.40.0: main
// moved on after the candidate) is never an ancestor of main, so
// without the walk main skipped those seeds for 0.37.0's (2026-11-05);
// 0.44.0's release commit sat on a testdata fix made on the candidate
// (43f0e8e70), so a release-commit rule alone refused it and a clean
// machine fell back to 0.43.0, which cannot build main (2026-11-09).
func seedBase(root, c string) string {
	for i := 0; i <= seedBaseMax; i++ {
		if isAncestor(root, c) {
			return c
		}
		if i == seedBaseMax || !codeFree(root, c) {
			return ""
		}
		c += "^"
	}
	return ""
}

// codeFree reports whether commit c changes no compiler or std code: a
// release commit, or one touching only tests, testdata and docs.
func codeFree(root, c string) bool {
	out, err := exec.Command("git", "-C", root, "diff", "--name-only", c+"^", c).Output()
	if err != nil {
		return false
	}
	files := strings.Fields(string(out))
	if len(files) == 0 {
		return false
	}
	release, tests := true, true
	for _, f := range files {
		// in compiler/ only the version constants may change: every
		// changed line is `pub const VERSION = "..."` or XO_VERSION
		if !releaseFiles[f] || strings.HasPrefix(f, "compiler/") && !versionOnly(root, c, f) {
			release = false
		}
		if !testOnlyFile(f) {
			tests = false
		}
	}
	return release || tests
}

// testOnlyFile reports whether path f is a test, test data or a document,
// which no build of xo reads.
func testOnlyFile(f string) bool {
	return strings.HasSuffix(f, "_test.go") || strings.HasSuffix(f, "_test.xo") ||
		strings.HasPrefix(f, "testdata/") || strings.Contains(f, "/testdata/") ||
		strings.HasPrefix(f, "knowledgebase/") || strings.HasSuffix(f, ".md")
}

// versionOnly reports whether every line commit c changes in file f is a
// version constant.
func versionOnly(root, c, f string) bool {
	out, err := exec.Command("git", "-C", root, "diff", "-U0", c+"^", c, "--", f).Output()
	if err != nil {
		return false
	}
	for _, l := range strings.Split(string(out), "\n") {
		if (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")) && !strings.HasPrefix(l, "+++") && !strings.HasPrefix(l, "---") {
			s := strings.TrimSpace(l[1:])
			if !strings.HasPrefix(s, "pub const VERSION = \"") && !strings.HasPrefix(s, "pub const XO_VERSION = \"") {
				return false
			}
		}
	}
	return true
}

// newestAncestorSeed is the highest version of the seed names whose
// commit is an ancestor of root's HEAD, or "".
func newestAncestorSeed(root string, names []string) string {
	best := ""
	for _, n := range names {
		if !seedNameRE.MatchString(n) || (best != "" && !versionLess(seedVersion(best), seedVersion(n))) {
			continue
		}
		if c := seedCommit(n); c != "" && seedPlaced(root, c) {
			best = n
		}
	}
	return best
}

// seedVersion is the version part of a seed name.
func seedVersion(n string) string {
	if c := seedCommit(n); c != "" {
		return strings.TrimSuffix(n, "-"+c)
	}
	return n
}

// cachedSeeds are the names of the seeds unpacked in base/seeds for plat.
func cachedSeeds(base, plat string) []string {
	ms, _ := filepath.Glob(filepath.Join(base, "seeds", "*", plat, "tree", "xo", "bin", seedExe()))
	var out []string
	for _, m := range ms {
		if isFile(m) {
			out = append(out, filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(m)))))))
		}
	}
	return out
}

// newestCachedSeedFor is newestCachedSeed, preferring the newest seed
// whose commit is an ancestor of root's HEAD.
func newestCachedSeedFor(root, base, plat string) string {
	if n := newestAncestorSeed(root, cachedSeeds(base, plat)); n != "" {
		return filepath.Join(base, "seeds", n, plat, "tree", "xo", "bin", seedExe())
	}
	return newestCachedSeed(base, plat)
}

func seedExe() string { return exeName("xo") }

// newestCachedSeed is the bin/xo of the highest version unpacked in
// base/seeds for plat ("" when none).
func newestCachedSeed(base, plat string) string {
	ms, _ := filepath.Glob(filepath.Join(base, "seeds", "*", plat, "tree", "xo", "bin", seedExe()))
	best, bestV := "", ""
	for _, m := range ms {
		v := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(m))))))
		if isFile(m) && (best == "" || versionLess(bestV, v)) {
			best, bestV = m, v
		}
	}
	return best
}

// versionLess orders versions by their dot separated fields, numbers
// numerically and anything else as strings.
func versionLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, ea := strconv.Atoi(pa[i])
		nb, eb := strconv.Atoi(pb[i])
		switch {
		case ea == nil && eb == nil && na != nb:
			return na < nb
		case (ea != nil || eb != nil) && pa[i] != pb[i]:
			return pa[i] < pb[i]
		}
	}
	return len(pa) < len(pb)
}

// fetchSeedVersion makes base/seeds/<v>/<plat>/tree the seed of version
// v once (under a file lock) and returns its bin/xo.
func fetchSeedVersion(base, v, plat string, log io.Writer) (string, error) {
	dir := filepath.Join(base, "seeds", v, plat)
	tree := filepath.Join(dir, "tree")
	bin := filepath.Join(tree, "xo", "bin", seedExe())
	if isFile(bin) {
		return bin, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	unlock, err := lockFile(filepath.Join(dir, "fetch.lock"))
	if err != nil {
		return "", err
	}
	defer unlock()
	if isFile(bin) {
		return bin, nil
	}
	st := seedStore{SeedURL()}
	rel := "seeds/" + v + "/" + plat
	sum, err := st.read(rel + ".tar.gz.sha256")
	if err != nil {
		return "", fmt.Errorf("no seed %s for %s at %s (%s.tar.gz.sha256: %v)", v, plat, st.loc, rel, err)
	}
	want := strings.ToLower(firstField(string(sum)))
	if len(want) != 64 {
		return "", fmt.Errorf("%s/%s.tar.gz.sha256: no sha256 in %q", st.loc, rel, strings.TrimSpace(string(sum)))
	}
	fmt.Fprintf(log, "xotool: fetching seed %s for %s from %s\n", v, plat, st.loc)
	t0 := time.Now()
	tgz := filepath.Join(dir, plat+".tar.gz.tmp")
	defer os.Remove(tgz)
	if err := st.fetch(rel+".tar.gz", tgz); err != nil {
		return "", fmt.Errorf("downloading %s/%s.tar.gz: %v", st.loc, rel, err)
	}
	got, err := fileSHA256(tgz)
	if err != nil {
		return "", err
	}
	if got != want {
		return "", fmt.Errorf("%s/%s.tar.gz: sha256 %s, want %s (the .tar.gz.sha256 beside it)", st.loc, rel, got, want)
	}
	tmp := tree + ".tmp"
	os.RemoveAll(tmp)
	if err := untarGz(tgz, tmp); err != nil {
		os.RemoveAll(tmp)
		return "", fmt.Errorf("unpacking %s.tar.gz: %v", rel, err)
	}
	if !isFile(filepath.Join(tmp, "xo", "bin", seedExe())) {
		os.RemoveAll(tmp)
		return "", fmt.Errorf("%s.tar.gz has no xo/bin/%s", rel, seedExe())
	}
	os.RemoveAll(tree)
	if err := os.Rename(tmp, tree); err != nil {
		return "", err
	}
	fmt.Fprintf(log, "xotool: seed %s unpacked into %s in %.1f s\n", v, tree, time.Since(t0).Seconds())
	return bin, nil
}

func firstField(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// untarGz unpacks the gzip compressed tar file src into the new
// directory dst: regular files and directories only, every name inside
// dst.
func untarGz(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(strings.TrimPrefix(h.Name, "./"))
		if name == "" || name == "." {
			continue
		}
		if filepath.IsAbs(name) || !filepath.IsLocal(name) {
			return fmt.Errorf("%q: a name outside the tree", h.Name)
		}
		if strings.HasPrefix(filepath.Base(name), "._") {
			continue // macOS metadata
		}
		p := filepath.Join(dst, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if h.Mode&0o111 != 0 {
				mode = 0o755
			}
			out, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		case tar.TypeXGlobalHeader:
		default:
			return fmt.Errorf("%q: type %q is not a file or a directory", h.Name, h.Typeflag)
		}
	}
}
