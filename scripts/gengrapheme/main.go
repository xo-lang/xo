// Command gengrapheme writes the grapheme cluster break tables of std/grapheme
// (decision 0811) and the break test cases of std/grapheme_test.xo from
// github.com/rivo/uniseg v0.4.7 (Unicode 15.0.0, MIT license): the
// graphemeCodePoints table (GraphemeBreakProperty.txt plus emoji-data.txt's
// Extended_Pictographic) and the test cases of grapheme_test.go and
// graphemebreak_test.go (GraphemeBreakTest.txt), and the emojiPresentation
// table cluster_width reads, from the module's
// source since uniseg does not export them. Hangul syllables (LV and LVT,
// 798 alternating ranges) are left out of the table: std/grapheme derives
// them by arithmetic, and gengrapheme checks that the two agree.
//
// Usage: GOFLAGS=-mod=mod GOPROXY=off go run . REPO
// (REPO is the xo checkout; the generated sections of std/grapheme.xo and
// std/grapheme_test.xo are replaced in place).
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

	"github.com/rivo/uniseg"
)

// The property codes of std/grapheme (its GB_* constants).
var codes = map[string]int{
	"prCR": 1, "prLF": 2, "prControl": 3, "prExtend": 4, "prZWJ": 5,
	"prRegionalIndicator": 6, "prPrepend": 7, "prSpacingMark": 8,
	"prL": 9, "prV": 10, "prT": 11, "prLV": 12, "prLVT": 13,
	"prExtendedPictographic": 14,
}

