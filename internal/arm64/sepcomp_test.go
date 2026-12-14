package arm64

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestSepcompLinks (decision 0388 stage 3): std built once on its own
// (xo dev stdcache: its store and facts), and a program built against it
// (XO_SEPCOMP: std's functions externs, std linked from its store)
// runs as the program built whole does, before and after an edit; the
// whole program's own std facts verify against std's (XO_STD_FACTS_VERIFY).
// The program passes a closure to std, has a by-reference var parameter
// of its own, and calls std's list, string and sort functions. A second,
// concurrent program (std's conc1 variant) passes a function constant to
// std (debug.router: specialize_args once cloned the extern, a body with
// no instructions, 2026-10-28).
func TestSepcompLinks(t *testing.T) {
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
	work, err := testtmp.Dir("xo-sepcomp-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	build := func(dir, out string, env ...string) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", out, "."))
		cmd.Dir = dir
		// the cache on as outside a gate (gate.sh exports it off;
		// gotchas/test-inherits-gate-cache-off.md)
		cmd.Env = append(append(os.Environ(), "XO_BACKEND_CACHE=on"), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xo build %s (%s): %v\n%s", dir, strings.Join(env, " "), err, log)
		}
	}
	run := func(bin string) string {
		t.Helper()
		out, err := testtmp.Guard(exec.Command(bin)).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", bin, err, out)
		}
		return string(out)
	}
	write := func(dir, src string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// std's store and facts through the std cache (xo dev stdcache: built
	// once per xo, target and concurrency, decision 0388)
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-std"))
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	store, facts := lines[0], lines[1]
	src := `struct Big {
  a: Int
  b: Int
  c: Int
  d: Int
  e: Int
  f: Int
  g: Int
  h: Int
  i: Int
  j: Int
  k: Int
  l: Int
  m: Int
  n: Int
  o: Int
  p: Int
  q: Int
  r: Int
  s: Int
  t: Int
  u: Int
  v: Int
  w: Int
  x: Int
  y: Int
  z: Int
  aa: Int
  bb: Int
  cc: Int
  dd: Int
  ee: Int
  ff: Int
  gg: Int
  hh: Int
}

fn bump(var s: Big, n: Int) {
  for i in 0..n {
    s.a = s.a + i
    s.hh = s.hh + s.a
  }
}

fn main(os: Os) {
  var xs: List[Int] = []
  for i in 0..20 {
    xs.push((i * 7) % 13)
  }
  let ys = xs.sort_by(fn(x) { -x })
  var s = Big{a: 1, b: 2, c: 3, d: 4, e: 5, f: 6, g: 7, h: 8, i: 9, j: 10, k: 11, l: 12, m: 13, n: 14, o: 15, p: 16, q: 17, r: 18, s: 19, t: 20, u: 21, v: 22, w: 23, x: 24, y: 25, z: 26, aa: 27, bb: 28, cc: 29, dd: 30, ee: 31, ff: 32, gg: 33, hh: 34}
  bump(s, 10)
  let words = "edit 0 of the program".split(" ")
  os.stdio.println("${ys.map(fn(y) { "${y}" }).join(",")} ${s.a} ${s.hh} ${words.len()} ${words[1].to_upper()}")
}
`
	prog := filepath.Join(work, progExe)
	write(prog, src)
	sep := []string{"XO_SEPCOMP=1", "XO_SEPCOMP_FACTS=" + facts, "XO_SEPCOMP_STORE=" + store, "XO_BACKEND_CACHE_DIR=" + filepath.Join(work, "c-sep")}
	for edit := 0; edit < 2; edit++ {
		if edit > 0 {
			write(prog, strings.Replace(src, "edit 0", "edit 1", 1))
		}
		whole := filepath.Join(work, "whole", progExe)
		build(prog, whole, "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-whole"), "XO_STD_FACTS_VERIFY="+facts)
		sepc := filepath.Join(work, "sep", progExe)
		build(prog, sepc, sep...)
		want, got := run(whole), run(sepc)
		if got != want {
			t.Fatalf("edit %d: the separately compiled program prints %q, the whole program %q", edit, got, want)
		}
	}
	// the concurrent variant: a facts directory (conc0.stdf, conc1.stdf)
	// and both stores, as the default sets them
	cmd = testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=1"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-std"))
	paths1, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache --conc=1: %v", err)
	}
	lines1 := strings.Fields(string(paths1))
	if len(lines1) != 2 {
		t.Fatalf("xo dev stdcache --conc=1 printed %q, want the store and the facts", paths1)
	}
	fdir := filepath.Join(work, "facts")
	if err := os.MkdirAll(fdir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]string{"conc0.stdf": facts, "conc1.stdf": lines1[1]} {
		if err := os.Symlink(f, filepath.Join(fdir, name)); err != nil {
			t.Fatal(err)
		}
	}
	prog2 := filepath.Join(work, "prog2")
	write(prog2, `use std/debug
use std/http

fn allow(_req: http.Request) -> Bool { true }

fn main(os: Os) {
  let r = debug.router(os.clock, allow)
  os.stdio.println("${r.call(http.new_request("GET", "/nothing")).status} ${r.call(http.new_request("GET", "/sched")).status}")
}
`)
	whole := filepath.Join(work, "whole", "prog2")
	build(prog2, whole, "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-whole"))
	sepc := filepath.Join(work, "sep", "prog2")
	build(prog2, sepc, "XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+fdir, "XO_SEPCOMP_STORE="+store, "XO_SEPCOMP_STORE_CONC="+lines1[0], "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-sep"))
	if want, got := run(whole), run(sepc); got != want {
		t.Fatalf("debug.router: the separately compiled program prints %q, the whole program %q", got, want)
	}
}

