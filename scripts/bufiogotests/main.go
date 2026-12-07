// Command bufiogotests writes the corpus that runs Go's bufio reader tests
// through std/bufio (task #1647 part 2): each case's data, buffer size and
// reads, and Go's answers through internal/goref/bufio (kind ops). The
// corpus is internal/stdtest/testdata/corpus/bufiogotests, which
// TestStdCorpora runs on every backend.
//
//	go run ./scripts/bufiogotests          # print the corpus
//	go run ./scripts/bufiogotests -write   # write it
//
// std/bufio is Go's bufio.Reader only (read_line, read_until, read_exact,
// peek, read); Go's Reader, Writer and Scanner tests are read here:
//
//	TestReadLine         testInput and testInputrn, read a line at a time
//	                     with a 16 and a 4096 byte buffer
//	TestReaderSimple     "hello world"
//	TestReadEmptyBuffer  an empty stream: no line
//	TestLinesAfterRead   "foo" read whole, then a line: none
//	TestReadAfterLines   a first line, then the rest, with the test's own
//	                     buffer size
//	TestReader           the test's 31 texts (each a run over a rune
//	                     prefixed by newlines, the last all of them) at Go's
//	                     buffer sizes 0, 16, 23 and 1024, read one byte at a
//	                     time and a line at a time
//
// The answer vocabulary is internal/goref/bufio's: "d" and the hex of the
// bytes, "n" at the end, "eeof" for a short read_exact, "efull" for a peek
// past the buffer.
//
// Skipped, with reasons (the generated header repeats them):
//
//	the Writer, ReadWriter, ReadRune and Unread* tests  std/bufio has no
//	                     writer, rune or unread API
//	the Scanner tests not in SCAN below (ScanLongLines' 512 generated
//	                     lines, the split-error, reader-failure and
//	                     loop-forever tests)  their subject is Go's Scanner
//	                     error plumbing or line generation; SCAN covers
//	                     ScanByte, ScanRune, ScanWords, the line endings,
//	                     BlankLines, EmptyTokens, WithNoEmptyTokens and
//	                     ScanLineTooLong
//	TestBufferFull       its subject is ReadSlice's ErrBufferFull and the
//	                     partial line; std's read_until gathers across
//	                     chunks instead (a documented difference)
//	TestPeek, TestPeekThenUnreadRune  std's peek fills past the buffer
//	                     rather than returning ErrBufferFull
//	TestReadZero, TestReaderReset, TestNegativeRead, TestBadReader,
//	TestLargeReader, TestHugeBuffer, TestPartialReadEOF, TestErrAtEOF,
//	TestNoUnreadByteAfter*, TestNoUnreadRuneAfter*, TestReadWriteRune,
//	TestWrite*, TestNewWriterSizeIdempotent, TestNewReaderSizeIdempotent,
//	TestReadStringAllocs  a Go Reader's error timing, unread state, writer
//	                     or allocation count, not an Xo reader's answers
//	TestReaderWriteTo, TestReaderClearError, TestReaderSize  no WriteTo,
//	                     ClearError or Size in std/bufio
//	examples and benchmarks
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// kase is one corpus row.
type kase struct {
	cite  string
	data  []byte
	sizes []int
	ops   []string
	want  []string
}

func main() {
	write := false
	for _, a := range os.Args[1:] {
		if a == "-write" {
			write = true
		}
	}
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	testInput, testInputrn := goInputs(filepath.Join(runtime.GOROOT(), "src", "bufio", "bufio_test.go"))
	ks := cases(ref, testInput, testInputrn)
	sc := scanCases(ref)
	text := corpus(ks, sc)
	if write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "bufiogotests", "bufiogotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "bufiogotests: wrote %s (%d reader cases, %d scanner cases)\n", p, len(ks), len(sc))
		return
	}
	os.Stdout.WriteString(text)
}

// goInputs reads testInput and testInputrn from bufio_test.go: the two
// `var testInput = []byte("...")` declarations.
func goInputs(path string) (string, string) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	check(err)
	vals := map[string]string{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Values) != 1 {
				continue
			}
			call, ok := vs.Values[0].(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				continue
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			s, err := strconv.Unquote(lit.Value)
			check(err)
			for _, n := range vs.Names {
				vals[n.Name] = s
			}
		}
	}
	a, b := vals["testInput"], vals["testInputrn"]
	if a == "" || b == "" {
		check(fmt.Errorf("bufio_test.go: testInput or testInputrn not found"))
	}
	return a, b
}

