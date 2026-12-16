// std/term/vt against the library it ports (decision 0827, task #2334):
// seeded random byte streams, each written in chunks split at random bytes
// so escape sequences and UTF-8 straddle writes, go to
// charmbracelet/x/vt v0.1.0 (bench/perf/termvt/govendor/vtdump, its own
// vendored module) and to std/term/vt (testdata/vtdiff), and every case's
// cursor, alt screen, text, render, scrollback lines and cells (content,
// width, link URL and params) must be the same, except where a known
// deviation (vtDiffKnown) explains the difference. The streams cover cursor
// moves, erases, inserts and deletes, scroll regions (DECSTBM, DECSLRM),
// saves and restores, origin, autowrap, insert and newline modes, alternate
// screens, tab stops, SGR, OSC 8 links, titles, charsets, DCS/APC/PM
// strings, 8-bit CSI, invalid UTF-8, wide characters, combining marks, ZWJ
// and flag sequences, and resizes (the review of task #2332 found three
// kinds of difference with it).
//
// Outside -short. XO_VTDIFF_SEED and XO_VTDIFF_N pick other streams (seed
// 1 and 1500 by default), XO_VTDIFF_BACKENDS the backends (arm64 by
// default; llvm too with "arm64 llvm"), and XO_VTDIFF_CASES=FILE keeps the
// cases (one a line, vtdump's input) to replay a failure by hand.
package stdtest

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// vtCase is one stream: the screen size, then writes and resizes in order.
type vtCase struct {
	rows, cols int
	steps      []vtStep
}

// vtStep is a write (data) or, when data is nil, a resize to rows by cols.
type vtStep struct {
	data       []byte
	rows, cols int
}

func (c vtCase) line() string {
	f := []string{strconv.Itoa(c.rows), strconv.Itoa(c.cols)}
	for _, s := range c.steps {
		if s.data == nil {
			f = append(f, fmt.Sprintf("R:%d:%d", s.rows, s.cols))
		} else {
			f = append(f, hex.EncodeToString(s.data))
		}
	}
	return strings.Join(f, " ")
}

// input is every byte the case writes, in order.
func (c vtCase) input() []byte {
	var b []byte
	for _, s := range c.steps {
		b = append(b, s.data...)
	}
	return b
}

// vtDiffKnown are the differences the test accepts: a differing case passes
// when one of these matches it. A temporary entry names the task that
// removes it, and the test fails once it matches no differing case (the
// fix landed: delete the entry).
var vtDiffKnown = []struct {
	name, why string
	temp      bool
	match     func(c vtCase) bool
}{
	{
		name: "utf8-st",
		why:  "decision 0828: in an OSC or DCS string a 0x9c byte that continues a UTF-8 sequence is text, not ST (xterm's rule; vt v0.1.0 ends the string)",
		match: func(c vtCase) bool {
			return vtStringHas9C(c.input())
		},
	},
}

// vtStringHas9C reports a 0x9c byte inside an OSC, DCS, APC or PM string
// (after ESC ] P _ ^ and before BEL or ESC \).
func vtStringHas9C(b []byte) bool {
	in := false
	for i := 0; i < len(b); i++ {
		switch {
		case !in && b[i] == 0x1b && i+1 < len(b) && strings.IndexByte("]P_^", b[i+1]) >= 0:
			in = true
			i++
		case in && (b[i] == 0x07 || b[i] == 0x1b):
			in = false
		case in && b[i] == 0x9c:
			return true
		}
	}
	return false
}