const sBase, sCount, tCount = 0xAC00, 11172, 28

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gengrapheme REPO")
		os.Exit(2)
	}
	repo := os.Args[1]
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/rivo/uniseg").Output()
	check(err)
	dir := strings.TrimSpace(string(out))
	_ = uniseg.GraphemeClusterCount // pins the module in go.mod

	// the table
	var recs []byte
	n, hangul := 0, 0
	for _, e := range elements(parse(filepath.Join(dir, "graphemeproperties.go")), "graphemeCodePoints") {
		lit := e.(*ast.CompositeLit)
		lo, hi := intLit(lit.Elts[0]), intLit(lit.Elts[1])
		name := lit.Elts[2].(*ast.Ident).Name
		code, ok := codes[name]
		if !ok {
			fail("unknown property %s", name)
		}
		if name == "prLV" || name == "prLVT" {
			for r := lo; r <= hi; r++ {
				lv := r >= sBase && r < sBase+sCount && (r-sBase)%tCount == 0
				lvt := r >= sBase && r < sBase+sCount && !lv
				if name == "prLV" && !lv || name == "prLVT" && !lvt {
					fail("U+%04X is %s, not as std/grapheme derives it", r, name)
				}
				hangul++
			}
			continue
		}
		recs = append(recs, byte(lo), byte(lo>>8), byte(lo>>16), byte(hi), byte(hi>>8), byte(hi>>16), byte(code))
		n++
	}
	if hangul != sCount {
		fail("%d Hangul syllables in the table, want %d", hangul, sCount)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Unicode 15.0.0, from github.com/rivo/uniseg v0.4.7's graphemeCodePoints (scripts/gengrapheme): %d ranges, Hangul syllables by arithmetic.\n", n)
	b.WriteString("const UNICODE_VERSION: Str = \"15.0.0\"\n\n")
	b.WriteString("/// The Grapheme_Cluster_Break and Extended_Pictographic ranges, ascending, 7\n")
	b.WriteString("/// bytes each: the first and last rune (3 bytes, little endian) and the\n")
	b.WriteString("/// property (a GB_ constant). A rune in none is GB_ANY.\n")
	b.WriteString("const PROPS: Bytes = b\"")
	for _, c := range recs {
		fmt.Fprintf(&b, "\\x%02x", c)
	}
	b.WriteString("\"\n")
	// the Emoji_Presentation runes (cluster_width's 2 for an emoji)
	var ep []byte
	for _, e := range elements(parse(filepath.Join(dir, "emojipresentation.go")), "emojiPresentation") {
		lit := e.(*ast.CompositeLit)
		if name := lit.Elts[2].(*ast.Ident).Name; name != "prEmojiPresentation" {
			fail("emojiPresentation: unknown property %s", name)
		}
		lo, hi := intLit(lit.Elts[0]), intLit(lit.Elts[1])
		ep = append(ep, byte(lo), byte(lo>>8), byte(lo>>16), byte(hi), byte(hi>>8), byte(hi>>16))
	}
	fmt.Fprintf(&b, "\n/// The Emoji_Presentation runes (uniseg's emojiPresentation), %d ascending\n", len(ep)/6)
	b.WriteString("/// ranges of 6 bytes: the first and last rune, 3 bytes each, little endian.\n")
	b.WriteString("const EMOJI_PRES: Bytes = b\"")
	for _, c := range ep {
		fmt.Fprintf(&b, "\\x%02x", c)
	}
	b.WriteString("\"\n")
	replace(filepath.Join(repo, "std", "grapheme.xo"), b.String())

	// the test cases
	var t strings.Builder
	t.WriteString("// From github.com/rivo/uniseg v0.4.7's grapheme_test.go (testCases) and\n")
	t.WriteString("// graphemebreak_test.go (Unicode 15.0.0's GraphemeBreakTest.txt), by\n")
	t.WriteString("// scripts/gengrapheme: each case is its clusters in order.\n")
	t.WriteString("fn break_cases() -> List[List[Str]] {\n  [\n")
	count := 0
	for _, f := range [][2]string{{"grapheme_test.go", "testCases"}, {"graphemebreak_test.go", "graphemeBreakTestCases"}} {
		for _, e := range elements(parse(filepath.Join(dir, f[0])), f[1]) {
			var orig string
			var want [][]int
			for _, kv := range e.(*ast.CompositeLit).Elts {
				kv := kv.(*ast.KeyValueExpr)
				switch kv.Key.(*ast.Ident).Name {
				case "original":
					s, err := strconv.Unquote(kv.Value.(*ast.BasicLit).Value)
					check(err)
					orig = s
				case "expected":
					for _, c := range kv.Value.(*ast.CompositeLit).Elts {
						var rs []int
						for _, r := range c.(*ast.CompositeLit).Elts {
							rs = append(rs, intLit(r))
						}
						want = append(want, rs)
					}
				}
			}
			var joined strings.Builder
			parts := make([]string, len(want))
			for i, rs := range want {
				var p strings.Builder
				for _, r := range rs {
					fmt.Fprintf(&p, "\\u{%X}", r)
					joined.WriteRune(rune(r))
				}
				parts[i] = "\"" + p.String() + "\""
			}
			if joined.String() != orig {
				fail("%s case %q: clusters do not join to the original", f[0], orig)
			}
			fmt.Fprintf(&t, "    [%s],\n", strings.Join(parts, ", "))
			count++
		}
	}
	t.WriteString("  ]\n}\n\n")
	// the width cases (uniseg's StringWidth, EastAsianAmbiguousWidth 1)
	t.WriteString("// From uniseg v0.4.7's width_test.go (widthTestCases): a string and its\n")
	t.WriteString("// StringWidth.\n")
	t.WriteString("fn width_cases() -> List[(Str, Int)] {\n  [\n")
	wcount := 0
	for _, e := range elements(parse(filepath.Join(dir, "width_test.go")), "widthTestCases") {
		lit := e.(*ast.CompositeLit)
		s, err := strconv.Unquote(lit.Elts[0].(*ast.BasicLit).Value)
		check(err)
		var p strings.Builder
		for _, r := range s {
			fmt.Fprintf(&p, "\\u{%X}", r)
		}
		fmt.Fprintf(&t, "    (\"%s\", %d),\n", p.String(), intLit(lit.Elts[1]))
		wcount++
	}
	t.WriteString("  ]\n}\n")
	replace(filepath.Join(repo, "std", "grapheme_test.xo"), t.String())
	fmt.Printf("gengrapheme: %d ranges (%d bytes), %d Hangul syllables derived, %d break cases, %d width cases\n", n, len(recs), hangul, count, wcount)
}

func parse(path string) *ast.File {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	check(err)
	return f
}

// elements returns the elements of the composite literal assigned to the
// package variable name.
func elements(f *ast.File, name string) []ast.Expr {
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range g.Specs {
			v, ok := s.(*ast.ValueSpec)
			if ok && len(v.Names) == 1 && v.Names[0].Name == name {
				return v.Values[0].(*ast.CompositeLit).Elts
			}
		}
	}
	fail("no variable %s", name)
	return nil
}

func intLit(e ast.Expr) int {
	n, err := strconv.ParseInt(e.(*ast.BasicLit).Value, 0, 64)
	check(err)
	return int(n)
}

// replace puts body between the file's "// BEGIN GENERATED" and
// "// END GENERATED" lines.
func replace(path, body string) {
	data, err := os.ReadFile(path)
	check(err)
	s := string(data)
	const begin, end = "// BEGIN GENERATED\n", "// END GENERATED\n"
	i, j := strings.Index(s, begin), strings.Index(s, end)
	if i < 0 || j < i || strings.Count(s, begin) != 1 {
		fail("%s: one BEGIN GENERATED before END GENERATED wanted", path)
	}
	check(os.WriteFile(path, []byte(s[:i+len(begin)]+body+s[j:]), 0o644))
}

func check(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "gengrapheme: "+format+"\n", a...)
	os.Exit(1)
}