// cases builds every row.
func cases(ref, testInput, testInputrn string) []kase {
	var ks []kase
	add := func(cite string, data []byte, sizes []int, ops []string) {
		in := fmt.Sprintf("%d:%s:%s", sizes[0], strings.Join(ops, ","), data)
		ans := ask(ref, "ops", []byte(in))
		ks = append(ks, kase{cite: cite, data: data, sizes: sizes, ops: ops, want: strings.Split(ans, ";")})
	}
	lines := func(data string) []string {
		n := strings.Count(data, "\n") + 1
		out := make([]string, n)
		for i := range out {
			out[i] = "L"
		}
		return out
	}
	reads := func(data string, m int) []string {
		n := (len(data)+m-1)/m + 2
		out := make([]string, n)
		for i := range out {
			out[i] = "R" + strconv.Itoa(m)
		}
		return out
	}
	for _, in := range []string{testInput, testInputrn} {
		add("TestReadLine", []byte(in), []int{16}, lines(in))
		add("TestReadLine", []byte(in), []int{4096}, lines(in))
	}
	add("TestReaderSimple", []byte("hello world"), []int{16}, lines("hello world"))
	add("TestReaderSimple", []byte("hello world"), []int{4096}, lines("hello world"))
	add("TestReadEmptyBuffer", nil, []int{16}, []string{"L"})
	add("TestLinesAfterRead", []byte("foo"), []int{16}, []string{"R4096", "L"})
	line1, rest := "this is line1", "this is line2\nthis is line 3\n"
	add("TestReadAfterLines", []byte(line1+"\n"+rest), []int{len(line1) + len(rest)/2}, []string{"L", "R4096"})
	// TestReader: texts[i] is the run of 'a'.. prefixed by the earlier
	// texts' newlines, texts[30] all of them (the test's own construction).
	var texts [31]string
	str, all := "", ""
	for i := 0; i < len(texts)-1; i++ {
		texts[i] = str + "\n"
		all += texts[i]
		str += string(rune(i%26 + 'a'))
	}
	texts[len(texts)-1] = all
	for _, text := range texts {
		for _, size := range []int{0, 16, 23, 1024} {
			// Go's NewReaderSize uses at least 16 bytes; the fake stream
			// hands out chunks of the same size
			chunk := size
			if chunk < 16 {
				chunk = 16
			}
			add("TestReader", []byte(text), []int{chunk}, reads(text, 1))
			add("TestReader", []byte(text), []int{chunk}, lines(text))
		}
	}
	return ks
}

// scanCase is one Scanner row: the splitter, the max token size (0 is
// Go's 64 KiB), the stream's bytes, and Go's answer ("ok " and the tokens
// hexed and joined by ";", "!" and the error, "&" and Text() of the last
// token).
type scanCase struct {
	cite, split string
	max         int
	data        []byte
	want        string
}

