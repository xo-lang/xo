package arm64

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestDebugVars checks decision 0252's variables on darwin/arm64:
// testdata/debugvars built by the arm64 backend, linked by compiler/macho
// and by cc (dsymutil), and by the LLVM backend, has DWARF (embedded or
// a dSYM, dwarfFile) that verifies
// and describes sum's parameter k and its locals (and, from the arm64
// backend, the struct Pair with its fields); lldb stopped at main.xo:12
// in the loop prints k, total, and d with the values of the first
// iteration.
func TestDebugVars(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	for _, tool := range []string{"dwarfdump", "dsymutil", "lldb"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out, err := testtmp.Dir("xo-debugvars-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(out)
	src, err := filepath.Abs(filepath.Join("testdata", "debugvars"))
	if err != nil {
		t.Fatal(err)
	}
	// macho is the whole program's link, its DWARF in the executable;
	// macho-sep the separately compiled one (decision 0388), whose
	// executable has no __DWARF but a debug map (decision 0401) that
	// dsymutil turns into a dSYM, std's variants built first
	// (sepDarwinEnv)
	for _, c := range []struct {
		name string
		args []string
		env  string
	}{
		{"macho", []string{"--backend=arm64", "--ld=macho"}, "XO_SEPCOMP=0"},
		{"macho-sep", []string{"--backend=arm64", "--ld=macho", "--phase-times"}, ""},
		{"cc", []string{"--backend=arm64", "--ld=cc"}, ""},
		{"llvm", []string{"--backend=llvm"}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(out, c.name)
			args := append(append([]string{"build"}, c.args...), "-o", bin, ".")
			cmd := testtmp.Guard(exec.Command(xo, args...))
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			if c.env != "" {
				cmd.Env = append(cmd.Env, c.env)
			}
			if c.name == "macho-sep" {
				cmd.Env = append(sepDarwinEnv(t), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			}
			b, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("xo %v: %v\n%s", args, err, b)
			}
			if c.name == "macho-sep" {
				sepDsym(t, bin, b)
			}
			dsym := dwarfFile(bin)
			if v, err := exec.Command("dwarfdump", "--verify", dsym).CombinedOutput(); err != nil || !strings.Contains(string(v), "No errors.") {
				t.Errorf("dwarfdump --verify: %v\n%s", err, v)
			}
			info, err := exec.Command("dwarfdump", "--debug-info", dsym).CombinedOutput()
			if err != nil {
				t.Fatalf("dwarfdump --debug-info: %v", err)
			}
			wants := []string{
				`DW_TAG_formal_parameter`,
				`DW_AT_name	("k")`,
				`DW_AT_name	("total")`,
				`DW_AT_location	(`,
			}
			if c.name != "llvm" {
				// structs: arm64 only (an LLVM aggregate has no per field
				// dbg.value, decision 0252 stage 3)
				wants = append(wants, `DW_AT_name	("Pair")`, `DW_AT_name	("ok")`)
			}
			for _, want := range wants {
				if !strings.Contains(string(info), want) {
					t.Errorf("%s's .debug_info lacks %s", dsym, want)
				}
			}
			b, err = lldb(t, true, "-b", "-o", "breakpoint set -f main.xo -l 12", "-o", "run", "-o", "frame variable", bin)
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, b)
			}
			for _, want := range []string{"k = 10", "total = 0", "d = 12"} {
				if !bytes.Contains(b, []byte(want)) {
					t.Errorf("lldb's frame variable at main.xo:12 lacks %q:\n%s", want, b)
				}
			}
		})
	}
}

// TestDebugVarsAfterCall checks that a variable in a caller saved
// register is not described past the call that clobbers it (decision 0252;
// 2026-11-05): testdata/debugcall's main passes n to fact in x0, and its
// range ended at the call instruction, which also makes the result moves,
// so lldb's finish out of fact showed n as fact's result (6). At the
// return address n is 3 or unavailable, on the arm64 and LLVM backends
// (LLVM keeps no n).
func TestDebugVarsAfterCall(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	if _, err := exec.LookPath("lldb"); err != nil {
		t.Skip("no lldb")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out, err := testtmp.Dir("xo-debugcall-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(out)
	src, err := filepath.Abs(filepath.Join("testdata", "debugcall"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		args []string
	}{
		{"arm64", []string{"--backend=arm64"}},
		{"llvm", []string{"--backend=llvm"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(out, c.name)
			args := append(append([]string{"build"}, c.args...), "-o", bin, ".")
			cmd := testtmp.Guard(exec.Command(xo, args...))
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("xo %v: %v\n%s", args, err, b)
			}
			b, err := lldb(t, true, "-b", "-o", "breakpoint set -n fact", "-o", "run", "-o", "breakpoint delete -f", "-o", "finish", "-o", "frame variable", bin)
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, b)
			}
			at := bytes.Index(b, []byte("stop reason = step out"))
			if at < 0 || !bytes.Contains(b[at:], []byte("`main")) {
				t.Fatalf("lldb's finish did not return to main:\n%s", b)
			}
			v := regexp.MustCompile(`\) n = (\S+)`).FindSubmatch(b[at:])
			// (LLVM folds n away: no n at all is fine too)
			if v != nil && string(v[1]) != "3" && string(v[1]) != "<variable" {
				t.Errorf("main's n after fact returned: want 3 or unavailable:\n%s", b[at:])
			}
		})
	}
}

var runtimeMods = struct {
	sync.Once
	m map[string]bool
}{}

// programFunc reports whether symbol sym (_xo_f_NAME on darwin, xo_f_NAME
// in the assembly) is a function of the program, not of the runtime (the
// modules of std/native and std/native/llrt), its generics (xo.*) or its
// glue (drop, dup, share): a runtime function that calls the DWARF
// readers differs by the branch on dwline.built().
func programFunc(sym string) bool {
	runtimeMods.Do(func() {
		runtimeMods.m = map[string]bool{"xo": true, "drop": true, "dropp": true, "dup": true, "share": true, "cabi": true}
		for _, pat := range []string{"../../std/native/*.xo", "../../std/native/llrt/*.xo"} {
			fs, _ := filepath.Glob(pat)
			for _, f := range fs {
				runtimeMods.m[strings.TrimSuffix(filepath.Base(f), ".xo")] = true
			}
		}
	})
	sym = strings.TrimPrefix(sym, "_")
	if !strings.HasPrefix(sym, "xo_f_") {
		return false
	}
	n := strings.NewReplacer("_2e", ".", "_5b", "[", "_20", " ", "_5d", "]", "_2c", ",").Replace(strings.TrimPrefix(sym, "xo_f_"))
	if i := strings.IndexAny(n, ".[ "); i >= 0 {
		n = n[:i]
	}
	return !runtimeMods.m[n]
}