// vtWidthRanges are the 71 ranges of code points that vt's displaywidth
// measures differently from uniseg, which std/grapheme ports (task #2335;
// std/term/vt measures as vt does).
var vtWidthRanges = [][2]rune{
	{0x0600, 0x0605}, {0x06DD, 0x06DD}, {0x070F, 0x070F}, {0x0890, 0x0891},
	{0x08E2, 0x08E2}, {0x09BE, 0x09BE}, {0x09D7, 0x09D7}, {0x0B3E, 0x0B3E},
	{0x0B57, 0x0B57}, {0x0BBE, 0x0BBE}, {0x0BD7, 0x0BD7}, {0x0CC2, 0x0CC2},
	{0x0CD5, 0x0CD6}, {0x0D3E, 0x0D3E}, {0x0D57, 0x0D57}, {0x0DCF, 0x0DCF},
	{0x0DDF, 0x0DDF}, {0x1B35, 0x1B35}, {0x2065, 0x2065}, {0x2630, 0x2637},
	{0x268A, 0x268F}, {0x2E3A, 0x2E3A}, {0x2E3B, 0x2E3B}, {0x2FFC, 0x2FFF},
	{0x302E, 0x302F}, {0x3030, 0x3030}, {0x303D, 0x303D}, {0x31E4, 0x31E5},
	{0x31EF, 0x31EF}, {0x3297, 0x3297}, {0x3299, 0x3299}, {0x4DC0, 0x4DFF},
	{0xFF9E, 0xFF9F}, {0xFFF0, 0xFFF8}, {0xFFFE, 0xFFFF}, {0x110BD, 0x110BD},
	{0x110CD, 0x110CD}, {0x1133E, 0x1133E}, {0x11357, 0x11357},
	{0x114B0, 0x114B0}, {0x114BD, 0x114BD}, {0x115AF, 0x115AF},
	{0x11930, 0x11930}, {0x16FF2, 0x16FF6}, {0x187F8, 0x187FF},
	{0x18CFF, 0x18CFF}, {0x18D09, 0x18D1E}, {0x18D80, 0x18DF2},
	{0x1D165, 0x1D165}, {0x1D16E, 0x1D172}, {0x1D300, 0x1D356},
	{0x1D360, 0x1D376}, {0x1F202, 0x1F202}, {0x1F237, 0x1F237},
	{0x1F260, 0x1F265}, {0x1F3FB, 0x1F3FF}, {0x1F6D8, 0x1F6D8},
	{0x1FA89, 0x1FA8A}, {0x1FA8E, 0x1FA8F}, {0x1FABE, 0x1FABE},
	{0x1FAC6, 0x1FAC6}, {0x1FAC8, 0x1FAC8}, {0x1FACD, 0x1FACD},
	{0x1FADC, 0x1FADC}, {0x1FADF, 0x1FADF}, {0x1FAE9, 0x1FAEA},
	{0x1FAEF, 0x1FAEF}, {0xE0000, 0xE0000}, {0xE0002, 0xE001F},
	{0xE0080, 0xE00FF}, {0xE01F0, 0xE0FFF},
}

var (
	vtWords = []string{"a", "hello", "xxxxxxx", "abc def", "0123456789"}
	vtWide  = []string{"世", "界", "😀", "한", "ｱ"}
	vtComb  = []string{"é", "ạ̈", "́", "👍🏽", "🇺🇸", "👨‍👩‍👧"}
)