// TestSepcompDefault (decision 0388 stage 3, step d): with the default on
// (on by default; XO_SEPCOMP_DEFAULT=0 turns it off), a build for the host takes
// std's variants from the std cache and links separately (its phase line
// says so), runs as the whole program (XO_SEPCOMP=0) does, and
// XO_SEPCOMP=0 is never answered from the separately compiled entries.
func TestSepcompDefault(t *testing.T) {
	t.Parallel()
	// an arm64 host whose builds take std's variants by default: darwin,
	// linux and (since 2026-11-12) windows
	if runtime.GOARCH != "arm64" || !sepcompDefaultHost() {
		t.Skip("the host is not arm64 with separate compilation by default")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepdef-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "fn main(os: Os) {\n  let ws = \"a b c\".split(\" \")\n  os.stdio.println(\"${ws.len()} ${ws[2].to_upper()}\")\n}\n"
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func(out string, env ...string) string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", out, "."))
		cmd.Dir = prog
		// one cache for both modes: a whole program's entries and a
		// separate build's must not answer each other
		// without the full tier's XO_SEPCOMP=0 (xotool tierSepcomp):
		// this test is of the default
		cmd.Env = append(append(environWithout("XO_SEPCOMP"), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_SEPCOMP_BG=0"), env...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (%s): %v\n%s", strings.Join(env, " "), err, log)
		}
		return string(log)
	}
	run := func(bin string) string {
		t.Helper()
		out, err := testtmp.Guard(exec.Command(bin)).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", bin, err, out)
		}
		return string(out)
	}
	// std's variants in the test's cache first: a miss would build the
	// whole program (the Go tests run with XO_SEPCOMP_BG=0, so no
	// background build either)
	// what xo dev stdcache said (its store paths name its keys), for a
	// miss right after it (tier 58, 2026-11-07: "std variant: miss" in
	// the full suite only)
	var made strings.Builder
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"))
		out, err := stdRun(cmd.CombinedOutput)
		if err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
		fmt.Fprintf(&made, "xo dev stdcache --conc=%s:\n%s", c, out)
	}
	whole := filepath.Join(work, "whole")
	build(whole, "XO_SEPCOMP=0")
	sep := filepath.Join(work, "sep")
	log := build(sep)
	if !strings.Contains(log, "cache std ") {
		t.Fatalf("the default build did not ask the std cache:\n%s\n%s%s", log, made.String(), stdDirList(filepath.Join(work, "cache")))
	}
	if got, want := run(sep), run(whole); got != want || want != "3 C\n" {
		t.Fatalf("separately compiled %q, whole %q, want %q", got, want, "3 C\n")
	}
	// the whole program again from the shared cache: still whole
	whole2 := filepath.Join(work, "whole2")
	build(whole2, "XO_SEPCOMP=0")
	if run(whole2) != "3 C\n" {
		t.Fatal("the whole program rebuilt from the shared cache runs wrong")
	}
}

// environWithout is os.Environ() without NAME.
func environWithout(name string) []string {
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, name+"=") {
			env = append(env, e)
		}
	}
	return env
}

// TestSepcompSharedMade (decision 0388): a function the compiler makes on
// demand under a fixed name (xo.neterr for a network result, zero.T for
// a function type's zero value) is in std's store and in the program's
// part alike; both are weak, so the separately compiled link keeps one
// (Lang 1's default-on gate: `duplicate symbol _xo_f_xo_2eneterr` in the
// net goldens, `_xo_f_zero_2efn_28Int_...` in sql_driver), and the
// program prints its golden's output.
func TestSepcompSharedMade(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variants and programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepmade-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=1"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-std"))
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	for _, g := range []string{"net_echo", "sql_driver"} {
		dir := filepath.Join("..", "llvm", "testdata", "golden", g)
		bin := filepath.Join(work, g)
		b := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", bin, "."))
		b.Dir = dir
		b.Env = append(os.Environ(), "XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+lines[1], "XO_SEPCOMP_STORE="+lines[0], "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-"+g))
		if log, err := b.CombinedOutput(); err != nil {
			t.Fatalf("%s: xo build: %v\n%s", g, err, log)
		}
		run := testtmp.Guard(exec.Command("sh", filepath.Join("..", "..", "scripts", "golden-run.sh"), bin, dir))
		if out, err := run.CombinedOutput(); err != nil {
			t.Fatalf("%s: not the golden's output: %v\n%s", g, err, out)
		}
	}
}

// TestSepcompZeroValWeak: std's object defines its zero functions
// (zero.T) and fault exits' shared zero values (zero_val.T, ssa build.xo
// zero_val_of) weak, as a separately compiled program does: a program
// function built before any std function that makes one emits its own,
// and both copies were strong, so the link failed with `duplicate symbol
// _xo_f_zero__val_2enative_2ehttp_2eRequest` (aws issue 12, 2026-11-05:
// an S3 program's first build after std's variants were cached; a
// rebuild took std's copy). Which build makes it first depends on the
// program, so this reads std's part objects instead.
func TestSepcompZeroValWeak(t *testing.T) {
	t.Parallel()
	if !native() || runtime.GOOS != "darwin" {
		t.Skip("reads Mach-O objects with nm -m")
	}
	if testing.Short() {
		t.Skip("builds std's variant")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepzero-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-std"))
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	objs, err := filepath.Glob(filepath.Join(lines[0]+".parts", "*.o"))
	if err != nil || len(objs) == 0 {
		t.Fatalf("no part objects beside std's store %s: %v", lines[0], err)
	}
	seen := 0
	for _, o := range objs {
		out, err := exec.Command("nm", "-m", "--defined-only", o).Output()
		if err != nil {
			t.Fatalf("nm -m %s: %v", o, err)
		}
		for _, l := range strings.Split(string(out), "\n") {
			// the functions, not their local unwind tables ($ui, $ut)
			if !strings.Contains(l, "(__TEXT,__text)") || strings.Contains(l, "non-external") || (!strings.Contains(l, " _xo_f_zero__val_") && !strings.Contains(l, " _xo_f_zero_2e")) {
				continue
			}
			seen++
			if !strings.Contains(l, "weak") {
				t.Errorf("%s: a strong zero definition, which a program's own copy duplicates: %s", filepath.Base(o), strings.TrimSpace(l))
			}
		}
	}
	if seen == 0 {
		t.Fatalf("std's object defines no zero.T or zero_val.T function: the test no longer sees what it checks")
	}
}

// TestSepcompDebugInfo (decision 0388): a separately compiled program's
// debug information is a whole program's. Its first compile unit is its
// own (DW_AT_comp_dir the module's directory with --trimpath=off, as
// TestDebugLineDarwin wants: the store's std units came first, with
// "."), and -s or --debug-info=off leaves none, embedded or in a dSYM
// (std's store carries DWARF the program's own build left out).
func TestSepcompDebugInfo(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("dsymutil, dwarfdump and otool read a darwin binary's debug map (the linux/arm64 host, 2026-10-30)")
	}
	if testing.Short() {
		t.Skip("builds std's variants and programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepdbg-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-std"))
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"debug\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func(out string, flags ...string) string {
		t.Helper()
		bin := filepath.Join(work, out)
		b := testtmp.Guard(exec.Command(xo, append(append([]string{"build", "--backend=arm64"}, flags...), "-o", bin, ".")...))
		b.Dir = prog
		b.Env = append(os.Environ(), "XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+lines[1], "XO_SEPCOMP_STORE="+lines[0], "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "c-"+out))
		if log, err := b.CombinedOutput(); err != nil {
			t.Fatalf("xo build %s: %v\n%s", strings.Join(flags, " "), err, log)
		}
		return bin
	}
	// the DWARF through the binary's debug map (decision 0401: no __DWARF
	// in a separately compiled darwin binary): dsymutil's dSYM
	full := build("full", "--trimpath=off")
	if log, err := exec.Command("dsymutil", full, "-o", full+".dSYM").CombinedOutput(); err != nil {
		t.Fatalf("dsymutil: %v\n%s", err, log)
	}
	ci, err := exec.Command("dwarfdump", "--debug-info", full+".dSYM").CombinedOutput()
	if err != nil {
		t.Fatalf("dwarfdump: %v\n%s", err, ci)
	}
	cd := regexp.MustCompile(`DW_AT_comp_dir\s+\("([^"]*)"\)`).FindSubmatch(ci)
	want, _ := filepath.EvalSymlinks(prog)
	if cd == nil {
		t.Fatalf("no DW_AT_comp_dir in\n%s", ci)
	}
	if got, _ := filepath.EvalSymlinks(string(cd[1])); got != want {
		t.Errorf("the first unit's DW_AT_comp_dir is %s, want the program's %s", cd[1], prog)
	}
	// --debug-info=off: the program compiles none, and std's is left out
	if segs, _ := exec.Command("otool", "-l", build("off", "--debug-info=off")).CombinedOutput(); strings.Contains(string(segs), "segname __DWARF") || strings.Contains(string(segs), "segname __XODW") {
		t.Errorf("--debug-info=off left a __DWARF or __XODW segment")
	}
	stripped := build("q", "-s", "--dsym")
	if _, err := os.Stat(stripped + ".dSYM"); err == nil {
		t.Errorf("-s wrote %s.dSYM", stripped)
	}
	if segs, _ := exec.Command("otool", "-l", stripped).CombinedOutput(); strings.Contains(string(segs), "segname __DWARF") || strings.Contains(string(segs), "segname __XODW") {
		t.Errorf("-s left a __DWARF or __XODW segment in %s", stripped)
	}
}

