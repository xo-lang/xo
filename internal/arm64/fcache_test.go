package arm64

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestBackendCacheModuleFacts shares one per-function back-end cache
// (decision 0220 addendum stage B) between a C library build and a no C
// library build of one program (linux/arm64 assembly, either first):
// each build's text equals its generation with the cache off, and
// XO_BACKEND_CACHE=verify passes. A function's cached text must not
// depend on facts of the module it was generated in (2026-10-17: weak_ref
// wrote `.weak __errno_location` only when the module did not define it,
// so a libc build's entries gave a no-libc build `.weak` lines; and
// c_sym_addr's direct or GOT address depends on nolibc, now in the key).
func TestBackendCacheModuleFacts(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "llvm", "testdata", "golden", "arith"))
	if err != nil {
		t.Fatal(err)
	}
	asm := func(t *testing.T, cache string, env ...string) (string, error) {
		cmd := testtmp.Guard(exec.Command(xo, "asm", "--backend=arm64", "--targets=linux/arm64", "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		out, err := cmd.Output()
		return string(out), err
	}
	for _, order := range [][2]string{{"0", "1"}, {"1", "0"}} {
		t.Run("nolibc"+order[0]+"_then_"+order[1], func(t *testing.T) {
			cache, err := testtmp.Dir("xo-fcache-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(cache)
			for _, nl := range order {
				want, err := asm(t, cache, "XO_NOLIBC="+nl, "XO_BACKEND_CACHE=off")
				if err != nil {
					t.Fatalf("XO_NOLIBC=%s, cache off: %v", nl, err)
				}
				got, err := asm(t, cache, "XO_NOLIBC="+nl, "XO_BACKEND_CACHE=on")
				if err != nil {
					t.Fatalf("XO_NOLIBC=%s: %v", nl, err)
				}
				if got != want {
					t.Errorf("XO_NOLIBC=%s: the cached text differs from the generation with the cache off", nl)
				}
				if _, err := asm(t, cache, "XO_NOLIBC="+nl, "XO_BACKEND_CACHE=verify"); err != nil {
					t.Errorf("XO_NOLIBC=%s: XO_BACKEND_CACHE=verify: %v", nl, err)
				}
			}
		})
	}
}

// TestBackendCacheEditIdentity is the edit loop's invariant (decision
// 0220 addendum stage D): a build through a warm back-end cache is the
// same file as a full build of the same source. One program of 300
// functions (enough for the per-function caches) and one cache directory:
// a first build, a second, an edit of one function's constant, a
// statement added to it, and the revert; after each, the cached build's
// binary must equal the binary of XO_BACKEND_CACHE=off, for the host, for
// linux/arm64 (an ELF with DWARF: a decoded function that lost its
// inline sites changed only that, 2026-10-18), and for linux/amd64,
// darwin/amd64 and windows/amd64 (the amd64 backend's caches, 2026-10-26). XO_BACKEND_CACHE=on is
// set, since a gate may export off (scripts/gate.sh).
func TestBackendCacheEditIdentity(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-editid-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	gen := func(k int, stmt bool) string {
		var b strings.Builder
		for i := 0; i < 300; i++ {
			fmt.Fprintf(&b, "fn f%d(x: Int) -> Int {\n", i)
			if i == 150 && stmt {
				b.WriteString("  if x == 12345 {\n    return 1\n  }\n")
			}
			mul := 3
			if i == 150 {
				mul = k
			}
			if i == 299 {
				fmt.Fprintf(&b, "  x * %d\n}\n\n", mul)
				continue
			}
			fmt.Fprintf(&b, "  if x > %d {\n    f%d(x - 1) + %d\n  } else {\n    x * %d\n  }\n}\n\n", i, i+1, i, mul)
		}
		// Float constants: the reference counting entries keep them by
		// their bits (rc cache v8; before, such a function was never cached)
		b.WriteString("fn scale(x: Int) -> Float {\n  Float(x) * 0.1 + 2.5e-300 - 1.5\n}\n\n")
		b.WriteString("fn main(os: Os) {\n  os.stdio.println(\"${f0(400)} ${scale(7)}\")\n}\n")
		return b.String()
	}
	build := func(t *testing.T, name, target string, env ...string) ([]byte, string) {
		// the same file name in both directories: a Mach-O signature names it
		// a cross build's name as given (a windows target's .exe added
		// below), the host's with its .exe on Windows
		pname := progExe
		if target != "" {
			pname = "prog"
		}
		out := filepath.Join(work, name, strings.ReplaceAll(target, "/", "-"), pname)
		backend := "--backend=arm64"
		if strings.HasSuffix(target, "/amd64") {
			backend = "--backend=amd64"
		}
		args := []string{"build", backend, "--phase-times", "-o", out}
		if target != "" {
			args = append(args, "--targets="+target)
		}
		cmd := testtmp.Guard(exec.Command(xo, append(args, ".")...))
		cmd.Dir = src
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, log)
		}
		if strings.HasPrefix(target, "windows/") {
			out += ".exe" // a PE build adds it
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	// "cache functions 312/320 reused": some read from the cache
	reused := func(log, what string) bool {
		m := regexp.MustCompile(`cache ` + what + ` (\d+)/\d+ reused`).FindStringSubmatch(log)
		return m != nil && m[1] != "0"
	}
	for _, s := range []struct {
		name string
		k    int
		stmt bool
	}{{"first", 3, false}, {"again", 3, false}, {"edit", 5, false}, {"statement", 5, true}, {"revert", 3, false}} {
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(gen(s.k, s.stmt)), 0o644); err != nil {
			t.Fatal(err)
		}
		// the amd64 backend's per-function and part caches too (2026-10-26):
		// an x86 ELF, an x86_64 Mach-O and a PE, cross built here (the PE's
		// since 2026-10-27: its entries carry the C functions' thunks)
		for _, target := range []string{"", "linux/arm64", "linux/amd64", "darwin/amd64", "windows/amd64"} {
			on, log := build(t, "on", target, "XO_BACKEND_CACHE=on")
			off, _ := build(t, "off", target, "XO_BACKEND_CACHE=off")
			if !bytes.Equal(on, off) {
				t.Errorf("%s %s: the build through the cache differs from the build with XO_BACKEND_CACHE=off", s.name, target)
			}
			// the front end cache (decision 0220 addendum stage 2): bodies
			// replayed from the second build on
			if s.name != "first" && !regexp.MustCompile(`cache fe [1-9]\d*/\d+ bodies`).MatchString(log) {
				t.Errorf("%s %s: no function body read from the front end cache:\n%s", s.name, target, log)
			}
			if s.name != "first" && (!reused(log, "rc") || !reused(log, "functions")) {
				t.Errorf("%s %s: no function read from the cache, so the test compares nothing:\n%s", s.name, target, log)
			}
			// from the third build on (the parts are in the target's pack
			// only, written by the second), an unchanged part is read
			// whole (stage D 2e) and the edited function's is generated
			if s.name != "first" && s.name != "again" && !reused(log, "parts") {
				t.Errorf("%s %s: no part read from the cache, so the part cache is not tested:\n%s", s.name, target, log)
			}
			// from the third build on, functions whose inlining is read
			// from the cache are never decoded (stage D 2b)
			if s.name != "first" && s.name != "again" && !regexp.MustCompile(`cache rc [1-9]\d*/\d+ undecoded`).MatchString(log) {
				t.Errorf("%s %s: no function left undecoded, so the lazy path is not tested:\n%s", s.name, target, log)
			}
		}
		if s.name == "edit" {
			// the third build of each target wrote its pack (decision
			// 0220 addendum stage D 2d; the first two only count, 2026-10-21);
			// without the loose entries the next build must still reuse
			// functions, from the packs
			segs, _ := filepath.Glob(filepath.Join(work, "cache", "packs", "*", "*", "*", "[psz]-*"))
			if len(segs) < 4 {
				t.Fatalf("after the third builds: %d pack segments, want at least rc and fn for each target", len(segs))
			}
			for _, kind := range []string{"rc", "inl", "fn", "sum", "part", "fe"} {
				if err := os.RemoveAll(filepath.Join(work, "cache", kind)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// TestBackendCacheCalleeSummary: a caller's code reads its callee's
// result bounds (compiler/ssa retle.xo: the result is at most a
// parameter), so the function cache keys them. A caller whose bounds
// check is proved by `i < n` for the n that trim_end(b, b.len()) returns
// has none; when an edit widens trim_end's result the cached caller must
// be generated again and the check is back, and a build through the
// cache equals one with XO_BACKEND_CACHE=off after every step, also from
// the third build on, when both functions are left undecoded and read
// their bounds from their body facts (2026-10-25).
func TestBackendCacheCalleeSummary(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-retle-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	gen := func(widen bool) string {
		var b strings.Builder
		for i := 0; i < 300; i++ {
			fmt.Fprintf(&b, "fn f%d(x: Int) -> Int {\n", i)
			if i == 299 {
				b.WriteString("  x * 3\n}\n\n")
				continue
			}
			fmt.Fprintf(&b, "  if x > %d {\n    f%d(x - 1) + %d\n  } else {\n    x * 3\n  }\n}\n\n", i, i+1, i)
		}
		ret := "n"
		if widen {
			ret = "n + 1"
		}
		fmt.Fprintf(&b, "fn trim_end(b: Bytes, hi: Int) -> Int {\n  var n = hi\n  while n > 0 && b[n - 1] == 32 {\n    n -= 1\n  }\n  %s\n}\n\n", ret)
		b.WriteString("fn first_nonspace(b: Bytes) -> Int {\n  let n = trim_end(b, b.len())\n  var i = 0\n  var c = 0\n  while i < n {\n    c += Int(b[i])\n    i += 1\n  }\n  c\n}\n\n")
		b.WriteString("fn main(os: Os) {\n  os.stdio.println(\"${f0(400)} ${first_nonspace(\"ab  \".bytes())}\")\n}\n")
		return b.String()
	}
	asm := func(t *testing.T, mode string) string {
		cmd := testtmp.Guard(exec.Command(xo, "asm", "--backend=arm64", "--targets=linux/arm64", "."))
		cmd.Dir = src
		// trim_end stays a call (inlined, its loop would carry the proof)
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE="+mode, "XO_INLINE_DENY=trim_end")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("XO_BACKEND_CACHE=%s: %v", mode, err)
		}
		return string(out)
	}
	// the text of function first_nonspace: its label to the next function
	fn := func(t *testing.T, text string) string {
		i := strings.Index(text, "first__nonspace:")
		if i < 0 {
			t.Fatalf("no first_nonspace in the assembly")
		}
		j := strings.Index(text[i:], ".cfi_endproc")
		if j < 0 {
			t.Fatalf("no end of first_nonspace in the assembly")
		}
		return text[i : i+j]
	}
	for _, s := range []struct {
		name  string
		widen bool
	}{{"first", false}, {"again", false}, {"third", false}, {"widen", true}, {"revert", false}} {
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(gen(s.widen)), 0o644); err != nil {
			t.Fatal(err)
		}
		on := asm(t, "on")
		off := asm(t, "off")
		if on != off {
			t.Errorf("%s: the build through the cache differs from the build with XO_BACKEND_CACHE=off", s.name)
		}
		checks := strings.Count(fn(t, off), "b.hs")
		if s.widen && checks == 0 {
			t.Errorf("%s: trim_end's result n + 1 is past the length, and first_nonspace has no bounds check", s.name)
		}
		if !s.widen && checks != 0 {
			t.Errorf("%s: first_nonspace has %d bounds checks, though n is at most b.len()", s.name, checks)
		}
	}
}

// TestFrontCacheInterfaceEdits: the front end cache (decision 0220
// addendum stage 2) keys a body by its module's interface, so an edit of
// a struct's field, of a callee's signature, or of a constant's value
// misses the bodies that use them, and the binary is the same file as a
// build with XO_BACKEND_CACHE=off after each edit; an edit inside one
// body leaves the others read from the cache, also when the edited body
// is early in the build and makes a type no other body has (an entry
// holds no state of the builder, decision 0271: before, every later body
// missed).
func TestFrontCacheInterfaceEdits(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fecache-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	type variant struct {
		name, field, sig, call, konst, body, g0 string
	}
	base := variant{"first", "", "x: Int", "callee(n)", "3", "n * 2", ""}
	gen := func(v variant) string {
		var b strings.Builder
		fmt.Fprintf(&b, "struct P {\n  a: Int\n%s}\n\nconst K = %s\n\n", v.field, v.konst)
		fmt.Fprintf(&b, "fn callee(%s) -> Int {\n  x + K\n}\n\n", v.sig)
		b.WriteString("fn use_p(p: P) -> Int {\n  p.a + 1\n}\n\n")
		fmt.Fprintf(&b, "fn use_callee(n: Int) -> Int {\n  %s\n}\n\n", v.call)
		fmt.Fprintf(&b, "fn body_only(n: Int) -> Int {\n  %s\n}\n\n", v.body)
		// generic instances: the first use makes pick[Int], the second
		// reuses it and is recorded
		b.WriteString("fn pick[T](a: T, b: T, first: Bool) -> T {\n  if first { a } else { b }\n}\n\n")
		b.WriteString("fn gen_a(n: Int) -> Int {\n  pick(n, 1, true)\n}\n\n")
		b.WriteString("fn gen_b(n: Int) -> Int {\n  pick(n, 2, false)\n}\n\n")
		// a contract wraps its body (Job.Inner): never replayed
		b.WriteString("fn checked(n: Int) -> Int\n  requires n > 0\n  ensures result > n\n{\n  n + 1\n}\n\n")
		for i := 0; i < 40; i++ {
			if i == 0 && v.g0 != "" {
				fmt.Fprintf(&b, "fn g0(x: Int) -> Int {\n  %s\n}\n\n", v.g0)
				continue
			}
			fmt.Fprintf(&b, "fn g%d(x: Int) -> Int {\n  x + %d\n}\n\n", i, i)
		}
		b.WriteString("fn main(os: Os) {\n  var s = 0\n")
		for i := 0; i < 40; i++ {
			fmt.Fprintf(&b, "  s = s + g%d(s)\n", i)
		}
		b.WriteString("  os.stdio.println(\"${s} ${use_p(P{a: 4})} ${use_callee(5)} ${body_only(6)} ${checked(7)} ${gen_a(8)} ${gen_b(9)}\")\n}\n")
		return b.String()
	}
	build := func(t *testing.T, name string, env ...string) ([]byte, string) {
		out := filepath.Join(work, name, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = src
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	hits := func(log string) (int, int) {
		m := regexp.MustCompile(`cache fe (\d+)/(\d+) bodies`).FindStringSubmatch(log)
		if m == nil {
			return -1, -1
		}
		h, _ := strconv.Atoi(m[1])
		n, _ := strconv.Atoi(m[2])
		return h, n
	}
	steps := []struct {
		v variant
		// all of the program's own bodies hit (want "all"), some (the
		// edited one missed: "some"), or the runtime's only ("std")
		want string
	}{
		{base, ""},
		{variant{"again", "", "x: Int", "callee(n)", "3", "n * 2", ""}, "all"},
		{variant{"body", "", "x: Int", "callee(n)", "3", "n * 3", ""}, "some"},
		// the first body built after main makes a tuple type no other
		// body has (one line, so no other body moves): the bodies built
		// after it still hit
		{variant{"newtype", "", "x: Int", "callee(n)", "3", "n * 3", "(x, true, \"g\").0"}, "some"},
		{variant{"field", "  b: Int = 0\n", "x: Int", "callee(n)", "3", "n * 3", ""}, "std"},
		{variant{"signature", "  b: Int = 0\n", "x: Int, y: Int", "callee(n, 1)", "3", "n * 3", ""}, "std"},
		{variant{"const", "  b: Int = 0\n", "x: Int, y: Int", "callee(n, 1)", "4", "n * 3", ""}, "std"},
	}
	var full int
	for _, s := range steps {
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(gen(s.v)), 0o644); err != nil {
			t.Fatal(err)
		}
		// XO_FE_STATS names why a body was not recorded (stderr only)
		on, log := build(t, "on", "XO_BACKEND_CACHE=on", "XO_FE_STATS=1")
		off, _ := build(t, "off", "XO_BACKEND_CACHE=off")
		if !bytes.Equal(on, off) {
			t.Errorf("%s: the build through the front end cache differs from the build with XO_BACKEND_CACHE=off", s.v.name)
		}
		// verify builds every body and fails the build on a difference
		build(t, "verify", "XO_BACKEND_CACHE=verify")
		h, n := hits(log)
		if h < 0 {
			t.Fatalf("%s: no front end cache line:\n%s", s.v.name, log)
		}
		switch s.want {
		case "all":
			full = h
			// a body that makes a new generic instance is never recorded
			// (fecache.xo, skip.gen): gen_a and the runtime's (7 before
			// 4345e67cc5, 8 after: crashbundle.prune's sort). Those are
			// by design; any other miss beyond checked's (a contract,
			// skip.queue) and one more is a lost entry. A fixed n-8 failed
			// once the runtime grew one such body (task #850).
			gen := feStat(log, "skip.gen")
			if gen > 16 {
				t.Errorf("%s: %d bodies made a new generic instance, want at most 16 (instances no longer found by key?)\n%s", s.v.name, gen, log)
			}
			if h < n-gen-2 {
				t.Errorf("%s: %d of %d bodies from the cache, want at least %d (all but the %d that made a generic instance and 2)\n%s", s.v.name, h, n, n-gen-2, gen, log)
			}
		case "some":
			if h >= full || h < full-8 {
				t.Errorf("%s: %d bodies from the cache, want a few fewer than %d (the edited body and those after it in its file)", s.v.name, h, full)
			}
		case "std":
			// the module's interface changed: none of its bodies hit (at
			// least the 40 g functions)
			if h > full-40 {
				t.Errorf("%s: %d bodies from the cache, want at most %d (every body of the edited module missed)", s.v.name, h, full-40)
			}
		}
	}
}

// TestModuleCheckDiagnostics: a module whose check comes from the module
// check cache (decision 0220 addendum stage 2) reports the diagnostics of
// its last full check, so `xo build --json` prints the same object warm
// as cold, warning included, and after an edit of the module (checked
// again) the new ones.
func TestModuleCheckDiagnostics(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkcache-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	gen := func(k int) string {
		return fmt.Sprintf(`enum Shape {
  Circle(r: Int)
  Rect(w: Int, h: Int)
  Empty
}

fn area(s: Shape) -> Int {
  match s {
    Circle(r) => r * r * %d
    _ => 0
  }
}

fn main(os: Os) {
  os.stdio.println("${area(Shape.Circle(r: 2))} ${area(Shape.Empty)}")
}
`, k)
	}
	build := func(t *testing.T) (string, string) {
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--json", "--phase-times", "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = src
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_CHK_CACHE=1")
		var out, errb bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errb
		if err := cmd.Run(); err != nil {
			t.Fatalf("build: %v\n%s\n%s", err, out.String(), errb.String())
		}
		return out.String(), errb.String()
	}
	skipped := func(log string) bool {
		return regexp.MustCompile(`cache chk [1-9]\d*/\d+ modules`).MatchString(log)
	}
	for _, s := range []struct {
		name string
		k    int
		hit  bool
	}{{"cold", 3, false}, {"warm", 3, true}, {"edit", 4, false}, {"again", 4, true}} {
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(gen(s.k)), 0o644); err != nil {
			t.Fatal(err)
		}
		got, log := build(t)
		if skipped(log) != s.hit {
			t.Errorf("%s: module skipped %v, want %v:\n%s", s.name, skipped(log), s.hit, log)
		}
		if !strings.Contains(got, `"XO0305"`) {
			t.Errorf("%s: the warning is missing:\n%s", s.name, got)
		}
		cold := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--json", "-o", filepath.Join(work, "prog-off"), "."))
		cold.Dir = src
		cold.Env = append(os.Environ(), "XO_BACKEND_CACHE=off")
		want, err := cold.Output()
		if err != nil {
			t.Fatal(err)
		}
		// the binaries' paths differ; the diagnostics must not
		norm := func(s string) string {
			return regexp.MustCompile(`"binaries": \{[^}]*\}`).ReplaceAllString(s, "")
		}
		if norm(got) != norm(string(want)) {
			t.Errorf("%s: the JSON through the cache differs from the cache-off build's:\n%s\nwant:\n%s", s.name, got, want)
		}
	}
	// verify checks every module and fails on an entry that differs
	var entries []string
	filepath.WalkDir(filepath.Join(work, "cache", "chk"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			entries = append(entries, p)
		}
		return nil
	})
	if len(entries) == 0 {
		t.Fatal("no chk entries stored")
	}
	verify := func() ([]byte, error) {
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = src
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=verify", "XO_CHK_CACHE=1")
		return cmd.CombinedOutput()
	}
	if log, err := verify(); err != nil {
		t.Fatalf("verify: %v\n%s", err, log)
	}
	for _, e := range entries {
		f, err := os.OpenFile(e, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString("x")
		f.Close()
	}
	if log, err := verify(); err == nil || !strings.Contains(string(log), "modules' check differs") {
		t.Errorf("verify with changed entries: %v, want the module mismatch:\n%s", err, log)
	}
}

// TestFrontCacheAbsentHelper: a body's entry records the function names
// it looked for and did not find (decision 0271 step 1a). fb removes from
// a Map[Str, Bytes], which lowers to Map[Str, Str] with a Bytes? result:
// alone, its helper is xo.map.remove[Map[Str, Str]]; after fa (a
// Map[Str, Str] with a Str? result) has that name, fb's helper takes a
// result suffix. fb's entry from the first build must not commit into the
// second, where the name is fa's other function: the binary is the same
// file as a build with XO_BACKEND_CACHE=off, and verify is clean.
func TestFrontCacheAbsentHelper(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feabsent-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	funcs := "fn fb(n: Int) -> Int {\n  var m: Map[Str, Bytes] = {}\n  m[\"a\"] = b\"xy\"\n  let v = m.remove(\"a\") ?? b\"\"\n  v.len() + n\n}\n\n" +
		"fn fa(n: Int) -> Int {\n  var m: Map[Str, Str] = {}\n  m[\"a\"] = \"xyz\"\n  let v = m.remove(\"a\") ?? \"\"\n  v.len() + n\n}\n\n"
	build := func(name string, env ...string) []byte {
		out := filepath.Join(work, name, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = src
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, body := range []string{"os.stdio.println(\"${fb(1)}\")", "os.stdio.println(\"${fa(1)} ${fb(1)}\")"} {
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(funcs+"fn main(os: Os) {\n  "+body+"\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// the first build after the edit commits the entries of the last
		on := build("on", "XO_BACKEND_CACHE=on")
		off := build("off", "XO_BACKEND_CACHE=off")
		if !bytes.Equal(on, off) {
			t.Errorf("%q: the build through the front end cache differs from the build with XO_BACKEND_CACHE=off", body)
		}
		build("verify", "XO_BACKEND_CACHE=verify")
	}
}

// stdTestModules: the --std-module arguments of std's modules with tests
// under stdDir, std/NAME for a module whose name std/native has too (a
// bare cbor is ambiguous beside native/cbor:
// gotchas/std-module-name-ambiguous-with-native.md).
func stdTestModules(stdDir string) []string {
	var mods []string
	filepath.WalkDir(stdDir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, "_test.xo") && !strings.Contains(p, string(filepath.Separator)+"testdata"+string(filepath.Separator)) {
			rel, _ := filepath.Rel(stdDir, p)
			mods = append(mods, strings.TrimSuffix(filepath.ToSlash(rel), "_test.xo"))
		}
		return nil
	})
	has := map[string]bool{}
	for _, m := range mods {
		has[m] = true
	}
	for i, m := range mods {
		if has["native/"+m] {
			mods[i] = "std/" + m
		}
	}
	return mods
}

// TestStdTestModulesDisambiguates: std/cbor_test.xo beside
// std/native/cbor_test.xo is std/cbor (TestFrontCacheAcrossPrograms ran
// --std-module=cbor, an error, from dfbc2a379 to this fix).
func TestStdTestModulesDisambiguates(t *testing.T) {
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	mods := stdTestModules(filepath.Join(root, "std"))
	got := map[string]bool{}
	for _, m := range mods {
		got[m] = true
	}
	if !got["std/cbor"] || got["cbor"] || !got["native/cbor"] {
		t.Errorf("stdTestModules: want std/cbor and native/cbor, no bare cbor; got %v", mods)
	}
	if !got["base64"] {
		t.Errorf("stdTestModules: want base64 as it is; got %v", mods)
	}
}

// TestFrontCacheAcrossPrograms: front end cache entries are shared by
// every program built with one cache (a std body's key does not name the
// program), so an entry recorded while building one program commits into
// another. The golden and run programs are built into a shared cache by 8
// builds at once (as `xo dev goldens -j 8` does), then again one at a time
// in three other orders (each program now after others' entries) and with
// the cache off, to one output path per program: each binary must be the
// same file. Every program with XO_SELFHOST_TIER=full, else a sample. The
// std modules with tests run their tests (xo test --std-module) among
// them, each pass of each order: a std module under test is the build's
// root, so its functions are named as main's (2026-10-20: a std body
// recorded there called "svc" for stop.svc in other builds).
func TestFrontCacheAcrossPrograms(t *testing.T) {
	// its own work and cache directories: beside the other tests
	// (lead, 2026-10-26: run alone, it was the full tier's serial time)
	t.Parallel()
	// the shared cache, kept once at the first mismatch (task #1992)
	var cacheKept sync.Once
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fexprog-")
	if err != nil {
		t.Fatal(err)
	}
	// a cleanup, not a defer: the orders below are parallel subtests,
	// which run after this function returns, so a deferred removal ran
	// before them, deleted the first pass's cache and owner.pid, and left
	// the 2 GB the orders wrote for no one to remove (2026-11-06, host 1)
	t.Cleanup(func() { os.RemoveAll(work) })
	runs, err := filepath.Glob(filepath.Join("testdata", "run", "*"))
	if err != nil {
		t.Fatal(err)
	}
	all := append(goldenDirs(t), runs...)
	// XO_FCACHE_FORCE=NAME,... (task #2080) adds those programs to the
	// sample: the every 6th sample is by index, so one golden added before
	// a program moves it in or out (native_sql, #1992's program, was index
	// 630 at 2ef3a8308b and 631 a day later, outside the sample)
	force := map[string]bool{}
	for _, n := range strings.Split(os.Getenv("XO_FCACHE_FORCE"), ",") {
		if n = strings.TrimSpace(n); n != "" {
			force[n] = true
		}
	}
	var dirs []string
	for i, d := range all {
		if _, err := os.Stat(filepath.Join(d, "main.xo")); err != nil {
			continue
		}
		if os.Getenv("XO_SELFHOST_TIER") == "full" || i%6 == 0 || force[filepath.Base(d)] {
			delete(force, filepath.Base(d))
			dirs = append(dirs, d)
		}
	}
	if len(force) > 0 {
		t.Fatalf("XO_FCACHE_FORCE names programs that are not here: %v", force)
	}
	// XO_TEST_WARM_XO (scripts/gate.sh warm, decision 0275): the first
	// pass builds with that xo (the parent commit's), so the orders read
	// entries an earlier xo wrote, as a cache keyed on the code generation
	// key shares them across xo builds
	warm := os.Getenv("XO_TEST_WARM_XO")
	if warm == "" {
		warm = xo
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range stdTestModules(filepath.Join(root, "std")) {
		dirs = append(dirs, "std:"+m)
	}
	// XO_FCACHE_SHARD=K/N (task #2070): every Nth program from the Kth, so
	// public CI's arm64 rest parts each run a share (scripts/gate.sh
	// ARM64_SPREAD); alone it spanned 46 of rest part 3's 57 test minutes
	// in full.yml run 48966459043. Each shard checks the same property on
	// a cache its own programs share.
	if dirs, err = progShard(dirs, "XO_FCACHE_SHARD", os.Getenv("XO_FCACHE_SHARD")); err != nil {
		t.Fatal(err)
	}
	// sh names the shard in each failure line, so a hit points at its
	// programs (xo-lang-1, task #1992's flake)
	sh := ""
	if s := os.Getenv("XO_FCACHE_SHARD"); s != "" {
		t.Logf("XO_FCACHE_SHARD=%s: %d programs", s, len(dirs))
		sh = "shard " + s + ", "
	}
	buildWith := func(bin string, pass string, i int, dir string, env ...string) ([]byte, error) {
		if m, ok := strings.CutPrefix(dir, "std:"); ok {
			// a std module's tests, on that xo's own std (bin/../std): they
			// must pass (no binary to compare). --timeout=10m: the first
			// pass runs 8 of these at once beside the other tests, and a
			// slow std test passed 60 s of real time there (task #1466,
			// ctier b965fea273 on host 3: brotli's quality sweep and png's
			// TestWriteRGBA "did not finish within 1m0s", so the parent
			// failed while its three orders passed); 10m still ends a hang
			std := filepath.Join(filepath.Dir(filepath.Dir(bin)), "std")
			cmd := testtmp.Guard(exec.Command(bin, "test", "--std-module="+m, "--backend=arm64", "--timeout=10m"))
			cmd.Dir = root
			// XO_TEST_GUARDS=off (task #2078): the modules' scaling guards
			// (testing.growth) answer 0.0, as their timing under the first
			// pass's 8 jobs is not this test's: std:base32's measured 77.3
			// (limit 24) on host 4 in ctier 8479eb1c73, failing the parent
			// while its three orders passed
			cmd.Env = append(append(os.Environ(), "XO_STD="+std, "PWD="+root, "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_TEST_GUARDS=off"), env...)
			if log, err := cmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("%v\n%s", err, log)
			}
			return nil, nil
		}
		// an output path per pass (the orders run at once) and program
		out := filepath.Join(work, "out", pass, strconv.Itoa(i), progExe)
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(bin, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("%v\n%s", err, log)
		}
		return os.ReadFile(out)
	}
	// the first pass: 8 builds at once
	next := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first []string
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				if _, err := buildWith(warm, "first", i, dirs[i], "XO_BACKEND_CACHE=on"); err != nil {
					mu.Lock()
					first = append(first, fmt.Sprintf("%s: %v", filepath.Base(dirs[i]), err))
					mu.Unlock()
				}
			}
		}()
	}
	for i := range dirs {
		next <- i
	}
	close(next)
	wg.Wait()
	for _, f := range first {
		t.Errorf("%sfirst pass: %s", sh, f)
	}
	n := len(dirs)
	orders := [][]int{{}, {}, {}}
	for i := 0; i < n; i++ {
		orders[0] = append(orders[0], n-1-i)
		orders[2] = append(orders[2], (i+n/2)%n)
	}
	for i := 1; i < n; i += 2 {
		orders[1] = append(orders[1], i)
	}
	for i := 0; i < n; i += 2 {
		orders[1] = append(orders[1], i)
	}
	// the three orders at once on the shared cache (lead, 2026-10-30: one
	// after the other they were the full tier's arm64 step's longest
	// test, 560 s): each order is still one program after another, and
	// each program now also after the other orders' entries, which the
	// property covers (an entry is the same whichever build recorded it)
	for k, order := range orders {
		k, order := k, order
		k0 := k
		t.Run("order"+strconv.Itoa(k), func(t *testing.T) {
			t.Parallel()
			pass := "order" + strconv.Itoa(k)
			for _, i := range order {
				d := dirs[i]
				on, err := buildWith(xo, pass, i, d, "XO_BACKEND_CACHE=on")
				if err != nil {
					t.Errorf("%sorder %d, %s through the cache: %v", sh, k, filepath.Base(d), err)
					continue
				}
				off, err := buildWith(xo, pass, i, d, "XO_BACKEND_CACHE=off")
				if err != nil {
					t.Fatalf("%s%s: %v", sh, filepath.Base(d), err)
				}
				if !bytes.Equal(on, off) {
					// which kind of difference (task #1992, public CI
					// 2026-12-11, not seen on the offload hosts): a second
					// cache-off build that differs from the first is
					// nondeterministic code generation; one that matches
					// while a second cached build still differs is a stale
					// or wrong cache entry
					again := func(env string) string {
						b, err := buildWith(xo, pass, i, d, env)
						switch {
						case err != nil:
							return "failed: " + err.Error()
						case bytes.Equal(b, on):
							return "same as the cached build"
						case bytes.Equal(b, off):
							return "same as the cache-off build"
						}
						return "differs from both: " + warmDiff(b, off)
					}
					off2 := again("XO_BACKEND_CACHE=off")
					on2 := again("XO_BACKEND_CACHE=on")
					// the first function whose code differs, dumped (XO_DUMP_FN:
					// its SSA and MIR) from a cached and a cache-off build,
					// kept beside the binaries (task #1992: sql.date_time's
					// landing pads chained differently, a replayed body's
					// block order suspected)
					if k := os.Getenv("XO_WARMSEQ_KEEP"); k != "" {
						if fn := firstDiffFunc(on, off); fn != "" {
							kd := filepath.Join(k, "fcache-order"+strconv.Itoa(k0)+"-"+filepath.Base(d))
							for _, m := range []string{"on", "off"} {
								dd := filepath.Join(kd, "dump-"+m)
								os.MkdirAll(dd, 0o755)
								buildWith(xo, pass, i, d, "XO_BACKEND_CACHE="+m, "XO_DUMP_FN="+fn, "XO_DUMP_DIR="+dd)
							}
						}
					}
					// and a verify build on the same shared cache, last (it may rewrite
					// entries): every layer
					// recomputed, the one whose entry differs named (task
					// #1992: the cached body's landing pads are ordered
					// differently; which layer handed it over)
					kept := keepWarmDiff("fcache-order"+strconv.Itoa(k)+"-"+filepath.Base(d), on, off) + keepWarmCache(&cacheKept, "fcache-cache", filepath.Join(work, "cache"))
					ver := again("XO_BACKEND_CACHE=verify")
					t.Errorf("%sorder %d, %s: the build through the shared cache differs from the build with XO_BACKEND_CACHE=off: %s%s; a second cache-off build: %s; a second cached build: %s; a verify build: %s", sh, k, filepath.Base(d), warmDiff(on, off), kept, off2, on2, ver)
				}
			}
		})
	}
}

// TestFrontCacheOneWayFlags guards the entry format: a body that sets one
// of the builder's one-way flags (uses_net here, need_conc alike) records
// the set, even when the recording builder had the flag already (decision
// 0271 step 1a). b dials, and so did a before it; after an edit a no
// longer dials, and the binary is the same file as a build with
// XO_BACKEND_CACHE=off, and verify is clean. A serial build passed this
// before the fix too (the commit's declares mark the network's modules,
// and the task scan sets need_conc before any body): the masking broke
// bodies recorded in other builders (step 2's prebuild).
func TestFrontCacheOneWayFlags(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feflags-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	dial := "match net.dial(\"127.0.0.1:1\") {\n    Ok(_) => 1\n    Err(_) => 0\n  }"
	gen := func(a string) string {
		return "fn a(net: Net) -> Int {\n  " + a + "\n}\n\nfn b(net: Net) -> Int {\n  " + dial + "\n}\n\n" +
			"fn main(os: Os) {\n  os.stdio.println(\"${a(os.net)} ${b(os.net)}\")\n}\n"
	}
	build := func(name string, env ...string) []byte {
		out := filepath.Join(work, name, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = src
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for i, a := range []string{dial, "0"} {
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(gen(a)), 0o644); err != nil {
			t.Fatal(err)
		}
		// the first build after the edit commits the entries of the last
		on := build("on", "XO_BACKEND_CACHE=on")
		off := build("off", "XO_BACKEND_CACHE=off")
		if !bytes.Equal(on, off) {
			t.Errorf("step %d: the build through the front end cache differs from the build with XO_BACKEND_CACHE=off", i)
		}
		build("verify", "XO_BACKEND_CACHE=verify")
	}
}

// TestFrontCacheStamps: a body that reads a stamped constant (--stamp,
// decision 0264) is keyed by the stamp, so a second build with another
// value in the same cache prints the new value (the front end cache keyed
// it by the source text alone and replayed the first value; a seed's
// `xo version` once named another build's commit). Native and LLVM.
func TestFrontCacheStamps(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-festamp-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := "const VERSION: Str = \"dev\"\n\nfn line() -> Str { \"version ${VERSION}\" }\n\nfn main(os: Os) {\n  os.stdio.println(line())\n}\n"
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"arm64", "llvm"} {
		for _, v := range []string{"one", "two", "one"} {
			out := filepath.Join(work, backend, v, progExe)
			cmd := testtmp.Guard(exec.Command(xo, "build", "--backend="+backend, "--stamp", "VERSION="+v, "-o", out, "."))
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"))
			if log, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s %s: %v\n%s", backend, v, err, log)
			}
			got, err := testtmp.Guard(exec.Command(out)).Output()
			if err != nil {
				t.Fatalf("%s %s: run: %v", backend, v, err)
			}
			if want := "version " + v + "\n"; string(got) != want {
				t.Errorf("%s, --stamp VERSION=%s: printed %q, want %q", backend, v, got, want)
			}
		}
	}
}

// TestFrontCacheEntryDoesNotReplay: an entry whose checks pass and whose
// commit fails (XO_FE_BREAK forces it for one function) does not fail
// the build: the build is made again without the entry, with a warning
// naming it, and the binary is the cache-off build's
// (gotchas/fe-cache-entry-does-not-replay.md).
func TestFrontCacheEntryDoesNotReplay(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fenoreplay-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	dir := filepath.Join(work, "p")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "fn twice(x: Int) -> Int {\n  x * 2\n}\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${twice(21)}\")\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(work, progExe)
	build := func(env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	build("XO_BACKEND_CACHE=on")
	broken, log := build("XO_BACKEND_CACHE=on", "XO_FE_BREAK=twice")
	if !strings.Contains(log, "did not replay") || !strings.Contains(log, "(twice, recorded by xo ") {
		t.Fatalf("the build with a broken entry printed no warning naming it:\n%s", log)
	}
	if kept, _ := filepath.Glob(filepath.Join(work, "cache", "fe-bad", "*")); len(kept) != 1 {
		t.Fatalf("the broken entry was not kept under the cache's fe-bad: %v", kept)
	}
	off, _ := build("XO_BACKEND_CACHE=off")
	if !bytes.Equal(broken, off) {
		t.Fatal("the build made again without the broken entry differs from the build with XO_BACKEND_CACHE=off")
	}
	again, log := build("XO_BACKEND_CACHE=on")
	if strings.Contains(log, "did not replay") || !bytes.Equal(again, off) {
		t.Fatalf("the build after the fallback warned again or differs from the cache-off build:\n%s", log)
	}
}

// chkautoSlow: goldens TestModuleCheckAuto builds only under
// XO_SELFHOST_TIER=full or XO_CHKCACHE_SLOW=1 (scripts/gate.sh sets it
// when the branch changes std/sqlite, the compiler's C build and link
// code or the module check cache: chkcache_slow_files). native_sqlite
// took 137 of the test's 139 s alone on host 1 (cc on sqlite3.c in each
// of its builds, outside the cache the test checks; lead, 2026-11-24,
// task #854). native_sqlite_file and native_sqlite_math compile it too:
// native_sqlite_file, in the every 8th sample, was 93 of 1278 s of the
// test's program time on host 2 and its longest chain (task #1541,
// 2026-12-05; notes/xo-lang-2/gate-costs-2026-12-05.md).
var chkautoSlow = map[string]bool{"native_sqlite": true, "native_sqlite_file": true, "native_sqlite_math": true}

// chkautoSampled: whether TestModuleCheckAuto builds the golden NAME, the
// I-th of goldenDirs: every golden under the full tier, else every 8th
// and the fixed cases; a slow golden when (and only when) SLOW is "1".
func chkautoSampled(i int, name string, fixed map[string]bool, tier, slow string) bool {
	if tier == "full" {
		return true
	}
	// a slow golden runs whenever SLOW is "1", whatever its index: gate.sh
	// runs it alone for a std/sqlite change (-run .../^native_sqlite$),
	// and new goldens move its index off the every 8th sample (task
	// #874: an unpublished commit's gate built nothing and failed "skipped no module")
	if chkautoSlow[name] {
		return slow == "1"
	}
	return i%8 == 0 || fixed[name]
}

// chkautoLong: a program whose build compiles sqlite's C source (its
// main.xo names sqlite), the longest of TestModuleCheckAuto's chains.
func chkautoLong(dir string) bool {
	b, _ := os.ReadFile(filepath.Join(dir, "main.xo"))
	return bytes.Contains(b, []byte("sqlite"))
}

// chkautoShard: shard K of N of TestModuleCheckAuto's programs for
// XO_CHKAUTO_SHARD=K/N (every Nth from the Kth; task #1845: public CI's
// 4-core arm64 runner ran the test past go test's 2 h timeout in one
// job), or every program for "".
func chkautoShard(dirs []string, spec string) ([]string, error) {
	return progShard(dirs, "XO_CHKAUTO_SHARD", spec)
}

// progShard: shard K of N of dirs for the variable name set to spec K/N
// (every Nth from the Kth), or every dir for "": XO_CHKAUTO_SHARD, and
// XO_FCACHE_SHARD for TestFrontCacheAcrossPrograms (task #2070).
func progShard(dirs []string, name, spec string) ([]string, error) {
	if spec == "" {
		return dirs, nil
	}
	var k, n int
	var rest string
	if c, _ := fmt.Sscanf(spec, "%d/%d%s", &k, &n, &rest); c != 2 || n < 1 || k < 1 || k > n {
		return nil, fmt.Errorf("%s=%q: want K/N with 1 <= K <= N", name, spec)
	}
	var out []string
	for i, d := range dirs {
		if i%n == k-1 {
			out = append(out, d)
		}
	}
	return out, nil
}

// TestModuleCheckAuto: XO_CHK_CACHE=auto skips a module's check only when
// every body of it has a front end cache entry, so no pass misses a body
// built from source (gotchas/module-check-cache-skips-whole-program-
// passes.md). Each program (a sample of the goldens and os_tasks, whose
// task closure lost its error under XO_CHK_CACHE=1) is built twice in one
// cache with auto, and again after the front end cache's entries are
// removed (the modules are skipped and their bodies built from source:
// the fallback checks them again, with a warning); every build's binary
// is the cache-off build's.
func TestModuleCheckAuto(t *testing.T) {
	// its own work and cache directories: beside the other tests
	// (lead, 2026-10-26: run alone, it was the full tier's serial time)
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkauto-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	dirs := []string{filepath.Join(root, "internal", "llvm", "testdata", "golden", "os_tasks")}
	// fixed cases, whatever the sample below holds (every 8th golden: a
	// new golden moves it, and grpc_calls, whose owner body was built
	// from source in every warm build since b7b3b4abe, entered the sample
	// only when 59546c594 added one; task #584): a closure that reads a
	// generic instance made after its owner's body (grpc_calls), one
	// made before it in another program's build (tls_errors, task #574),
	// a handle type (websocket, #573) and a list drop function
	// (grpc_health_watch, #557)
	fixed := map[string]bool{"grpc_calls": true, "tls_errors": true, "websocket": true, "grpc_health_watch": true}
	for i, d := range goldenDirs(t) {
		if _, err := os.Stat(filepath.Join(d, "main.xo")); err == nil && chkautoSampled(i, filepath.Base(d), fixed, os.Getenv("XO_SELFHOST_TIER"), os.Getenv("XO_CHKCACHE_SLOW")) {
			dirs = append(dirs, d)
			delete(fixed, filepath.Base(d))
		} else if chkautoSlow[filepath.Base(d)] {
			t.Logf("%s: left to XO_SELFHOST_TIER=full or XO_CHKCACHE_SLOW=1 (task #854)", filepath.Base(d))
		}
	}
	for n := range fixed {
		t.Errorf("the fixed case %s is not a golden with a main.xo", n)
	}
	if dirs, err = chkautoShard(dirs, os.Getenv("XO_CHKAUTO_SHARD")); err != nil {
		t.Fatal(err)
	}
	if s := os.Getenv("XO_CHKAUTO_SHARD"); s != "" {
		t.Logf("XO_CHKAUTO_SHARD=%s: %d programs", s, len(dirs))
	}
	// the longest chains start first (task #1492): native_sqlite_file
	// (compiles sqlite's C source: a 22 s cache-off build, then three
	// dependent 15 s builds) started last of 132 and ran alone for the
	// run's last 35 of 245 s on host 4 (8 builds at once, GOMAXPROCS from
	// its memory); first, it overlaps the rest: 215 s
	sort.SliceStable(dirs, func(a, b int) bool { return chkautoLong(dirs[a]) && !chkautoLong(dirs[b]) })
	build := func(t *testing.T, out, dir, cache string, env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build %v: %v\n%s", filepath.Base(dir), env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	skipped := regexp.MustCompile(`cache chk ([1-9]\d*)/\d+ modules`)
	var nskip atomic.Int64
	// a parallel subtest per program, each with its own cache and output
	// (lead, 2026-10-30: one after the other, 229 s in the full tier)
	t.Run("programs", func(t *testing.T) {
		for i, d := range dirs {
			i, d := i, d
			t.Run(filepath.Base(d), func(t *testing.T) {
				t.Parallel()
				cache := filepath.Join(work, "cache", strconv.Itoa(i))
				out := filepath.Join(work, "out", strconv.Itoa(i), progExe)
				off, _ := build(t, out, d, cache, "XO_BACKEND_CACHE=off")
				auto := []string{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto"}
				// the cold build is checked too (task #1492: it was built and
				// thrown away; equal to the cache-off build in all 132
				// programs on host 4, 2026-12-05)
				if cold, _ := build(t, out, d, cache, auto...); !bytes.Equal(cold, off) {
					t.Errorf("%s: the cold build with XO_CHK_CACHE=auto differs from the cache-off build: %s", filepath.Base(d), warmDiff(cold, off))
				}
				warm, log := build(t, out, d, cache, auto...)
				if strings.Contains(log, "module check cache skipped") {
					t.Errorf("%s: the warm build fell back:\n%s", filepath.Base(d), log)
				}
				if !bytes.Equal(warm, off) {
					// where, and both binaries kept (task #476: sql_conv
					// differed on host 3 twice, 2026-11-19 and 11-20, and the
					// test kept nothing to look at)
					t.Errorf("%s: the warm build with XO_CHK_CACHE=auto differs from the cache-off build: %s%s", filepath.Base(d), warmDiff(warm, off), keepWarmDiff("chkauto-"+filepath.Base(d), warm, off))
				}
				if skipped.MatchString(log) {
					nskip.Add(1)
					// the front end cache's entries gone, the module entries kept:
					// the skipped modules' bodies are built from source. A golden's
					// one module has no body the front end cache replays (its root
					// bodies are on its entry's eager list, checked before the
					// whole-program passes), so it need not fall back;
					// TestModuleCheckAutoGeneric has a module that must
					removeFeEntries(cache)
					fb, _ := build(t, out, d, cache, auto...)
					if !bytes.Equal(fb, off) {
						t.Errorf("%s: the build after the fallback differs from the cache-off build", filepath.Base(d))
					}
				}
			})
		}
	})
	if nskip.Load() == 0 {
		t.Error("XO_CHK_CACHE=auto skipped no module of any program")
	}
}

// TestFrontCacheClosures: a body that makes closures is cached with its
// closures' bodies (decision 0271 step 1b, the closure relocation): a
// second build replays them, renumbered as that build numbers closures,
// and is the cache-off build's binary; verify builds every body, closures
// too, and compares. Programs: nested and capturing closures, and
// conc_mutex_rollback's `m.with(fn(var l) ...)` (closure_with).
func TestFrontCacheClosures(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feclos-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `fn adder(n: Int) -> fn(Int) -> Int {
  fn(x: Int) -> Int { x + n }
}

fn twice(f: fn(Int) -> Int) -> fn(Int) -> Int {
  fn(x: Int) -> Int {
    let g = fn(y: Int) -> Int { f(f(y)) }
    g(x)
  }
}

fn main(os: Os) uses stdio {
  let k = 3
  let h = twice(adder(k))
  let xs = [1, 2, 3].map(fn(x) { h(x) * k })
  os.stdio.println("${xs[0]} ${xs[1]} ${xs[2]}")
}
`
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	dirs := []string{own, filepath.Join("..", "llvm", "testdata", "golden", "conc_mutex_rollback")}
	out := filepath.Join(work, progExe)
	build := func(dir, cache string, env ...string) []byte {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: xo build %v: %v\n%s", filepath.Base(dir), env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for i, d := range dirs {
		cache := filepath.Join(work, "cache", strconv.Itoa(i))
		off := build(d, cache, "XO_BACKEND_CACHE=off")
		build(d, cache, "XO_BACKEND_CACHE=on")
		if !bytes.Equal(build(d, cache, "XO_BACKEND_CACHE=on"), off) {
			t.Errorf("%s: the build replaying closures differs from the cache-off build", filepath.Base(d))
		}
		if !bytes.Equal(build(d, cache, "XO_BACKEND_CACHE=verify"), off) {
			t.Errorf("%s: the verify build differs from the cache-off build", filepath.Base(d))
		}
	}
	// closures numbered differently: a function made first now makes a
	// closure, so every replayed closure gets another name than the one
	// it was recorded under (as when a std body's entry from another
	// program replays)
	first := "fn first(n: Int) -> Int {\n  let f = fn(x: Int) -> Int { x + n }\n  f(1)\n}\n\n"
	src2 := strings.Replace(src, "fn main(os: Os) uses stdio {\n", "fn main(os: Os) uses stdio {\n  let _ = first(2)\n", 1)
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(first+src2), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache", "0")
	off := build(own, filepath.Join(work, "cache", "off"), "XO_BACKEND_CACHE=off")
	if !bytes.Equal(build(own, cache, "XO_BACKEND_CACHE=on"), off) {
		t.Error("the build replaying renumbered closures differs from the cache-off build")
	}
}

// TestFrontCacheConsts: bodies that read constants of collection types
// are cached, the constants numbered at a commit as the build there
// numbers them (decision 0271's consts relocation).
func TestFrontCacheConsts(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feconst-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `const PRIMES = [2, 3, 5, 7, 11]
const NAMES: List[Str] = ["a", "b", "c"]
const WORDS = {"if": 1, "else": 2}

fn sum() -> Int {
  var s = 0
  for p in PRIMES {
    s += p
  }
  s + PRIMES.len()
}

fn label(i: Int) -> Str {
  "${NAMES[i % NAMES.len()]}${WORDS.get("else") ?? 0}"
}

fn main(os: Os) uses stdio {
  os.stdio.println("${sum()} ${label(4)} ${PRIMES[2]} ${WORDS.len()}")
}
`
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	dirs := []string{own, filepath.Join("..", "llvm", "testdata", "golden", "native_bytes")}
	out := filepath.Join(work, progExe)
	build := func(dir, cache string, env ...string) []byte {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: xo build %v: %v\n%s", filepath.Base(dir), env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for i, d := range dirs {
		cache := filepath.Join(work, "cache", strconv.Itoa(i))
		off := build(d, cache, "XO_BACKEND_CACHE=off")
		build(d, cache, "XO_BACKEND_CACHE=on")
		if !bytes.Equal(build(d, cache, "XO_BACKEND_CACHE=on"), off) {
			t.Errorf("%s: the build replaying constants differs from the cache-off build", filepath.Base(d))
		}
		if !bytes.Equal(build(d, cache, "XO_BACKEND_CACHE=verify"), off) {
			t.Errorf("%s: the verify build differs from the cache-off build", filepath.Base(d))
		}
	}
	// constants numbered differently: a function built first now reads a
	// constant no other body reads, so every replayed body's constants
	// get other numbers than the ones they were recorded under
	first := "const FIRST = [9, 8]\n\nfn first() -> Int {\n  FIRST[1]\n}\n\n"
	src2 := strings.Replace(src, "fn main(os: Os) uses stdio {\n", "fn main(os: Os) uses stdio {\n  let _ = first()\n", 1)
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(first+src2), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache", "0")
	off := build(own, filepath.Join(work, "cache", "off"), "XO_BACKEND_CACHE=off")
	if !bytes.Equal(build(own, cache, "XO_BACKEND_CACHE=on"), off) {
		t.Error("the build replaying renumbered constants differs from the cache-off build")
	}
	// another body makes a constant first: a library's sum, whose entry
	// made PRIMES (and its list type's drop), replays with peek's (the
	// same functions, by their names) instead of missing, which made
	// every warm edit of xo fall back under XO_CHK_CACHE=auto
	// (2026-10-21). A library: the root module's bodies have no entries.
	lp := filepath.Join(work, "lp")
	if err := os.MkdirAll(filepath.Join(lp, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	lib := "const PRIMES = [2, 3, 5, 7, 11]\n\npub fn peek() -> Int {\n  PRIMES[0]\n}\n\npub fn sum() -> Int {\n  var s = 0\n  for p in PRIMES {\n    s += p\n  }\n  s\n}\n"
	for p, s := range map[string]string{"xo.mod": "module example.com/p\n", "lib/lib.xo": lib} {
		if err := os.WriteFile(filepath.Join(lp, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mainOf := func(call string) []byte {
		return []byte("use example.com/p/lib\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${" + call + "}\")\n}\n")
	}
	lcache := filepath.Join(work, "cache", "lib")
	stats := func() string {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = lp
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+lcache, "XO_BACKEND_CACHE=on", "XO_FE_STATS=1")
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		return string(log)
	}
	if err := os.WriteFile(filepath.Join(lp, "main.xo"), mainOf("lib.sum()"), 0o644); err != nil {
		t.Fatal(err)
	}
	stats()
	if err := os.WriteFile(filepath.Join(lp, "main.xo"), mainOf("lib.peek()} ${lib.sum()"), 0o644); err != nil {
		t.Fatal(err)
	}
	if log := stats(); strings.Contains(log, "fe miss.const") || strings.Contains(log, "fe miss.absent") {
		t.Errorf("sum missed over a constant peek made first:\n%s", log)
	}
	got, _ := os.ReadFile(out)
	if !bytes.Equal(got, build(lp, filepath.Join(work, "cache", "liboff"), "XO_BACKEND_CACHE=off")) {
		t.Error("the build replaying a constant another body made differs from the cache-off build")
	}
}

// TestFrontCacheSitesThunks: bodies that spawn tasks that can fail and
// bodies that take functions as values are cached, the spawn sites
// numbered and the thunks found or made at a commit as the build there
// does (decision 0271's sites and thunks relocations).
func TestFrontCacheSitesThunks(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fesite-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `enum JobErr {
  Bad(id: Int)
}

fn job(id: Int) -> Int ! JobErr {
  if id == 2 {
    return Err(JobErr.Bad(id: id))
  }
  id * 10
}

fn double(x: Int) -> Int { x * 2 }

fn inc(x: Int) -> Int { x + 1 }

fn run(n: Int) -> Int ! JobErr {
  scope s {
    s.spawn(fn() { job(n) })
    s.spawn(fn() { job(n + 3) })
  }
  n
}

fn show(r: Result[Int, JobErr]) -> Str {
  match r {
    Ok(v) => "ok ${v}"
    Err(e) => match e {
      Bad(id) => "bad ${id}"
    }
  }
}

fn main(os: Os) uses stdio {
  let f = double
  let xs = [1, 2, 3].map(inc)
  os.stdio.println("${f(4)} ${xs[2]} ${[5].map(double)[0]}")
  os.stdio.println("${show(run(4))} ${show(run(2))}")
}
`
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	dirs := []string{own, filepath.Join("..", "llvm", "testdata", "golden", "conc_scopes")}
	out := filepath.Join(work, progExe)
	build := func(dir, cache string, env ...string) []byte {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: xo build %v: %v\n%s", filepath.Base(dir), env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for i, d := range dirs {
		cache := filepath.Join(work, "cache", strconv.Itoa(i))
		off := build(d, cache, "XO_BACKEND_CACHE=off")
		build(d, cache, "XO_BACKEND_CACHE=on")
		if !bytes.Equal(build(d, cache, "XO_BACKEND_CACHE=on"), off) {
			t.Errorf("%s: the build replaying sites and thunks differs from the cache-off build", filepath.Base(d))
		}
		if !bytes.Equal(build(d, cache, "XO_BACKEND_CACHE=verify"), off) {
			t.Errorf("%s: the verify build differs from the cache-off build", filepath.Base(d))
		}
	}
	// numbered differently: a function built first now spawns and makes
	// a thunk, so the replayed bodies' sites get other numbers and their
	// thunks are found rather than made
	first := "fn first() -> Int ! JobErr {\n  let g = inc\n  scope s {\n    s.spawn(fn() { job(g(0)) })\n  }\n  0\n}\n\n"
	src2 := strings.Replace(src, "fn main(os: Os) uses stdio {\n", "fn main(os: Os) uses stdio {\n  os.stdio.println(show(first()))\n", 1)
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(first+src2), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache", "0")
	off := build(own, filepath.Join(work, "cache", "off"), "XO_BACKEND_CACHE=off")
	if !bytes.Equal(build(own, cache, "XO_BACKEND_CACHE=on"), off) {
		t.Error("the build replaying renumbered sites and found thunks differs from the cache-off build")
	}
}

// TestModuleCheckAutoGeneric: XO_CHK_CACHE=auto skips a module whose
// bodies include a generic function (always built from source): its
// entry lists the function and the inferred function its body reads
// (ModEntry.eager), checked before the whole-program passes, so the
// warm build and a build after an edit of another module skip it with
// no fallback and are the cache-off builds' binaries.
// by_weight, a body with a closure (built from source too), reads weight's
// inferred effects: its entry, written by a build that checked lib's
// bodies lazily (decision 0517), listed by_weight alone, and every warm
// build fell back until the check took the bodies such a body reads
// (Checker.check_read_bodies, 2026-11-05).
func TestModuleCheckAutoGeneric(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkgen-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(filepath.Join(own, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"xo.mod": "module example.com/p\n",
		"lib/lib.xo": `fn clamp(i: Int, n: Int) -> Int {
  if i < 0 { 0 } else if i >= n { n - 1 } else { i }
}

pub fn pick[T](xs: List[T], i: Int) -> T {
  xs[clamp(i, xs.len())]
}

pub fn total(xs: List[Int]) -> Int {
  var s = 0
  for x in xs {
    s += x
  }
  s
}

fn weight(x: Int) -> Int {
  x % 7
}

fn by_weight(xs: List[Int]) -> List[Int] {
  xs.sort_by(fn(x) { weight(x) })
}

pub fn heaviest(xs: List[Int]) -> Int {
  by_weight(xs).last() ?? 0
}
`,
		"main.xo": `use example.com/p/lib

fn main(os: Os) uses stdio {
  let xs = [4, 5, 6]
  os.stdio.println("v1 ${lib.pick(xs, 9)} ${lib.pick(["a", "b"], -1)} ${lib.total(xs)} ${lib.heaviest(xs)}")
}
`,
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(work, progExe)
	build := func(cache string, env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = own
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	skipped := regexp.MustCompile(`cache chk ([1-9]\d*)/\d+ modules`)
	cache := filepath.Join(work, "cache")
	auto := []string{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto"}
	for _, v := range []string{"v1", "v2"} {
		if v == "v2" {
			// an edit of main's module only: lib's entry still applies
			m := strings.Replace(files["main.xo"], "v1 ", "v2 ", 1)
			if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(m), 0o644); err != nil {
				t.Fatal(err)
			}
		} else {
			build(cache, auto...)
		}
		off, _ := build(filepath.Join(work, "off"), "XO_BACKEND_CACHE=off")
		warm, log := build(cache, auto...)
		if strings.Contains(log, "module check cache skipped") {
			t.Errorf("%s: the build fell back:\n%s", v, log)
		}
		if !skipped.MatchString(log) {
			t.Errorf("%s: no module skipped:\n%s", v, log)
		}
		if !bytes.Equal(warm, off) {
			t.Errorf("%s: the build with XO_CHK_CACHE=auto differs from the cache-off build", v)
		}
	}
	// the front end cache's entries gone: lib's total, which its entry
	// left to check lazily, is built from source after the whole-program
	// passes, so the build falls back and checks lib again
	removeFeEntries(cache)
	fb, log := build(cache, auto...)
	if !strings.Contains(log, "module check cache skipped") {
		t.Errorf("no fallback with the front end cache's entries removed:\n%s", log)
	}
	off, _ := build(filepath.Join(work, "off"), "XO_BACKEND_CACHE=off")
	if !bytes.Equal(fb, off) {
		t.Error("the build after the fallback differs from the cache-off build")
	}
}

// TestModuleCheckAutoKernel: a body of a skipped module that is built
// from source after all is checked alone, without the rest of its
// module: a check that reads what another body of the module set (a
// kernel field's name, from the struct literal that makes the kernel:
// decision 0770) finds nothing there. The build is dropped and the
// module checked in full (the fallback), so what the lone check reported
// must be dropped with it: it stopped the build with XO1525 for every
// kernel call of the body (task #1017: an engine build failed in one
// second on a tree that built before and after; the front end cache had
// lost entries its module entry counted on).
func TestModuleCheckAutoKernel(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkkern-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	files := map[string]string{
		"xo.mod": "module example.com/p\n",
		"lib/k.metal": `kernel void fill(device float *out [[buffer(0)]], uint g [[thread_position_in_grid]]) {
  out[g] = 1;
}
kernel void add2(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                 device float *out [[buffer(2)]], uint g [[thread_position_in_grid]]) {
  out[g] = a[g] + b[g];
}
`,
		"lib/lib.xo": `const K: Str = embed("k.metal")

/// @kernel_new
fn mk(src: Str, name: Str) -> Int {
  src.len() + name.len()
}

/// @kernel_call: k bufs
fn run_plain(k: Int, bufs: List[Int], n: Int) -> Int {
  k + bufs.len() + n
}

/// @kernel_source: K
pub struct Ks {
  fill: Int
  add: Int
}

// the kernels' names are known to the checker from this literal
pub fn make() -> Ks {
  Ks{fill: mk(K, "fill"), add: mk(K, "add2")}
}

// checked alone, this body's kernel fields have no names
fn work(m: Ks) -> Int {
  run_plain(m.fill, [1], 4) + run_plain(m.add, [1, 2, 3], 4)
}

pub fn total(ms: List[Ks]) -> Int {
  var t = 0
  for m in ms {
    t += work(m)
  }
  t
}

// make, two calls away: a build that takes bodies as it meets them
// reaches work (through total) before make (through all, then one)
fn one() -> Ks {
  make()
}

pub fn all() -> List[Ks] {
  [one()]
}
`,
	}
	// the two orders a build may reach lib's bodies in: the body that
	// calls the kernels before the one that makes them, and after it
	mains := map[string]string{
		"calls-first": `use example.com/p/lib

fn main(os: Os) uses stdio {
  let none: List[lib.Ks] = []
  let n0 = lib.total(none)
  os.stdio.println("${n0} ${lib.total(lib.all())}")
}
`,
		"makes-first": `use example.com/p/lib

fn main(os: Os) uses stdio {
  let m = lib.make()
  os.stdio.println("${lib.total([m])}")
}
`,
	}
	for name, mainSrc := range mains {
		name, mainSrc := name, mainSrc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			moduleCheckAutoKernel(t, xo, filepath.Join(work, name), files, mainSrc)
		})
	}
}

func moduleCheckAutoKernel(t *testing.T, xo, work string, files map[string]string, mainSrc string) {
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(filepath.Join(own, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(work, progExe)
	build := func(cache string, env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = own
		// (the whole-build cache off: a warm build must reach the module
		// check's skip, not be answered before it)
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_WHOLE_BUILD=off"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	skipped := regexp.MustCompile(`cache chk ([1-9]\d*)/\d+ modules`)
	cache := filepath.Join(work, "cache")
	auto := []string{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto"}
	off, _ := build(filepath.Join(work, "off"), "XO_BACKEND_CACHE=off")
	build(cache, auto...)
	warm, log := build(cache, auto...)
	if !skipped.MatchString(log) {
		t.Fatalf("no module skipped in the warm build:\n%s", log)
	}
	if !bytes.Equal(warm, off) {
		t.Error("the warm build differs from the cache-off build")
	}
	// the module check cache off, the front end cache warm: lib is a
	// dependency whose bodies are taken as the build reaches them, and the
	// kernel calls that waited are judged at the build's end with the
	// names of every reached literal (task #1019)
	dep := filepath.Join(work, "dep")
	build(dep, "XO_CHK_CACHE=off")
	if db, _ := build(dep, "XO_CHK_CACHE=off"); !bytes.Equal(db, off) {
		t.Error("the warm build with the module check cache off differs from the cache-off build")
	}
	// the front end cache's entries gone, the module entries kept: lib is
	// skipped and work is built from source, checked alone
	removeFeEntries(cache)
	fb, log := build(cache, auto...)
	if !strings.Contains(log, "module check cache skipped") {
		t.Errorf("no fallback with the front end cache's entries removed:\n%s", log)
	}
	if !bytes.Equal(fb, off) {
		t.Error("the build after the fallback differs from the cache-off build")
	}
}

// TestModuleCheckAutoKernelUnknown: a kernel call in a dependency module
// whose kernel no struct literal names is XO1525, once, in a build (task
// #1019). Before, a module checked as the build reaches its bodies was
// let off (b13705af07, task #1017: the call might be named by a body
// not checked yet), so this program built. The call is judged at the
// build's end now, with every reached body read.
func TestModuleCheckAutoKernelUnknown(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkkernu-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(filepath.Join(own, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"xo.mod": "module example.com/p\n",
		"lib/k.metal": `kernel void fill(device float *out [[buffer(0)]], uint g [[thread_position_in_grid]]) {
  out[g] = 1;
}
`,
		"lib/lib.xo": `const K: Str = embed("k.metal")

/// @kernel_new
fn mk(src: Str, name: Str) -> Int {
  src.len() + name.len()
}

/// @kernel_call: k bufs
fn run_plain(k: Int, bufs: List[Int], n: Int) -> Int {
  k + bufs.len() + n
}

/// @kernel_source: K
pub struct Ks {
  fill: Int
  other: Int
}

// fill is made by name; other is a number no literal makes a kernel of
pub fn make(n: Int) -> Ks {
  Ks{fill: mk(K, "fill"), other: n}
}

pub fn work(m: Ks) -> Int {
  run_plain(m.fill, [1], 4) + run_plain(m.other, [1], 4)
}
`,
		// work is reached before make
		"main.xo": `use example.com/p/lib

fn main(os: Os) uses stdio {
  let ms: List[lib.Ks] = []
  var t = 0
  for m in ms {
    t += lib.work(m)
  }
  os.stdio.println("${t} ${lib.work(lib.make(3))}")
}
`,
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, env := range [][]string{
		{"XO_BACKEND_CACHE=off"},
		{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto"},
		// (again on the cache the failed build left)
		{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto"},
	} {
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = own
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_WHOLE_BUILD=off"), env...)
		log, err := cmd.CombinedOutput()
		if err == nil {
			t.Errorf("%v: the build passed with a kernel no literal names:\n%s", env, log)
			continue
		}
		if n := strings.Count(string(log), "XO1525"); n != 1 {
			t.Errorf("%v: %d XO1525, want 1:\n%s", env, n, log)
		}
		if !strings.Contains(string(log), "lib.xo:25:") {
			t.Errorf("%v: XO1525 is not at the call in lib.xo:\n%s", env, log)
		}
	}
}

// removeFeEntries removes the front end cache's entries (every fe
// directory) from the back-end cache dir, keeping the module entries.
// Only a pack's fe directory (packs/<shard>/<key>/fe): a two hex digit
// shard of another store (ast/fe, chk/fe) is named fe too, and removing
// one dropped a module check entry whose key began with fe (2026-11-12).
func removeFeEntries(cache string) {
	filepath.WalkDir(cache, func(p string, e fs.DirEntry, err error) error {
		if err == nil && e.IsDir() && e.Name() == "fe" && filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(p)))) == "packs" {
			os.RemoveAll(p)
			return filepath.SkipDir
		}
		return nil
	})
}

// TestPruneBudget: a build that falls on an overdue prune of the
// back-end cache prunes for its budget only (XO_CACHE_PRUNE_BUDGET, 2 s
// by default; 1ms here, so the stop shows) and leaves the rest for the
// next build, which goes on: a build of one golden once timed out in
// the middle of a prune of a busy day's cache (2026-10-21).
func TestPruneBudget(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-prunebudget-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	old := time.Now().Add(-10 * 24 * time.Hour)
	stale := filepath.Join(cache, "00stale") // first among the shards: a run walks a slice of them
	if err := os.MkdirAll(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	const n = 20000
	for i := 0; i < n; i++ {
		p := filepath.Join(stale, strconv.Itoa(i))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	stamp := filepath.Join(cache, "prune-stamp")
	if err := os.WriteFile(stamp, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(stamp, old, old); err != nil {
		t.Fatal(err)
	}
	left := func() int {
		es, _ := os.ReadDir(stale)
		return len(es)
	}
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "os_tasks")
	build := func() time.Duration {
		t.Helper()
		t0 := time.Now()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_CACHE_PRUNE_BUDGET=1ms", "XO_PRUNE_DETACH=off")
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		return time.Since(t0)
	}
	d1 := build()
	n1 := left()
	if n1 == 0 || n1 == n {
		t.Fatalf("first build: %d of %d stale entries left, want some removed and some left (its prune stopped at the budget)", n1, n)
	}
	// the stopped prune left the stamp due a minute on (prune
	// PARTIAL_PAUSE): the next build, after that minute, goes on
	if err := os.Chtimes(stamp, old, old); err != nil {
		t.Fatal(err)
	}
	build()
	if n2 := left(); n2 >= n1 {
		t.Errorf("second build: %d stale entries left after %d, want the prune to go on", n2, n1)
	}
	t.Logf("first build %v, %d of %d stale entries left", d1, n1, n)
}

// TestModuleCheckAutoZones: a skipped module's eagerly checked bodies
// that call time.zone keep their names' resolution: replaying the
// module's entry removed their zone records, which shifted the indexes
// name_at holds, so their names resolved to other objects and the warm
// build failed with XO1201 (2026-10-21, the tz_table golden).
func TestModuleCheckAutoZones(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkzones-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `use std/time

const NAMES: List[Str] = ["Europe/Berlin", "Asia/Kathmandu"]

fn zone_of(name: Str) -> time.Zone {
  match name {
    "Europe/Berlin" => time.zone("Europe/Berlin")
    _ => time.zone("Asia/Kathmandu")
  }.ok() ?? time.utc()
}

fn main(os: Os) {
  for name in NAMES {
    let z = zone_of(name)
    os.stdio.println("${name} ${z}")
  }
}
`
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(work, progExe)
	build := func(cache string, env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = own
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	off, _ := build(filepath.Join(work, "off"), "XO_BACKEND_CACHE=off")
	cache := filepath.Join(work, "cache")
	auto := []string{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto"}
	build(cache, auto...)
	warm, log := build(cache, auto...)
	if !regexp.MustCompile(`cache chk 1/1 modules`).MatchString(log) {
		t.Fatalf("the warm build skipped no module:\n%s", log)
	}
	if !bytes.Equal(warm, off) {
		t.Error("the warm build with XO_CHK_CACHE=auto differs from the cache-off build")
	}
}

// TestFrontCacheRootThenLibrary: a module's bodies cached while it was
// the build's root (`xo test` of it: its functions named unprefixed) are
// not replayed where it is a library (its functions named with its
// module): an entry `xo test compiler/ssa` recorded called
// value_self_faults by a name the build of compiler/arm64's tests lacked
// (2026-10-21). The front end cache keys a program module's body by
// whether its module is the root.
func TestFrontCacheRootThenLibrary(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feroot-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(filepath.Join(own, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"xo.mod":          "module example.com/p\n",
		"lib/a.xo":        "pub fn api(xs: List[Int]) -> Int {\n  var n = 0\n  for x in xs {\n    if helper(x) {\n      n += 1\n    }\n  }\n  n\n}\n",
		"lib/b.xo":        "fn helper(x: Int) -> Bool {\n  x > 1\n}\n",
		"lib/lib_test.xo": "test \"api counts\" {\n  expect(api([1, 2, 3])) == 2\n}\n",
		"main.xo":         "use example.com/p/lib\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${lib.api([1, 2, 3, 4])}\")\n}\n",
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := filepath.Join(work, "cache")
	run := func(env []string, args ...string) string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, args...))
		cmd.Dir = own
		cmd.Env = append(os.Environ(), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo %v %v: %v\n%s", args, env, err, log)
		}
		return string(log)
	}
	on := []string{"XO_BACKEND_CACHE_DIR=" + cache, "XO_BACKEND_CACHE=on"}
	// lib as the root, then as a library
	run(on, "test", "--backend=arm64", "./lib")
	out := filepath.Join(work, progExe)
	run(on, "build", "--backend=arm64", "-o", out, ".")
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	// the same output path (the code signature names the file)
	run([]string{"XO_BACKEND_CACHE_DIR=" + filepath.Join(work, "off"), "XO_BACKEND_CACHE=off"}, "build", "--backend=arm64", "-o", out, ".")
	want, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("the build after lib's test build differs from the cache-off build")
	}
}

// TestBorrowIncremental: the borrow inference after an edit infers only
// the changed functions and their callers, the others keeping the last
// build's flags (decision 0283 stage A), and finds the full inference's
// flags (XO_BORROW_CHECK=1 fails the build otherwise): keep stops
// consuming its list (owned to borrowed), which changes mid's flag
// through it, and then consumes it again.
func TestBorrowIncremental(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-borrowinc-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(filepath.Join(own, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	owned := "pub fn keep(xs: List[Int]) -> List[Int] {\n  xs\n}\n"
	borrowed := "pub fn keep(xs: List[Int]) -> List[Int] {\n  [xs.len()]\n}\n"
	rest := "\npub fn len_of(xs: List[Int]) -> Int {\n  xs.len()\n}\n\npub fn mid(xs: List[Int]) -> Int {\n  len_of(keep(xs)) + xs.len()\n}\n"
	main := "use example.com/p/lib\n\nfn main(os: Os) uses stdio {\n  let xs = [1, 2, 3]\n  os.stdio.println(\"${lib.mid(xs)} ${xs.len()}\")\n}\n"
	for p, s := range map[string]string{"xo.mod": "module example.com/p\n", "main.xo": main} {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(work, progExe)
	build := func(env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = own
		cmd.Env = append(os.Environ(), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	kept := regexp.MustCompile(`cache borrows (\d+)/(\d+) kept`)
	cache := filepath.Join(work, "cache")
	on := []string{"XO_BACKEND_CACHE_DIR=" + cache, "XO_BACKEND_CACHE=on", "XO_BORROW_CHECK=1"}
	for i, lib := range []string{owned, borrowed, owned} {
		if err := os.WriteFile(filepath.Join(own, "lib", "lib.xo"), []byte(lib+rest), 0o644); err != nil {
			t.Fatal(err)
		}
		off, _ := build("XO_BACKEND_CACHE_DIR="+filepath.Join(work, "off"), "XO_BACKEND_CACHE=off")
		got, log := build(on...)
		if !bytes.Equal(got, off) {
			t.Errorf("step %d: the build differs from the cache-off build", i)
		}
		m := kept.FindStringSubmatch(log)
		if m == nil {
			t.Fatalf("step %d: no borrow record line:\n%s", i, log)
		}
		if i > 0 && m[1] == "0" {
			t.Errorf("step %d: the edit build kept no function's flags (%s)", i, m[0])
		}
	}
}

// TestFrontCacheStdCommentEdit: a comment added to a std file keeps every
// std body's front end cache entry (the std key hashes interfaces: the
// tokens outside bodies, without comments, compiler/parser iface.xo);
// before 2026-10-21 it hashed the full sources, and a comment added to
// json.xo missed every std body of every program.
func TestFrontCacheStdCommentEdit(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-festdedit-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	if err := os.CopyFS(std, os.DirFS(filepath.Join(root, "std"))); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte("fn main(os: Os) uses stdio {\n  let xs = [3, 1, 2].sort()\n  os.stdio.println(\"${xs[0]} ${xs.len()}\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(work, progExe)
	cache := filepath.Join(work, "cache")
	hits := regexp.MustCompile(`cache fe (\d+)/(\d+) bodies`)
	build := func(env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "--std="+std, "-o", out, "."))
		cmd.Dir = own
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	build()
	_, warm := build()
	w := hits.FindStringSubmatch(warm)
	if w == nil {
		t.Fatalf("no cache fe line:\n%s", warm)
	}
	prelude := filepath.Join(std, "prelude.xo")
	b, err := os.ReadFile(prelude)
	if err != nil {
		t.Fatal(err)
	}
	// at the end: a line added above a body moves it, and its position is
	// in its own key
	if err := os.WriteFile(prelude, append(b, []byte("\n// a comment the test adds\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	got, edit := build()
	e := hits.FindStringSubmatch(edit)
	if e == nil || e[1] != w[1] {
		t.Errorf("after a comment in prelude.xo: %v, want the warm build's %s hits", e, w[1])
	}
	off, _ := build("XO_BACKEND_CACHE=off")
	if !bytes.Equal(got, off) {
		t.Error("the build after the comment differs from the cache-off build")
	}
}

// TestStdSumMemoPerTree: the std tree hash's memo is one file per std
// directory, so builds alternating between two std trees (two agents'
// worktrees) keep both; one shared file made every build hash std again.
func TestStdSumMemoPerTree(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdsum-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte("fn main(os: Os) uses stdio {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache")
	for _, name := range []string{"std1", "std2"} {
		std := filepath.Join(work, name, "std")
		if err := os.CopyFS(std, os.DirFS(filepath.Join(root, "std"))); err != nil {
			t.Fatal(err)
		}
		// older than the memo's two-second window
		old := time.Now().Add(-time.Hour)
		filepath.WalkDir(std, func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				os.Chtimes(p, old, old)
			}
			return nil
		})
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--std="+std, "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = own
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on")
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build with %s: %v\n%s", name, err, log)
		}
	}
	es, err := os.ReadDir(filepath.Join(cache, "stdsums"))
	if err != nil || len(es) != 2 {
		t.Fatalf("stdsums memos: %d (%v), want one per std tree, 2", len(es), err)
	}
}

// TestParseListForTests: `xo test` keeps the build target's parse list
// and parses its files on tasks before the check, as a build does
// (2026-10-21: a test build parsed std serially, 0.14 s of a warm 0.5 s
// build of json's tests).
func TestParseListForTests(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-parselist-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"xo.mod":      "module example.com/p\n",
		"lib.xo":      "pub fn twice(x: Int) -> Int {\n  x * 2\n}\n",
		"lib_test.xo": "test \"twice\" {\n  expect(twice(2)) == 4\n}\n",
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := filepath.Join(work, "cache")
	for i := 0; i < 2; i++ {
		if i == 1 {
			// an unchanged test build is served by the test binary
			// cache and checks nothing (decision 0236): edit first
			if err := os.WriteFile(filepath.Join(own, "lib.xo"), []byte(files["lib.xo"]+"\n// edited\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "."))
		cmd.Dir = own
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on")
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo test (%d): %v\n%s", i, err, log)
		}
	}
	lists, _ := filepath.Glob(filepath.Join(cache, "packs", "*", "*", "parse", "list"))
	if len(lists) == 0 {
		t.Fatal("no parse list after two test builds")
	}
	b, err := os.ReadFile(lists[0])
	if err != nil || !strings.Contains(string(b), "lib.xo") {
		t.Errorf("the parse list does not name the module's file:\n%s", b)
	}
}

// TestFrontCacheMovedBodies: a library's bodies keep their front end
// cache entries when a line is added above them (an entry's lines are
// relative to its declaration's, decision 0271 addendum), and the build,
// its line tables and fault positions included, is the cache-off one:
// for linux/arm64 too, whose executable holds its DWARF (a Mach-O one
// does not, so the host build alone missed debug rows moved into the
// columns, front cache v12, 2026-10-21).
func TestFrontCacheMovedBodies(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-femoved-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(filepath.Join(own, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	lib := "// lib\n\npub fn pick(xs: List[Int], i: Int) -> Int {\n  xs[i]\n}\n\npub fn sum(xs: List[Int]) -> Int {\n  var s = 0\n  for x in xs {\n    s += x\n  }\n  s\n}\n"
	files := map[string]string{
		"xo.mod":     "module example.com/p\n",
		"lib/lib.xo": lib,
		"main.xo":    "use example.com/p/lib\n\nfn main(os: Os) uses stdio {\n  let xs = [4, 5, 6]\n  os.stdio.println(\"${lib.sum(xs)} ${lib.pick(xs, 1)}\")\n}\n",
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(work, progExe)
	cache := filepath.Join(work, "cache")
	hits := regexp.MustCompile(`cache fe (\d+)/(\d+) bodies`)
	target := ""
	build := func(env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		args := []string{"build", "--backend=arm64", "--phase-times", "-o", out}
		if target != "" {
			args = append(args, "--targets="+target)
		}
		cmd := testtmp.Guard(exec.Command(xo, append(args, ".")...))
		cmd.Dir = own
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	for _, target = range []string{"", "linux/arm64"} {
		if err := os.WriteFile(filepath.Join(own, "lib", "lib.xo"), []byte(lib), 0o644); err != nil {
			t.Fatal(err)
		}
		build()
		_, warm := build()
		w := hits.FindStringSubmatch(warm)
		if w == nil {
			t.Fatalf("%s: no cache fe line:\n%s", target, warm)
		}
		// three lines above every body of lib
		if err := os.WriteFile(filepath.Join(own, "lib", "lib.xo"), []byte("// moved\n// down\n// three lines\n"+lib), 0o644); err != nil {
			t.Fatal(err)
		}
		got, edit := build()
		e := hits.FindStringSubmatch(edit)
		if e == nil || e[1] != w[1] {
			t.Errorf("%s: after lines added above lib's bodies: %v, want the warm build's %s hits", target, e, w[1])
		}
		off, _ := build("XO_BACKEND_CACHE=off")
		if !bytes.Equal(got, off) {
			t.Errorf("%s: the build with moved bodies replayed differs from the cache-off build", target)
		}
	}
}

// TestPruneDetached: a build that finds the back-end cache's prune due
// starts it in a detached `xo dev prune-backend` (decision 0223
// addendum, 2026-10-21): the build does not wait for the walk, and the
// child logs its run and brings the cache toward its cap.
func TestPruneDetached(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-prunedetach-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	old := time.Now().Add(-10 * 24 * time.Hour)
	stale := filepath.Join(cache, "00", "aa")
	if err := os.MkdirAll(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	const n = 200
	for i := 0; i < n; i++ {
		p := filepath.Join(stale, strconv.Itoa(i))
		if err := os.WriteFile(p, make([]byte, 1024), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	stamp := filepath.Join(cache, "prune-stamp")
	if err := os.WriteFile(stamp, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(stamp, old, old); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "os_tasks")
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, progExe), "."))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_PRUNE_DETACH=", "XO_BACKEND_CACHE_MAX=1")
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("xo build: %v\n%s", err, log)
	}
	logf := filepath.Join(cache, "prune-log")
	deadline := time.Now().Add(60 * time.Second)
	var b []byte
	for time.Now().Before(deadline) {
		b, _ = os.ReadFile(logf)
		_, lerr := os.Stat(filepath.Join(cache, "prune-lock"))
		if len(b) > 0 && os.IsNotExist(lerr) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if len(b) == 0 {
		t.Fatal("no prune-log line within a minute of the build: the detached prune did not run")
	}
	es, _ := os.ReadDir(stale)
	if len(es) >= n {
		t.Errorf("%d of %d stale entries left after the detached prune:\n%s", len(es), n, b)
	}
	t.Logf("prune-log:\n%s", b)
	// the child's output and exit status, so a fault in it is seen
	var cl []byte
	for time.Now().Before(deadline) {
		cl, _ = os.ReadFile(filepath.Join(cache, "prune-child.log"))
		if strings.Contains(string(cl), "prune-backend exit ") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !strings.Contains(string(cl), "prune-backend exit 0") {
		t.Errorf("prune-child.log has no `prune-backend exit 0`:\n%s", cl)
	}
}

// TestFrontCacheStdTestEdit: an edit to one std test block's body keeps
// the front end cache entries of every other body (the interface hash
// cuts test bodies, compiler/parser iface.xo); before 2026-10-21 it did
// not, and `xo test --std-module=native/path` (now `path`, merged by decision 0588) after a one-line test edit
// hit 0 of 1,148 bodies.
func TestFrontCacheStdTestEdit(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-festdtest-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	if err := os.CopyFS(std, os.DirFS(filepath.Join(root, "std"))); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache")
	hits := regexp.MustCompile(`cache fe (\d+)/(\d+) bodies`)
	run := func() (int, int) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "--std-module=path"))
		cmd.Dir = work
		// the run cache off: it serves the unchanged second run without a
		// build (5b98eec1), and this test measures the front end cache
		cmd.Env = append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE_DIR="+cache, "XO_BIN_CACHE=off", "XO_BACKEND_CACHE=on")
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo test: %v\n%s", err, log)
		}
		m := hits.FindStringSubmatch(string(log))
		if m == nil {
			t.Fatalf("no cache fe line:\n%s", log)
		}
		h, _ := strconv.Atoi(m[1])
		n, _ := strconv.Atoi(m[2])
		return h, n
	}
	run()
	wh, wn := run()
	tf := filepath.Join(std, "path_test.xo")
	b, err := os.ReadFile(tf)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\ntest \"")
	j := strings.Index(s[i:], "{\n")
	if i < 0 || j < 0 {
		t.Fatal("no test block in path_test.xo")
	}
	// the edit on the body's first line, so no body after it moves: a
	// property test's body after it (path_test.xo's, 3db7bb4c2c) makes
	// closures and is pinned to its line (ssa fecache.xo), so one line
	// more above it missed it too
	at := i + j + 1
	if err := os.WriteFile(tf, []byte(s[:at]+" let _edit = 1"+s[at:]), 0o644); err != nil {
		t.Fatal(err)
	}
	eh, en := run()
	// the edited test's own body misses; every other body hits as warm
	if en != wn || eh < wh-1 {
		t.Errorf("after an edit to one test body: %d/%d front end hits, warm %d/%d", eh, en, wh, wn)
	}
}

// TestIfaceLexMatchesParse: the std tree hash's interface from tokens
// alone (compiler/parser iface_text_lex, no parse) is iface_text's, on
// every std and compiler file and on mutations of each (identifiers
// renamed through the file: signatures, types, consts, fields, bodies,
// test bodies; a comment added; pub added): a key that missed an
// interface change would replay a stale body.
func TestIfaceLexMatchesParse(t *testing.T) {
	if testing.Short() {
		t.Skip("reads every std file many times")
	}
	// std and compiler at once, beside the other tests (lead, 2026-10-26:
	// 204 s serial in the full tier)
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	// each tree in shards of files, parallel subtests (lead, 2026-10-30:
	// std and compiler whole were 204 and 194 s in the full tier); every
	// 8th file by position, so each shard mixes big and small files
	const shards = 8
	for _, d := range []string{"std", "compiler"} {
		var files []string
		filepath.WalkDir(filepath.Join(root, d), func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.HasSuffix(p, ".xo") {
				files = append(files, p)
			}
			return nil
		})
		for s := 0; s < shards; s++ {
			var part []string
			for i := s; i < len(files); i += shards {
				part = append(part, files[i])
			}
			d, s, part := d, s, part
			t.Run(d+"/"+strconv.Itoa(s), func(t *testing.T) {
				t.Parallel()
				out, err := testtmp.Guard(exec.Command(xo, append([]string{"dev", "iface-check"}, part...)...)).CombinedOutput()
				if err != nil {
					t.Errorf("iface-check %s shard %d: %v\n%s", d, s, err, out)
					return
				}
				t.Logf("%s shard %d: %s", d, s, strings.TrimSpace(string(out)))
			})
		}
	}
}

// TestPruneVersionGuard: a back-end cache stamped by a newer prune
// (DIR/prune-version above this xo's) is left alone by this xo's prune,
// at any cap; an older xo pruning a cache a newer one manages took it to
// 3.55 GB under a 16 GiB cap on 2026-10-21.
func TestPruneVersionGuard(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-pruneversion-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	old := time.Now().Add(-10 * 24 * time.Hour)
	stale := filepath.Join(cache, "00", "aa")
	if err := os.MkdirAll(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	const n = 50
	for i := 0; i < n; i++ {
		p := filepath.Join(stale, strconv.Itoa(i))
		if err := os.WriteFile(p, make([]byte, 1024), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"prune-stamp", "prune-version"} {
		body := []byte(nil)
		if f == "prune-version" {
			body = []byte("999\n")
		}
		if err := os.WriteFile(filepath.Join(cache, f), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chtimes(filepath.Join(cache, "prune-stamp"), old, old); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "os_tasks")
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, progExe), "."))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_PRUNE_DETACH=off", "XO_BACKEND_CACHE_MAX=1")
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("xo build: %v\n%s", err, log)
	}
	if es, _ := os.ReadDir(stale); len(es) != n {
		t.Errorf("%d of %d stale entries left in a cache a newer prune manages, want all", len(es), n)
	}
	if b, _ := os.ReadFile(filepath.Join(cache, "prune-version")); strings.TrimSpace(string(b)) != "999" {
		t.Errorf("prune-version %q, want the newer 999 kept", b)
	}
}

// TestBuildSweepsStaleAsm: a build removes the assembly files left in its
// build directory unused for 10 minutes (a failed or killed build's, a
// cross build's), and keeps a recent one; XO_KEEP_ASM=1 keeps them all.
func TestBuildSweepsStaleAsm(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-asmsweep-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	// XO_BUILD_DIR is the base: a build's directory is <base>/<hash>
	bd := filepath.Join(work, "bd")
	old := time.Now().Add(-time.Hour)
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "os_tasks")
	build := func(env ...string) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BUILD_DIR="+bd, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache")), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
	}
	build()
	subs, _ := filepath.Glob(filepath.Join(bd, "*", "arm64"))
	if len(subs) != 1 {
		t.Fatalf("build directories %v, want one <hash>/arm64", subs)
	}
	sub := subs[0]
	// another target's files: the build rewrites its own (prog-linux.7.s on
	// the linux/arm64 host, 2026-10-30)
	other := "linux"
	if runtime.GOOS == "linux" {
		other = "darwin"
	}
	stale := filepath.Join(sub, "prog-"+other+".7.s")
	fresh := filepath.Join(sub, "prog-"+other+".8.s")
	for _, p := range []string{stale, fresh} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}
	build("XO_KEEP_ASM=1")
	if _, err := os.Stat(stale); err != nil {
		t.Errorf("XO_KEEP_ASM=1 removed %s", stale)
	}
	build("XO_KEEP_ASM=")
	if _, err := os.Stat(stale); err == nil {
		t.Errorf("the build left %s, unused for an hour", stale)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("the build removed the recent %s", fresh)
	}
}

// TestStdModuleRunCache: `xo test --std-module=M` uses the run cache
// (decision 0236 addendum): a second run with nothing changed skips the
// check and the build, and an edit to M's test file builds again.
func TestStdModuleRunCache(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdruncache-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	if err := os.CopyFS(std, os.DirFS(filepath.Join(root, "std"))); err != nil {
		t.Fatal(err)
	}
	run := func() string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "--std-module=path"))
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"))
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo test: %v\n%s", err, log)
		}
		return string(log)
	}
	run()
	if warm := run(); !strings.Contains(warm, "phase run_cache ") || strings.Contains(warm, "phase check ") {
		t.Errorf("the second run checked again:\n%s", warm)
	}
	tf := filepath.Join(std, "path_test.xo")
	b, err := os.ReadFile(tf)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tf, append(b, []byte("\n// edited\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if edit := run(); !strings.Contains(edit, "phase check ") {
		t.Errorf("an edit to the module's test file did not build again:\n%s", edit)
	}
}

// TestParseListAfterRunCache: a test build's first check writes the build
// target's parse list and its first build packs the parts, so the first
// edit build after builds the test run cache served (which reach neither
// the check nor the back end) parses its files ahead on tasks and
// regenerates only the edited part (2026-10-21: it reused 0 of 185
// parses, check 0.8 to 1.2 s; with the list 185 of 185, 0.33 to 0.47 s).
func TestParseListAfterRunCache(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-parselistrc-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	test := "test \"twice\" {\n  expect(twice(2)) == 4\n}\n"
	files := map[string]string{
		"xo.mod":      "module example.com/p\n",
		"lib.xo":      "pub fn twice(x: Int) -> Int {\n  x * 2\n}\n",
		"lib_test.xo": test,
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(own, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	parse := regexp.MustCompile(`cache parse (\d+)/(\d+) reused`)
	run := func() string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "."))
		cmd.Dir = own
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_BACKEND_CACHE=on")
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo test: %v\n%s", err, log)
		}
		return string(log)
	}
	run()
	if second := run(); !strings.Contains(second, "phase run_cache ") {
		t.Fatalf("the second build was not served by the run cache:\n%s", second)
	}
	if err := os.WriteFile(filepath.Join(own, "lib_test.xo"), []byte(test+"\n// edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second) // past the parse memo's 2 s window
	edit := run()
	m := parse.FindStringSubmatch(edit)
	if m == nil {
		t.Fatalf("no cache parse line:\n%s", edit)
	}
	h, _ := strconv.Atoi(m[1])
	n, _ := strconv.Atoi(m[2])
	if n == 0 || h < n-1 {
		t.Errorf("the edit build reused %d of %d parses, want all but at most the edited file", h, n)
	}
	// the parts too: packed on the first build (fn_cache_store
	// first_parts), so only the edited one is generated again
	pm := regexp.MustCompile(`cache parts (\d+)/(\d+) reused`).FindStringSubmatch(edit)
	if pm == nil {
		t.Fatalf("no cache parts line:\n%s", edit)
	}
	ph, _ := strconv.Atoi(pm[1])
	pn, _ := strconv.Atoi(pm[2])
	if pn < 2 || ph < pn-1 {
		t.Errorf("the edit build reused %d of %d parts, want all but the edited one", ph, pn)
	}
}

// TestCacheStoreLog: with the module skip off (no XO_CHK_CACHE, the
// default) a build stores no module check entries (each build wrote them
// and none read them, 2026-10-22) and says so, and every store appends
// `UNIX store KIND BYTES id ID` to the cache's store-log: a cold build
// logs its fn entries under one id, a warm one stores no fn entry.
func TestCacheStoreLog(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-storelog-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := "fn twice(n: Int) -> Int {\n  n * 2\n}\n\nfn main(os: Os) {\n  os.stdio.println(\"${twice(21)}\")\n}\n"
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache")
	// the cache settings after the environment's: exec keeps the last of
	// a name, and scripts/gate.sh exports XO_BACKEND_CACHE=off
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "XO_CHK_CACHE=") {
			env = append(env, e)
		}
	}
	// the module check cache off: auto is the default since 2026-10-22
	// (decision 0220 addendum), and this test is about the store log
	env = append(env, "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_CHK_CACHE=0")
	logged := func() []string {
		b, _ := os.ReadFile(filepath.Join(cache, "store-log"))
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	line := regexp.MustCompile(`^\d+ store (fe|fn|inl|inl-list|rc|sum|obj|hobj|hfacts|hextra|hwhole|cln|ast|chk|pack/[a-z]+) \d+ id [0-9a-f]{12}$`)
	n := 0
	for _, run := range []string{"cold", "warm"} {
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", filepath.Join(work, progExe), "."))
		cmd.Dir = src
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s build: %v\n%s", run, err, out)
		}
		if !strings.Contains(string(out), "cache chk off") {
			t.Errorf("%s build: no `cache chk off`:\n%s", run, out)
		}
		ls := logged()
		ids := map[string]bool{}
		fns := 0
		for _, l := range ls[n:] {
			if !line.MatchString(l) {
				t.Errorf("%s build: store-log line %q", run, l)
				continue
			}
			f := strings.Fields(l)
			ids[f[5]] = true
			// loose, or a segment of the shared pack (XO_COLD_PACK, on by default)
			if f[2] == "fn" || f[2] == "pack/fn" {
				fns++
			}
		}
		if run == "cold" && (fns == 0 || len(ids) != 1) {
			t.Errorf("cold build: %d fn stores under %d ids, want some under one:\n%s", fns, len(ids), strings.Join(ls[n:], "\n"))
		}
		if run == "warm" && fns != 0 {
			t.Errorf("warm build stored fn entries:\n%s", strings.Join(ls[n:], "\n"))
		}
		n = len(ls)
	}
	if fs, _ := filepath.Glob(filepath.Join(cache, "chk", "*", "*")); len(fs) != 0 {
		t.Errorf("%d module check entries stored with the module skip off", len(fs))
	}
}

// TestBackendCacheObjectsAcrossDirs: a split program's objects name no
// directory in the back-end cache (their .debug_str path slots hold
// placeholders, filled as each object leaves the compiler; 2026-10-22: a
// second worktree reused none of xo's 117 objects), so the same program
// built in another directory reuses every object, its binary is that
// directory's cache-off build, and its debug information names that
// directory, not the first one or a placeholder (the DWARF on darwin, the
// executable's .debug_str on linux). Built with --trimpath=off: the default
// records the directories relative to the working directory, which holds no
// path to name (decision 0354's addendum).
func TestBackendCacheObjectsAcrossDirs(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-objdirs-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	// the directory xo sees as its working directory (/private/var, not
	// /var, on macOS)
	if r, err := filepath.EvalSymlinks(work); err == nil {
		work = r
	}
	var b strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&b, "fn f%d(x: Int) -> Int {\n  if x > %d {\n    f%d(x - 1) + %d\n  } else {\n    x * 3\n  }\n}\n\n", i, i, (i+1)%300, i)
	}
	b.WriteString("fn main(os: Os) {\n  os.stdio.println(\"${f0(400)}\")\n}\n")
	// two directories of different lengths
	dirs := []string{filepath.Join(work, "a"), filepath.Join(work, "second-dir")}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "main.xo"), []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, target := range []string{"", "linux/arm64"} {
		cache := filepath.Join(work, "cache"+strings.ReplaceAll(target, "/", "-"))
		build := func(dir string, env ...string) ([]byte, []byte, string) {
			t.Helper()
			out := filepath.Join(work, "out", progExe)
			os.RemoveAll(filepath.Join(work, "out"))
			args := []string{"build", "--backend=arm64", "--phase-times", "--trimpath=off", "-o", out}
			if target != "" {
				args = append(args, "--targets="+target)
			}
			cmd := testtmp.Guard(exec.Command(xo, append(args, ".")...))
			cmd.Dir = dir
			cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
			log, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s %s: %v\n%s", target, dir, err, log)
			}
			bin, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			dbg := bin
			if target == "" {
				if dbg, err = os.ReadFile(dwarfFile(out)); err != nil {
					t.Fatal(err)
				}
			}
			return bin, dbg, string(log)
		}
		build(dirs[0], "XO_BACKEND_CACHE=on")
		on, dbg, log := build(dirs[1], "XO_BACKEND_CACHE=on")
		m := regexp.MustCompile(`cache objects (\d+)/(\d+) reused`).FindStringSubmatch(log)
		if m == nil || m[1] != m[2] || m[2] == "0" || m[2] == "1" {
			t.Errorf("%s: the second directory's build did not reuse every object:\n%s", target, log)
		}
		off, _, _ := build(dirs[1], "XO_BACKEND_CACHE=off")
		if !bytes.Equal(on, off) {
			t.Errorf("%s: the second directory's build through the cache differs from its cache-off build", target)
		}
		if !bytes.Contains(dbg, []byte(dirs[1]+"\x00")) {
			t.Errorf("%s: the debug information does not name %s", target, dirs[1])
		}
		if bytes.Contains(dbg, []byte(dirs[0]+"\x00")) || bytes.Contains(dbg, []byte("@@xo-dwarf-slot")) {
			t.Errorf("%s: the debug information names the first directory or a placeholder", target)
		}
	}
}

// TestFrontCacheNegKeys: the front end asks for one key per checked body
// and stores only the reachable ones, so once the build target's pack has
// formed, the keys found nowhere are listed (pack neg) and not read as
// loose files again (decision 0351: hello's 4,146 failed opens on every
// warm build), and the binary does not change.
func TestFrontCacheNegKeys(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feneg-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte("fn main(os: Os) uses stdio {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(work, progExe)
	cache := filepath.Join(work, "cache")
	loose := regexp.MustCompile(`cache loose fe (\d+) of (\d+) \(pack (\d+), (?:shared \d+, )?missing (\d+)\)`)
	build := func() ([]byte, []string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = own
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_FE_STATS=1")
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		m := loose.FindStringSubmatch(string(log))
		if m == nil {
			t.Fatalf("no cache loose fe line:\n%s", log)
		}
		return b, m
	}
	first, m := build()
	// the pack forms within a few builds (PACK_AFTER); then the list
	for i := 0; i < 4; i++ {
		_, m = build()
	}
	got, m := build()
	if !bytes.Equal(got, first) {
		t.Errorf("the warm build's binary differs from the first")
	}
	if m[1] != "0" || m[4] != "0" || m[3] == "0" || m[2] == m[3] {
		t.Errorf("warm build: %s, want no loose reads, no missing lookups, and fewer bodies in the pack than keys", m[0])
	}
}

// TestModuleCheckAutoClosureGen: a module whose closure makes a generic
// instance (a Map method first called inside a Mutex.with closure, fe
// skip.gen: the closure has no front end entry) still skips its check
// under XO_CHK_CACHE=auto, with that closure's owner checked eagerly;
// before 2026-10-23 such a closure marked its whole module incomplete,
// and bench/perf/http/xo's one module never skipped (cache chk 0/1).
func TestModuleCheckAutoClosureGen(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-chkclo-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	own := filepath.Join(work, "p")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `struct Store {
  users: Map[Int, Str]
}

fn add(m: Mutex[Store], id: Int, name: Str) {
  m.with(fn(var s) { s.users[id] = name })
}

fn count(m: Mutex[Store]) -> Int {
  m.with_read(fn(s) { s.users.len() })
}

fn main(os: Os) {
  let m = Mutex[Store].new(Store{users: {}})
  add(m, 1, "a")
  add(m, 2, "b")
  os.stdio.println("${count(m)}")
}
`
	if err := os.WriteFile(filepath.Join(own, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(work, progExe)
	build := func(cache string, env ...string) ([]byte, string) {
		t.Helper()
		os.Remove(out)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = own
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	off, _ := build(filepath.Join(work, "off"), "XO_BACKEND_CACHE=off")
	cache := filepath.Join(work, "cache")
	auto := []string{"XO_BACKEND_CACHE=on", "XO_CHK_CACHE=auto", "XO_FE_STATS=1"}
	build(cache, auto...)
	warm, log := build(cache, auto...)
	if !strings.Contains(log, "fe skip.gen") {
		t.Fatalf("no closure without a front end entry (fe skip.gen): the program no longer tests the case:\n%s", log)
	}
	if !regexp.MustCompile(`cache chk 1/1 modules`).MatchString(log) {
		t.Fatalf("the warm build skipped no module:\n%s", log)
	}
	if !bytes.Equal(warm, off) {
		t.Error("the warm build with XO_CHK_CACHE=auto differs from the cache-off build")
	}
	got, err := testtmp.Guard(exec.Command(out)).CombinedOutput()
	if err != nil || strings.TrimSpace(string(got)) != "2" {
		t.Errorf("the program printed %q (%v), want 2", got, err)
	}
}

// TestSharedPack: with XO_SHARED_PACK=on (decision 0351) a cold build's
// many new entries go to the shared pack as one segment (store_entries;
// with XO_COLD_PACK=off the entries one program read loose go there on its
// second build), and a new program in a new directory (no pack of its
// own) reads its std and runtime entries from there instead of loose
// files; its binary equals a cache-off build.
func TestSharedPack(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-shpack-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache-loose")
	stats := regexp.MustCompile(`cache loose rc (\d+) of (\d+) \(pack (\d+), shared (\d+), missing (\d+)\)`)
	build := func(name, body string, env ...string) ([]byte, []string) {
		t.Helper()
		dir := filepath.Join(work, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		src := "fn main(os: Os) uses stdio {\n  os.stdio.println(\"" + body + "\")\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, name+".bin")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_SHARED_PACK=on", "XO_FE_STATS=1"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %s: %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, stats.FindStringSubmatch(string(log))
	}
	// XO_COLD_PACK=off: the first program's cold build stores loose; its
	// second build reads them loose (no pack yet) and adds them to the
	// shared pack
	build("one", "one", "XO_COLD_PACK=off")
	_, m := build("one", "one", "XO_COLD_PACK=off")
	if m == nil || m[1] == "0" {
		t.Fatalf("XO_COLD_PACK=off: the second build read no rc entry loose: %v", m)
	}
	// XO_COLD_PACK=on (opt in since 2026-10-23): the cold build writes its entries as a shared pack
	// segment, so the second build reads them there, none loose
	cache = filepath.Join(work, "cache")
	build("one", "one", "XO_COLD_PACK=on")
	_, m = build("one", "one", "XO_COLD_PACK=on")
	if m == nil || m[4] == "0" || m[1] != "0" {
		t.Fatalf("the second build after a packed cold build: %v, want its rc entries from the shared pack and none loose", m)
	}
	got, m := build("two", "two", "XO_COLD_PACK=on")
	if m == nil || m[4] == "0" || m[1] != "0" {
		t.Fatalf("a new program in a new directory: %v, want its rc entries from the shared pack and none loose", m)
	}
	// the same directory: the binary names its source directory
	off, _ := build("two", "two", "XO_BACKEND_CACHE=off")
	if !bytes.Equal(got, off) {
		t.Error("the build through the shared pack differs from the cache-off build")
	}
}

// TestSharedPackBounded: cold builds whose entries are all new (each a new
// xo, as every CI run's is; here XO_INLINE_DENY of a function no program
// has, which changes the keys and nothing else) write their entries to the
// shared pack, and the pack is compacted as shared_store compacts it
// instead of growing a segment per build (2026-10-23: 11 segments and
// 114 MB after eight such builds, every build reading them all). The last
// build's binary is the cache-off build's.
func TestSharedPackBounded(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-shpackb-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	dir := filepath.Join(work, progExe)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte("fn main(os: Os) uses stdio {\n  os.stdio.println(\"bounded\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func(gen int, env ...string) []byte {
		t.Helper()
		out := filepath.Join(work, "prog.bin")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_SHARED_PACK=on", "XO_COLD_PACK=on", fmt.Sprintf("XO_INLINE_DENY=no_such_fn_%d", gen)), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build, generation %d: %v\n%s", gen, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// the most segments any kind's shared pack held after a build
	most := func() (int, string) {
		t.Helper()
		kinds, _ := filepath.Glob(filepath.Join(cache, "packs", "shared", "*", "*"))
		n, which := 0, ""
		for _, k := range kinds {
			segs, _ := filepath.Glob(filepath.Join(k, "[psz]-*"))
			c := 0
			for _, s := range segs {
				if !strings.Contains(filepath.Base(s), ".") {
					c++
				}
			}
			if c > n {
				n, which = c, filepath.Base(k)
			}
		}
		return n, which
	}
	var got []byte
	for gen := 1; gen <= 8; gen++ {
		got = build(gen)
		// PACK_SEGS (4) segments, plus the one a build adds before the
		// next build compacts them
		if n, kind := most(); n > 5 {
			t.Fatalf("after generation %d the %s shared pack has %d segments, want at most 5: it grows a segment per new xo", gen, kind, n)
		}
	}
	if off := build(8, "XO_BACKEND_CACHE=off"); !bytes.Equal(got, off) {
		t.Error("the build through the compacted shared pack differs from the cache-off build")
	}
}

// TestSharedPackNegKeys: with XO_SHARED_PACK=on (decision 0351) a formed
// pack's list of front end keys found nowhere is copied to the shared
// pack, and a build in a new directory (no pack of its own) skips those
// keys' loose reads: no missing fe lookups, the same binary.
func TestSharedPackNegKeys(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-shneg-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	src := "fn main(os: Os) uses stdio {\n  os.stdio.println(\"hi\")\n}\n"
	fe := regexp.MustCompile(`cache loose fe (\d+) of (\d+) \(pack (\d+), shared (\d+), missing (\d+)\)`)
	build := func(name string, env ...string) ([]byte, []string) {
		t.Helper()
		dir := filepath.Join(work, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, name+".bin")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_SHARED_PACK=on", "XO_FE_STATS=1"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build %s: %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, fe.FindStringSubmatch(string(log))
	}
	// the first directory's pack forms within a few builds (PACK_AFTER),
	// then its list of keys found nowhere is written, and copied
	for i := 0; i < 5; i++ {
		build("one")
	}
	got, m := build("two")
	// the program's own bodies are keyed by their file, so in a new
	// directory they are real misses (main: 1); without the list and the
	// last build's hint, 9,520 of hello's 10,776 lookups failed
	if m == nil {
		t.Fatal("no cache loose fe line")
	}
	if n, _ := strconv.Atoi(m[5]); n > 4 || m[2] == "" {
		t.Fatalf("a build in a new directory: %v, want at most the program's own bodies missing", m)
	}
	off, _ := build("two", "XO_BACKEND_CACHE=off")
	if !bytes.Equal(got, off) {
		t.Error("the build in the new directory differs from the cache-off build")
	}
}

// TestFrontCacheClosureMadeMapHelper: a closure's front end entry that
// made a Map helper whole (std/metrics' series_of closure makes
// xo.maph.logget[Map[Str, metrics.Series]]) replays in a program where
// another body made the helper first. Before (2026-10-26), its "absent"
// check refused it there, and a closure's entry cannot fall back to its
// source, so the second program's build printed "did not replay" and
// was made again without the cache.
func TestFrontCacheClosureMadeMapHelper(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fehelper-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	// one histogram: the closure makes the helper whole (the program
	// that recorded the entry kept in fe-bad on 2026-10-26)
	one := filepath.Join(work, "one")
	if err := os.MkdirAll(one, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(one, "xo.mod"), []byte("module gdef\n"), 0o644)
	os.WriteFile(filepath.Join(one, "main.xo"), []byte("use std/metrics\n\nfn main(os: Os) {\n  let r = metrics.registry()\n  let h = r.histogram(\"x\", \"y\")\n  h.observe(0.3)\n  os.stdio.println(\"ok\")\n}\n"), 0o644)
	// two histograms, one with labels: another body makes the helper
	// before the closure's turn (the program it did not replay in)
	two := filepath.Join("..", "llvm", "testdata", "golden", "std_default_call")
	cache := filepath.Join(work, "cache")
	for _, d := range []string{one, two} {
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, filepath.Base(d)+".bin"), "."))
		cmd.Dir = d
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_BIN_CACHE=off", "XO_WHOLE_BUILD=off", "XO_SHARED_PACK=off", "XO_FE_KEEP_DIR="+filepath.Join(work, "kept"))
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", filepath.Base(d), err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s: a front end cache entry did not replay:\n%s", filepath.Base(d), log)
		}
	}
	out, err := testtmp.Guard(exec.Command(filepath.Join(work, "std_default_call.bin"))).Output()
	if err != nil || !strings.Contains(string(out), `db_seconds_bucket{table="users",le="0.05"} 1`) {
		t.Errorf("the second program's run: %v\n%s", err, out)
	}
}

// TestFrontCacheClosureReadMapHelper: a closure's front end entry that
// read a Map helper another body made (std/metrics' cells_of and
// series_of closures call xo.maph.logget[Map[Str, Int]], which
// internal/llvm golden metrics_child makes before them) replays in a
// program where nothing made it yet (metrics_empty). Before (2026-11-15,
// TestWarmBuildSequence on main at 1eef3ee9e), the entry listed the
// helper as a read, missed there, and the build was made again without
// the cache; the entry now records such a helper as made whole.
func TestFrontCacheClosureReadMapHelper(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-femaphelper-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	cache := filepath.Join(work, "cache")
	for _, prog := range []string{"metrics_child", "metrics_empty"} {
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, prog+".bin"), "."))
		cmd.Dir = filepath.Join("..", "llvm", "testdata", "golden", prog)
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_BIN_CACHE=off", "XO_WHOLE_BUILD=off", "XO_SHARED_PACK=off", "XO_FE_KEEP_DIR="+filepath.Join(work, "kept"))
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", prog, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s after metrics_child: a front end cache entry did not replay:\n%s", prog, log)
		}
	}
	want, err := os.ReadFile(filepath.Join("..", "llvm", "testdata", "golden", "metrics_empty", "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := testtmp.Guard(exec.Command(filepath.Join(work, "metrics_empty.bin"))).Output()
	if len(out) == 0 || !strings.Contains(string(want), strings.TrimSpace(string(out))) {
		t.Errorf("metrics_empty's run printed %q, want the stdout of its want.txt", out)
	}
}

// TestFrontCacheClosureReadDropList: a closure's front end entry that
// read a list's drop function another body made (std/grpc's serve_call
// closures call xo.droplist[Map[Str, Str]] and xo.droplist[Str], which
// internal/llvm golden grpc_health_watch makes before them) replays in a
// program where nothing made it yet (grpchealth_calls). Before
// (2026-11-20, TestWarmBuildSequence on main at a17d5467c, task #557),
// the entry listed the function as a read, missed there, and the build
// was made again without the cache; the entry now records it as made
// whole, as it does a Map helper. The replayed build equals a build
// without the cache.
func TestFrontCacheClosureReadDropList(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fedroplist-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	cache := filepath.Join(work, "cache")
	// one file name for every build: a Mach-O binary holds its own
	build := func(prog, dir string, env ...string) []byte {
		out := filepath.Join(work, dir, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = filepath.Join("..", "llvm", "testdata", "golden", prog)
		cmd.Env = append(warmSeqEnv(), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", prog, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s: a front end cache entry did not replay:\n%s", prog, log)
		}
		bin, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return bin
	}
	// the environments of TestWarmBuildSequence's pairs: xo's defaults on
	// a fresh cache, against a build with every cache off
	on := []string{"XO_BACKEND_CACHE_DIR=" + cache, "XO_FE_KEEP_DIR=" + filepath.Join(work, "kept")}
	build("grpc_health_watch", "first", on...)
	warm := build("grpchealth_calls", "warm", on...)
	cold := build("grpchealth_calls", "cold", "XO_BACKEND_CACHE=off", "XO_FE_CACHE=off", "XO_CHK_CACHE=off", "XO_BIN_CACHE=off",
		"XO_SEPCOMP=0", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cold-cache"))
	if !bytes.Equal(warm, cold) {
		t.Errorf("grpchealth_calls after grpc_health_watch differs from its build without the cache: %s", warmDiff(warm, cold))
	}
}

// TestFrontCacheClosureReadHandle: a closure's front end entry that read
// a handle type another body made after its owner's body began
// (std/http's Server.serve closures read Chan[()], which internal/llvm
// golden websocket_stop makes before their jobs) replays in a program
// where nothing made it yet (websocket). Before (2026-11-20, task #573,
// found by TestWarmBuildSequence over every golden with seed 569001),
// the entry listed the type as a read and missed there ("its entry
// missed: read type Chan[()]"), and the build was made again without the
// cache; fe_seal's owner check covers only types from before the owner's
// body. A handle type is its name and type arguments, so the entry now
// records it as made (name_made), as a list or function type. The
// replayed build equals a build without the cache.
func TestFrontCacheClosureReadHandle(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fehandle-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	cache := filepath.Join(work, "cache")
	// one file name for every build: a Mach-O binary holds its own
	build := func(prog, dir string, env ...string) []byte {
		out := filepath.Join(work, dir, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = filepath.Join("..", "llvm", "testdata", "golden", prog)
		cmd.Env = append(warmSeqEnv(), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", prog, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s: a front end cache entry did not replay:\n%s", prog, log)
		}
		bin, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return bin
	}
	// the environments of TestWarmBuildSequence's pairs: xo's defaults on
	// a fresh cache, against a build with every cache off
	on := []string{"XO_BACKEND_CACHE_DIR=" + cache, "XO_FE_KEEP_DIR=" + filepath.Join(work, "kept")}
	build("websocket_stop", "first", on...)
	warm := build("websocket", "warm", on...)
	cold := build("websocket", "cold", "XO_BACKEND_CACHE=off", "XO_FE_CACHE=off", "XO_CHK_CACHE=off", "XO_BIN_CACHE=off",
		"XO_SEPCOMP=0", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cold-cache"))
	if !bytes.Equal(warm, cold) {
		t.Errorf("websocket after websocket_stop differs from its build without the cache: %s", warmDiff(warm, cold))
	}
}

// TestFrontCacheClosureReadGeneric: a closure's front end entry that
// found a generic instance another body made (std/tls's server_vpeer
// closures call prelude.list_map[List[Bytes], List[x509.Certificate],
// Never], which internal/llvm golden tls_ekm instantiates before their
// jobs) does not break the build of a program where nothing made it yet
// (tls_errors). Before (2026-11-20, task #574, found by
// TestWarmBuildSequence over every golden with seed 569001), the
// closure's entry missed ("its entry missed: generic NNNN:
// prelude.list_map[...]"), and a closure cannot be built from its
// source, so the build was made again without the cache. The owner's
// entry now lists its closures' generic instances (fe_seal) and misses
// first, quietly: its body is built from source. The build equals a
// build without the cache.
func TestFrontCacheClosureReadGeneric(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fegeneric-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	cache := filepath.Join(work, "cache")
	// one file name for every build: a Mach-O binary holds its own
	build := func(prog, dir string, env ...string) []byte {
		out := filepath.Join(work, dir, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = filepath.Join("..", "llvm", "testdata", "golden", prog)
		cmd.Env = append(warmSeqEnv(), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", prog, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s: a front end cache entry did not replay:\n%s", prog, log)
		}
		bin, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return bin
	}
	// the environments of TestWarmBuildSequence's pairs: xo's defaults on
	// a fresh cache, against a build with every cache off
	on := []string{"XO_BACKEND_CACHE_DIR=" + cache, "XO_FE_KEEP_DIR=" + filepath.Join(work, "kept")}
	build("tls_ekm", "first", on...)
	warm := build("tls_errors", "warm", on...)
	cold := build("tls_errors", "cold", "XO_BACKEND_CACHE=off", "XO_FE_CACHE=off", "XO_CHK_CACHE=off", "XO_BIN_CACHE=off",
		"XO_SEPCOMP=0", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cold-cache"))
	if !bytes.Equal(warm, cold) {
		t.Errorf("tls_errors after tls_ekm differs from its build without the cache: %s", warmDiff(warm, cold))
	}
}

// TestFrontCacheClosureReadMadeType: a closure's front end entry that
// read types another body made where it was recorded replays in a
// program where nothing made them yet. tls.vconn_wrap's closures read
// Result[x509.Certificate, x509.CertErr] and x509.CertErr, which
// internal/gen's test_fakenet_tls made before them and test_smtp does
// not; before (2026-11-11, seen in the 0.48.1 release verify), the entry
// missed there, and a closure's entry cannot fall back to its source, so
// the build printed "did not replay" and was made again without the
// cache. The entry now records such types as made, with their shapes.
func TestFrontCacheClosureReadMadeType(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fereadtype-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	gen := filepath.Join("..", "llvm", "testdata", "testgolden")
	for _, g := range []string{"test_fakenet_tls", "test_smtp", "test_fakenet_raw"} {
		cmd := testtmp.Guard(exec.Command(xo, "test", "--no-gc", "--backend=arm64", "-v", filepath.Join(gen, g)))
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_BUILD_DIR="+filepath.Join(work, "build"), "XO_TRACEBACK=0", "XO_FE_KEEP_DIR="+filepath.Join(work, "kept"))
		log, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(log), " 0 failed") {
			t.Fatalf("%s: xo test: %v\n%s", g, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s: a front end cache entry did not replay:\n%s", g, log)
		}
	}
}

// TestFrontCacheTypeNaming: an entry names the types it uses as the
// program that recorded it did, and a user type two loaded modules both
// declare is named by its module path (ssa ambiguous_type_names), so a
// program that loads only one of them names it otherwise and reads
// other entries (2026-11-04: aws's sigv4 bodies recorded in `xo test
// ./config`, where config.Options sits beside sigv4.Options, did not
// replay in `xo test ./credentials/stscreds`; ssa fecache.xo names_key).
func TestFrontCacheTypeNaming(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fenames-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	files := map[string]string{
		"xo.mod":       "module fenames\n",
		"sig/sig.xo":   "pub struct Options {\n  pub region: Str\n  pub service: Str\n}\n\nfn cred_scope(date: Str, opts: Options) -> Str {\n  \"${date}/${opts.region}/${opts.service}\"\n}\n\npub fn sign(date: Str, opts: Options) -> Str {\n  let o = Options{region: opts.region, service: \"${opts.service}!\"}\n  cred_scope(date, o)\n}\n",
		"conf/conf.xo": "use fenames/sig\n\npub struct Options {\n  pub region: Str\n}\n\npub fn signed(o: Options) -> Str {\n  sig.sign(\"20261104\", sig.Options{region: o.region, service: \"sts\"})\n}\n",
		// both Options loaded: sig's is named fenames/sig.Options
		"a/main.xo": "use fenames/conf\n\nfn main(os: Os) {\n  os.stdio.println(conf.signed(conf.Options{region: \"us-east-1\"}))\n}\n",
		// only sig's: named Options
		"b/main.xo": "use fenames/sig\n\nfn main(os: Os) {\n  os.stdio.println(sig.sign(\"20261104\", sig.Options{region: \"eu-west-1\", service: \"s3\"}))\n}\n",
	}
	for name, text := range files {
		if err := os.MkdirAll(filepath.Join(src, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := filepath.Join(work, "cache")
	for _, p := range []struct{ dir, want string }{{"a", "20261104/us-east-1/sts!"}, {"b", "20261104/eu-west-1/s3!"}} {
		bin := filepath.Join(work, p.dir+".bin")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", bin, "./"+p.dir))
		cmd.Dir = src
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_BIN_CACHE=off", "XO_WHOLE_BUILD=off", "XO_SHARED_PACK=off", "XO_FE_KEEP_DIR="+filepath.Join(work, "kept"))
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build: %v\n%s", p.dir, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Errorf("%s: a front end cache entry did not replay:\n%s", p.dir, log)
		}
		out, err := testtmp.Guard(exec.Command(bin)).Output()
		if err != nil || strings.TrimSpace(string(out)) != p.want {
			t.Errorf("%s: run: %v: %q, want %q", p.dir, err, out, p.want)
		}
	}
}

// TestFrontCacheRootAndLibrary: one cache across `xo test` of each
// package (a package root, then a library of the next) and `xo run`,
// with b declaring an Options and a sanitize_code beside a's (shared
// names) and inlining a.error_code, and a's error_code switched between
// a body that calls sanitize_code and one that does not: every build
// gives its own body's answers (aws-19, 2026-11-04: a replayed
// restjson.error_code inlined into a test package's function failed
// "runtime call restjson.sanitize_code" once, on a shared cache since
// replaced; this pins the root, library and shared name cases), and a
// second module named a, whose programs name the library's functions by
// their path (2026-11-04: aws's internal/protocoltest/restjson beside
// protocol/restjson; jsonrpc10's entries replayed there called
// `restjson.sanitize_code`, "runtime call", until the front end cache
// keyed the path named modules).
func TestFrontCacheRootAndLibrary(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	t.Parallel()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-ferootlib-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	aBody := "pub struct Options {\n  pub n: Int\n}\n\npub fn sanitize_code(raw: Str) -> Str {\n  let head = (raw.cut(\":\") ?? (raw, \"\")).0\n  match head.cut(\"#\") {\n    Some((_, name)) => name.trim()\n    None => head.trim()\n  }\n}\n\nfn field(o: Options) -> Str? {\n  if o.n > 2 { Some(\"n#Big\") } else { None }\n}\n\npub fn error_code(h: Str, o: Options) -> Str {\n  if h != \"\" {\n    return CALL\n  }\n  if let Some(c) = field(o) {\n    return sanitize_code(c)\n  }\n  \"\"\n}\n"
	files := map[string]string{
		"xo.mod":      "module ferootlib\n",
		"a/a_test.xo": "test \"a\" {\n  expect(error_code(\"p#Foo:x\", Options{n: 0})) == WANT\n  expect(error_code(\"\", Options{n: 3})) == \"Big\"\n}\n",
		"b/b.xo":      "use ferootlib/a\n\npub struct Options {\n  pub s: Str\n}\n\npub fn sanitize_code(raw: Str) -> Str {\n  \"b:${raw}\"\n}\n\npub fn decode(h: Str, o: Options) -> Str {\n  \"${a.error_code(h, a.Options{n: o.s.len()})}/${sanitize_code(o.s)}\"\n}\n",
		"b/b_test.xo": "test \"b\" {\n  expect(decode(\"p#Foo:x\", Options{s: \"ab\"})) == \"${WANT}/b:ab\"\n  expect(decode(\"\", Options{s: \"abc\"})) == \"Big/b:abc\"\n}\n",
		"c/c.xo":      "use ferootlib/a\nuse ferootlib/b\n\npub fn both(h: Str) -> Str {\n  \"${a.error_code(h, a.Options{n: 4})}|${b.decode(h, b.Options{s: \"xyz\"})}\"\n}\n",
		"c/c_test.xo": "test \"c\" {\n  expect(both(\"p#Foo:x\")) == \"${WANT}|${WANT}/b:xyz\"\n}\n",
		"d/d.xo":      "use ferootlib/a\n\npub fn only(h: Str) -> Str {\n  a.error_code(h, a.Options{n: h.len()})\n}\n",
		"d/d_test.xo": "test \"d\" {\n  expect(only(\"p#Foo:x\")) == WANT\n}\n",
		"main.xo":     "use ferootlib/c\nuse ferootlib/d\n\nfn main(os: Os) {\n  os.stdio.println(\"${c.both(\"\")} ${d.only(\"p#Foo:x\")}\")\n}\n",
		// a second module named a: the library's functions are named by
		// their path in its programs, and by `a.` in the others
		"t/a/t.xo":      "use ferootlib/a\n\npub fn via(h: Str) -> Str {\n  a.error_code(h, a.Options{n: 3})\n}\n",
		"t/a/t_test.xo": "test \"t/a\" {\n  expect(via(\"p#Foo:x\")) == WANT\n  expect(via(\"\")) == \"Big\"\n}\n",
	}
	// v2 calls sanitize_code where v1 trims, so each answers differently
	versions := []struct{ call, want string }{
		{"h.trim()", `"p#Foo:x"`},
		{"sanitize_code(h)", `"Foo"`},
		{"h.trim()", `"p#Foo:x"`},
		{"sanitize_code(h)", `"Foo"`},
	}
	cache := filepath.Join(work, "cache")
	for i, v := range versions {
		texts := map[string]string{"a/a.xo": strings.Replace(aBody, "CALL", v.call, 1)}
		for name, text := range files {
			texts[name] = strings.ReplaceAll(text, "WANT", v.want)
		}
		for name, text := range texts {
			if err := os.MkdirAll(filepath.Join(src, filepath.Dir(name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, p := range []string{"a", "b", "t/a", "c", "d", "."} {
			args := []string{"test", "--backend=arm64", "./" + p}
			if p == "." {
				args = []string{"run", "--backend=arm64", "."}
			}
			cmd := testtmp.Guard(exec.Command(xo, args...))
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_BIN_CACHE=off")
			log, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("version %d, %s: xo %s: %v\n%s", i+1, p, args[0], err, log)
				continue
			}
			if strings.Contains(string(log), "did not replay") {
				t.Errorf("version %d, %s: a front end cache entry did not replay:\n%s", i+1, p, log)
			}
			if p == "." {
				want := "Big|Big/b:xyz " + strings.Trim(v.want, `"`)
				if got := strings.TrimSpace(string(log)); got != want {
					t.Errorf("version %d: run: %q, want %q", i+1, got, want)
				}
			}
		}
	}
}

// TestFirstEditAfterColdParts: a program of more than PART_PACK_FIRST
// parts but under PART_PACK_FIRST_BYTES (the HTTP server, 35) packs its
// parts on its build target's first build, so the first edit after a
// cold build and the builds the run cache served regenerates only the
// edited part, on arm64 and amd64 (2026-10-27: it regenerated all 35,
// emit 67 ms against 24 ms with them; compiler/xo bcache.xo
// fn_cache_store).
func TestFirstEditAfterColdParts(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-firstedit-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	parts := regexp.MustCompile(`cache parts (\d+)/(\d+) reused`)
	for _, target := range []string{"", "linux/amd64"} {
		name := strings.ReplaceAll(target, "/", "-")
		if name == "" {
			name = "host"
		}
		src := filepath.Join(work, name, "src")
		if err := os.CopyFS(src, os.DirFS(filepath.Join(root, "bench", "perf", "http", "xo"))); err != nil {
			t.Fatal(err)
		}
		build := func() string {
			t.Helper()
			args := []string{"build", "--phase-times", "-o", filepath.Join(work, name, progExe)}
			if target != "" {
				args = append(args, "--targets="+target)
			}
			cmd := testtmp.Guard(exec.Command(xo, append(args, ".")...))
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, name, "cache"), "XO_BIN_CACHE="+filepath.Join(work, name, "bin"), "XO_BACKEND_CACHE=on",
				// the run cache, which this package turns off (arm64_test.go),
				// serves the unchanged second build as for a user
				"XO_WHOLE_BUILD=on")
			log, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: xo build: %v\n%s", name, err, log)
			}
			return string(log)
		}
		cold := build()
		if m := parts.FindStringSubmatch(cold); m == nil {
			t.Fatalf("%s: the cold build has no cache parts line (not split?):\n%s", name, cold)
		} else if n, _ := strconv.Atoi(m[2]); n < 16 {
			t.Fatalf("%s: %d parts, not more than PART_PACK_FIRST: the test checks nothing new", name, n)
		}
		if second := build(); !strings.Contains(second, "phase run_cache ") {
			// the cold build's run cache lines too: whether it stored an
			// entry, and under which key (2026-11-07: a miss here only in
			// the full suite on the second linux/arm64 host)
			var runs []string
			for _, l := range strings.Split(cold, "\n") {
				if strings.Contains(l, "run_cache") || strings.Contains(l, "cache run") || strings.Contains(l, "std variant") {
					runs = append(runs, l)
				}
			}
			t.Fatalf("%s: the second build was not served by the run cache:\n%s\nthe cold build's run cache lines:\n%s", name, second, strings.Join(runs, "\n"))
		}
		f := filepath.Join(src, "main.xo")
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		edited := strings.Replace(string(b), `log.info("listening",`, `log.info("listening on",`, 1)
		if edited == string(b) {
			t.Fatalf("%s: main.xo has no log.info(\"listening\", to edit", name)
		}
		if err := os.WriteFile(f, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		edit := build()
		m := parts.FindStringSubmatch(edit)
		if m == nil {
			t.Fatalf("%s: no cache parts line:\n%s", name, edit)
		}
		ph, _ := strconv.Atoi(m[1])
		pn, _ := strconv.Atoi(m[2])
		if ph != pn-1 {
			t.Errorf("%s: the first edit after a cold build reused %d of %d parts, want all but the edited one", name, ph, pn)
		}
	}
}

// TestWindowsWarmEditEntryShims: a windows/amd64 edit through the
// per-function cache, of a program with C ABI entry functions (llvm-fib:
// tasks, element drops, constant builders), builds and writes what a
// build with the cache off writes. The entry functions' Win64 shims read
// their parameters' types, which an undecoded cached function has no
// blocks for (w64_exports faulted on index 0, 2026-10-27).
func TestWindowsWarmEditEntryShims(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-winshim-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.CopyFS(src, os.DirFS(filepath.Join(root, "bench", "perf", "llvm", "xo", "fib"))); err != nil {
		t.Fatal(err)
	}
	n := 0
	build := func(mode string) ([]byte, string) {
		t.Helper()
		n++
		out := filepath.Join(work, fmt.Sprintf("out%d", n), "prog")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=amd64", "--targets=windows/amd64", "--phase-times", "-o", out, "."))
		cmd.Dir = src
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache-"+mode), "XO_BACKEND_CACHE="+mode, "XO_WHOLE_BUILD=off")
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (cache %s): %v\n%s", mode, err, log)
		}
		b, err := os.ReadFile(out + ".exe")
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	edit := func(from, to string) {
		t.Helper()
		f := filepath.Join(src, "main.xo")
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		e := strings.Replace(string(b), from, to, 1)
		if e == string(b) {
			t.Fatalf("main.xo has no %q", from)
		}
		if err := os.WriteFile(f, []byte(e), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	build("on")
	edit("if n < 2 {", "if n < 3 {")
	got, log := build("on")
	if !regexp.MustCompile(`cache functions [1-9]\d*/\d+ reused`).MatchString(log) {
		t.Fatalf("the edit read no function from the cache, so the test checks nothing:\n%s", log)
	}
	if want, _ := build("off"); !bytes.Equal(got, want) {
		t.Errorf("the edit through the cache differs from a build with the cache off")
	}
}

// TestLinkKeyFollowsObjects: the link's cache key names each object by
// its back-end cache key (2026-10-27), not by hashing its bytes. Through
// one backend and one binary cache, a body edit, its revert, and the same
// source built from another directory (with --trimpath=false the debug
// information's slots name it, so its binary differs) each give the file a cold build in fresh caches writes: a key that
// missed a change would serve the earlier binary.
func TestLinkKeyFollowsObjects(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-linkkey-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	srcs := []string{filepath.Join(work, "a", "src"), filepath.Join(work, "b", "src")}
	for _, s := range srcs {
		if err := os.CopyFS(s, os.DirFS(filepath.Join(root, "bench", "perf", "llvm", "xo", "fib"))); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	// build src through caches (or fresh ones when cold), the output named
	// prog in a directory of its own (an ad hoc signature names the file)
	build := func(src string, cold bool) []byte {
		t.Helper()
		n++
		cache, bin := filepath.Join(work, "cache"), filepath.Join(work, "bin")
		if cold {
			cache, bin = filepath.Join(work, fmt.Sprintf("cold%d", n), "cache"), filepath.Join(work, fmt.Sprintf("cold%d", n), "bin")
		}
		// one output path for every build (removed first, so a binary
		// cache link is never written through): a PE names its PDB by
		// path, so builds to out1 and out2 differed on Windows whatever
		// the key (winarm VM, 2026-11-10)
		out := filepath.Join(work, "out", progExe)
		os.Remove(out)
		os.Remove(strings.TrimSuffix(out, ".exe") + ".pdb")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--phase-times", "--trimpath=false", "-o", out, "."))
		cmd.Dir = src
		// no run cache, so each build links (or takes its link from the
		// binary cache)
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BIN_CACHE="+bin, "XO_BACKEND_CACHE=on", "XO_WHOLE_BUILD=off")
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		if !strings.Contains(string(log), "cache parts ") {
			t.Fatalf("not a split build, so no object has a cache key:\n%s", log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	edit := func(src, from, to string) {
		t.Helper()
		f := filepath.Join(src, "main.xo")
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		e := strings.Replace(string(b), from, to, 1)
		if e == string(b) {
			t.Fatalf("main.xo has no %q", from)
		}
		if err := os.WriteFile(f, []byte(e), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	first := build(srcs[0], false)
	edit(srcs[0], "if n < 2 {", "if n < 3 {")
	if got, want := build(srcs[0], false), build(srcs[0], true); !bytes.Equal(got, want) {
		t.Errorf("the edited build differs from a cold build of the edit")
	}
	edit(srcs[0], "if n < 3 {", "if n < 2 {")
	if got := build(srcs[0], false); !bytes.Equal(got, first) {
		t.Errorf("the reverted build differs from the first build")
	}
	if got, want := build(srcs[1], false), build(srcs[1], true); !bytes.Equal(got, want) {
		t.Errorf("the build from another directory differs from a cold build there")
	}
}

// TestWindowsPDBObjCheck (tier 2 of the PDB design, step 1): every
// function of a windows/amd64 build read from its own object's DWARF, with
// the object's relocations applied against bases of its own (macho
// obj_dwarf), has the facts the PDB is made from (size, inlined calls and
// their ranges, variables, line rows) that the same function has in the
// linked image's DWARF, relative to its start (XO_PDB_OBJ_CHECK=1 prints
// "N functions, M differ"). The HTTP server's 1299 functions matched on
// 2026-10-27; this program has inlining and a split build's parts.
func TestWindowsPDBObjCheck(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-pdbobj-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.CopyFS(src, os.DirFS(filepath.Join(root, "bench", "perf", "http", "xo"))); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=amd64", "--targets=windows/amd64", "-o", filepath.Join(work, "out", progExe), "."))
	cmd.Dir = src
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_PDB_OBJ_CHECK=1")
	log, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xo build: %v\n%s", err, log)
	}
	m := regexp.MustCompile(`XO_PDB_OBJ_CHECK: (\d+) functions, (\d+) differ`).FindStringSubmatch(string(log))
	if m == nil || m[1] == "0" || m[2] != "0" {
		t.Fatalf("XO_PDB_OBJ_CHECK: want some functions and 0 differ:\n%s", log)
	}
	// step 2a: the PDB made from the objects' own DWARF and the link's
	// layout (macho merge_facts, pe_pdb_facts) is the image's, byte for byte
	cmd = testtmp.Guard(exec.Command(xo, "build", "--backend=amd64", "--targets=windows/amd64", "-o", filepath.Join(work, "out2", progExe), "."))
	cmd.Dir = src
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_PDB_OBJ_CHECK=2")
	log, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xo build: %v\n%s", err, log)
	}
	if !strings.Contains(string(log), "XO_PDB_OBJ_CHECK=2: the PDB from the objects is identical") {
		t.Fatalf("XO_PDB_OBJ_CHECK=2: want an identical PDB:\n%s", log)
	}
	// step 2a': each function's rows and inline sites made from its own
	// object (macho obj_pdb, pre_procs): the same PDB
	cmd = testtmp.Guard(exec.Command(xo, "build", "--backend=amd64", "--targets=windows/amd64", "-o", filepath.Join(work, "out3", progExe), "."))
	cmd.Dir = src
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_PDB_OBJ_CHECK=3")
	log, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xo build: %v\n%s", err, log)
	}
	if !strings.Contains(string(log), "XO_PDB_OBJ_CHECK=3: the PDB from the objects' parts is identical") {
		t.Fatalf("XO_PDB_OBJ_CHECK=3: want an identical PDB:\n%s", log)
	}
	// the default PDB, from each object's cached part (cold in out, warm in
	// out3), is the image path's (XO_PDB_OBJ=0) byte for byte
	if ents, err := os.ReadDir(filepath.Join(work, "cache", "pdb")); err != nil || len(ents) == 0 {
		t.Fatalf("no PDB parts in the back-end cache (%v)", err)
	}
	cmd = testtmp.Guard(exec.Command(xo, "build", "--backend=amd64", "--targets=windows/amd64", "-o", filepath.Join(work, "out4", progExe), "."))
	cmd.Dir = src
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_PDB_OBJ=0")
	if log, err = cmd.CombinedOutput(); err != nil {
		t.Fatalf("xo build: %v\n%s", err, log)
	}
	want, err := os.ReadFile(filepath.Join(work, "out4", "prog.pdb"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"out", "out3"} {
		got, err := os.ReadFile(filepath.Join(work, d, "prog.pdb"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s/prog.pdb (from the objects' parts) differs from the image path's (%d and %d bytes)", d, len(got), len(want))
		}
	}
}

// A PDB part from the back-end cache is never one made for other debug
// settings: --trimpath=off (other paths in the objects' DWARF; trimmed is
// the default), --debug-info=off
// (no PDB) and back, and entries that do not decode give the image path's
// PDB (XO_PDB_OBJ=0) byte for byte. The xo's identity is in every key
// through the object's (compiler/macho and compiler/debug are codegen
// inputs, xotool.CodegenRoots).
func TestWindowsPDBPartKeys(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-pdbkeys-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := filepath.Join(work, "src")
	if err := os.CopyFS(src, os.DirFS(filepath.Join(root, "bench", "perf", "http", "xo"))); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache")
	// every build to one path: with --trimpath=off the image names its PDB
	// by its full path, which the GUID hashes
	build := func(out string, env []string, flags ...string) []byte {
		t.Helper()
		os.Remove(filepath.Join(work, "o", "prog.pdb"))
		args := append([]string{"build", "--backend=amd64", "--targets=windows/amd64"}, flags...)
		args = append(args, "-o", filepath.Join(work, "o", progExe), ".")
		cmd := testtmp.Guard(exec.Command(xo, args...))
		cmd.Dir = src
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on"), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build %v: %v\n%s", flags, err, log)
		}
		b, err := os.ReadFile(filepath.Join(work, "o", "prog.pdb"))
		if err != nil {
			return nil
		}
		return b
	}
	img := []string{"XO_PDB_OBJ=0"}
	plain := build("a", nil)
	if plain == nil || !bytes.Equal(plain, build("aref", img)) {
		t.Fatal("the default PDB differs from the image path's")
	}
	trim := build("t", nil, "--trimpath=off")
	if bytes.Equal(trim, plain) {
		t.Fatal("--trimpath=off gave the same PDB: the test cannot see a stale part")
	}
	if !bytes.Equal(trim, build("tref", img, "--trimpath=off")) {
		t.Error("--trimpath=off after a plain build: the PDB differs from the image path's (a stale part)")
	}
	if b := build("off", nil, "--debug-info=off"); b != nil {
		t.Error("--debug-info=off wrote a PDB")
	}
	if !bytes.Equal(build("a2", nil), plain) {
		t.Error("a plain build after --trimpath=off and --debug-info=off: the PDB differs (a stale part)")
	}
	// every part entry unreadable: the parts are made again
	n := 0
	filepath.WalkDir(filepath.Join(cache, "pdb"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
			return os.WriteFile(p, []byte("not a part"), 0o644)
		}
		return nil
	})
	if n == 0 {
		t.Fatal("no PDB parts in the back-end cache")
	}
	if !bytes.Equal(build("a3", nil), plain) {
		t.Error("with unreadable part entries: the PDB differs")
	}
}

// TestHollowWholeHitTexts: a warm build whose parts' facts keys all match
// a stored build (asmparts.xo incr_whole) reads its objects without the
// parts' facts or the reach, so a tool that reads the hollowed texts after
// all (XO_KEEP_ASM=1) gets them from a scan of the parts again
// (incr_texts): they must equal a cold build's.
func TestHollowWholeHitTexts(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds a program three times")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-hwhole-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "os_tasks")
	// build in cache name, a build directory per call; the kept text
	build := func(name, bd string, env ...string) string {
		t.Helper()
		bdir := filepath.Join(work, bd)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, "prog-"+bd), "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BUILD_DIR="+bdir, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, name)), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		ss, _ := filepath.Glob(filepath.Join(bdir, "*", "arm64", "prog-"+runtime.GOOS+".s"))
		if len(ss) != 1 {
			return ""
		}
		b, err := os.ReadFile(ss[0])
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cold := build("cold", "b1", "XO_KEEP_ASM=1")
	if cold == "" {
		t.Fatal("the cold XO_KEEP_ASM=1 build kept no prog-" + runtime.GOOS + ".s")
	}
	build("warm", "b2")
	whole := 0
	filepath.WalkDir(filepath.Join(work, "warm"), func(p string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "hwhole" {
			whole++
		}
		return nil
	})
	if whole == 0 {
		t.Fatal("the first warm build stored no hwhole entry, so the test checks nothing")
	}
	// the cold build's directory and output again: the text names them
	if warm := build("warm", "b1", "XO_KEEP_ASM=1"); warm != cold {
		t.Errorf("the kept text of a whole hit differs from a cold build's (%d bytes against %d)", len(warm), len(cold))
	}
}

// TestFrontCacheReplayMadeInterface: an interface value type a replayed
// front end cache entry made (fecache.xo makes an entry's named types
// before its bodies decode) is lowered again by the builder, with its
// methods and slot function types (iface_type's ifaces, itab_ft), when a
// body built from source uses it. On an empty cache, log_state's build
// records entries that make xo.iface[log.Handler]; log_error's then
// replays them and builds log.record from source, which saw each slot as
// its Int code word: XO1201 at std/native/log.xo (2026-11-13, the
// 2-hourly windows/amd64 cross build; the host target too; 0.51.0).
// log_error then log_with: log.record's entry reads Handler's slot
// function types from iface_type's side table (slot_ft), which another
// function's lowering made; unrecorded, log_with (where nothing had made
// them yet) tried the entry and warned "its body did not decode: no
// fn(log.Level) -> Bool" (2026-11-14, Xo Lang 2's TestWarmCacheSequence).
func TestFrontCacheReplayMadeInterface(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-feiface-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	for si, seq := range [][]string{{"log_state", "log_error"}, {"log_error", "log_with"}} {
		for _, target := range [][]string{{"--backend=arm64"}, {"--backend=amd64", "--target=windows/amd64"}} {
			cache := filepath.Join(work, fmt.Sprintf("cache-%d-%s", si, strings.ReplaceAll(target[len(target)-1], "/", "-")))
			for _, prog := range seq {
				args := append([]string{"build"}, target...)
				args = append(args, "-o", filepath.Join(work, "out", fmt.Sprintf("%d-%s%s", si, prog, progExe)), ".")
				cmd := testtmp.Guard(exec.Command(xo, args...))
				cmd.Dir = filepath.Join("..", "llvm", "testdata", "golden", prog)
				cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on", "XO_FE_KEEP_DIR="+filepath.Join(work, "fe-bad"))
				log, err := cmd.CombinedOutput()
				if err != nil || strings.Contains(string(log), "did not replay") {
					t.Errorf("%v: xo build %s after %v filled the cache: %v\n%s", target, prog, seq, err, log)
				}
			}
		}
	}
}

// TestFrontCacheSpecSameNameInstances: generic instances whose SSA names
// collide (Str's and Bytes' firsts[Str] and firsts[Str]#2, and the
// prelude's sorts) made ahead by speculative workers (decision 0637 stage
// 3) replay as the instance they were made for: with the workers
// deterministic (XO_FE_SPEC_WAIT) and each replay checked against the
// body lowered here (XO_FE_SPEC_VERIFY), the build passes, replays
// instances, and makes the binary the speculation-off build makes. An
// instance keyed by its SSA name replayed another instance in xo's own
// build (XO1510, 2026-11-14).
func TestFrontCacheSpecSameNameInstances(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fespec-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	dir := filepath.Join("..", "llvm", "testdata", "golden", "spec_instance_same_name")
	out := filepath.Join(work, "prog"+progExe)
	build := func(name string, env ...string) ([]byte, string) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache-"+name), "XO_BACKEND_CACHE=on", "XO_FE_STATS=1"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (%s): %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		run := testtmp.Guard(exec.Command(out))
		got, err := run.CombinedOutput()
		if err != nil || string(got) != "a 3\n1 2\n" {
			t.Fatalf("the program built with %s printed %q (%v), want \"a 3\\n1 2\\n\"", name, got, err)
		}
		return b, string(log)
	}
	_, log := build("spec", "XO_FE_SPEC=4", "XO_FE_SPEC_WAIT=1", "XO_FE_SPEC_VERIFY=1")
	m := regexp.MustCompile(`fe spec\.verify\.same (\d+)`).FindStringSubmatch(log)
	if m == nil || m[1] == "0" {
		t.Fatalf("no entry made ahead was replayed and verified:\n%s", log)
	}
	spec2, log2 := build("spec2", "XO_FE_SPEC=4", "XO_FE_SPEC_WAIT=1")
	if !regexp.MustCompile(`fe spec\.hit\.inst [1-9]`).MatchString(log2) {
		t.Errorf("no generic instance made ahead was replayed:\n%s", log2)
	}
	off, _ := build("off", "XO_FE_SPEC=0")
	if !bytes.Equal(spec2, off) {
		t.Error("the build replaying the workers' entries differs from the build without workers")
	}
}

// TestFrontCacheVerifyAcrossPrograms: two programs built in turn with one
// cache, the second under XO_BACKEND_CACHE=verify, record the bodies they
// share as the same entries (task #353, 2026-11-18). A flag a declare
// sets while a body records (a signature naming a concurrency type sets
// need_conc) is the body's, though declare runs with the log off:
// http.stream_request declared such a callee itself in http_duplex_h2tls
// but found it made in http_client_proxy, and the flag bits differed. A
// generic instance a body calls is compared by its key: http.dispatch's
// list_sort[Str] was `#2` in http_h2c after http_client, which a replay
// renames, but verify compared the names.
func TestFrontCacheVerifyAcrossPrograms(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	for _, seq := range [][]string{{"http_client_proxy", "http_duplex_h2tls"}, {"http_client", "http_h2c"}} {
		t.Run(seq[1], func(t *testing.T) {
			t.Parallel()
			work, err := testtmp.Dir("xo-feverify-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(work)
			for _, g := range seq {
				cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", filepath.Join(work, g, progExe), "."))
				cmd.Dir = filepath.Join("..", "llvm", "testdata", "golden", g)
				cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=verify")
				if log, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s: %v\n%s", g, err, log)
				}
			}
		})
	}
}

// feStat reads one XO_FE_STATS counter ("fe NAME N") from a build log; 0
// when the build printed none.
func feStat(log, name string) int {
	m := regexp.MustCompile(`(?m)^fe ` + regexp.QuoteMeta(name) + ` (\d+)$`).FindStringSubmatch(log)
	if m == nil {
		return 0
	}
	v, _ := strconv.Atoi(m[1])
	return v
}

// TestChkautoSampled: TestModuleCheckAuto's sample leaves the goldens that
// compile sqlite3.c (native_sqlite, native_sqlite_file, native_sqlite_math)
// out of a gate unless XO_CHKCACHE_SLOW=1 and builds it under the full
// tier (task #854); the 8th goldens and the fixed cases stay in.
func TestChkautoSampled(t *testing.T) {
	fixed := map[string]bool{"grpc_calls": true}
	for _, c := range []struct {
		i          int
		name       string
		tier, slow string
		want       bool
	}{
		{8, "native_sqlite", "", "", false},
		{8, "native_sqlite", "merge", "", false},
		{8, "native_sqlite", "", "1", true},
		{3, "native_sqlite", "", "1", true},
		{3, "native_sqlite", "full", "", true},
		// task #1541: the other goldens that compile sqlite3.c
		{8, "native_sqlite_file", "", "", false},
		{8, "native_sqlite_file", "", "1", true},
		{8, "native_sqlite_math", "", "", false},
		{8, "native_sqlite_math", "full", "", true},
		{16, "ret_bounds", "", "", true},
		{5, "ret_bounds", "", "", false},
		{5, "grpc_calls", "", "", true},
		{5, "ret_bounds", "full", "", true},
	} {
		if got := chkautoSampled(c.i, c.name, fixed, c.tier, c.slow); got != c.want {
			t.Errorf("chkautoSampled(%d, %s, tier %q, slow %q) = %v, want %v", c.i, c.name, c.tier, c.slow, got, c.want)
		}
	}
}

// TestChkautoShard (task #1845): XO_CHKAUTO_SHARD's shards of
// TestModuleCheckAuto's programs cover each program once, and a malformed
// value is an error.
func TestChkautoShard(t *testing.T) {
	var dirs []string
	for i := 0; i < 11; i++ {
		dirs = append(dirs, fmt.Sprint("p", i))
	}
	if got, err := chkautoShard(dirs, ""); err != nil || len(got) != 11 {
		t.Errorf("no shard: %v %v", got, err)
	}
	for _, n := range []int{1, 2, 3} {
		seen := map[string]int{}
		for k := 1; k <= n; k++ {
			got, err := chkautoShard(dirs, fmt.Sprintf("%d/%d", k, n))
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range got {
				seen[d]++
			}
		}
		for _, d := range dirs {
			if seen[d] != 1 {
				t.Errorf("N=%d: %s in %d shards", n, d, seen[d])
			}
		}
	}
	for _, bad := range []string{"0/2", "3/2", "1", "a/b", "1/0", "1/2x"} {
		if _, err := chkautoShard(dirs, bad); err == nil {
			t.Errorf("XO_CHKAUTO_SHARD=%s: no error", bad)
		}
	}
	// XO_FCACHE_SHARD (task #2070) shares the split; its error names it
	if _, err := progShard(dirs, "XO_FCACHE_SHARD", "5/4"); err == nil || !strings.Contains(err.Error(), "XO_FCACHE_SHARD") {
		t.Errorf("XO_FCACHE_SHARD=5/4: %v, want an error naming XO_FCACHE_SHARD", err)
	}
	if got, _ := progShard(dirs, "XO_FCACHE_SHARD", "2/4"); len(got) != 3 || got[0] != "p1" {
		t.Errorf("XO_FCACHE_SHARD=2/4: %v, want p1 p5 p9", got)
	}
}

// TestFrontCachePredecode (task #1567): a rebuild after an edit replays
// the unchanged bodies from the front end cache, and their bodies are
// decoded ahead on the task pool (fe_predecode) rather than one by one on
// the main fiber: an edited test of a 3,000 line module replayed 4,767
// bodies there. The edited build uses decoded-ahead bodies and makes the
// binary a build without workers (XO_FE_SPEC=0, no decoding ahead) makes.
func TestFrontCachePredecode(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fepre-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	src, err := os.ReadFile(filepath.Join("..", "llvm", "testdata", "golden", "http_client", "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(work, "prog")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	build := func(name, text string, env ...string) ([]byte, string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		// one file name for every build, each in its own directory: a darwin
		// binary's ad hoc signature names its output file, so two names
		// differ there alone (gotchas/darwin-binary-identity-output-name.md;
		// task #2496: edit and off failed on the Mac only)
		odir := filepath.Join(work, name)
		if err := os.MkdirAll(odir, 0o755); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(odir, "prog"+progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BACKEND_CACHE=on", "XO_FE_STATS=1"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (%s): %v\n%s", name, err, log)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b, string(log)
	}
	build("cold", string(src), "XO_FE_SPEC=4")
	edited := string(src) + "\nfn unused_after_edit() -> Int { 41 + 1 }\n"
	got, log := build("edit", edited, "XO_FE_SPEC=4")
	if n := feStat(log, "pre.used"); n == 0 {
		t.Fatalf("the edited build decoded no replayed body ahead (fe pre.used 0, pre.decoded %d, pre.left %d):\n%s", feStat(log, "pre.decoded"), feStat(log, "pre.left"), log)
	}
	off, _ := build("off", edited, "XO_FE_SPEC=0")
	if !bytes.Equal(got, off) {
		t.Error("the build with bodies decoded ahead differs from the build without workers")
	}
}
