// Command genwidth writes the East Asian Width table of std/width (decision
// 0811 stage 2) from golang.org/x/text v0.43.0's width package (Unicode
// 15.0.0 for a go1.26 build: tables15.0.0.go is `!go1.27`, and a go1.27
// toolchain would read tables17.0.0.go), through its public API: width.LookupRune(r).Kind() for every
// rune, merged into ranges; Neutral, the default, is left out. It checks the
// Wide, Fullwidth and Ambiguous runes against github.com/rivo/uniseg v0.4.7's
// eastAsianWidth table (the one uniseg's StringWidth reads), so std/term's
// widths match uniseg's, and fails on a difference other than the four
// noncharacters at the ends of planes 2 and 3 (Wide in x/text, not in
// uniseg; std/grapheme's cluster_width gives them uniseg's width 1).
//
// Usage: GOFLAGS=-mod=mod GOPROXY=off go run . REPO
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"golang.org/x/text/width"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: genwidth REPO")
		os.Exit(2)
	}
	repo := os.Args[1]
	_ = uniseg.StringWidth
	kinds := make([]int, 0x110000)
	for r := 0; r <= 0x10FFFF; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		kinds[r] = int(width.LookupRune(rune(r)).Kind())
	}
	// uniseg's W, F and A against x/text's
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/rivo/uniseg").Output()
	check(err)
	dir := strings.TrimSpace(string(out))
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, "eastasianwidth.go"), nil, 0)
	check(err)
	want := map[string]int{"prA": int(width.EastAsianAmbiguous), "prW": int(width.EastAsianWide), "prF": int(width.EastAsianFullwidth)}
	useg := make([]int, 0x110000)
	for i := range useg {
		useg[i] = -1
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range g.Specs {
			v, ok := s.(*ast.ValueSpec)
			if !ok || v.Names[0].Name != "eastAsianWidth" {
				continue
			}
			for _, e := range v.Values[0].(*ast.CompositeLit).Elts {
				lit := e.(*ast.CompositeLit)
				lo, hi := intLit(lit.Elts[0]), intLit(lit.Elts[1])
				if k, ok := want[lit.Elts[2].(*ast.Ident).Name]; ok {
					for r := lo; r <= hi; r++ {
						useg[r] = k
					}
				}
			}
		}
	}
	diff, nonchar := 0, 0
	for r := 0; r <= 0x10FFFF; r++ {
		wide := func(k int) bool {
			return k == int(width.EastAsianAmbiguous) || k == int(width.EastAsianWide) || k == int(width.EastAsianFullwidth)
		}
		xk := kinds[r]
		if !wide(xk) {
			xk = -1
		}
		if xk != useg[r] {
			if r&0xFFFE == 0xFFFE && r >= 0x20000 && r <= 0x3FFFF && useg[r] == -1 {
				nonchar++ // x/text's Wide plane ends; std/grapheme's width takes uniseg's 1
				continue
			}
			if diff < 10 {
				fmt.Fprintf(os.Stderr, "genwidth: U+%04X x/text %d uniseg %d\n", r, kinds[r], useg[r])
			}
			diff++
		}
	}
	n := 0
	for r := 0; r <= 0x10FFFF; {
		k := kinds[r]
		e := r
		for e+1 <= 0x10FFFF && kinds[e+1] == k {
			e++
		}
		if k != int(width.Neutral) {
			n++
		}
		r = e + 1
	}
	// two stages, as x/text's trie: each block of 256 runes is one of a few
	// distinct blocks of 4-bit kinds (128 bytes), found through a byte index
	var blocks []byte
	idx := make([]byte, 0x1100)
	seen := map[string]int{}
	for blk := 0; blk < 0x1100; blk++ {
		packed := make([]byte, 128)
		for i := 0; i < 256; i++ {
			packed[i/2] |= byte(kinds[blk*256+i]) << (4 * (i % 2))
		}
		id, ok := seen[string(packed)]
		if !ok {
			id = len(seen)
			seen[string(packed)] = id
			blocks = append(blocks, packed...)
		}
		if id > 255 {
			fmt.Fprintln(os.Stderr, "genwidth: more than 256 distinct blocks")
			os.Exit(1)
		}
		idx[blk] = byte(id)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Unicode 15.0.0, from golang.org/x/text v0.43.0's width.LookupRune (scripts/genwidth): %d ranges in %d distinct blocks of 256 runes; Wide, Fullwidth and Ambiguous as uniseg v0.4.7's but the %d noncharacters U+2FFFE, U+2FFFF, U+3FFFE and U+3FFFF (Wide here, width 1 in uniseg).\n", n, len(seen), nonchar)
	b.WriteString("const UNICODE_VERSION: Str = \"15.0.0\"\n\n")
	b.WriteString("/// The block of each 256 runes (r >> 8, 0x1100 bytes): an index into BLOCKS.\n")
	writeBytes(&b, "BLOCK_IDX", idx)
	b.WriteString("\n/// The distinct blocks, 128 bytes each: the Kind index of rune 2i in the\n")
	b.WriteString("/// low 4 bits of byte i, of rune 2i+1 in the high 4.\n")
	writeBytes(&b, "BLOCKS", blocks)
	// the variants (Folded, Narrow, Wide), each checked against x/text's
	// transform of the rune alone, as runs of runes that map by one offset
	maps := []struct {
		name, doc string
		get       func(width.Properties) rune
		tr        width.Transformer
	}{
		{"FOLD", "Properties.Folded (Fold)", width.Properties.Folded, width.Fold},
		{"NARROW", "Properties.Narrow (Narrow)", width.Properties.Narrow, width.Narrow},
		{"WIDE", "Properties.Wide (Widen)", width.Properties.Wide, width.Widen},
	}
	for _, m := range maps {
		var recs []byte
		runs, total := 0, 0
		for r := 0; r <= 0x10FFFF; {
			if r >= 0xD800 && r <= 0xDFFF {
				r++
				continue
			}
			v := int(m.get(width.LookupRune(rune(r))))
			want := r
			if v != 0 {
				want = v
			}
			if got := m.tr.String(string(rune(r))); got != string(rune(want)) {
				fmt.Fprintf(os.Stderr, "genwidth: %s of U+%04X: transform %+q, property %U\n", m.name, r, got, want)
				os.Exit(1)
			}
			if v == 0 {
				r++
				continue
			}
			d := v - r
			e := r
			for e+1 <= 0x10FFFF && int(m.get(width.LookupRune(rune(e+1)))) != 0 && int(m.get(width.LookupRune(rune(e+1))))-(e+1) == d {
				e++
			}
			z := d + 0x800000
			recs = append(recs, byte(r), byte(r>>8), byte(r>>16), byte(e), byte(e>>8), byte(e>>16), byte(z), byte(z>>8), byte(z>>16))
			runs++
			total += e - r + 1
			r = e + 1
		}
		fmt.Fprintf(&b, "\n/// The runes with a variant under x/text's %s: %d runes in %d runs\n", m.doc, total, runs)
		b.WriteString("/// of 9 bytes, ascending: the first and last rune and the offset to the\n")
		b.WriteString("/// variant plus 0x800000, 3 bytes each, little endian.\n")
		writeBytes(&b, m.name, recs)
		fmt.Printf("genwidth: %s %d runes in %d runs\n", m.name, total, runs)
	}
	// Widen's ASCII (the only table with ASCII keys): each ASCII rune's wide
	// variant as 3 bytes of UTF-8, so widen writes it without a lookup
	var wa []byte
	for c := 0; c < 0x80; c++ {
		v := width.LookupRune(rune(c)).Wide()
		if v == 0 {
			wa = append(wa, 0, 0, 0)
			continue
		}
		if e := string(v); len(e) != 3 {
			fmt.Fprintf(os.Stderr, "genwidth: Wide(%U) = %U is not 3 bytes\n", c, v)
			os.Exit(1)
		} else {
			wa = append(wa, e[0], e[1], e[2])
		}
	}
	for _, m := range maps[:2] {
		for c := 0; c < 0x80; c++ {
			if m.get(width.LookupRune(rune(c))) != 0 {
				fmt.Fprintf(os.Stderr, "genwidth: %s has an ASCII key, U+%04X\n", m.name, c)
				os.Exit(1)
			}
		}
	}
	b.WriteString("\n/// Widen's variant of each ASCII rune as its 3 bytes of UTF-8 (0 0 0: none).\n")
	writeBytes(&b, "WIDE_ASCII", wa)
	replace(filepath.Join(repo, "std", "width.xo"), b.String())

	// x/text's transform tests whose source is valid UTF-8 (the others test
	// a streaming buffer, which a Str has not)
	f2, err := parser.ParseFile(token.NewFileSet(), filepath.Join(xtextDir(), "width", "transform_test.go"), nil, 0)
	check(err)
	var tb strings.Builder
	tb.WriteString("// From golang.org/x/text v0.43.0's width/transform_test.go (TestFold,\n")
	tb.WriteString("// TestWiden, TestNarrow) by scripts/genwidth: the cases whose source is\n")
	tb.WriteString("// valid UTF-8, as (transform, source, result).\n")
	tb.WriteString("fn transform_cases() -> List[(Str, Str, Str)] {\n  [\n")
	ncase := 0
	for _, d := range f2.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := map[string]string{"TestFold": "fold", "TestWiden": "widen", "TestNarrow": "narrow"}[fd.Name.Name]
		if name == "" {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			var src, dst string
			has := 0
			for _, el := range cl.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				k, ok := kv.Key.(*ast.Ident)
				lit, ok2 := kv.Value.(*ast.BasicLit)
				if !ok || !ok2 || lit.Kind != token.STRING {
					continue
				}
				s, err := strconv.Unquote(lit.Value)
				check(err)
				switch k.Name {
				case "src":
					src, has = s, has|1
				case "dst":
					dst, has = s, has|2
				}
			}
			if has != 3 {
				return true // the slice of cases: look inside
			}
			if utf8.ValidString(src) {
				fmt.Fprintf(&tb, "    (%q, \"%s\", \"%s\"),\n", name, xoEsc(src), xoEsc(dst))
				ncase++
			}
			return false
		})
	}
	tb.WriteString("  ]\n}\n")
	replace(filepath.Join(repo, "std", "width_test.xo"), tb.String())
	fmt.Printf("genwidth: %d transform cases\n", ncase)
	fmt.Printf("genwidth: %d ranges, %d blocks (%d bytes), %d noncharacters and %d other runes differ from uniseg\n", n, len(seen), len(idx)+len(blocks), nonchar, diff)
	if diff > 0 {
		os.Exit(1)
	}
}