// TestSepcompConstIds: a separately compiled program numbers its
// constants past std's (ssa show.xo const_base). From 0 they shared the
// process's constants table with std's store, so a program with five
// collection constants that called mime.detect_content_type faulted
// (SIGTRAP; 0.44.0 to 0.48.0 with more constants, SIGSEGV in other
// orders), and `xo test --std-module=mime` failed by value without a
// fault (gotchas/sepcomp-const-ids-shared-with-std.md).
func TestSepcompConstIds(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepconst-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	var src strings.Builder
	src.WriteString("use std/mime\n\nfn mk(n: Int) -> List[Str] {\n  var out: List[Str] = []\n  for i in 0..n {\n    out.push(\"c${i}\")\n  }\n  out\n}\n\n")
	var sum []string
	for k := 0; k < 5; k++ {
		fmt.Fprintf(&src, "const C%d: List[Str] = mk(%d)\n", k, k+1)
		sum = append(sum, fmt.Sprintf("C%d.len()", k))
	}
	src.WriteString("\nfn main(os: Os) {\n  os.stdio.println(\"${" + strings.Join(sum, " + ") + "}\")\n")
	src.WriteString("  os.stdio.println(mime.detect_content_type(b\"\\n<?xml!\"))\n  os.stdio.println(\"${C4[4]}\")\n}\n")
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	cmd := testtmp.Guard(exec.Command(xo, "run", "--backend=arm64", "--phase-times", "."))
	cmd.Dir = prog
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	log := string(out)
	if !strings.Contains(log, "reused") || !strings.Contains(log, "cache std ") {
		t.Fatalf("want std's variant reused (std from its store):\n%s", log)
	}
	if err != nil || !strings.Contains(log, "15\ntext/xml; charset=utf-8\nc4\n") {
		t.Fatalf("xo run, want 15, text/xml; charset=utf-8, c4: %v\n%s", err, log)
	}
	// the silent case: mime built from source over std's test variant read
	// std's constants as its own and returned wrong strings ("", another
	// input's hex) with no fault, so its tests failed by value
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--test", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --test --conc=%s: %v\n%s", c, err, out)
		}
	}
	mt := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "--std-module=mime"))
	mt.Dir = prog
	mt.Env = env
	out, err = mt.CombinedOutput()
	log = string(out)
	if !strings.Contains(log, "test=1 reused") {
		t.Fatalf("xo test --std-module=mime, want std's test variant reused:\n%s", log)
	}
	if err != nil || !strings.Contains(log, " 0 failed") || strings.Contains(log, "fatal error") {
		t.Fatalf("xo test --std-module=mime, want every test passing by value: %v\n%s", err, log)
	}
}

// TestSepcompTestVariant (decision 0436): `xo test` links std's test
// variant (std built in test mode: Fs calls on the test world's MemFs)
// when it is in the cache, and its tests, including one whose std
// calls go through MemFs, pass as the whole program's do.
func TestSepcompTestVariant(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's test variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-septest-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "fn main(os: Os) {\n}\n\ntest \"fs\" {\n  os.fs.create_dir_all(\"d/e\").or_fault(\"mk\")\n  os.fs.write(\"d/e/x.txt\", b\"hi\").or_fault(\"w\")\n  os.fs.copy(\"d/e/x.txt\", \"d/y.txt\").or_fault(\"cp\")\n  expect(os.fs.read(\"d/y.txt\").or_fault(\"r\")) == b\"hi\"\n  expect(os.fs.glob(\"d/*.txt\").or_fault(\"g\").len()) == 1\n  os.fs.remove_all(\"d\").or_fault(\"rm\")\n  expect(os.fs.exists(\"d\").or_fault(\"ex\")) == false\n}\n"
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--test", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --test --conc=%s: %v\n%s", c, err, out)
		}
	}
	test := func(extra ...string) string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "."))
		cmd.Dir = prog
		cmd.Env = append(append([]string{}, env...), extra...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo test (%s): %v\n%s", strings.Join(extra, " "), err, log)
		}
		return string(log)
	}
	whole := test("XO_SEPCOMP=0")
	if !strings.Contains(whole, "1 passed, 0 failed") {
		t.Fatalf("whole program:\n%s", whole)
	}
	os.RemoveAll(filepath.Join(work, "bin", "run"))
	sep := test()
	if !strings.Contains(sep, "test=1 reused") || !strings.Contains(sep, "1 passed, 0 failed") {
		t.Fatalf("with std's test variant:\n%s", sep)
	}
}