var (
	sameCodeAddr = regexp.MustCompile(`0x[0-9a-f]+`)
	sameCodePage = regexp.MustCompile(`(adrp\t\w+), -?\d+`)
	// a callee's name: identical functions are merged under a hash name in
	// one build and not the other
	sameCodeSym = regexp.MustCompile(`_xo_\w+`)
	// pc-relative addresses of data and functions (adr): layout
	sameCodeAdr = regexp.MustCompile(`(adr\t\w+), #-?\d+`)
)

// sameCodeFuncs is TestDebugInfoSameCode's reading of `otool -tV`: each
// function's instructions by its symbol, without addresses, branch
// targets, page offsets and callee names. otool gives a function every
// word up to the next symbol it prints, so the last function of an
// object file (one of the build's units) also gets what follows it: the
// unit's end marker (`_xo_utend_*: brk #0x484f`, compiler/arm64) and the
// zero words the linker puts before the next object's text when that is
// 8 byte aligned (a unit with a Float constant, `.p2align 3`, since
// 43a07d467). Neither is the function's code, and which function ends a
// unit differs between the two builds when one has a function more
// (task #601: http_max_idle differed by the padding, grpc_balance by the
// marker and the padding), so both are dropped from a function's end.
// A fault stub's position record (decision 0796 part 2: `bl _xo_fpos_K`,
// `brk #0x1`, then a 32 bit pc relative offset to the file name and the
// line and column) reads as `pos record` for its two words: the offset
// changes with the function's place, and otool prints it as udf or .long
// by its value (task #2496: conc_stress, 0x105c1 against 0xe486, both to
// main.xo).
func sameCodeFuncs(otool string) map[string]string {
	out := map[string]string{}
	var name string
	var body []string
	// tail: how many of body's last lines are zero words, and whether
	// the line before them is the unit end marker
	zeros, marker := 0, false
	// fpos: the last instruction was a bl to a fault position thunk;
	// rec: the record words still to read after its brk
	fpos, rec := false, 0
	flush := func() {
		if name != "" {
			n := len(body) - zeros
			if marker && n > 1 {
				n--
			}
			if n == 0 {
				n = len(body)
			}
			out[name] = strings.Join(body[:n], "\n") + "\n"
		}
		body, zeros, marker = body[:0:0], 0, false
		fpos, rec = false, 0
	}
	for _, l := range strings.Split(otool, "\n") {
		switch {
		case strings.HasSuffix(l, ":") && strings.HasPrefix(l, "_"):
			flush()
			name = strings.TrimSuffix(l, ":")
		case name != "" && len(l) > 17 && l[16] == '\t':
			raw := l[17:]
			if rec > 0 {
				rec--
				zeros, marker = 0, false
				body = append(body, "pos record")
				continue
			}
			if fpos && raw == "brk\t#0x1" {
				rec = 2
			}
			fpos = strings.HasPrefix(raw, "bl\t") && strings.Contains(raw, "_xo_fpos_")
			l = sameCodeAddr.ReplaceAllString(raw, "X")
			l = sameCodePage.ReplaceAllString(l, "$1, N")
			l = sameCodeSym.ReplaceAllString(l, "S")
			l = sameCodeAdr.ReplaceAllString(l, "$1, N")
			// alignment padding (before a literal pool) is not code
			if l == "nop" {
				continue
			}
			switch {
			case raw == "udf\t#0x0":
				zeros++
			case raw == "brk\t#0x484f":
				zeros, marker = 0, true
			default:
				zeros, marker = 0, false
			}
			body = append(body, l)
		}
	}
	flush()
	return out
}

// TestSameCodeFuncsUnitEnd is task #601: the last function of a unit
// reads the same whether otool hands it the unit's end marker and the
// linker's padding or not, and a function that differs still differs.
func TestSameCodeFuncsUnitEnd(t *testing.T) {
	const head = "_xo_f_a:\n0000000100000000\tmov\tx0, xzr\n0000000100000004\tret\n"
	const pool = "0000000100000008\tudf\t#0x0\n000000010000000c\t.long\t0x3ff00000\n"
	const next = "_xo_f_b:\n0000000100000020\tret\n"
	want := sameCodeFuncs(head + pool + next)["_xo_f_a"]
	if want != "mov\tx0, xzr\nret\nudf\t#X\n.long\tX\n" {
		t.Fatalf("plain function reads %q", want)
	}
	for _, c := range []struct{ name, tail string }{
		{"marker", "0000000100000010\tbrk\t#0x484f\n"},
		{"padding", "0000000100000010\tudf\t#0x0\n"},
		{"marker and padding", "0000000100000010\tbrk\t#0x484f\n0000000100000014\tudf\t#0x0\n"},
	} {
		if got := sameCodeFuncs(head + pool + c.tail + next)["_xo_f_a"]; got != want {
			t.Errorf("%s: %q, want %q", c.name, got, want)
		}
	}
	// a function that is one brk (the hollow pass) stays one brk
	if got := sameCodeFuncs("_xo_f_h:\n0000000100000000\tbrk\t#0x484f\n" + next)["_xo_f_h"]; got != "brk\t#X\n" {
		t.Errorf("hollow function reads %q", got)
	}
	// real code after the same start is still a difference
	if got := sameCodeFuncs(head + "0000000100000008\tbrk\t#0x1\n" + next)["_xo_f_a"]; got == sameCodeFuncs(head + next)["_xo_f_a"] {
		t.Errorf("a trailing brk #0x1 was dropped")
	}
}