// vtToken is one piece of a stream: text, a control, or a sequence.
func vtToken(r *rand.Rand, rows, cols int) string {
	n := func(lo, hi int) string { return strconv.Itoa(lo + r.Intn(hi-lo+1)) }
	pick := func(s ...string) string { return s[r.Intn(len(s))] }
	const esc, csi, osc = "\x1b", "\x1b[", "\x1b]"
	switch k := r.Intn(43); {
	case k < 6:
		return pick(vtWords...)
	case k < 9:
		return strings.Repeat(pick(vtWide...), 1+r.Intn(3))
	case k < 11:
		return pick(vtComb...)
	case k == 11:
		return pick("\r", "\n", "\r\n", "\b", "\t", "\x0b", "\x0c", "\x07")
	case k == 12:
		return csi + n(0, rows+2) + ";" + n(0, cols+2) + "H"
	case k == 13:
		return csi + n(0, 5) + pick("A", "B", "C", "D", "E", "F", "G", "d", "`", "a")
	case k == 14:
		return csi + pick("", "0", "1", "2", "3") + "J"
	case k == 15:
		return csi + pick("", "0", "1", "2") + "K"
	case k == 16:
		return csi + n(0, 4) + pick("L", "M", "P", "X", "@", "b")
	case k == 17:
		return csi + n(0, 3) + pick("S", "T")
	case k == 18:
		return csi + n(0, rows) + ";" + n(0, rows+1) + "r"
	case k == 19:
		return esc + pick("7", "8", "D", "M", "E", "H")
	case k == 20:
		return csi + pick("s", "u")
	case k == 21:
		return csi + "?" + pick("7", "6", "1049", "47", "1047", "25", "69") + pick("h", "l")
	case k == 22:
		return csi + pick("4h", "4l", "20h", "20l")
	case k == 23:
		return csi + n(2, 12) + ";" + n(2, 12) + "s"
	case k == 24:
		return csi + pick("0", "1", "3", "4", "4:3", "5", "7", "8", "9", "21", "22", "24", "27",
			"38;5;"+n(0, 255), "48;2;"+n(0, 255)+";9;200", "31", "42", "93", "104", "58;5;9", "39;49", "") + "m"
	case k == 25:
		if r.Intn(2) == 0 {
			return osc + "8;id=" + n(0, 12) + ";http://x/" + n(0, 12) + "\x07"
		}
		return osc + "8;;" + esc + "\\"
	case k == 26:
		return esc + pick("(0", "(B", ")0", "(A") + pick("lqk", "x", "") + pick("\x0e", "\x0f", "")
	case k == 27:
		return csi + n(0, 3) + "g"
	case k == 28:
		return csi + n(0, 3) + pick("I", "Z")
	case k == 29:
		return esc + "#8"
	case k == 30:
		if r.Intn(10) == 0 {
			return esc + "c"
		}
		return csi + "!p"
	case k == 31:
		return csi + "?" + n(0, 3) + "J"
	case k == 32:
		return osc + "0;title " + n(0, 12) + "\x07"
	case k == 33:
		return esc + pick("P1$q m"+esc+"\\", "_apc"+esc+"\\", "^pm"+esc+"\\")
	case k == 34:
		return "\x9b" + n(1, 3) + "C" // an 8-bit CSI byte, not UTF-8
	case k == 35:
		return "\xc3" // a lone UTF-8 lead byte
	case k == 36:
		return csi + n(0, 3) + ";" + n(0, 3) + "f"
	case k == 37:
		var p []string
		for i := 1; i <= 33; i++ {
			p = append(p, strconv.Itoa(i))
		}
		return csi + strings.Join(p, ";") + "m"
	case k == 38:
		return esc + pick("=", ">")
	case k == 40 || k == 41:
		// code points whose width vt and uniseg disagree on, alone and
		// after a letter (task #2335)
		g := vtWidthRanges[r.Intn(len(vtWidthRanges))]
		cp := g[0] + rune(r.Intn(int(g[1]-g[0])+1))
		return pick("", "a", "\u0915\u094d") + string(cp) + pick("", "x", "\u0937")
	case k == 39:
		// a title whose UTF-8 holds 0x9c (한 is ED 95 9C): decision 0828.
		// Rare, since vtDiffKnown's utf8-st excuses the whole case.
		if r.Intn(8) == 0 {
			return osc + "2;" + pick("한", "a한b") + pick("\x07", esc+"\\")
		}
		return osc + "2;" + pick("ab", "é") + "\x07"
	default:
		return strings.Repeat("\n", 1+r.Intn(rows+2))
	}
}

// vtChunks splits b at random bytes into writes of 1 to 40 bytes.
func vtChunks(r *rand.Rand, b []byte) []vtStep {
	var out []vtStep
	for i := 0; i < len(b); {
		j := min(len(b), i+1+r.Intn(40))
		out = append(out, vtStep{data: b[i:j]})
		i = j
	}
	return out
}

// vtHandCases are the edges the random streams reach rarely: a wide
// character at the last column and at the phantom column, autowrap off,
// region scrolls, origin mode, sequences and UTF-8 split across writes,
// ICH/DCH/ECH/EL over a wide character, tab stops, the alternate screen,
// links over wide characters, and resizes with scrollback.
var vtHandCases = []struct {
	rows, cols int
	writes     []string
}{
	{3, 5, []string{"abcd世", "x"}},
	{3, 5, []string{"abcde世"}},
	{3, 5, []string{"\x1b[?7labcdefgh"}},
	{6, 8, []string{"\x1b[2;4r\x1b[4;1Ha\nb\nc\nd\ne"}},
	{6, 8, []string{"1\n2\n3\n4\n5\n6\n7\n8\n9"}},
	{5, 8, []string{"\x1b[3;3H\x1b7\x1b[H\x1b8x"}},
	{5, 8, []string{"\x1b[2;4r\x1b[?6h\x1b[Ho\x1b[9;9Hz"}},
	{3, 6, []string{"́a", "世́"}},
	{3, 8, []string{"ab\x1b", "[2", ";3H", "z"}},
	{3, 8, []string{"\xe4\xb8", "\x96"}},
	{4, 6, []string{"1\n2\n3\n4\n5\n6", "R:2:6", "R:5:4"}},
	{2, 6, []string{"a世b\x1b[1;2H\x1b[@"}},
	{2, 6, []string{"a世b\x1b[1;3H\x1b[P"}},
	{2, 6, []string{"a世b\x1b[1;3H\x1b[X"}},
	{2, 6, []string{"a世b\x1b[1;3H\x1b[1K"}},
	{2, 20, []string{"\x1b[3g\x1b[1;5H\x1bH\x1b[1;1H\tx\x1b[2Zy"}},
	{3, 6, []string{"main\x1b[?1049halt\x1b[?1049l!"}},
	{2, 8, []string{"\x1b]8;;http://a\x07世x\x1b]8;;\x07y"}},
}