// xoEsc writes s as the inside of an Xo string literal: ASCII printable
// as itself (with \\, " and $ escaped), the rest as \\u{X}.
func xoEsc(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\\' || r == '"' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "\\u{%X}", r)
		}
	}
	return b.String()
}

func xtextDir() string {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "golang.org/x/text").Output()
	check(err)
	return strings.TrimSpace(string(out))
}

func writeBytes(b *strings.Builder, name string, data []byte) {
	fmt.Fprintf(b, "const %s: Bytes = b\"", name)
	for _, c := range data {
		fmt.Fprintf(b, "\\x%02x", c)
	}
	b.WriteString("\"\n")
}

func intLit(e ast.Expr) int {
	n, err := strconv.ParseInt(e.(*ast.BasicLit).Value, 0, 64)
	check(err)
	return int(n)
}

func replace(path, body string) {
	data, err := os.ReadFile(path)
	check(err)
	s := string(data)
	const begin, end = "// BEGIN GENERATED\n", "// END GENERATED\n"
	i, j := strings.Index(s, begin), strings.Index(s, end)
	if i < 0 || j < i || strings.Count(s, begin) != 1 {
		fmt.Fprintf(os.Stderr, "genwidth: %s: one BEGIN GENERATED before END GENERATED wanted\n", path)
		os.Exit(1)
	}
	check(os.WriteFile(path, []byte(s[:i+len(begin)]+body+s[j:]), 0o644))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "genwidth:", err)
		os.Exit(1)
	}
}