// scanCases builds Go's bufio Scanner tests' rows (scan_test.go; Go's
// bufio tests are Copyright 2013 The Go Authors, BSD-style license).
func scanCases(ref string) []scanCase {
	var out []scanCase
	add := func(cite, split string, max int, data []byte) {
		in := fmt.Sprintf("%d:%s:%s", max, split, data)
		// ask trims the "ok " of the answer; the scan answer keeps it
		ans := "ok " + ask(ref, "scan", []byte(in))
		// std's BufErr.TooLong is one error for Go's
		ans = strings.ReplaceAll(ans, "bufio.Scanner: token too long", "etoolong")
		out = append(out, scanCase{cite: cite, split: split, max: max, data: data, want: ans})
	}
	scanTests := []string{
		"",
		"a",
		"¼",
		"☹",
		"\x81",   // UTF-8 error
		"�", // correctly encoded RuneError
		"abcdefgh",
		"abc def\n\t\tgh    ",
		"abc¼☹\x81�日本語\x82abc",
	}
	for _, test := range scanTests {
		add("TestScanByte", "bytes", 0, []byte(test))
		add("TestScanRune", "runes", 0, []byte(test))
	}
	wordScanTests := []string{
		"",
		" ",
		"\n",
		"a",
		" a ",
		"abc def",
		" abc def ",
		" abc\tdef\nghi\rjkl\fmno\vpqr\u0085stu \n",
	}
	for _, test := range wordScanTests {
		add("TestScanWords", "words", 0, []byte(test))
	}
	// TestScanWordsExcessiveWhiteSpace: the spaces before the word must not
	// fill the buffer (the split advances past them)
	add("TestScanWordsExcessiveWhiteSpace", "words", 256, append(bytes.Repeat([]byte{' '}, 4*256), []byte("ipsum")...))
	for _, t := range []struct{ cite, text string }{
		{"TestScanLineNoNewline", "abcdefghijklmn\nopqrstuvwxyz"},
		{"TestScanLineReturnButNoNewline", "abcdefghijklmn\nopqrstuvwxyz\r"},
		{"TestScanLineEmptyFinalLine", "abcdefghijklmn\nopqrstuvwxyz\n\n"},
		{"TestScanLineEmptyFinalLineWithCR", "abcdefghijklmn\nopqrstuvwxyz\n\r"},
	} {
		add(t.cite, "lines", 0, []byte(t.text))
	}
	add("TestBlankLines", "lines", 0, bytes.Repeat([]byte{'\n'}, 1000))
	// TestEmptyTokens and TestWithNoEmptyTokens: scan_test.go's commaSplit,
	// x for the split without the final token and f with it
	add("TestEmptyTokens", "f2c", 0, []byte("1,2,3,"))
	add("TestWithNoEmptyTokens", "f2c", 0, []byte("1,2,3"))
	// TestScanLineTooLong: genLine's lines at Go's smallMaxTokenSize (256);
	// the test's 512 lines are cut after the 301st that errors
	var buf bytes.Buffer
	j := 0
	for lineNum := 0; lineNum < 301; lineNum++ {
		n := j
		if lineNum%5 == 0 {
			n--
		}
		for i := 0; i < n-1; i++ {
			c := byte('a') + byte(lineNum+i)
			if c == '\n' || c == '\r' {
				c = 'N'
			}
			buf.WriteByte(c)
		}
		buf.WriteByte('\n')
		if j < 256 {
			j++
		} else {
			j--
		}
	}
	add("TestScanLineTooLong", "lines", 256, buf.Bytes())
	return out
}

// corpus renders the generated Xo test file.
func corpus(ks []kase, sc []scanCase) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/bufiogotests from Go's bufio reader tests (go1.26.11;\n")
	b.WriteString("// Go's bufio tests are Copyright 2009 The Go Authors, BSD-style license):\n")
	b.WriteString("// each reader case's data, buffer size and reads and each Scanner case's\n")
	b.WriteString("// splitter, max token size and data, and Go's answers through\n")
	b.WriteString("// internal/goref/bufio (kinds ops and scan) against std/bufio (tasks\n")
	b.WriteString("// #1647 part 2 and #1651).\n")
	b.WriteString("// Each case carries its Go test name: the // go: citation\n")
	b.WriteString("// scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons: the Writer, ReadWriter, ReadRune and Unread tests\n")
	b.WriteString("// (std/bufio has no writer, rune or unread API); the Scanner tests not in\n")
	b.WriteString("// SCAN below (ScanLongLines' 512 generated lines, the split-error,\n")
	b.WriteString("// reader-failure and loop-forever tests: Go's Scanner error plumbing or\n")
	b.WriteString("// line generation; SCAN covers ScanByte, ScanRune, ScanWords, the line\n")
	b.WriteString("// endings, BlankLines, EmptyTokens, WithNoEmptyTokens and ScanLineTooLong);\n")
	b.WriteString("// TestBufferFull (ReadSlice's ErrBufferFull and partial line; std's\n")
	b.WriteString("// read_until gathers across chunks instead, a documented difference);\n")
	b.WriteString("// TestPeek and TestPeekThenUnreadRune (std's peek fills past the buffer);\n")
	b.WriteString("// the error-timing, reset, allocation, WriteTo, ClearError and Size tests;\n")
	b.WriteString("// examples and benchmarks.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/bufiogotests -write\n")
	b.WriteString("\nuse std/bufio\n\n")
	b.WriteString("/// (the Go test, the data as hex, chunk sizes, reads as kind and\n")
	b.WriteString("/// argument, Go's answers)\n")
	b.WriteString("const CASES: List[(Str, Str, List[Int], List[(Str, Int)], List[Str])] = [\n")
	for _, k := range ks {
		var ops []string
		for _, op := range k.ops {
			kind, arg := opKind(op)
			ops = append(ops, fmt.Sprintf("(%s, %d)", xoStr(kind), arg))
		}
		var want []string
		for _, w := range k.want {
			want = append(want, xoStr(w))
		}
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, [%s], [%s]),\n", k.cite, xoStr(k.cite),
			xoStr(hex.EncodeToString(k.data)), xoInts(k.sizes), strings.Join(ops, ", "), strings.Join(want, ", "))
	}
	b.WriteString("]\n\n")
	b.WriteString("\n/// (the Go test, the splitter, the max token size, the data as hex,\n")
	b.WriteString("/// Go's answer)\n")
	b.WriteString("const SCAN: List[(Str, Str, Int, Str, Str)] = [\n")
	for _, c := range sc {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %d, %s, %s),\n", c.cite, xoStr(c.cite), xoStr(c.split), c.max,
			xoStr(hex.EncodeToString(c.data)), xoStr(c.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	b.WriteString(`test "std/bufio answers as Go's bufio.Reader does on Go's own test data (task #1647)" {
	let bad = bgt_check(CASES)
	if !bad.is_empty() {
		fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
	}
}

test "the corpus catches a wrong answer (task #1647)" {
	// the negative control: each answer with a byte appended must differ
	let bad = bgt_check(CASES.map(fn(c) -> (Str, Str, List[Int], List[(Str, Int)], List[Str]) {
		(c.0, c.1, c.2, c.3, c.4.map(fn(w) -> Str { w + "!" }))
	}))
	if bad.len() != CASES.len() {
		fault("${CASES.len() - bad.len()} of ${CASES.len()} corrupted answers were not caught")
	}
}

test "std/bufio's Scanner answers as Go's bufio.Scanner does on Go's own test data (task #1651)" {
	let bad = bgt_scan_check(SCAN)
	if !bad.is_empty() {
		fault("${bad.len()} of ${SCAN.len()} cases differ, first: ${bad[0]}")
	}
}

test "the scanner corpus catches a wrong answer (task #1651)" {
	let bad = bgt_scan_check(SCAN.map(fn(c) -> (Str, Str, Int, Str, Str) {
		(c.0, c.1, c.2, c.3, c.4 + "!")
	}))
	if bad.len() != SCAN.len() {
		fault("${SCAN.len() - bad.len()} of ${SCAN.len()} corrupted answers were not caught")
	}
}
`)
	return b.String()
}

