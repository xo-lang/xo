// vtgen writes the generated section of std/term/vt.xo (task #2335,
// decision 0828): the tables std/term/vt splits and measures grapheme
// clusters with, as charmbracelet/x/vt v0.1.0 does. vt does not use
// uniseg (which std/grapheme ports, Unicode 15.0.0): x/ansi's
// FirstGraphemeCluster splits with github.com/clipperhouse/uax29/v2 v2.7.0
// (Unicode 17.0.0, with GB9c's Indic conjuncts) and measures with
// github.com/clipperhouse/displaywidth v0.11.0, both MIT licensed and
// vendored here. Their tables are unexported tries, so vtgen copies each
// vendored trie.go into a scratch module with an exported lookup, asks it
// about every code point, and writes ascending ranges:
//
//   - VT_GB: the uax29 property bit set of each range (9 bytes a range: the
//     first and last rune and the bit set, 3 bytes each, little endian);
//     Hangul syllables are left out, std/term/vt derives LV and LVT by
//     arithmetic, and vtgen checks that the two agree.
//   - VT_WIDTH: the displaywidth property of each range that is not the
//     default (7 bytes: the first and last rune, 3 bytes each, then 1 for
//     zero width, 2 for wide, 3 for East Asian ambiguous).
//
// From bench/perf/termvt/govendor:
//
//	go run -mod=vendor ./vtgen ../../../../std/term/vt.xo
//
// replaces the text between "// BEGIN GENERATED vtgen" and "// END
// GENERATED vtgen"; -check compares instead and exits 1 on a difference.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	begin = "// BEGIN GENERATED vtgen\n"
	end   = "// END GENERATED vtgen\n"
	sBase = 0xAC00
	sLen  = 11172
	tLen  = 28
)

// The uax29 property bits (graphemes/trie.go), in the order std/term/vt
// names them.
var gbBits = []string{"CR", "Control", "Extend", "ExtendedPictographic", "InCBConsonant",
	"InCBExtend", "InCBLinker", "L", "LF", "LV", "LVT", "Prepend", "RegionalIndicator",
	"SpacingMark", "T", "V", "ZWJ"}

const dump = `package main

import (
	"fmt"
	"unicode/utf8"

	g "vtgentmp/g"
	w "vtgentmp/w"
)

func main() {
	var buf [4]byte
	for r := rune(0); r <= 0x10FFFF; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		n := utf8.EncodeRune(buf[:], r)
		gv, gn := g.Lookup(buf[:n])
		wv, wn := w.Lookup(buf[:n])
		if gn != n || wn != n {
			panic(fmt.Sprintf("U+%04X: lookup read %d and %d of %d bytes", r, gn, wn, n))
		}
		fmt.Println(r, gv, wv)
	}
}
`

func vendored(rel string) string {
	return filepath.Join("vendor", "github.com", "clipperhouse", rel)
}

// lookups returns, for every code point but surrogates, uax29's property
// bits and displaywidth's property.
func lookups() (gb, wd map[int]int) {
	tmp, err := os.MkdirTemp("", "vtgen-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			panic(err)
		}
	}
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
	write(filepath.Join(tmp, "go.mod"), "module vtgentmp\n\ngo 1.22\n")
	write(filepath.Join(tmp, "g", "trie.go"), read(vendored("uax29/v2/graphemes/trie.go")))
	write(filepath.Join(tmp, "g", "export.go"), "package graphemes\n\nfunc Lookup(s []byte) (uint32, int) { v, n := lookup(s); return uint32(v), n }\n")
	write(filepath.Join(tmp, "w", "trie.go"), read(vendored("displaywidth/trie.go")))
	write(filepath.Join(tmp, "w", "export.go"), "package displaywidth\n\nfunc Lookup(s []byte) (uint8, int) { return lookup(s) }\n")
	write(filepath.Join(tmp, "main.go"), dump)
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	gb, wd = map[int]int{}, map[int]int{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		r, _ := strconv.Atoi(f[0])
		g, _ := strconv.Atoi(f[1])
		w, _ := strconv.Atoi(f[2])
		gb[r], wd[r] = g, w
	}
	return gb, wd
}