// TestSameCodeFuncsPosRecord is task #2496: a fault stub's position
// record reads the same whatever its pc relative word and however otool
// prints it, and a real instruction difference around it still differs.
func TestSameCodeFuncsPosRecord(t *testing.T) {
	stub := func(word, line, after string) string {
		return "_xo_f_a:\n" +
			"0000000100000000\tmov\tx1, #0x2b\n" +
			"0000000100000004\tbl\t_xo_fpos_overflow\n" +
			"0000000100000008\tbrk\t#0x1\n" +
			"000000010000000c\t" + word + "\n" +
			"0000000100000010\t" + line + "\n" +
			"0000000100000014\t" + after + "\n" +
			"_xo_f_b:\n0000000100000020\tret\n"
	}
	base := sameCodeFuncs(stub(".long\t0x000105c1", ".long\t0x0003f00d", "ret"))["_xo_f_a"]
	if !strings.Contains(base, "pos record\npos record\n") {
		t.Fatalf("the record is not read as one: %q", base)
	}
	for _, c := range []struct{ name, word, line, after string }{
		{"offset printed as udf", "udf\t#0xe486", ".long\t0x0003f00d", "ret"},
		{"another line and column", ".long\t0x000105c1", ".long\t0x0004000d", "ret"},
	} {
		if got := sameCodeFuncs(stub(c.word, c.line, c.after))["_xo_f_a"]; got != base {
			t.Errorf("%s: %q, want %q", c.name, got, base)
		}
	}
	// a real instruction after the record still differs
	if got := sameCodeFuncs(stub("udf\t#0xe486", ".long\t0x0003f00d", "mov\tx0, xzr"))["_xo_f_a"]; got == base {
		t.Errorf("an instruction after the record was dropped: %q", got)
	}
	// and before it: another argument register (an immediate is
	// normalized with every hex number)
	other := strings.Replace(stub(".long\t0x000105c1", ".long\t0x0003f00d", "ret"), "mov\tx1, #0x2b", "mov\tx2, #0x2b", 1)
	if got := sameCodeFuncs(other)["_xo_f_a"]; got == base {
		t.Errorf("an instruction before the record was dropped: %q", got)
	}
	// words after a brk that follows no fault thunk call are code
	plain := strings.Replace(stub(".long\t0x000105c1", ".long\t0x0003f00d", "ret"), "bl\t_xo_fpos_overflow", "bl\t_xo_f_c", 1)
	plain2 := strings.Replace(stub("udf\t#0xe486", ".long\t0x0003f00d", "ret"), "bl\t_xo_fpos_overflow", "bl\t_xo_f_c", 1)
	if sameCodeFuncs(plain)["_xo_f_a"] == sameCodeFuncs(plain2)["_xo_f_a"] {
		t.Errorf("words after a brk with no fault thunk call were read as a record")
	}
}

// TestDebugInfoSameCode is decision 0252's gate: debug information does
// not change the code you debug. Every golden program built by the arm64
// backend with debug information (the default) and without it
// (--debug-info=off: -s would also strip the symbols that name the
// functions) has,
// for every function of the program (not the runtime's), a function with
// the same machine code (otool -tV, addresses, branch targets and callee
// names normalized) in the build with it. The runtime is excepted:
// dwline.built() folds to the build's debug information (decision 0354's
// addendum), so the DWARF readers are in the build with it only, and a
// runtime function that calls them differs by the branch.
func TestDebugInfoSameCode(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	if _, err := exec.LookPath("otool"); err != nil {
		t.Skip("no otool")
	}
	// funcs: each function's instructions by its symbol, as otool -tV
	// prints them, without addresses
	funcs := func(t *testing.T, bin string) map[string]string {
		t.Helper()
		b, err := exec.Command("otool", "-tV", bin).Output()
		if err != nil {
			t.Fatalf("otool -tV %s: %v", bin, err)
		}
		return sameCodeFuncs(string(b))
	}
	for _, dir := range goldenDirs(t) {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			skipUnselectedArm64(t, dir)
			t.Parallel()
			// build is one build of the pair: shared, the default build is
			// TestGoldenRun's (sharedBuild); otherwise its own, removed after
			build := func(shared bool, flags, env []string) (map[string]string, string, string) {
				t.Helper()
				// inlining on: which calls are inlined follows call-site
				// counts and callee costs, so the two builds must reach the
				// inliner with one call graph. It decides for the DWARF
				// readers and the functions only they reach as the build
				// without them does (compiler/arm64 inline.xo
				// release_view; gotchas/same-code-test-inline-hole.md,
				// 2026-10-25)
				opts := xotool.Options{Backend: xotool.BackendArm64, Flags: flags, Env: env}
				var res *xotool.Result
				var err error
				if shared {
					res, err = sharedBuild(dir, opts)
				} else {
					res, err = xotool.Build([]string{dir}, opts)
					if err == nil && res.Dir != "" {
						d := res.Dir
						t.Cleanup(func() { os.RemoveAll(d) })
					}
				}
				if err != nil {
					t.Fatalf("build: %v", err)
				}
				if res.Failed {
					t.Fatalf("build failed:\n%s", res.Output)
				}
				// a shared result's binary stays until TestMain's cleanup,
				// the other until the subtest ends
				return funcs(t, res.Binaries[xotool.Host()]), res.Binaries[xotool.Host()], res.Output
			}
			// differ: the program's functions of the build without debug
			// information that have no function with their code in the
			// build with it (by body, not by name: identical functions are
			// merged under a hash name that depends on the others in the
			// build)
			differ := func(on, off map[string]string) []string {
				have := map[string]bool{}
				for _, body := range on {
					have[body] = true
				}
				var bad []string
				for name, body := range off {
					// a function nothing reaches is one brk (the hollow
					// pass, decision 0371): the DWARF readers in a build
					// without debug information
					if !programFunc(name) || body == "brk\tX\n" || have[body] {
						continue
					}
					bad = append(bad, name)
				}
				sort.Strings(bad)
				return bad
			}
			on, onBin, _ := build(true, nil, nil)
			off, offBin, _ := build(false, []string{"--debug-info=off"}, nil)
			if len(off) == 0 {
				t.Errorf("no functions found in otool -tV")
			}
			bad := differ(on, off)
			if len(bad) > 0 {
				// seen only in the full package run on a loaded Mac, tiers
				// 62 and 63 (2026-11-09): 10 goldens, every program
				// function, while the test alone passes. What differs, for
				// the next time: the first function in both builds (by
				// name), the binaries under $XO_TEST_KEEP_DIR, then both
				// built again with --phase-times, saying when a build
				// compiled std apart (decision 0388) and the other did not
				// (a std variant missed in the shared cache: that changes
				// every program function). The first pair's mismatch
				// fails the subtest either way: a pass on retry would hide
				// the nondeterminism (lead, 2026-11-09)
				t.Logf("%d functions differ; first %s:\n%s", len(bad), bad[0], bodyDiff(on[bad[0]], off[bad[0]]))
				if k := os.Getenv("XO_TEST_KEEP_DIR"); k != "" {
					d := filepath.Join(k, filepath.Base(dir))
					os.MkdirAll(d, 0o755)
					for n, b := range map[string]string{"on": onBin, "off": offBin} {
						if data, err := os.ReadFile(b); err == nil {
							os.WriteFile(filepath.Join(d, n), data, 0o755)
						}
					}
					t.Logf("binaries kept in %s", d)
				}
				const pt = "--phase-times"
				on2, _, log1 := build(false, []string{pt}, nil) // the first pair still decides
				off2, _, log2 := build(false, []string{pt, "--debug-info=off"}, nil)
				std := regexp.MustCompile(`(?m)^.*(std variant: miss|separate compilation is off|cache std .* reused|cache stdx used).*$`)
				t.Logf("built again: %d functions differ; std with debug information %q; without %q", len(differ(on2, off2)), std.FindAllString(log1, -1), std.FindAllString(log2, -1))
			}
			for i, name := range bad {
				if i == 5 {
					t.Errorf("... and %d more", len(bad)-5)
					break
				}
				t.Errorf("%s: no function with its code in the build with debug information", name)
			}
		})
	}
}

