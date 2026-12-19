package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// stdProbe writes, in a new directory, a module of the toolchain's own
// namespace (so std/internal is visible, decision 0214) whose main.xo
// imports every std module, and returns the directory.
func stdProbe(t *testing.T, std string) string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(std, "*.xo"))
	if err != nil {
		t.Fatal(err)
	}
	var src strings.Builder
	for _, n := range names {
		m := strings.TrimSuffix(filepath.Base(n), ".xo")
		// a merged module's tests sit beside it (decision 0588), not a module
		if m == "prelude" || strings.HasSuffix(m, "_test") {
			continue
		}
		fmt.Fprintf(&src, "use std/%s\n", m)
	}
	src.WriteString("\nfn main(os: Os) {}\n")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module github.com/xo-lang/xo/stdprobe\nedition preview\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

type stdDiag struct {
	Code string `json:"code"`
	Span struct {
		File string `json:"file"`
		Line int    `json:"line"`
	} `json:"span"`
	Message string `json:"message"`
}

// nativeCheck runs the eager native check, `xo check --no-gc --json`, in
// dir and returns its diagnostics.
func nativeCheck(t *testing.T, dir string) []stdDiag {
	t.Helper()
	chdir(t, dir)
	// eager: `xo check` checks the runtime's bodies only as a build does
	// since the decision 0351 addendum (2026-10-23); this guard checks
	// them all
	setenv(t, "XO_CHECK_EAGER", "1")
	var out, errOut bytes.Buffer
	run(t, []string{"check", "--no-gc", "--json", "--all", "."}, &out, &errOut)
	var r struct {
		Diagnostics []stdDiag `json:"diagnostics"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("xo check --no-gc --json: %v\n%s%s", err, out.String(), errOut.String())
	}
	return r.Diagnostics
}

// TestStdChecks checks every function body of the native runtime (the
// implementation modules std/native/*.xo and the runtime modules
// std/native/llrt/*.xo) with no diagnostic, in an eager native check
// (XO_CHECK_EAGER=1) of a program that imports every std module. A native build checks only the
// bodies it builds (decision 0247), so this is where an error in an
// unreached body is reported. The second part proves the program reaches
// every runtime file with a body: in a copy of std with a function that
// does not check appended to each, each one is reported.
func TestStdChecks(t *testing.T) {
	t.Parallel()
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	std := filepath.Join(root, "std")
	dir := stdProbe(t, std)
	// without clang a std module that binds C (`use c`: sqlite) cannot be
	// read; its errors are expected there (windows/amd64, 2026-11-10)
	usesC := map[string]bool{}
	if _, err := xotool.Clang(); err != nil {
		usesC = stdUseCFiles(t, std)
	}
	for _, d := range nativeCheck(t, dir) {
		if d.Code == "XO0110" && d.Span.File == "main.xo" {
			continue // the probe's imports, unused by design
		}
		if usesC[filepath.ToSlash(d.Span.File)] {
			t.Logf("no clang: %s:%d: %s (a `use c` module)", d.Span.File, d.Span.Line, d.Code)
			continue
		}
		t.Errorf("%s:%d: %s %s", d.Span.File, d.Span.Line, d.Code, d.Message)
	}
	stdDecodedInt(t, root)
	stdWallBudgets(t, root)
	stdSummaries(t)
	stdDeprecateBeforeRemove(t, root)
	if t.Failed() {
		return
	}

	copyStd := filepath.Join(t.TempDir(), "std")
	var want []string
	err = filepath.WalkDir(std, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(std, p)
		if e.IsDir() {
			if e.Name() == "testdata" || rel == "rt" || e.Name() == ".xo" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(copyStd, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		native := strings.HasPrefix(filepath.ToSlash(rel), "native/") && strings.HasSuffix(rel, ".xo") && !strings.HasSuffix(rel, "_test.xo")
		if native && bytes.Contains(b, []byte("{\n")) && !declOnly(rel) {
			want = append(want, filepath.ToSlash(rel))
			b = append(b, []byte("\nfn zz_std_probe() -> Int { \"not an Int\" }\n")...)
		}
		return os.WriteFile(filepath.Join(copyStd, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	setenv(t, "XO_STD", copyStd)
	got := map[string]bool{}
	for _, d := range nativeCheck(t, dir) {
		if d.Code != "XO0110" {
			f := filepath.ToSlash(d.Span.File)
			if i := strings.Index(f, "native/"); i >= 0 {
				got[f[i:]] = true
			}
		}
	}
	var missed []string
	for _, w := range want {
		if !got[w] {
			missed = append(missed, w)
		}
	}
	sort.Strings(missed)
	t.Logf("%d runtime files with bodies, %d reported", len(want), len(want)-len(missed))
	if len(missed) > 0 {
		t.Errorf("the probe program does not reach %d runtime file(s), so their bodies are never checked in full: %v", len(missed), missed)
	}
}

// stdDeprecateBeforeRemove is decision 0567 rule 3 checked (decision
// 0775 section 4, task #1106): `xo dev deprecations --check TAG` against
// the last release (the tag v + std/VERSION) fails when a `pub` std
// declaration of that release is gone from the work tree without a
// `// xo:deprecated` marker there. A checkout without that tag (a
// shallow clone, an offload host's bundle) logs and skips: the newest
// tag it does have may be releases old (v0.37.0 on host 2, 2026-12-01).
func stdDeprecateBeforeRemove(t *testing.T, root string) {
	t.Helper()
	tag, ok, err := deprecateBaseTag(root)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Logf("no tag %s (the release std/VERSION names) in this checkout: the deprecate-before-remove check is skipped", tag)
		return
	}
	if ver, err := os.ReadFile(filepath.Join(root, "std", "VERSION")); err == nil && tag != "v"+strings.TrimSpace(string(ver)) {
		t.Logf("no tag v%s yet (std/VERSION's release: the mirror's sync pushes main, the owner the tag): the deprecate-before-remove check compares with %s, the newest release tag HEAD descends from (XO_GATE_NEED_RELEASE_TAG=prev)", strings.TrimSpace(string(ver)), tag)
	}
	cli, err := xoCommand()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(cli[0], append(append([]string{}, cli[1:]...), "dev", "deprecations", "--check", tag)...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("xo dev deprecations --check %s: %v: a pub std declaration of %s is removed without a deprecation marker first (decision 0567 rule 3):\n%s", tag, err, tag, out)
	}
}

// declOnly reports the native files of declarations without bodies (the
// intrinsics std/native/rt*.xo and the platform symbols sys_*.xo), which
// the checker reads as declarations.
func declOnly(rel string) bool {
	base := filepath.Base(rel)
	return filepath.Dir(filepath.ToSlash(rel)) == "native" && (strings.HasPrefix(base, "rt") || strings.HasPrefix(base, "sys_"))
}

// stdUseCFiles is the std files that bind C (`use c`), by their path from
// the repository root (std/native/sqlite.xo) and from std
// (native/sqlite.xo).
func stdUseCFiles(t *testing.T, std string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	err := filepath.WalkDir(std, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(p, ".xo") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if bytes.Contains(b, []byte("\nuse c \"")) || bytes.HasPrefix(b, []byte("use c \"")) {
			rel, _ := filepath.Rel(std, p)
			out[filepath.ToSlash(rel)] = true
			out["std/"+filepath.ToSlash(rel)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// deprecateBaseTag is the release tag the deprecate-before-remove check
// compares with (v + std/VERSION) and whether the checkout has it. A missing
// tag is an error under XO_GATE_NEED_RELEASE_TAG=1, which scripts/gate.sh
// sets: in a gate the check must run (task #1114).
//
// XO_GATE_NEED_RELEASE_TAG=prev (the public gate, gate.yml; task #2290):
// the mirror's 12-hourly sync pushes main only and the owner pushes the
// tag later, so after a version cut std/VERSION names a tag the mirror
// does not have yet. Then the newest v* tag HEAD descends from is the
// base (the release before the cut, which the private gate compared with
// until the cut), and stdDeprecateBeforeRemove logs it; no release tag at all is
// still an error, never a skip.
func deprecateBaseTag(root string) (string, bool, error) {
	ver, err := os.ReadFile(filepath.Join(root, "std", "VERSION"))
	if err != nil {
		return "", false, err
	}
	tag := "v" + strings.TrimSpace(string(ver))
	c := exec.Command("git", "rev-parse", "--verify", "--quiet", tag+"^{commit}")
	c.Dir = root
	if c.Run() == nil {
		return tag, true, nil
	}
	switch os.Getenv("XO_GATE_NEED_RELEASE_TAG") {
	case "1":
		return tag, false, fmt.Errorf("no tag %s (the release std/VERSION names) in this checkout, and a gate needs it for the deprecate-before-remove check (XO_GATE_NEED_RELEASE_TAG=1): fetch the release tags (git fetch origin 'refs/tags/v*:refs/tags/v*')", tag)
	case "prev":
		d := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*", "HEAD")
		d.Dir = root
		out, err := d.Output()
		prev := strings.TrimSpace(string(out))
		if err != nil || prev == "" {
			return tag, false, fmt.Errorf("no tag %s (the release std/VERSION names) and no earlier v* release tag HEAD descends from, and the public gate needs one for the deprecate-before-remove check (XO_GATE_NEED_RELEASE_TAG=prev): fetch with tags (fetch-depth: 0)", tag)
		}
		return prev, true, nil
	}
	return tag, false, nil
}

// TestDeprecateBaseTagGate: a checkout without the release tag std/VERSION
// names skips the deprecate-before-remove check outside a gate and fails it
// in one (XO_GATE_NEED_RELEASE_TAG=1, set by scripts/gate.sh; task #1114:
// offload hosts had only v0.37.0, so every gated push skipped the check).
func TestDeprecateBaseTagGate(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "std"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "std", "VERSION"), []byte("9.9.9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "std/VERSION")
	git("commit", "-q", "-m", "base")

	t.Setenv("XO_GATE_NEED_RELEASE_TAG", "")
	if tag, ok, err := deprecateBaseTag(dir); tag != "v9.9.9" || ok || err != nil {
		t.Errorf("no tag, outside a gate: got %q %v %v, want v9.9.9 false nil (a skip)", tag, ok, err)
	}
	t.Setenv("XO_GATE_NEED_RELEASE_TAG", "1")
	if _, ok, err := deprecateBaseTag(dir); ok || err == nil || !strings.Contains(err.Error(), "no tag v9.9.9") {
		t.Errorf("no tag, in a gate: got %v %v, want an error naming v9.9.9", ok, err)
	}
	git("tag", "v9.9.9")
	if _, ok, err := deprecateBaseTag(dir); !ok || err != nil {
		t.Errorf("tag present, in a gate: got %v %v, want true nil", ok, err)
	}
}

// TestDeprecateBaseTagPublicLag: the public gate (gate.yml,
// XO_GATE_NEED_RELEASE_TAG=prev) in the window after a version cut, when
// std/VERSION names a release whose tag the mirror's sync has not pushed
// (it pushes main only; tags are the owner's push): the check compares
// with the newest release tag HEAD descends from, the release the private
// gate compared with before the cut, and says so; with no such tag it
// fails, never skips (stdDeprecateBeforeRemove logs which tag it used).
// The private gate's XO_GATE_NEED_RELEASE_TAG=1 still
// fails without the exact tag (task #2290: public run 49525531539 failed
// stdchecks on "no tag v0.62.0" after the 0.62.0 cut).
func TestDeprecateBaseTagPublicLag(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "std"), 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	version := func(v string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "std", "VERSION"), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "std/VERSION")
		git("commit", "-q", "-m", "Version "+v)
	}
	git("init", "-q")
	version("9.9.7")
	t.Setenv("XO_GATE_NEED_RELEASE_TAG", "prev")
	if _, ok, err := deprecateBaseTag(dir); ok || err == nil || !strings.Contains(err.Error(), "no tag v9.9.7") {
		t.Errorf("no release tag at all, public gate: got %v %v, want an error naming v9.9.7 (never a skip)", ok, err)
	}
	git("tag", "v9.9.7")
	version("9.9.8")
	git("tag", "v9.9.8")
	version("9.9.9")
	// the cut's window: v9.9.9 not on the mirror yet
	if tag, ok, err := deprecateBaseTag(dir); tag != "v9.9.8" || !ok || err != nil {
		t.Errorf("public gate, v9.9.9 not pushed: got %q %v %v, want v9.9.8 true nil", tag, ok, err)
	}
	t.Setenv("XO_GATE_NEED_RELEASE_TAG", "1")
	if _, ok, err := deprecateBaseTag(dir); ok || err == nil || !strings.Contains(err.Error(), "no tag v9.9.9") {
		t.Errorf("private gate, v9.9.9 missing: got %v %v, want an error naming v9.9.9", ok, err)
	}
	t.Setenv("XO_GATE_NEED_RELEASE_TAG", "prev")
	git("tag", "v9.9.9")
	if tag, ok, err := deprecateBaseTag(dir); tag != "v9.9.9" || !ok || err != nil {
		t.Errorf("public gate, tag pushed: got %q %v %v, want v9.9.9 true nil", tag, ok, err)
	}
}