type span struct{ lo, hi, v int }

// ranges merges runs of equal non-zero values, skipping surrogates and the
// runes skip reports.
func ranges(m map[int]int, skip func(int) bool) []span {
	var out []span
	for r := 0; r <= 0x10FFFF; r++ {
		v, ok := m[r]
		if !ok || v == 0 || skip(r) {
			continue
		}
		if l := len(out); l > 0 && out[l-1].hi == r-1 && out[l-1].v == v {
			out[l-1].hi = r
			continue
		}
		out = append(out, span{r, r, v})
	}
	return out
}

func lit(spans []span, vbytes int) string {
	var b strings.Builder
	b.WriteString(`b"`)
	put := func(x, n int) {
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, `\x%02x`, (x>>(8*i))&0xff)
		}
	}
	for _, s := range spans {
		put(s.lo, 3)
		put(s.hi, 3)
		put(s.v, vbytes)
	}
	b.WriteString(`"`)
	return b.String()
}

func main() {
	check := flag.Bool("check", false, "compare with the file instead of writing it; exit 1 on a difference")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: vtgen [-check] PATH/std/term/vt.xo")
		os.Exit(2)
	}
	gb, wd := lookups()
	if len(gb) != 0x110000-0x800 {
		panic(fmt.Sprintf("%d code points read", len(gb)))
	}
	bit := func(name string) int {
		for i, n := range gbBits {
			if n == name {
				return 1 << i
			}
		}
		panic(name)
	}
	// std/term/vt derives Hangul syllables: LV where (r - S) % 28 == 0.
	for r := sBase; r < sBase+sLen; r++ {
		want := bit("LVT")
		if (r-sBase)%tLen == 0 {
			want = bit("LV")
		}
		if gb[r] != want {
			panic(fmt.Sprintf("U+%04X: uax29 has %#x, the arithmetic %#x", r, gb[r], want))
		}
	}
	hangul := func(r int) bool { return r >= sBase && r < sBase+sLen }
	g := ranges(gb, hangul)
	w := ranges(wd, func(int) bool { return false })
	var sec strings.Builder
	sec.WriteString(begin)
	fmt.Fprintf(&sec, "// From github.com/clipperhouse/uax29/v2 v2.7.0 (Unicode 17.0.0) and\n")
	fmt.Fprintf(&sec, "// github.com/clipperhouse/displaywidth v0.11.0, MIT licensed, by\n")
	fmt.Fprintf(&sec, "// bench/perf/termvt/govendor/vtgen: %d and %d ranges.\n\n", len(g), len(w))
	fmt.Fprintf(&sec, "/// uax29's grapheme properties, ascending ranges of 9 bytes: the first\n")
	fmt.Fprintf(&sec, "/// and last rune and the VT_GB_ bit set, 3 bytes each, little endian.\n")
	fmt.Fprintf(&sec, "/// A rune in none has no property; Hangul syllables are by arithmetic.\n")
	fmt.Fprintf(&sec, "const VT_GB: Bytes = %s\n\n", lit(g, 3))
	fmt.Fprintf(&sec, "/// displaywidth's properties, ascending ranges of 7 bytes: the first and\n")
	fmt.Fprintf(&sec, "/// last rune, 3 bytes each, little endian, then 1 (zero width), 2 (wide)\n")
	fmt.Fprintf(&sec, "/// or 3 (East Asian ambiguous). A rune in none is 1 column.\n")
	fmt.Fprintf(&sec, "const VT_WIDTH: Bytes = %s\n", lit(w, 1))
	sec.WriteString(end)

	path := flag.Arg(0)
	old, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	s := string(old)
	i, j := strings.Index(s, begin), strings.Index(s, end)
	if i < 0 || j < i {
		panic(path + ": no generated section")
	}
	next := s[:i] + sec.String() + s[j+len(end):]
	if *check {
		if next != s {
			fmt.Printf("%s: the vtgen section differs from what uax29 v2.7.0 and displaywidth v0.11.0 give\n", path)
			os.Exit(1)
		}
		return
	}
	if err := os.WriteFile(path, []byte(next), 0o644); err != nil {
		panic(err)
	}
}