// TestDwarfReader checks decision 0253's DWARF reader (compiler/debug,
// through `xo dev dwarf`) on testdata/debugvars: from the arm64
// backend's DWARF (compiler/macho's embedded, dsymutil's dSYM) it reads sum's variables
// with the address ranges dwarfdump prints for each, and from the LLVM
// backend's, sum inlined into main with k the constant 10; from each, a
// breakpoint at main.xo:11 resolves to lldb's address, and the line
// tables give that address's line back.
func TestDwarfReader(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	if _, err := exec.LookPath("dwarfdump"); err != nil {
		t.Skip("no dwarfdump")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out, err := testtmp.Dir("xo-dwarfreader-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(out)
	src, err := filepath.Abs(filepath.Join("testdata", "debugvars"))
	if err != nil {
		t.Fatal(err)
	}
	// a location range as dwarfdump prints it, and as xo dev dwarf does
	ddRange := regexp.MustCompile(`\[0x([0-9a-f]+), 0x([0-9a-f]+)\)`)
	xoRange := regexp.MustCompile(`^\s+0x([0-9a-f]+)\.\.0x([0-9a-f]+) `)
	norm := func(a, b string) string {
		x, _ := strconv.ParseUint(a, 16, 64)
		y, _ := strconv.ParseUint(b, 16, 64)
		return strconv.FormatUint(x, 16) + ".." + strconv.FormatUint(y, 16)
	}
	for _, c := range []struct {
		name string
		args []string
		want []string
	}{
		{"macho", []string{"--backend=arm64", "--ld=macho"}, []string{"param k: Int line 5", "var total: Int line 9", "var p: Point line 10", "var d: Int line 11", "var pr: Pair line 14", "reg11 (8), reg12 (8)"}},
		{"cc", []string{"--backend=arm64", "--ld=cc"}, []string{"param k: Int line 5", "var total: Int line 9", "var p: Point line 10", "var d: Int line 11"}},
		{"llvm", []string{"--backend=llvm"}, []string{"inlined sum call line 24", "param k: Int line 5", "var total: Int line 9", "=10"}},
		// separately compiled (decision 0388's default): the dSYM of its
		// debug map (decision 0401)
		{"macho-sep", []string{"--backend=arm64", "--ld=macho", "--phase-times"}, []string{"param k: Int line 5", "var total: Int line 9", "var p: Point line 10", "var d: Int line 11", "var pr: Pair line 14", "reg11 (8), reg12 (8)"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sep := c.name == "macho-sep"
			bin := filepath.Join(out, c.name)
			args := append(append([]string{"build"}, c.args...), "-o", bin, ".")
			cmd := testtmp.Guard(exec.Command(xo, args...))
			cmd.Dir = src
			// the whole program's link, its DWARF in the executable,
			// except in the separately compiled case
			env := append(os.Environ(), "XO_SEPCOMP=0")
			if sep {
				env = sepDarwinEnv(t)
			}
			cmd.Env = append(env, "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			b, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("xo %v: %v\n%s", args, err, b)
			}
			dw := dwarfFile(bin)
			if sep {
				dw = sepDsym(t, bin, b)
			}
			got, err := testtmp.Guard(exec.Command(xo, "dev", "dwarf", "--func=sum", dw)).CombinedOutput()
			if err != nil {
				t.Fatalf("xo dev dwarf: %v\n%s", err, got)
			}
			for _, w := range c.want {
				if !bytes.Contains(got, []byte(w)) {
					t.Errorf("xo dev dwarf --func=sum lacks %q:\n%s", w, got)
				}
			}
			// the runtime's static words, the debugger's way to its records
			all, err := testtmp.Guard(exec.Command(xo, "dev", "dwarf", dw)).CombinedOutput()
			if err != nil {
				t.Fatalf("xo dev dwarf: %v\n%s", err, all)
			}
			if !regexp.MustCompile(`(?m)^global var xo_static: \[256\]Int line 0\n\s+always \[0x[0-9a-f]+\]$`).Match(all) {
				t.Errorf("xo dev dwarf: no xo_static global with an address:\n%s", lastLines(all, 20))
			}
			// a breakpoint at main.xo:11 (in sum's loop; inlined into main
			// by LLVM) at lldb's address, and the line at that address
			brk, err := testtmp.Guard(exec.Command(xo, "dev", "dwarf", "--break=main.xo:11", dw)).CombinedOutput()
			if err != nil {
				t.Fatalf("xo dev dwarf --break: %v\n%s", err, brk)
			}
			lb, err := lldb(t, false, "-b", "-o", "breakpoint set -f main.xo -l 11", bin)
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, lb)
			}
			m := regexp.MustCompile(`address = 0x0*([0-9a-f]+)`).FindSubmatch(lb)
			if m == nil {
				t.Fatalf("lldb set no breakpoint:\n%s", lb)
			}
			if got := strings.TrimSpace(string(brk)); got != "0x"+string(m[1]) {
				t.Errorf("xo dev dwarf --break=main.xo:11: %s, lldb: 0x%s", got, m[1])
			}
			at, err := testtmp.Guard(exec.Command(xo, "dev", "dwarf", "--pc=0x"+string(m[1]), dw)).CombinedOutput()
			if err != nil || !strings.HasSuffix(strings.TrimSpace(string(at)), "/main.xo:11") {
				t.Errorf("xo dev dwarf --pc=0x%s: %v %s, want .../main.xo:11", m[1], err, at)
			}
			if c.name == "llvm" {
				return
			}
			// a breakpoint on sum: past its prologue, at its first statement
			// (line 6, the prologue_end row), for lldb and xo debug alike
			fb, err := testtmp.Guard(exec.Command(xo, "dev", "dwarf", "--break=sum", dw)).CombinedOutput()
			if err != nil {
				t.Fatalf("xo dev dwarf --break=sum: %v\n%s", err, fb)
			}
			lf, err := lldb(t, false, "-b", "-o", "breakpoint set -n sum", bin)
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, lf)
			}
			if !bytes.Contains(lf, []byte("at main.xo:6:")) {
				t.Errorf("lldb's breakpoint on sum is not at its first statement, main.xo:6:\n%s", lf)
			}
			if m := regexp.MustCompile(`address = 0x0*([0-9a-f]+)`).FindSubmatch(lf); m == nil || strings.TrimSpace(string(fb)) != "0x"+string(m[1]) {
				t.Errorf("xo dev dwarf --break=sum: %s, lldb:\n%s", fb, lf)
			}
			// each variable's ranges against dwarfdump's
			dd, err := exec.Command("dwarfdump", "--name=sum", "--show-children", dwarfFile(bin)).CombinedOutput()
			if err != nil {
				t.Fatalf("dwarfdump: %v\n%s", err, dd)
			}
			want := map[string][]string{}
			name := ""
			for _, l := range strings.Split(string(dd), "\n") {
				if i := strings.Index(l, `DW_AT_name	("`); i >= 0 {
					name = strings.TrimSuffix(l[i+len(`DW_AT_name	("`):], `")`)
				}
				if m := ddRange.FindStringSubmatch(l); m != nil && name != "" {
					want[name] = append(want[name], norm(m[1], m[2]))
				}
			}
			have := map[string][]string{}
			name = ""
			for _, l := range strings.Split(string(got), "\n") {
				f := strings.Fields(l)
				if len(f) >= 2 && (f[0] == "param" || f[0] == "var") {
					name = strings.TrimSuffix(f[1], ":")
				}
				if m := xoRange.FindStringSubmatch(l); m != nil && name != "" {
					have[name] = append(have[name], norm(m[1], m[2]))
				}
			}
			for _, v := range []string{"k", "total", "p", "d", "pr"} {
				if strings.Join(have[v], " ") != strings.Join(want[v], " ") {
					t.Errorf("%s's ranges: xo dev dwarf %v, dwarfdump %v", v, have[v], want[v])
				}
			}
		})
	}
}