// TestSepcompStdModuleEdits (item 2 of the test speed queue): `xo test
// --std-module` links std's test variant, which is keyed without std's
// _test.xo files, so a module's edited tests still take the variant and
// are compiled fresh (one more test passes), and an edit to the module's
// own source never runs the store's stale code (the probe sees the new
// body).
func TestSepcompStdModuleEdits(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's test variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepstdmod-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	// a copy of std to edit
	std := filepath.Join(work, "std")
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	wd := filepath.Join(work, "wd")
	if err := os.MkdirAll(wd, 0o755); err != nil {
		t.Fatal(err)
	}
	// an interface method's thunk (xo.iface[SepProbe].SepImpl.v) std's
	// variant defines too, weak in both objects. After an edit the
	// program's from-source instance must replace the variant's, or the
	// variant's old body runs (2026-11-15: a pg mutant of
	// xo.iface[sql.DriverConn].native.sql.Traced.pipeline passed, since
	// the link kept the store's weak copy; gotchas/
	// std-module-weak-store-copy-wins.md)
	b64 := filepath.Join(std, "base64.xo")
	{
		f, err := os.OpenFile(b64, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.WriteString("\ninterface SepProbe {\n  fn v(self) -> Int\n}\n\nstruct SepImpl {\n  k: Int\n}\n\nfn (s: SepImpl) v() -> Int {\n  if s.k <= 0 { 51 } else { SepImpl{k: s.k - 1}.v() }\n}\n\nfn sepcomp_make(k: Int) -> SepProbe { SepImpl{k: k} }\n\npub fn sepcomp_use() -> Int { sepcomp_make(3).v() }\n")
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--test", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --test --conc=%s: %v\n%s", c, err, out)
		}
	}
	run := func() (string, error) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "--std-module=base64"))
		cmd.Dir = wd
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	passed := func(log string) int {
		m := regexp.MustCompile(`(\d+) passed`).FindStringSubmatch(log)
		if m == nil {
			t.Fatalf("no summary:\n%s", log)
		}
		n, _ := strconv.Atoi(m[1])
		return n
	}
	appendTo := func(p, s string) {
		f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(s); err != nil {
			t.Fatal(err)
		}
	}
	// the parse prefetch reads no more files than the check parses: the
	// parse list of the unedited build (std's runtime declared from
	// source, about 190 files in full) is not an edit build's (std from
	// its record), and prefetching it cost a json test's first edit
	// 95 MB of heap and half its check time (2026-11-11)
	prefetchFits := func(what, log string) {
		t.Helper()
		pf := regexp.MustCompile(`cache prefetch (\d+) files`).FindStringSubmatch(log)
		pc := regexp.MustCompile(`cache parse \d+/(\d+) reused`).FindStringSubmatch(log)
		if pf == nil || pc == nil {
			t.Fatalf("%s: want the cache prefetch and parse lines:\n%s", what, log)
		}
		f, _ := strconv.Atoi(pf[1])
		c, _ := strconv.Atoi(pc[1])
		if f > c {
			t.Errorf("%s: the parse prefetch read %d files and the check parsed %d: a list of another shape of check was prefetched", what, f, c)
		}
	}
	// a module whose importer imports it from its declaration file only
	// (std/http.xo `use std/multipart`, std/native/http.xo not): the
	// importer is built from source too, or it was declared from std's
	// record before multipart and saw none of its types (XO0601 "module
	// `multipart` has no type `Form`", 2026-11-11; gotchas/
	// std-module-test-new-module-importers.md)
	mp := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "--phase-times", "--std-module=multipart"))
	mp.Dir = wd
	mp.Env = env
	if out, err := mp.CombinedOutput(); err != nil || !strings.Contains(string(out), "test=1 reused") {
		t.Fatalf("xo test --std-module=multipart, want std's variant reused and its tests passing: %v\n%s", err, out)
	}
	log, err := run()
	if err != nil || !strings.Contains(log, "test=1 reused") {
		t.Fatalf("unchanged std: %v\n%s", err, log)
	}
	n := passed(log)
	tests := filepath.Join(std, "base64_test.xo")
	appendTo(tests, "\ntest \"sepcomp edit\" {\n  expect(encode(b\"x\")) == \"eA==\"\n}\n")
	log, err = run()
	if err != nil || !strings.Contains(log, "test=1 reused") || passed(log) != n+1 {
		t.Fatalf("after a test edit, want the variant reused and %d passed: %v\n%s", n+1, err, log)
	}
	prefetchFits("the test edit", log)
	appendTo(filepath.Join(std, "base64.xo"), "\nfn sepcomp_probe() -> Int { 41 }\n")
	appendTo(tests, "\ntest \"sepcomp probe\" {\n  expect(sepcomp_probe()) == 42\n}\n")
	log, err = run()
	if err == nil || !strings.Contains(log, "sepcomp probe") {
		t.Fatalf("after a source edit the probe (41, want 42) must fail by name:\n%s", log)
	}
	// the rest of std from the variant, base64 and its importers from
	// source
	if !strings.Contains(log, "module(s) from source") {
		t.Fatalf("after a source edit, want the variant reused with base64 from source:\n%s", log)
	}
	prefetchFits("the source edit", log)
	src := filepath.Join(std, "base64.xo")
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte(strings.Replace(string(b), "{ 41 }", "{ 42 }", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	log, err = run()
	if err != nil || !strings.Contains(log, "module(s) from source") || passed(log) != n+2 {
		t.Fatalf("after fixing the probe, want the variant reused and %d passed: %v\n%s", n+2, err, log)
	}
	// the method's edit (51 to 52) runs through the interface: the
	// variant's weak thunk still says 51
	b, err = os.ReadFile(b64)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b64, []byte(strings.Replace(string(b), "{ 51 }", "{ 52 }", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	appendTo(tests, "\ntest \"sepcomp iface\" {\n  expect(sepcomp_use()) == 52\n}\n")
	log, err = run()
	if err != nil || !strings.Contains(log, "module(s) from source") || passed(log) != n+3 {
		t.Fatalf("after an interface method's edit, want its new body (52) and %d passed: %v\n%s", n+3, err, log)
	}
}

// TestSepcompStdBuildEdit (task #299): a build after an edit of a std
// module links std's stored build variant from before the edit and builds
// the edited module and its std importers from source (std_near_env,
// XO_SEPCOMP_SOURCE), and runs the new bodies: a plain function, an
// interface method behind its thunk, a generic instance and a struct
// whose layout changed, passed through an instance (task #1726: code
// generation read the link view, which had dropped the source set, so
// the program's instances were weak and std's stored ones from before
// the edit ran, with the old layout). The build variant is all weak, as
// the test variant, or the link fails with a duplicate symbol; the
// program's helpers are strong, or the variant's old thunk runs
// (gotchas/std-module-weak-store-copy-wins.md). XO_STD_NEAR=off builds
// the whole program and prints the same.
func TestSepcompStdBuildEdit(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepstdbuild-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	std := filepath.Join(work, "std")
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	b64 := filepath.Join(std, "base64.xo")
	f, err := os.OpenFile(b64, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("\ninterface SepProbe {\n  fn v(self) -> Int\n}\n\nstruct SepImpl {\n  k: Int\n}\n\nfn (s: SepImpl) v() -> Int {\n  if s.k <= 0 { 51 } else { SepImpl{k: s.k - 1}.v() }\n}\n\nfn sepcomp_make(k: Int) -> SepProbe { SepImpl{k: k} }\n\npub fn sepcomp_use() -> Int { sepcomp_make(3).v() }\n\npub fn sepcomp_plain(n: Int) -> Int { n + 41 }\n\npub struct SepRec {\n  pub a: Str\n}\n\nfn sep_gen[T](x: T, n: Int) -> Int {\n  if n <= 0 { 6061 } else { sep_gen(x, n - 1) }\n}\n\nfn sep_keep[T](x: T, n: Int) -> T {\n  if n <= 0 { x } else { sep_keep(x, n - 1) }\n}\n\npub fn sepcomp_gen(n: Int) -> Int { sep_gen(true, n) }\n\npub fn sepcomp_rec(s: Str) -> Str { sep_keep(SepRec{a: s}, 3).a }\n")
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "use std/base64\n\nfn main(os: Os) {\n  os.stdio.println(\"${base64.sepcomp_plain(1)} ${base64.sepcomp_use()} ${base64.sepcomp_gen(2)} ${base64.sepcomp_rec(\"record-${os.env.args().len()}-abcdefghijklmnop\")} ${base64.encode(b\"hi\")}\")\n}\n"
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	n := 0
	build := func(extra ...string) (string, string) {
		t.Helper()
		n++
		exe := filepath.Join(work, fmt.Sprintf("p%d", n))
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", exe, "."))
		cmd.Dir = prog
		cmd.Env = append(append([]string{}, env...), extra...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (%s): %v\n%s", strings.Join(extra, " "), err, log)
		}
		out, err := exec.Command(exe).CombinedOutput()
		if err != nil {
			t.Fatalf("run (%s): %v\n%s", strings.Join(extra, " "), err, out)
		}
		return string(log), strings.TrimSpace(string(out))
	}
	edit := func(from, to string) {
		t.Helper()
		b, err := os.ReadFile(b64)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(b), from) != 1 {
			t.Fatalf("base64.xo: want one %q", from)
		}
		if err := os.WriteFile(b64, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	log, out := build()
	if !strings.Contains(log, "reused") || out != "42 51 6061 record-0-abcdefghijklmnop aGk=" {
		t.Fatalf("unchanged std: want the variant reused and \"42 51 6061 record-0-abcdefghijklmnop aGk=\", got %q\n%s", out, log)
	}
	for _, e := range []struct{ from, to, want string }{
		{"n + 41", "n + 42", "43 51 6061 record-0-abcdefghijklmnop aGk="},
		{"{ 51 }", "{ 52 }", "43 52 6061 record-0-abcdefghijklmnop aGk="},
		// a generic instance's body (task #1726: the program's
		// instances were weak and std's stored ones won)
		{"{ 6061 }", "{ 6062 }", "43 52 6062 record-0-abcdefghijklmnop aGk="},
		// a layout: fields before the Str, through an instance
		{"pub struct SepRec {\n  pub a: Str", "pub struct SepRec {\n  pub z: Int = 7\n  pub q: List[Int] = []\n  pub a: Str", "43 52 6062 record-0-abcdefghijklmnop aGk="},
	} {
		edit(e.from, e.to)
		log, out = build()
		if !strings.Contains(log, "module(s) from source") || out != e.want {
			t.Fatalf("after %q to %q: want the stored variant with base64 from source and %q, got %q\n%s", e.from, e.to, e.want, out, log)
		}
		if _, whole := build("XO_STD_NEAR=off"); whole != out {
			t.Fatalf("after %q to %q: XO_STD_NEAR=off printed %q, the near build %q", e.from, e.to, whole, out)
		}
	}
}

// TestSepcompStdNearPreludeImport (task #1922): a build after an edit
// of a module the prelude's imports depend on (std/native/rt, which
// std/task imports; the prelude has `use std/task`) builds the whole
// program, not a near variant. std_source_set never puts the prelude in
// the source set (it is declared from the record's block), so a near
// build checked std/task from source while the record's prelude
// referred to it, and every build failed with XO0601 "module `task` has
// no type `Group`" at prelude.xo until the variant was gone
// (gotchas/std-near-build-prelude-import.md).
func TestSepcompStdNearPreludeImport(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepnearprelude-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	std := filepath.Join(work, "std")
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"prelude ok\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	rt := filepath.Join(std, "native", "rt.xo")
	f, err := os.OpenFile(rt, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("\n// an edit of rt (task #1922)\n")
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(work, "p1")
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", exe, "."))
	cmd.Dir = prog
	cmd.Env = env
	log, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xo build after an rt edit: %v\n%s", err, log)
	}
	if strings.Contains(string(log), "module(s) from source") {
		t.Fatalf("after an rt edit: want the whole program, not a near variant\n%s", log)
	}
	out, err := exec.Command(exe).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "prelude ok" {
		t.Fatalf("run: %v: %q", err, out)
	}
}

// TestSepcompStdNearCodeRuntime (task #2163): an edit of a runtime module
// (std/native/llrt/heapos.xo, a comment) builds the full code set: the
// narrowed set put cabi_c, an importer of heapos, in the set and left the
// rest of the runtime to std's store, and every darwin build after the
// edit failed with "_xo_thread_exit is named in cabi_c.xo_init but no
// function of the program defines it".
func TestSepcompStdNearCodeRuntime(t *testing.T) {
	skipWholeTier(t)
	if !native() || runtime.GOOS != "darwin" {
		t.Skip("the narrowed code set is darwin's (its store link's guard)")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepnearrt-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	std := filepath.Join(work, "std")
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte("fn main(os: Os) { os.stdio.println(\"hi\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	heapos := filepath.Join(std, "native", "llrt", "heapos.xo")
	b, err := os.ReadFile(heapos)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(heapos, append(b, []byte("\n// an edit (task #2163)\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(work, "p")
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", exe, "."))
	cmd.Dir = prog
	cmd.Env = env
	log, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xo build after a heapos edit: %v\n%s", err, log)
	}
	if !strings.Contains(string(log), "near code: the full code set (the runtime module") {
		t.Errorf("want the full code set for a runtime edit\n%s", log)
	}
	out, err := exec.Command(exe).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "hi" {
		t.Fatalf("run: %v: %q", err, out)
	}
}

// TestSepcompStdNearCode (decision 0780): by default (on darwin) a
// build after a std edit builds from source only the edited module and
// the importers whose inline record names it; the rest of the importers'
// code comes from std's stored variant. std/png's stored code inlines
// binary.get_u32_be, so an edit of the helper that keeps its facts must
// rebuild png (the inlined-helper case), and XO_BACKEND_CACHE=verify
// agrees. std/cbor calls binary.get_u64_be without inlining it, so an
// edit that changes its facts (returns 0, which callers fold) must fall
// back to the full code set (the folded-constant case). Each build prints
// what XO_STD_NEAR=off (the whole program) prints. http and regexp make
// the program big enough for the facts check (256 functions).
func TestSepcompStdNearCode(t *testing.T) {
	skipWholeTier(t)
	if !native() || runtime.GOOS != "darwin" {
		t.Skip("the narrowed code set is darwin's (its store link's guard)")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepnearcode-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	std := filepath.Join(work, "std")
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `use std/binary
use std/cbor
use std/image
use std/png
use std/regexp
use std/http

fn main(os: Os) ! {
  let req = http.new_request("POST", "http://example.invalid/a?b=1", {"X-A": "1"}, b"body")
  os.stdio.println("http ${http.dump_request(req).len()}")
  match regexp.compile("a(b+)c\\d{2,}") {
    Ok(r) => os.stdio.println("re ${r.is_match("xxabbbc123")}")
    Err(e) => os.stdio.println("re err ${e.display()}")
  }
  os.stdio.println("direct ${binary.get_u64_be(b"\x00\x00\x00\x00\x00\x00\x01\x00", 0)}")
  match cbor.decode(b"\x1b\x00\x00\x01\x00\x00\x00\x00\x00") {
    Ok(v) => match cbor.encode(v) {
      Ok(e) => os.stdio.println("cbor ${e.to_hex()}")
      Err(e) => os.stdio.println("cbor enc err ${e.display()}")
    }
    Err(e) => os.stdio.println("cbor dec err ${e.display()}")
  }
  let img = image.Image{width: 3, height: 2, model: image.Model.Gray, pix: b"\x10\x20\x30\x40\x50\x60", stride: 3}
  match png.encode(img) {
    Ok(data) => match png.decode(data) {
      Ok(d) => os.stdio.println("png ${d.width}x${d.height} ${d.pix.to_hex()}")
      Err(e) => os.stdio.println("png decode err ${e.display()}")
    }
    Err(e) => os.stdio.println("png encode err ${e.display()}")
  }
}
`
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	n := 0
	build := func(extra ...string) (string, string) {
		t.Helper()
		n++
		exe := filepath.Join(work, fmt.Sprintf("p%d", n))
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", exe, "."))
		cmd.Dir = prog
		cmd.Env = append(append([]string{}, env...), extra...)
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build (%s): %v\n%s", strings.Join(extra, " "), err, log)
		}
		out, err := exec.Command(exe).CombinedOutput()
		if err != nil {
			t.Fatalf("run (%s): %v\n%s", strings.Join(extra, " "), err, out)
		}
		return string(log), strings.TrimSpace(string(out))
	}
	bin := filepath.Join(std, "binary.xo")
	edit := func(from, to string) {
		t.Helper()
		b, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(b), from) != 1 {
			t.Fatalf("binary.xo: want one %q", from)
		}
		if err := os.WriteFile(bin, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, base := build()
	// the inlined helper: facts kept, the set narrowed, png rebuilt
	edit("pub fn get_u32_be(b: Bytes, at: Int) -> Int { swap32(get_u32_le(b, at)) }", "pub fn get_u32_be(b: Bytes, at: Int) -> Int { swap32(get_u32_le(b, at)) ^ 2 }")
	log, out := build()
	if !strings.Contains(log, "module(s) built from source") || !strings.Contains(log, " 0 changed") || strings.Contains(log, "the full code set") {
		t.Fatalf("get_u32_be ^ 2: want a narrowed code set with no facts change\n%s", log)
	}
	if log, _ := build("XO_STD_NEAR_CODE=0"); strings.Contains(log, "module(s) built from source") {
		t.Fatalf("XO_STD_NEAR_CODE=0: want the full code set\n%s", log)
	}
	_, whole := build("XO_STD_NEAR=off")
	if out != whole || out == base {
		t.Fatalf("get_u32_be ^ 2: the narrowed build printed %q, the whole program %q (before the edit %q)", out, whole, base)
	}
	log, vout := build("XO_BACKEND_CACHE=verify")
	if vout != whole || strings.Contains(log, "does not verify") {
		t.Fatalf("get_u32_be ^ 2: XO_BACKEND_CACHE=verify printed %q, the whole program %q\n%s", vout, whole, log)
	}
	// the folded constant (get_u64_be returns 0, so its callers fold it):
	// cbor's stored code inlined it, so the record puts cbor in the code
	// set and the narrowed build is right
	edit("pub fn get_u64_be(b: Bytes, at: Int) -> Int { swap64(get_u64_le(b, at)) }", "pub fn get_u64_be(b: Bytes, at: Int) -> Int { 0 }")
	log, out = build()
	t.Logf("get_u64_be returns 0: %s", firstLine(log, "near code: "))
	_, whole = build("XO_STD_NEAR=off")
	if out != whole || !strings.Contains(out, "direct 0") {
		t.Fatalf("get_u64_be returns 0: the near build printed %q, the whole program %q\n%s", out, whole, log)
	}
	// the folded constant the other way (decision #597's condition 1): std's
	// stored variant is built where get_u64_be returns 0, so cbor's stored
	// code may fold it (a known result); the edit gives the body back, the
	// facts check finds the known result gone and builds the full code set
	env = append(append([]string{}, env...), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache2"), "XO_BIN_CACHE="+filepath.Join(work, "bin2"))
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s (get_u64_be returns 0): %v\n%s", c, err, out)
		}
	}
	zero := out
	edit("pub fn get_u64_be(b: Bytes, at: Int) -> Int { 0 }", "pub fn get_u64_be(b: Bytes, at: Int) -> Int { swap64(get_u64_le(b, at)) }")
	log, out = build()
	_, whole = build("XO_STD_NEAR=off")
	if out != whole || out == zero {
		t.Fatalf("get_u64_be's body back: the near build printed %q, the whole program %q (with the 0 %q)\n%s", out, whole, zero, log)
	}
	if !strings.Contains(log, "near code: the full code set (a facts change") {
		t.Fatalf("get_u64_be's body back: want the facts check to fall back to the full code set\n%s", log)
	}
}

// TestFeCacheStdEditXo: builds of compiler/xo after a std edit (std's
// stored variant with the edited module and its importers from source)
// and after std is back replay every front end cache entry. An entry
// named a generic instance by check's object number, which moves when a
// build declares other std modules from source: closure watch_run.fn10
// (llrt_chan_hold[Int], 14358 against 11480) missed on the edit's build
// and again on the next plain one, and the front end was built twice
// (task #299, gotchas/fe-cache-generic-key-object-number.md). Small
// programs did not reproduce it.
func TestFeCacheStdEditXo(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds compiler/xo four times")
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
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	b64 := filepath.Join(std, "base64.xo")
	orig, err := os.ReadFile(b64)
	if err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = env
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	exe := filepath.Join(work, "xo-built")
	build := func(step string) string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--phase-times", "-o", exe, "./compiler/xo"))
		cmd.Dir = root
		cmd.Env = env
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: xo build ./compiler/xo: %v\n%s", step, err, log)
		}
		if strings.Contains(string(log), "did not replay") {
			t.Fatalf("%s: a front end cache entry did not replay\n%s", step, log)
		}
		return string(log)
	}
	build("warm")
	edited := strings.Replace(string(orig), "\"illegal base64 data at input byte", "\"illegal base64 data (edited) at input byte", 1)
	if edited == string(orig) {
		t.Fatal("base64.xo: no \"illegal base64 data at input byte\" to edit")
	}
	if err := os.WriteFile(b64, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if log := build("after the base64 edit"); !strings.Contains(log, "module(s) from source") {
		t.Fatalf("after the base64 edit: want std's variant with base64 from source\n%s", log)
	}
	if err := os.WriteFile(b64, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	build("std back")
}

// TestSepcompBackgroundBoth: a build that misses std's variants starts
// one background build that makes both concurrency variants, so the next
// build compiles separately. Each launch used to make only the variant
// that missed, and the other waited for a later build to miss it: an edit
// loop stayed whole program for about 15 builds (2026-11-05,
// gotchas/sepcomp-one-variant-per-launch.md).
func TestSepcompBackgroundBoth(t *testing.T) {
	skipWholeTier(t)
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepbg-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(word string) {
		t.Helper()
		src := "fn twice(n: Int) -> Int {\n  n * 2\n}\n\nfn main(os: Os) {\n  os.stdio.println(\"" + word + " ${twice(21)}\")\n}\n"
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("one")
	cache := filepath.Join(work, "cache")
	build := func() string {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", filepath.Join(work, "bin"), "."))
		cmd.Dir = prog
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_SEPCOMP_BG=1", "XO_CACHE_STATS=1", "XDG_CACHE_HOME="+filepath.Join(work, "xdg"))
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		return string(log)
	}
	if log := build(); !strings.Contains(log, "building in the background") {
		t.Fatalf("the first build did not start a background build:\n%s", log)
	}
	// both variants' facts, the lock free, then the warm build of the
	// program done (its .busy marker gone: the child is done)
	// 10 minutes without a change in the std cache's files, at most 20
	// in all: GitHub's 4-core arm64 runner, beside other tests, took 9
	// minutes for the first variant and its second had just started at
	// 10 (full.yml run 48895225480, task #1992), where a hung child
	// changes nothing
	start := time.Now()
	deadline := start.Add(10 * time.Minute)
	last := ""
	for {
		fs, _ := filepath.Glob(filepath.Join(cache, "std", "*.stdf"))
		busy, _ := filepath.Glob(filepath.Join(cache, "std", ".warm-*"))
		locked := bgLocked(t, xo, cache)
		if len(fs) == 2 && !locked && len(busy) == 0 {
			break
		}
		if l := stdDirList(cache); l != last {
			last = l
			deadline = time.Now().Add(10 * time.Minute)
			if hard := start.Add(20 * time.Minute); deadline.After(hard) {
				deadline = hard
			}
		}
		if time.Now().After(deadline) {
			// which wait held, and what the background child was doing:
			// "made 2 of std's 2 variants" alone hid that the lock or the
			// warm build's marker kept the test waiting (task #1891)
			t.Fatalf("after %v: std's variants %d of 2, background lock held %v, warm build markers %v\n%s\n%s", time.Since(start).Round(time.Second), len(fs), locked, baseNames(busy), stdDirList(cache), bgChildDump(xo, cache))
		}
		time.Sleep(time.Second)
	}
	// an edit: the child's warm build of the program left std's record and
	// the unchanged function's front end entry (2026-11-05: the first
	// edit after the stores were built filled them, 1.17 s, the next 0.33 s)
	write("two")
	log := build()
	if n := strings.Count(log, "reused"); !strings.Contains(log, "conc=false reused") || !strings.Contains(log, "conc=true reused") {
		t.Fatalf("the next build did not reuse both variants (%d reused):\n%s\n%s", n, log, stdDirList(cache))
	}
	if !strings.Contains(log, "cache stdx record loaded") {
		t.Errorf("the background child's warm build left no std record:\n%s", log)
	}
	if m := regexp.MustCompile(`cache fe (\d+)/\d+ bodies`).FindStringSubmatch(log); m == nil || m[1] == "0" {
		t.Errorf("the background child's warm build left no front end entry:\n%s", log)
	}
}

// bgLocked reports whether a background std build holds the cache's
// lock, by `xo dev stdcache --peek`'s note.
func bgLocked(t *testing.T, xo, cache string) bool {
	t.Helper()
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--peek"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	out, _ := cmd.CombinedOutput()
	return strings.Contains(string(out), "a background build is running")
}

// TestSepcompStdxKeepsFrontCache: the first build that loads std from its
// record (stdx) replays the front end cache entries of the build before
// it, which parsed std: a program module's interface closure hashes std's
// modules by path, not in their load order, which differs between the two
// (2026-11-05: the second edit after a cold build checked and built
// every body again, 0.58 s where 0.30 s was due).
func TestSepcompStdxKeepsFrontCache(t *testing.T) {
	skipWholeTier(t)
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's variants")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepstdx-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache")
	for _, c := range []string{"0", "1"} {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+c))
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
		if out, err := stdRun(cmd.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache --conc=%s: %v\n%s", c, err, out)
		}
	}
	fe := regexp.MustCompile(`cache fe (\d+)/(\d+) bodies`)
	build := func(word string) string {
		t.Helper()
		src := "use std/base64\nuse std/crc32\n\nfn words(s: Str) -> Int {\n  s.split(\" \").len() + crc32.checksum(s.bytes())\n}\n\nfn main(os: Os) {\n  os.stdio.println(\"" + word + " ${words(\"a b c\")} ${base64.encode(b\"xo\")}\")\n}\n"
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", filepath.Join(work, "bin"), "."))
		cmd.Dir = prog
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_SEPCOMP_BG=0", "XO_CACHE_STATS=1", "XDG_CACHE_HOME="+filepath.Join(work, "xdg"))
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("xo build: %v\n%s", err, log)
		}
		return string(log)
	}
	build("one")
	log := build("two")
	if !strings.Contains(log, "cache stdx record loaded") {
		t.Fatalf("the second build did not load std's record:\n%s\n%s", log, stdDirList(cache))
	}
	m := fe.FindStringSubmatch(log)
	if m == nil || m[1] == "0" {
		t.Errorf("the first build with std's record replayed no front end cache entry of the build before it:\n%s", log)
	}
}

// stdDirList is cache's std directory, one "NAME SIZE MTIME" line an
// entry, for a test whose build missed std's variants right after they
// were made (2026-11-07: TestSepcompStdxKeepsFrontCache and
// TestSepcompBackgroundBoth, only in the full suite): a store under
// another key than the build's miss line names, or none at all.
func stdDirList(cache string) string {
	es, err := os.ReadDir(filepath.Join(cache, "std"))
	if err != nil {
		return "std cache: " + err.Error()
	}
	var b strings.Builder
	b.WriteString("std cache:\n")
	for _, e := range es {
		if fi, err := e.Info(); err == nil {
			fmt.Fprintf(&b, "  %s %d %s\n", e.Name(), fi.Size(), fi.ModTime().Format("15:04:05.000"))
		}
	}
	return b.String()
}

// baseNames is the base names of paths.
func baseNames(paths []string) []string {
	var ns []string
	for _, p := range paths {
		ns = append(ns, filepath.Base(p))
	}
	return ns
}

// bgChildDump describes the processes of the background std build that
// uses cache (task #1891: one that did not end failed
// TestSepcompBackgroundBoth with no word of what it did): on Linux each
// process whose environment names the cache and XO_STD_BG_CHILD, its
// command line and state, and for each xo among them its tasks' stacks
// (`xo debug -p`, the hang tool). Elsewhere a note that there is none.
func bgChildDump(xo, cache string) string {
	if runtime.GOOS != "linux" {
		return "background build processes: not listed on " + runtime.GOOS
	}
	ds, _ := os.ReadDir("/proc")
	var b strings.Builder
	// every process's parent, so the tree under each background child is
	// listed too: its `xo dev stdobj` runs with XO_BACKEND_CACHE_DIR of its
	// own build directory, so the environment match below missed it and
	// everything it ran (task #2130: GitHub run 49089205463 showed only
	// the stdcache process, asleep after 2.3 s of CPU in 11 minutes)
	parent := map[int]int{}
	var roots []int
	for _, d := range ds {
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		if st, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
			if f := statFields(string(st)); len(f) > 1 {
				parent[pid], _ = strconv.Atoi(f[1])
			}
		}
		env, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
		if err != nil {
			continue
		}
		vars := strings.Split(string(env), "\x00")
		// a read of the child's environment, not a build's setting
		// (repotest TestBackendCacheEnvExplicit matches the name with "=")
		if !slices.Contains(vars, strings.Join([]string{"XO_BACKEND_CACHE_DIR", cache}, "=")) || !slices.Contains(vars, "XO_STD_BG_CHILD=1") {
			continue
		}
		roots = append(roots, pid)
	}
	if len(roots) == 0 {
		return "background build processes: none running"
	}
	seen := map[int]bool{}
	var walk func(pid, depth int)
	walk = func(pid, depth int) {
		if seen[pid] {
			return
		}
		seen[pid] = true
		ind := strings.Repeat("  ", depth)
		cmd, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		stat, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		f := statFields(string(stat))
		state, cpu := "?", "?"
		if len(f) > 13 {
			u, _ := strconv.Atoi(f[11])
			k, _ := strconv.Atoi(f[12])
			state, cpu = f[0], fmt.Sprintf("%.2fs user %.2fs sys", float64(u)/100, float64(k)/100)
		}
		fmt.Fprintf(&b, "%sprocess %d (%s, %s): %s\n%s  threads: %s\n%s  stdio: %s\n", ind, pid, state, cpu, strings.ReplaceAll(strings.TrimRight(string(cmd), "\x00"), "\x00", " "), ind, threadWchans(pid), ind, stdioTargets(pid))
		if depth == 0 {
			if exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); err == nil && filepath.Base(exe) == "xo" {
				ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
				out, err := exec.CommandContext(ctx, xo, "debug", "-p", strconv.Itoa(pid), "--batch", "--timeout=30s", "-c", "tasks", "-c", "task 1 bt", "-c", "task 2 bt", "-c", "task 3 bt").CombinedOutput()
				cancel()
				fmt.Fprintf(&b, "%s  xo debug -p %d (%v):\n%s\n", ind, pid, err, out)
			}
		}
		var kids []int
		for c, pp := range parent {
			if pp == pid {
				kids = append(kids, c)
			}
		}
		sort.Ints(kids)
		for _, c := range kids {
			walk(c, depth+1)
		}
	}
	sort.Ints(roots)
	for _, r := range roots {
		walk(r, 0)
	}
	return b.String()
}

// statFields: /proc/PID/stat's fields after the command name (state
// first, then ppid, ...): the name may hold spaces and parentheses.
func statFields(stat string) []string {
	i := strings.LastIndexByte(stat, ')')
	if i < 0 {
		return nil
	}
	return strings.Fields(stat[i+1:])
}

// threadWchans: each thread's kernel wait channel (what a sleeping
// thread waits in: do_wait, pipe_read, futex_wait_queue, ...), counted.
func threadWchans(pid int) string {
	ts, _ := os.ReadDir(fmt.Sprintf("/proc/%d/task", pid))
	n := map[string]int{}
	var keys []string
	for _, t := range ts {
		w, err := os.ReadFile(fmt.Sprintf("/proc/%d/task/%s/wchan", pid, t.Name()))
		k := strings.TrimSpace(string(w))
		if err != nil || k == "" || k == "0" {
			k = "running"
		}
		if n[k] == 0 {
			keys = append(keys, k)
		}
		n[k]++
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%d in %s", n[k], k))
	}
	return strings.Join(out, ", ")
}

// stdioTargets: what fds 0, 1 and 2 point at (a pipe a parent reads to
// its end keeps it waiting while any holder lives).
func stdioTargets(pid int) string {
	var out []string
	for fd := 0; fd <= 2; fd++ {
		l, err := os.Readlink(fmt.Sprintf("/proc/%d/fd/%d", pid, fd))
		if err != nil {
			l = "?"
		}
		out = append(out, fmt.Sprintf("%d=%s", fd, l))
	}
	return strings.Join(out, " ")
}

// TestSepcompConstCap: a separately compiled program's constants number
// from 2048 (TestSepcompConstIds), so std's store must stay below that:
// building a std of 2048 or more constants of collection types fails,
// naming the count, instead of letting a program's constants share std's
// slots again (gotchas/sepcomp-const-ids-shared-with-std.md).
func TestSepcompConstCap(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds std's object")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-sepcap-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	if err := os.CopyFS(std, os.DirFS(filepath.Join(root, "std"))); err != nil {
		t.Fatal(err)
	}
	mime := filepath.Join(std, "mime.xo")
	b, err := os.ReadFile(mime)
	if err != nil {
		t.Fatal(err)
	}
	var add strings.Builder
	for k := 0; k < 2100; k++ {
		// the function returns the list itself: `ZZ.len()` of a constant
		// list folds to 2 and leaves no constant to count (task #1056)
		fmt.Fprintf(&add, "\nconst ZZ%d: List[Int] = [%d, %d]\n\n/// test only\npub fn zz_%d() -> List[Int] { ZZ%d }\n", k, k, k+1, k, k)
	}
	if err := os.WriteFile(mime, append(b, add.String()...), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Dir = work
	cmd.Env = append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_BIN_CACHE="+filepath.Join(work, "bin"), "XO_SEPCOMP_BG=0")
	out, _ := stdRun(cmd.CombinedOutput)
	if !strings.Contains(string(out), "constants of collection types, more than the 2048") {
		t.Fatalf("xo dev stdcache over a std of more than 2048 constants: want the build refused naming the count:\n%s", out)
	}
}

// firstLine returns the first line of log that contains sub, trimmed.
func firstLine(log, sub string) string {
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, sub) {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

// TestBgChildDumpTree (task #2130): the background child's dump lists the
// processes under it, whose environment names another cache (stdobj's
// XO_BACKEND_CACHE_DIR is its build directory's), with their wait
// channels; it used to list the stdcache process alone.
func TestBgChildDumpTree(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("reads /proc")
	}
	cache := t.TempDir()
	cmd := exec.Command("/bin/sh", "-c", "env XO_BACKEND_CACHE_DIR=/elsewhere sleep 30 & wait")
	cmd.Env = append(os.Environ(), "XO_STD_BG_CHILD=1", "XO_BACKEND_CACHE=off", "XO_BACKEND_CACHE_DIR="+cache)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	var d string
	for i := 0; i < 50; i++ {
		d = bgChildDump("/nonexistent/xo", cache)
		if strings.Contains(d, "\n  process ") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(d, fmt.Sprintf("process %d (", cmd.Process.Pid)) || !strings.Contains(d, "\n  process ") || !strings.Contains(d, ": sleep 30") {
		t.Fatalf("the dump does not list the child's tree:\n%s", d)
	}
	if !strings.Contains(d, "threads: 1 in ") || !strings.Contains(d, "stdio: 0=") {
		t.Errorf("no wait channel or stdio in the dump:\n%s", d)
	}
}