// vtCases are the hand cases, then n streams from seed.
func vtCases(seed int64, n int) []vtCase {
	r := rand.New(rand.NewSource(seed))
	var out []vtCase
	for _, h := range vtHandCases {
		c := vtCase{rows: h.rows, cols: h.cols}
		for _, w := range h.writes {
			if strings.HasPrefix(w, "R:") {
				p := strings.Split(w, ":")
				rr, _ := strconv.Atoi(p[1])
				cc, _ := strconv.Atoi(p[2])
				c.steps = append(c.steps, vtStep{rows: rr, cols: cc})
				continue
			}
			c.steps = append(c.steps, vtStep{data: []byte(w)})
		}
		out = append(out, c)
	}
	for range n {
		c := vtCase{rows: 2 + r.Intn(7), cols: 3 + r.Intn(14)}
		var s strings.Builder
		for range 1 + r.Intn(30) {
			s.WriteString(vtToken(r, c.rows, c.cols))
			if r.Intn(20) == 0 {
				c.steps = append(c.steps, vtChunks(r, []byte(s.String()))...)
				s.Reset()
				c.steps = append(c.steps, vtStep{rows: 1 + r.Intn(9), cols: 2 + r.Intn(17)})
			}
		}
		c.steps = append(c.steps, vtChunks(r, []byte(s.String()))...)
		out = append(out, c)
	}
	return out
}

// vtOutputs splits a dumper's output into its cases' lines.
func vtOutputs(out string) map[int][]string {
	m := map[int][]string{}
	cur := -1
	for _, l := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(l, "case "); ok {
			cur, _ = strconv.Atoi(rest)
			m[cur] = nil
			continue
		}
		if cur >= 0 && l != "" {
			m[cur] = append(m[cur], l)
		}
	}
	return m
}

func vtEnvInt(name string, def int64) int64 {
	if v := os.Getenv(name); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return n
		}
	}
	return def
}