// lastLines is the last n lines of b.
func lastLines(b []byte, n int) string {
	ls := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// TestUnwind checks decision 0253's unwinder (compiler/debug unwind.xo,
// through `xo dev unwind`) against lldb: testdata/debugvars stopped in sum
// and testdata/unwind/fiber stopped in work on a task that parked on a
// channel and resumed on its own fiber stack, each built by the arm64
// backend (compiler/macho and cc) and by LLVM. lldb records the stopped
// thread (testdata/unwind/snap.py: registers and stack), and the frames
// xo dev unwind finds in it (inlined calls as frames, each with its
// function and line, or symbol and offset) are lldb's own, in order.
func TestUnwind(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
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
	out, err := testtmp.Dir("xo-unwind-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(out)
	snapPy, err := filepath.Abs(filepath.Join("testdata", "unwind", "snap.py"))
	if err != nil {
		t.Fatal(err)
	}
	// an lldb frame: its function (arguments dropped) at file:line, or its
	// symbol + offset
	lldbAt := regexp.MustCompile(`^(.*?)(\(.*\))? at ([^ :]+):(\d+)`)
	lldbOff := regexp.MustCompile(`^(.*) \+ (\d+)$`)
	norm := func(rest string) string {
		rest = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(rest), " [inlined]"), " [opt]")
		rest = strings.TrimSuffix(rest, " [opt]")
		if m := lldbAt.FindStringSubmatch(rest); m != nil {
			return m[1] + " at " + m[3] + ":" + m[4]
		}
		if m := lldbOff.FindStringSubmatch(rest); m != nil {
			return m[1] + "+" + m[2]
		}
		return rest
	}
	for _, p := range []struct {
		name, dir, stop string
		locals          []string
		// a frame's function and a variable to print in it, and what the
		// session prints
		fn, print, want string
	}{
		{"sum", "debugvars", "main.xo:12", []string{"k = 10", "total = 0", "d = 12"}, "sum", "k", "k = 10"},
		{"fiber", filepath.Join("unwind", "fiber"), "main.xo:4", []string{"units = 4"}, "tasks.run_claimed", "units", "units = 4"},
	} {
		src, err := filepath.Abs(filepath.Join("testdata", p.dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			name string
			args []string
			// a separately compiled edit build with the program's own
			// sections (decision 0409, _ptext): its DWARF is a debug
			// map, so dsymutil makes the dSYM the unwinder reads
			half bool
		}{
			{"macho", []string{"--backend=arm64", "--ld=macho"}, false},
			{"cc", []string{"--backend=arm64", "--ld=cc"}, false},
			{"llvm", []string{"--backend=llvm"}, false},
			{"sephalf", []string{"--backend=arm64", "--ld=macho"}, true},
			// separately compiled (decision 0388's default): the dSYM of
			// its debug map, std's locals included (decision 0401)
			{"sep", []string{"--backend=arm64", "--ld=macho", "--phase-times"}, false},
		} {
			t.Run(p.name+"/"+c.name, func(t *testing.T) {
				bin := filepath.Join(out, p.name+"-"+c.name)
				args := append(append([]string{"build"}, c.args...), "-o", bin, ".")
				cmd := testtmp.Guard(exec.Command(xo, args...))
				cmd.Dir = src
				cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
				if c.name == "macho" {
					// the whole program's link: std's variables read from the
					// executable (a separately compiled one leaves std's
					// location lists to the debug map, decision 0401: sephalf)
					cmd.Env = append(cmd.Env, "XO_SEPCOMP=0")
				}
				if c.half {
					cmd.Env = append(cmd.Env, sepHalfEnv(t, xo, root, out)...)
				}
				if c.name == "sep" {
					cmd.Env = append(sepDarwinEnv(t), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
				}
				b, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("xo %v: %v\n%s", args, err, b)
				}
				if c.name == "sep" {
					sepDsym(t, bin, b)
				}
				if c.half {
					if l, _ := testtmp.Guard(exec.Command("otool", "-l", bin)).Output(); !strings.Contains(string(l), "sectname _ptext") {
						t.Fatalf("no _ptext section in the edit build")
					}
					if b, err := testtmp.Guard(exec.Command("dsymutil", bin, "-o", bin+".dSYM")).CombinedOutput(); err != nil {
						t.Fatalf("dsymutil: %v\n%s", err, b)
					}
				}
				snap := bin + ".snap"
				lb, err := lldb(t, true, "-b", "-o", "command script import "+snapPy, "-o", "breakpoint set -f main.xo -l "+strings.TrimPrefix(p.stop, "main.xo:"), "-o", "run", "-o", "snap "+snap, "-o", "bt", bin)
				if err != nil {
					t.Fatalf("lldb: %v\n%s", err, lb)
				}
				img := filepath.Base(bin) + "`"
				var want []string
				seen := map[string]bool{}
				for _, l := range strings.Split(string(lb), "\n") {
					l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "*"))
					if !strings.HasPrefix(l, "frame #") || !strings.Contains(l, img) {
						continue
					}
					// lldb prints the stop's frame twice (the stop, then bt)
					n := l[:strings.Index(l, ":")]
					if seen[n] {
						want = nil
						seen = map[string]bool{}
					}
					seen[n] = true
					want = append(want, norm(l[strings.Index(l, img)+len(img):]))
				}
				if len(want) == 0 {
					t.Fatalf("lldb printed no frames of %s:\n%s", img, lb)
				}
				dw := dwarfFile(bin)
				got, err := testtmp.Guard(exec.Command(xo, "dev", "unwind", "--snap="+snap, "--dwarf="+dw, "--locals", bin)).CombinedOutput()
				if err != nil {
					t.Fatalf("xo dev unwind: %v\n%s", err, got)
				}
				var have []string
				for _, l := range strings.Split(string(got), "\n") {
					if !strings.HasPrefix(l, "#") {
						continue
					}
					f := strings.SplitN(l, " ", 3)
					if len(f) < 3 {
						continue
					}
					rest := f[2]
					if i := strings.LastIndex(rest, " ("); i >= 0 {
						rest = rest[:i]
					}
					rest = strings.Replace(rest, " [inlined]", "", 1)
					if rest == "?" {
						continue
					}
					have = append(have, rest)
				}
				if strings.Join(have, "\n") != strings.Join(want, "\n") {
					t.Errorf("xo dev unwind's frames:\n  %s\nlldb's:\n  %s\n(lldb:\n%s)", strings.Join(have, "\n  "), strings.Join(want, "\n  "), lb)
				}
				for _, w := range p.locals {
					if !bytes.Contains(got, []byte("    "+w+"\n")) {
						t.Errorf("xo dev unwind --locals lacks %q:\n%s", w, got)
					}
				}
				// the batch session on the same thread: select p.fn's frame,
				// print p.print there, set a breakpoint, and refuse to run
				frame := -1
				for i, h := range have {
					if frame < 0 && strings.HasPrefix(h, p.fn+" ") {
						frame = i
					}
				}
				if frame < 0 {
					t.Fatalf("no frame of %s in %v", p.fn, have)
				}
				sess, _ := testtmp.Guard(exec.Command(xo, "dev", "debug", "--snap="+snap, "--dwarf="+dw, "-c", fmt.Sprintf("frame %d", frame), "-c", "print "+p.print, "-c", "b "+p.stop, "-c", "continue", bin)).CombinedOutput()
				for _, w := range []string{"(xo) print " + p.print + "\n" + p.want + "\n", "breakpoint 1: 0x", "error: this session is a recorded thread"} {
					if !bytes.Contains(sess, []byte(w)) {
						t.Errorf("xo dev debug lacks %q:\n%s", w, sess)
					}
				}
				// the same with --json (spec 11.5): one object a line, v 1
				js, _ := testtmp.Guard(exec.Command(xo, "dev", "debug", "--json", "--snap="+snap, "--dwarf="+dw, "-c", fmt.Sprintf("frame %d", frame), "-c", "print "+p.print, "-c", "bt", bin)).CombinedOutput()
				var objs []map[string]any
				for _, l := range strings.Split(strings.TrimSpace(string(js)), "\n") {
					var o map[string]any
					if err := json.Unmarshal([]byte(l), &o); err != nil {
						t.Fatalf("xo dev debug --json: a line is not JSON (%v): %s", err, l)
					}
					if o["v"] != 1.0 || o["ok"] != true {
						t.Errorf("xo dev debug --json: want v 1 and ok: %s", l)
					}
					objs = append(objs, o)
				}
				if len(objs) != 3 {
					t.Fatalf("xo dev debug --json: want 3 lines:\n%s", js)
				}
				if got := objs[1]["text"]; got != strings.TrimPrefix(p.want, p.print+" = ") {
					t.Errorf("print %s: text %v, want %s", p.print, got, p.want)
				}
				frames, _ := objs[2]["frames"].([]any)
				if len(frames) <= frame || frames[frame].(map[string]any)["selected"] != true {
					t.Errorf("backtrace: frame %d is not the selected one:\n%s", frame, js)
				}
				// the line protocol on standard input: an empty line repeats
				// the last command; quit ends it
				in := testtmp.Guard(exec.Command(xo, "dev", "debug", "--json", "--snap="+snap, "--dwarf="+dw, bin))
				in.Stdin = strings.NewReader(fmt.Sprintf("frame %d\nprint %s\n\nquit\nbt\n", frame, p.print))
				lp, err := in.CombinedOutput()
				if err != nil {
					t.Fatalf("xo dev debug on standard input: %v\n%s", err, lp)
				}
				ls := strings.Split(strings.TrimSpace(string(lp)), "\n")
				if len(ls) != 4 || !strings.Contains(ls[1], `"cmd":"print"`) || ls[1] != ls[2] || !strings.Contains(ls[3], `"cmd":"quit"`) {
					t.Errorf("xo dev debug on standard input: want frame, print twice, quit (and nothing after quit):\n%s", lp)
				}
			})
		}
	}
}

