package arm64

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// faultRecLong is a string literal long enough that the expression after
// it starts past column 4095, the record's 12 bit column (decision 0796
// part 2): that stub keeps its argument moves.
var faultRecLong = strings.Repeat("x", 4100)

// faultRecCases are the fault kinds whose stubs pass their position as a
// record (compiler/arm64 emit.xo FAULT_REC_KINDS), each a function whose
// body is the faulting expression, with the argument main gives it
// (n is the argument count, 1).
var faultRecCases = []struct {
	name, fn, expr, call string
}{
	{"add", "fn f_add(a: Int, b: Int) -> Int { a + b }", "a + b", "f_add(9223372036854775807, n)"},
	{"mul", "fn f_mul(a: Int, b: Int) -> Int { a * b }", "a * b", "f_mul(4611686018427387904, 2 * n)"},
	{"shl", "fn f_shl(a: Int, b: Int) -> Int { a << b }", "a << b", "f_shl(3, 61 + n)"},
	{"shift", "fn f_shr(a: Int, b: Int) -> Int { a >> b }", "a >> b", "f_shr(1, 63 + n)"},
	{"div", "fn f_div(a: Int, b: Int) -> Int { a / b }", "a / b", "f_div(7, n - 1)"},
	{"neg", "fn f_neg(a: Int) -> Int { -a }", "-a", "f_neg(-9223372036854775807 - n)"},
	// abs's position has no column (its stub passes 0, the runtime prints
	// file:line)
	{"abs", "fn f_abs(a: Int) -> Int { a.abs() }", "", "f_abs(-9223372036854775807 - n)"},
	{"index", "fn f_idx(xs: List[Int], i: Int) -> Int { xs[i] }", "xs[i]", "f_idx([1, 2, 3], 2 + n)"},
	{"bytes_index", "fn f_bidx(s: Bytes, i: Int) -> Int { Int(s[i]) }", "s[i]", "f_bidx(\"abc\".bytes(), 2 + n)"},
	{"float_int", "fn f_fint(f: Float) -> Int { Int(f) }", "Int(f)", "f_fint(1.0e30 * Float(n))"},
	{"long", "fn f_long(a: Int) -> Int { \"" + faultRecLong + "\".len() + a }", "\"" + faultRecLong + "\".len() + a", "f_long(9223372036854775807 - 4099 + n)"},
}

// faultRecProg is the program, and each case's position (main.xo:L:C).
func faultRecProg() (string, map[string]string) {
	var b strings.Builder
	pos := map[string]string{}
	line := 1
	for _, c := range faultRecCases {
		b.WriteString(c.fn + "\n\n")
		if c.expr == "" {
			pos[c.name] = fmt.Sprintf("main.xo:%d", line)
		} else {
			pos[c.name] = fmt.Sprintf("main.xo:%d:%d", line, strings.Index(c.fn, c.expr)+1)
		}
		line += 2
	}
	b.WriteString("fn main(os: Os) uses stdio, env {\n  let args = os.env.args()\n  let n = args.len()\n  let w = args.get(0) ?? \"\"\n")
	for _, c := range faultRecCases {
		fmt.Fprintf(&b, "  if w == %q {\n    os.stdio.println(\"${%s}\")\n  }\n", c.name, c.call)
	}
	b.WriteString("}\n")
	return b.String(), pos
}