func TestTermVtDifferential(t *testing.T) {
	if testing.Short() {
		t.Skip("builds vt's Go oracle and an Xo program, then compares 1500 streams")
	}
	seed := vtEnvInt("XO_VTDIFF_SEED", 1)
	n := int(vtEnvInt("XO_VTDIFF_N", 1500))
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-vtdiff-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cases := vtCases(seed, n)
	var lines []string
	for _, c := range cases {
		lines = append(lines, c.line())
	}
	file := filepath.Join(work, "cases.txt")
	if err := os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if keep := os.Getenv("XO_VTDIFF_CASES"); keep != "" {
		if err := os.WriteFile(keep, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gobin := filepath.Join(work, "vtdump")
	build := exec.Command("go", "build", "-mod=vendor", "-o", gobin, "./vtdump")
	build.Dir = filepath.Join(root, "bench", "perf", "termvt", "govendor")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building vt's oracle: %v\n%s", err, out)
	}
	goOut, err := exec.Command(gobin, file).Output()
	if err != nil {
		t.Fatalf("vt's oracle: %v", err)
	}
	want := vtOutputs(string(goOut))
	backends := strings.Fields(os.Getenv("XO_VTDIFF_BACKENDS"))
	if len(backends) == 0 {
		backends = []string{"arm64"}
	}
	for _, be := range backends {
		t.Run(be, func(t *testing.T) {
			bin := filepath.Join(work, "vtdiff-"+be)
			b := testtmp.Guard(exec.Command(xo, "build", "--backend="+be, "-o", bin, filepath.Join(root, "internal", "stdtest", "testdata", "vtdiff")))
			if out, err := b.CombinedOutput(); err != nil {
				t.Fatalf("xo build: %v\n%s", err, out)
			}
			out, err := testtmp.Guard(exec.Command(bin, file)).Output()
			if err != nil {
				t.Fatalf("std/term/vt faulted (it must not, on any stream: decision 0828): %v", err)
			}
			vtCompare(t, cases, want, vtOutputs(string(out)), seed)
		})
	}
}

// vtCompare checks every case and the known deviations' use.
func vtCompare(t *testing.T, cases []vtCase, want, got map[int][]string, seed int64) {
	used := make([]int, len(vtDiffKnown))
	panics, bad := 0, 0
	for i, c := range cases {
		w, g := want[i], got[i]
		if len(g) == 0 {
			t.Errorf("case %d: no output from std/term/vt", i)
			continue
		}
		if len(w) == 1 && w[0] == "panic" {
			// vt panics, std/term/vt returns a screen (decision 0828)
			panics++
			continue
		}
		first := vtFirstDiff(w, g)
		if first < 0 {
			continue
		}
		known := false
		for k, d := range vtDiffKnown {
			if d.match(c) {
				used[k]++
				known = true
				break
			}
		}
		if known {
			continue
		}
		bad++
		if bad <= 10 {
			wl, gl := "", ""
			if first < len(w) {
				wl = w[first]
			}
			if first < len(g) {
				gl = g[first]
			}
			t.Errorf("case %d (seed %d; %dx%d): std/term/vt differs from vt v0.1.0\n  input %q\n  vt:  %s\n  xo:  %s", i, seed, c.rows, c.cols, c.input(), vtShow(wl), vtShow(gl))
		}
	}
	if bad > 10 {
		t.Errorf("%d more cases differ", bad-10)
	}
	for k, d := range vtDiffKnown {
		t.Logf("known deviation %s: %d cases", d.name, used[k])
		if d.temp && used[k] == 0 && !t.Failed() {
			t.Errorf("known deviation %s matched no differing case: its fix landed, delete its vtDiffKnown entry (%s)", d.name, d.why)
		}
	}
	t.Logf("%d cases, %d where vt panics", len(cases), panics)
}

func vtFirstDiff(a, b []string) int {
	for i := 0; i < max(len(a), len(b)); i++ {
		if i >= len(a) || i >= len(b) || a[i] != b[i] {
			return i
		}
	}
	return -1
}

// vtShow decodes a dump line's hex fields.
func vtShow(l string) string {
	f := strings.Split(l, " ")
	dec := func(s string) string {
		b, err := hex.DecodeString(s)
		if err != nil {
			return s
		}
		return strconv.Quote(string(b))
	}
	switch {
	case len(f) == 2 && (f[0] == "text" || f[0] == "render"):
		return f[0] + " " + dec(f[1])
	case len(f) == 4 && f[0] == "sbline":
		return "scrollback " + f[1] + " " + dec(f[2]) + " " + dec(f[3])
	case len(f) == 7 && f[0] == "cell":
		return fmt.Sprintf("cell row %s col %s %s width %s link %s %s", f[1], f[2], dec(f[3]), f[4], dec(f[5]), dec(f[6]))
	}
	return l
}

// TestTermVtCaptureOracle: each capture's oracle under
// std/term/testdata/term_vt is what bench/perf/termvt/govendor/vtref makes
// of it with vt v0.1.0 (task #2334: the files came from Crosswalk without
// their generator), so a capture or oracle edited alone fails here.
func TestTermVtCaptureOracle(t *testing.T) {
	if testing.Short() {
		t.Skip("runs vt v0.1.0 over the six captures")
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "-mod=vendor", "./vtref", "-check", filepath.Join(root, "std", "term", "testdata", "term_vt"))
	cmd.Dir = filepath.Join(root, "bench", "perf", "termvt", "govendor")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vtref -check: %v\n%s(regenerate with: cd bench/perf/termvt/govendor && go run -mod=vendor ./vtref ../../../../std/term/testdata/term_vt)", err, out)
	}
}