// TestDebugTypes checks decision 0252 stage 4's types on darwin/arm64:
// testdata/debugtypes built by the arm64 backend (compiler/macho and cc)
// and by LLVM has DWARF that verifies, and lldb stopped in report (inlined into
// main) reads main's List[Int] through its object (count, length,
// capacity), a Map[Str, Int] as its struct of lists, a Str's bytes
// through its object, and an enum as its tag's name and the union of its
// variants.
func TestDebugTypes(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	for _, tool := range []string{"dwarfdump", "lldb"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out, err := testtmp.Dir("xo-debugtypes-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(out)
	src, err := filepath.Abs(filepath.Join("testdata", "debugtypes"))
	if err != nil {
		t.Fatal(err)
	}
	arm64Cmds := []string{"frame variable *xs", "frame variable m", "frame variable *it.name.obj", "frame variable sh"}
	arm64Wants := []string{
		"(List[Int].obj) *xs = (count = 1, len = 3, cap = 3",
		"(Map[Str, Int]) m = {",
		"keys = 0x",
		// it.name, a literal: no retain keeps its word in a register
		// (an immortal field), so its location is the constant itself,
		// DW_OP_addrx of the static object (dwvars.xo)
		`bytes = "box`,
		"(Shape) sh = {",
		"tag = Rect",
		"Rect = (w = 4, h = 5)",
	}
	for _, c := range []struct {
		name  string
		args  []string
		cmds  []string
		wants []string
		// what lldb must not print: a stale value of a variable
		nots []string
	}{
		{"macho", []string{"--backend=arm64", "--ld=macho"}, arm64Cmds, arm64Wants, nil},
		// separately compiled (decision 0388): lldb reads the program's
		// DWARF through the debug map (decision 0401), as dsymutil does,
		// so not the string's bytes either
		{"macho-sep", []string{"--backend=arm64", "--ld=macho", "--phase-times"}, arm64Cmds, append(append([]string{}, arm64Wants[:3]...), arm64Wants[4:]...), nil},
		// not the string's bytes: dsymutil relocates an address in a
		// location list as the function's
		// (gotchas/dsymutil-loclist-address-function-offset.md)
		{"cc", []string{"--backend=arm64", "--ld=cc"}, arm64Cmds, append(append([]string{}, arm64Wants[:3]...), arm64Wants[4:]...), nil},
		// LLVM (compiler/llvm debug.xo): a value the function builds (a
		// struct or enum literal) by its parts, a list through its object,
		// and the parts of a parameter the code extracts (report's name.len,
		// m.n); not the other parts of an aggregate that arrives whole (lldb
		// prints such an empty piece as 0 or NULL, gdb as <optimized out>),
		// not main's m, a call's result it never splits, and not the
		// string's address (gotchas/llvm-aggregate-dbg-value.md). main's m
		// was the zero map of `{}` until a later binding ended that location
		{"llvm", []string{"--backend=llvm"}, []string{"frame variable *xs", "frame variable m", "frame variable it", "frame select 0", "frame variable name m"},
			[]string{"(List[Int].obj) *xs = (count = 1, len = 3, cap = 3", "(Item) it = {", "len = 3", "tags = 0x", "(Str) name = {", "len = 5", "n = 2"},
			[]string{"(Map[Str, Int]) m = {\n  keys = NULL\n  vals = NULL\n  live = NULL\n  slots = NULL\n  n = 0"}},
		// LLVM at -O0, without LTO: the debug map names the objects xo
		// keeps in the build directory (link.xo ir_objects); from a .ll
		// clang's one step link named a temporary object it deleted, so
		// the program had no source lines and main.xo:19 no location
		// (2026-11-15, 0.51.1 too)
		{"llvm-O0", []string{"--backend=llvm", "--opt=O0"}, []string{"frame variable *xs", "frame select 0", "frame variable name m"},
			[]string{"(List[Int].obj) *xs = (count = 1, len = 3, cap = 3", "(Str) name = {", "len = 5", "n = 2"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(out, c.name)
			args := append(append([]string{"build"}, c.args...), "-o", bin, ".")
			cmd := testtmp.Guard(exec.Command(xo, args...))
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			if c.name == "macho" {
				// the whole program's link (its DWARF in the executable)
				cmd.Env = append(cmd.Env, "XO_SEPCOMP=0")
			}
			if c.name == "macho-sep" {
				cmd.Env = append(sepDarwinEnv(t), "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			}
			bo, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("xo %v: %v\n%s", args, err, bo)
			}
			if c.name == "macho-sep" {
				sepDsym(t, bin, bo)
			}
			if v, err := exec.Command("dwarfdump", "--verify", dwarfFile(bin)).CombinedOutput(); err != nil || !strings.Contains(string(v), "No errors.") {
				t.Errorf("dwarfdump --verify: %v\n%s", err, v)
			}
			largs := []string{"-b", "-o", "breakpoint set -f main.xo -l 19", "-o", "run", "-o", "frame select 1"}
			for _, x := range c.cmds {
				largs = append(largs, "-o", x)
			}
			b, err := lldb(t, true, append(largs, bin)...)
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, b)
			}
			for _, want := range c.wants {
				if !bytes.Contains(b, []byte(want)) {
					t.Errorf("lldb lacks %q:\n%s", want, b)
				}
			}
			for _, not := range c.nots {
				if bytes.Contains(b, []byte(not)) {
					t.Errorf("lldb shows %q:\n%s", not, b)
				}
			}
		})
	}
}

// TestDebugLoclistsBudget pins the size of the arm64 backend's variable
// locations (decision 0252 stage 4): the DWARF of internal/llvm's
// http_server golden has a __debug_loclists under 3 MB (2.35 MB on
// 2026-10-17, 445 KB before stage 4 described Str, Map, and struct
// values; 4.2 MB before they were compacted: one piece per run of absent
// words or of consecutive spill slots, offset pairs from a base address).
// A change that grows it past the bound should compact it again, not
// raise the bound without a measurement.
func TestDebugLoclistsBudget(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" || !native() {
		t.Skip("darwin/arm64 only")
	}
	if testing.Short() {
		t.Skip("builds a program")
	}
	if _, err := exec.LookPath("otool"); err != nil {
		t.Skip("no otool")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "internal", "llvm", "testdata", "golden", "http_server")
	// the whole program's DWARF in the executable, and the separately
	// compiled build's (decision 0388's default) in the dSYM dsymutil
	// makes from its debug map (decision 0401), program and std together
	for _, sep := range []bool{false, true} {
		t.Run(map[bool]string{false: "whole", true: "sep"}[sep], func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "hs")
			cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", bin, "."))
			cmd.Dir = src
			env := append(os.Environ(), "XO_SEPCOMP=0")
			if sep {
				env = sepDarwinEnv(t)
			}
			cmd.Env = append(env, "XO_STD="+filepath.Join(root, "std"), "PWD="+src, "XO_BIN_CACHE=off")
			b, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("xo build: %v\n%s", err, b)
			}
			dw := dwarfFile(bin)
			if sep {
				dw = sepDsym(t, bin, b)
			}
			lc, err := exec.Command("otool", "-l", dw).Output()
			if err != nil {
				t.Fatalf("otool -l: %v", err)
			}
			size := int64(-1)
			in := false
			for _, l := range strings.Split(string(lc), "\n") {
				f := strings.Fields(l)
				if len(f) == 2 && f[0] == "sectname" {
					in = f[1] == "__debug_loclists"
				}
				if in && len(f) == 2 && f[0] == "size" {
					size, err = strconv.ParseInt(strings.TrimPrefix(f[1], "0x"), 16, 64)
					if err != nil {
						t.Fatal(err)
					}
					break
				}
			}
			if size < 0 {
				t.Fatalf("no __debug_loclists in %s:\n%s", dw, lc)
			}
			const budget = 3 << 20
			t.Logf("__debug_loclists: %d bytes (budget %d)", size, budget)
			if size > budget {
				t.Errorf("__debug_loclists is %d bytes, over its %d byte budget: compact the location lists (dwvars.xo dv_field, debug.xo)", size, budget)
			}
		})
	}
}