// TestFaultPosRecord: an arm64 fault stub on Mach-O and ELF passes its
// position (file, line, column) as a record after its brk, which the
// runtime reads through the stub's return address (decision 0796 part 2,
// task #1662), and the fault reports the same position as with the
// argument moves (XO_PASSES=-fault_rec): every kind with a record, and a
// column past the record's 12 bits, which keeps the moves. The assembly
// of each arm64 target holds records except windows/arm64's (COFF's
// arm64 linker has no 32 bit pc relative data relocation). Runs on a
// darwin/arm64 or linux/arm64 host.
func TestFaultPosRecord(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs two programs")
	}
	if runtime.GOARCH != "arm64" || !(runtime.GOOS == "darwin" || runtime.GOOS == "linux") {
		t.Skip("runs arm64 programs on darwin or linux")
	}
	src, pos := faultRecProg()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module faultrec\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func(env ...string) (string, string) {
		asm := filepath.Join(t.TempDir(), "prog.s")
		res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64, Env: append([]string{"XO_BACKEND_CACHE=off"}, env...), Flags: []string{"--asm=" + asm}})
		if err != nil {
			t.Fatal(err)
		}
		if res.Failed {
			t.Fatalf("build %v failed:\n%s", env, res.Output)
		}
		text, err := os.ReadFile(asm)
		if err != nil {
			t.Fatal(err)
		}
		return res.Binaries[xotool.Host()], string(text)
	}
	run := func(bin, w string) string {
		cmd := testtmp.Guard(exec.Command(bin, w))
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		_ = cmd.Run()
		first, _, _ := strings.Cut(stderr.String(), "\n")
		return first
	}
	on, onAll := build()
	off, offAll := build("XO_PASSES=-fault_rec")
	// main's own code, where the cases are inlined (std's objects are
	// not this build's)
	onAsm, offAsm := faultRecMain(onAll), faultRecMain(offAll)
	for _, k := range []string{"overflow", "shl", "shift", "divzero", "neg", "abs", "index", "bytes_index", "float_int"} {
		if !strings.Contains(onAsm, "xo_fpos_"+k+"\n") {
			t.Errorf("no stub calls xo_fpos_%s: the %s fault has no record", k, k)
		}
	}
	if strings.Contains(offAsm, "bl _xo_fpos_") || strings.Contains(offAsm, "bl xo_fpos_") {
		t.Errorf("XO_PASSES=-fault_rec still calls a record thunk")
	}
	for _, c := range faultRecCases {
		got, want := run(on, c.name), run(off, c.name)
		if !strings.HasPrefix(got, "fault: ") || !strings.HasSuffix(got, " at "+pos[c.name]) {
			t.Errorf("%s: %q, want a fault at %s", c.name, got, pos[c.name])
		}
		if got != want {
			t.Errorf("%s: with records %q, with argument moves %q", c.name, got, want)
		}
	}
	// the assembly of each arm64 target: records but on windows
	for _, tg := range []string{"darwin/arm64", "linux/arm64", "freebsd/arm64", "windows/arm64"} {
		asm := filepath.Join(t.TempDir(), "prog.s")
		res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64, Targets: tg, Env: []string{"XO_BACKEND_CACHE=off"}, Flags: []string{"--asm=" + asm}})
		if err != nil {
			t.Fatal(err)
		}
		text, rerr := os.ReadFile(asm)
		if rerr != nil {
			t.Errorf("%s: no assembly (%v):\n%s", tg, rerr, res.Output)
			continue
		}
		has := strings.Contains(faultRecMain(string(text)), "xo_fpos_overflow\n")
		if want := tg != "windows/arm64"; has != want {
			t.Errorf("%s: records %v, want %v", tg, has, want)
		}
	}
}

// faultRecMain is the assembly of xo_f_main and its stubs: from its label
// to the next function's (a label at the start of a line naming xo_).
func faultRecMain(asm string) string {
	i := strings.Index(asm, "\n_xo_f_main:\n")
	if i < 0 {
		i = strings.Index(asm, "\nxo_f_main:\n")
	}
	if i < 0 {
		return ""
	}
	rest := asm[i+1:]
	for _, l := range strings.SplitAfter(rest, "\n")[1:] {
		if (strings.HasPrefix(l, "_xo_") || strings.HasPrefix(l, "xo_")) && strings.HasSuffix(l, ":\n") {
			return rest[:strings.Index(rest, l)]
		}
	}
	return rest
}
