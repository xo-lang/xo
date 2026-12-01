package main

import (
	"regexp"
	"strings"
	"testing"
)

// TestDumpAsmFnIsBuildCode (task #468): `xo dev dump asm --fn=NAME DIR`
// prints the function as the build generates it, the same text as
// `xo asm --backend=arm64 --fn=NAME DIR`, which is that function's
// section of the whole `xo asm` output. The program's List[UInt8]
// literal is packed by the build (the dump's own pipeline left it
// unpacked, and read no XO_PASSES). sq, not main: --fn=main also
// names std's cabi_c.main (ssa.named_in, as dump ssa --fn).
// The leading "." of an ELF label stays outside the match, so a part's
// .Lxo_pGL1jtk_loc0 and a whole program's .Lxo_loc0 both keep it (#1056).
var asmPartLabel = regexp.MustCompile(`\bL(p[A-Za-z0-9]+_)?f[0-9]+_|\bLxo_p[A-Za-z0-9]+_`)

// asmNoPartNames is assembly text with each function's local label prefix
// (Lf1_, LpGL1jtk_f2_, .Lf1_) and each part's data label prefix
// (Lxo_pGL1jtk_loc0 for Lxo_loc0) made one name and without the directives
// that only a separately compiled part has (.globl, .private_extern,
// .hidden).
func asmNoPartNames(s string) string {
	var keep []string
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, ".globl ") || strings.HasPrefix(t, ".private_extern ") || strings.HasPrefix(t, ".hidden ") {
			continue
		}
		keep = append(keep, strings.ReplaceAll(asmPartLabel.ReplaceAllString(l, "Lf_"), "Lxo_", "Lf_"))
	}
	return strings.Join(keep, "\n")
}

func TestDumpAsmFnIsBuildCode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module example.com/asmfn\n",
		"main.xo": "fn sq(x: Int) -> Int { x * x + 1 }\n\nfn main(os: Os) {\n  let b: List[UInt8] = [1, 2, 3, 4, 5, 6, 7, 8, 9]\n  os.stdio.println(\"${sq(Int(b[1]))} ${b.len()}\")\n}\n",
	})
	chdir(t, dir)
	whole := xo(t, "asm", "--backend=arm64", ".").want(0).out
	one := xo(t, "asm", "--backend=arm64", "--fn=sq", ".").want(0).out
	dump := xo(t, "dev", "dump", "asm", "--fn=sq", ".").want(0).out
	if !strings.HasPrefix(one, "// func sq\n") || strings.Count(one, "// func ") != 1 {
		t.Fatalf("xo asm --fn=sq is not sq alone:\n%s", firstLines(one, 5))
	}
	// the same code: a separately compiled build names a part's local
	// labels by the part (LpGL1jtk_f2_b0 for Lf1_b0) and marks its
	// functions global for the other parts, which a dump of one function
	// (a whole program build of it) does not; which of the two xo asm
	// prints depends on what the caches hold, so the labels' names are
	// left out of the comparison (it failed on a warm cache, 2026-11-24)
	if !strings.Contains(asmNoPartNames(whole), asmNoPartNames(one)) {
		t.Errorf("xo asm --fn=sq is not a section of xo asm:\n%s", firstLines(one, 5))
	}
	if dump != one {
		t.Errorf("xo dev dump asm --fn=sq (%d lines) differs from xo asm --fn=sq (%d lines):\n%s", strings.Count(dump, "\n"), strings.Count(one, "\n"), firstLines(dump, 5))
	}
	// a qualified name is exact: main.main is the program's main, not
	// also std's cabi_c.main, which --fn=main names too
	mm := xo(t, "asm", "--backend=arm64", "--fn=main.main", ".").want(0).out
	if !strings.HasPrefix(mm, "// func main\n") || strings.Count(mm, "// func ") != 1 {
		t.Errorf("xo asm --fn=main.main is not the program's main alone (%d functions):\n%s", strings.Count(mm, "// func "), firstLines(mm, 3))
	}
	if d := xo(t, "dev", "dump", "asm", "--fn=main.main", ".").want(0).out; d != mm {
		t.Errorf("xo dev dump asm --fn=main.main differs from xo asm --fn=main.main")
	}
	if n := strings.Count(xo(t, "asm", "--backend=arm64", "--fn=main", ".").want(0).out, "// func "); n < 2 {
		t.Errorf("xo asm --fn=main names %d functions, want main and std's cabi_c.main", n)
	}
	if got := xo(t, "asm", "--backend=arm64", "--fn=gone", ".").want(0).out; got != "== no function matches gone\n" {
		t.Errorf("xo asm --fn=gone: %q", got)
	}
}

func firstLines(s string, n int) string {
	l := strings.SplitN(s, "\n", n+1)
	if len(l) > n {
		l = l[:n]
	}
	return strings.Join(l, "\n")
}

// TestAsmNoPartNamesELF (task #1056): on ELF the local labels start with
// ".L", and a part's data label (.Lxo_pGL1jtk_loc0) and a whole program's
// (.Lxo_loc0) must come out the same, dot and all, as on Mach-O (no dot).
// The dot was matched with the part prefix and dropped on one side only,
// so TestDumpAsmFnIsBuildCode failed on every linux/arm64 run.
func TestAsmNoPartNamesELF(t *testing.T) {
	for _, c := range []struct{ part, whole string }{
		{"\tadrp x3, .Lxo_pGL1jtk_loc0\n.LpGL1jtk_f2_b0:", "\tadrp x3, .Lxo_loc0\n.Lf1_b0:"},
		{"\tadrp x3, Lxo_pGL1jtk_loc0@PAGE\nLpGL1jtk_f2_b0:", "\tadrp x3, Lxo_loc0@PAGE\nLf1_b0:"},
	} {
		if p, w := asmNoPartNames(c.part), asmNoPartNames(c.whole); p != w {
			t.Errorf("part %q and whole %q differ: %q, %q", c.part, c.whole, p, w)
		}
	}
}