// TestNoLeafWithPads checks the unwind regions of arm64 leaf functions
// whose fault stubs have landing pads (decision 0482's Mutex.with
// closures, 2026-11-04): the stubs' region (its `_sbegin` label) names the
// personality and its own call site table, and no pad entry is at the
// region's start, where a landing pad offset of 0 means none. Before the
// fix such a leaf kept one region (the `_leafpads` label after its code),
// whose body a compact encoding got wrong
// (gotchas/arm64-compact-unwind-leaf-fault-frames.md), and its pad
// returned into the stub. mutex_poison_leaf must have such a region.
func TestNoLeafWithPads(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("generates every golden's assembly")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := filepath.Glob(filepath.Join(root, "internal", "llvm", "testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no golden programs: %v", err)
	}
	for _, dir := range dirs {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			// the DWARF personality layout: windows/arm64 unwinds with
			// .pdata/.xdata instead, so a Windows host checks linux's
			args := []string{"asm", "--backend=arm64", "."}
			if runtime.GOOS == "windows" {
				args = []string{"asm", "--backend=arm64", "--target=linux/arm64", "."}
			}
			cmd := testtmp.Guard(exec.Command(xo, args...))
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+dir)
			out, err := cmd.Output()
			if err != nil {
				t.Skipf("xo asm: %v", err)
			}
			if bytes.Contains(out, []byte("_leafpads:")) {
				t.Errorf("a leaf with fault stubs and landing pads: give its stubs an unwind region of their own (gotchas/arm64-compact-unwind-leaf-fault-frames.md)")
			}
			lines := strings.Split(string(out), "\n")
			regions := 0
			for i, l := range lines {
				if !strings.HasSuffix(l, "_sbegin:") {
					continue
				}
				regions++
				if i+1 >= len(lines) || !strings.HasPrefix(lines[i+1], "\t.cfi_personality") {
					t.Errorf("%s: a leaf's stubs region does not name the personality first", l)
				}
				// up to its first instruction: no pad entry at offset 0
				for _, m := range lines[i+1:] {
					if strings.HasSuffix(m, ":") {
						if strings.Contains(m, "_pe") {
							t.Errorf("%s: pad entry %s at the region's start (offset 0 means no landing pad)", l, m)
						}
						continue
					}
					if !strings.HasPrefix(m, "\t.") {
						break
					}
				}
			}
			if filepath.Base(dir) == "mutex_poison_leaf" && regions == 0 {
				t.Errorf("mutex_poison_leaf has no leaf stubs region with landing pads (`_sbegin`): the test no longer sees the case")
			}
		})
	}
}

// bodyDiff is the lines of two function bodies (otool -tV, normalized)
// that differ, up to 12, as "-" (with debug information) and "+".
func bodyDiff(on, off string) string {
	a, b := strings.Split(on, "\n"), strings.Split(off, "\n")
	var out strings.Builder
	n := 0
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x == y {
			continue
		}
		fmt.Fprintf(&out, "  %d: - %s\n  %d: + %s\n", i, x, i, y)
		if n++; n == 12 {
			break
		}
	}
	if on == "" {
		return "  (no function of that name with debug information)\n"
	}
	return out.String()
}