// opKind maps a goref op to std/bufio's read and its argument.
func opKind(op string) (string, int) {
	if op == "L" {
		return "line", 0
	}
	n, err := strconv.Atoi(op[1:])
	check(err)
	switch op[0] {
	case 'U':
		return "until", n
	case 'E':
		return "exact", n
	case 'P':
		return "peek", n
	}
	return "read", n
}

// xoInts is a List[Int] literal.
func xoInts(ns []int) string {
	var parts []string
	for _, n := range ns {
		parts = append(parts, strconv.Itoa(n))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// machinery is the Xo side: a fake stream in scripted chunks and the reads.
const machinery = `/// What a test reads from: data in scripted chunks.
struct Chunks {
	data: Bytes
	sizes: List[Int]
	pos: Int = 0
	k: Int = 0
}

struct Fake {
	st: Mutex[Chunks]
}

fn bgt_fake(data: Bytes, sizes: List[Int]) -> Fake {
	Fake{st: Mutex[Chunks].new(Chunks{data: data, sizes: sizes})}
}

fn (f: Fake) read(max: Int) -> Bytes? ! NetErr uses net {
	f.st.with(fn(var s: Chunks) -> Bytes? ! NetErr {
		if s.pos >= s.data.len() {
			return Ok(None)
		}
		var n = s.sizes[s.k % s.sizes.len()]
		s.k += 1
		if n > max {
			n = max
		}
		if n > s.data.len() - s.pos {
			n = s.data.len() - s.pos
		}
		let out = s.data[s.pos..s.pos + n]
		s.pos += n
		Ok(Some(out))
	})
}

fn (f: Fake) write(data: Bytes) -> () ! NetErr uses net { Ok(()) }

fn (f: Fake) close() {}

fn bgt_hex(b: Bytes) -> Str {
	let digits = "0123456789abcdef"
	var s = ""
	for c in b {
		let v = Int(c)
		s = s + digits[v >> 4..(v >> 4) + 1] + digits[v & 15..(v & 15) + 1]
	}
	s
}

fn bgt_ops(var r: bufio.Reader, ops: List[(Str, Int)]) -> List[Str] uses net {
	var out: List[Str] = []
	for (kind, n) in ops {
		match kind {
			"line" => {
				match r.read_line() {
					Ok(Some(s)) => out.push("d" + bgt_hex(s.bytes()))
					Ok(None) => out.push("n")
					Err(e) => out.push("err " + e.display())
				}
			}
			"until" => {
				match r.read_until(UInt8(n)) {
					Ok(Some(b)) => out.push("d" + bgt_hex(b))
					Ok(None) => out.push("n")
					Err(e) => out.push("err " + e.display())
				}
			}
			"exact" => {
				match r.read_exact(n) {
					Ok(b) => out.push("d" + bgt_hex(b))
					Err(_) => out.push("eeof")
				}
			}
			"peek" => {
				match r.peek(n) {
					Ok(b) => out.push("d" + bgt_hex(b))
					Err(_) => out.push("efull")
				}
			}
			_ => {
				match r.read(n) {
					Ok(Some(b)) => out.push("d" + bgt_hex(b))
					Ok(None) => out.push("n")
					Err(e) => out.push("err " + e.display())
				}
			}
		}
	}
	out
}

fn bgt_check(cases: List[(Str, Str, List[Int], List[(Str, Int)], List[Str])]) -> List[Str] {
	var bad: List[Str] = []
	for (name, h, sizes, ops, want) in cases {
		let data = Bytes.from_hex(h) ?? b""
		var r = bufio.reader(bgt_fake(data, sizes))
		let got = bgt_ops(r, ops)
		if got != want {
			bad.push("go: ${name}: ${h}: got ${got} want ${want}")
		}
	}
	bad
}

/// scan_test.go's commaSplit with it (f2c: ErrFinalToken): the rest of the
/// data is the final token, empty or not
fn bgt_comma_final(data: Bytes, at_eof: Bool) -> (Int, Bytes?, bufio.SplitEnd) {
	var i = 0
	while i < data.len() {
		if data[i] == 44 {
			return (i + 1, Some(data[0..i]), bufio.SplitEnd.More)
		}
		i += 1
	}
	(0, Some(data), bufio.SplitEnd.Final)
}

/// A Scanner's tokens as goref/bufio's scan answer: "ok " and the tokens
/// hexed and joined by ";", "!" and the error class ("etoolong"), "&" and
/// Text() of the last token.
fn bgt_scan(split: Str, max: Int, data: Bytes, sizes: List[Int]) -> Str uses net {
	var s = bufio.scanner(bgt_fake(data, sizes))
	match split {
		"lines" => s.split(bufio.Split.Lines)
		"words" => s.split(bufio.Split.Words)
		"runes" => s.split(bufio.Split.Runes)
		"bytes" => s.split(bufio.Split.Bytes)
		_ => s.split(bufio.Split.Custom(bgt_comma_final))
	}
	if max > 0 {
		s.max_token(max)
	}
	var out: List[Str] = []
	var more = true
	while more {
		match s.scan() {
			Ok(b) => {
				if b {
					out.push(bgt_hex(s.bytes()))
				} else {
					more = false
				}
			}
			Err(_) => {
				more = false
			}
		}
	}
	var ans = "ok " + out.join(";")
	match s.err() {
		Some(e) => {
			ans = ans + "!" + match e {
				bufio.BufErr.TooLong => "etoolong"
				_ => e.display()
			}
		}
		None => {}
	}
	ans + "&" + bgt_hex(s.text().bytes())
}

fn bgt_scan_check(cases: List[(Str, Str, Int, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (name, split, max, h, want) in cases {
		let data = Bytes.from_hex(h) ?? b""
		// a final-token split sees the whole data at once (Go's tests read
		// a strings.Reader); the built-in splits are chunk independent
		let got = bgt_scan(split, max, data, if split == "f2c" { [4096] } else { [1] })
		if got != want {
			bad.push("go: ${name}: ${split} ${max}: got ${got} want ${want}")
		}
	}
	bad
}

`

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			b, _ := os.ReadFile(filepath.Join(p, "go.mod"))
			if strings.Contains(string(b), "module github.com/xo-lang/xo") {
				return p, nil
			}
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

// buildRef builds internal/goref/bufio and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "bufiogotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-bufio")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "bufio")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/bufio: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref on one kind and input, returning the answer's text.
func ask(ref, kind string, in []byte) string {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "bufiogotests: goref/bufio %s: %v\n", kind, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		fmt.Fprintf(os.Stderr, "bufiogotests: goref/bufio %s: no answer\n", kind)
		os.Exit(1)
	}
	f := strings.Fields(sc.Text())
	if len(f) < 2 {
		fmt.Fprintf(os.Stderr, "bufiogotests: goref/bufio %s: bad answer %q\n", kind, sc.Text())
		os.Exit(1)
	}
	b, err := hex.DecodeString(f[1])
	check(err)
	return strings.TrimPrefix(string(b), "ok ")
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "bufiogotests:", err)
		os.Exit(1)
	}
}
