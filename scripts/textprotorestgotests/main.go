// Command textprotorestgotests writes the corpus that runs Go's
// net/textproto tests through std/textproto (task #1754): each case's
// arguments and Go's answer through internal/goref/textproto. The corpus
// is internal/stdtest/testdata/corpus/textprotorestgotests, which
// TestStdCorpora runs on every backend.
//
//	go run ./scripts/textprotorestgotests          # print the corpus
//	go run ./scripts/textprotorestgotests -write   # write it
//
// The tests ported here:
//
//	TestCanonicalMIMEHeaderKey  canonicalHeaderKeyTests
//	TestDotWriter, TestDotWriterCloseEmptyWrite, TestDotWriterCloseNoWrite
//	TestReadLine, TestReadLineLongLine
//	TestReadContinuedLine
//	TestReadCodeLine
//	TestReadMultiLineError   ReadResponse's error text
//	TestReadDotLines, TestReadDotBytes   their first block (the second
//	  call returns lines together with an error, which std's TextErr
//	  cannot carry)
//	TestReadMIMEHeader, TestReadMIMEHeaderSingle, TestReadMIMEHeaderNoKey,
//	  TestLargeReadMIMEHeader, TestReadMIMEHeaderNonCompliant,
//	  TestReadMIMEHeaderMalformed, TestReadMIMEHeaderTrimContinued,
//	  TestReadMIMEHeaderBytes (every byte 0 to 0xff, both families)
//	TestMIMEHeaderMultipleValues
//
// Cited: TestReaderUpcomingHeaderKeys (an unexported function),
// TestReadMIMEHeaderAllocations (allocation counts) and
// TestReadMIMEHeaderShortLimitLongLine (readMIMEHeader's internal limit).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// row is one corpus case.
type row struct {
	cite, kind, arg, want string
}

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	var rows []row
	add := func(cite, kind, arg string) {
		rows = append(rows, row{cite: cite, kind: kind, arg: arg})
	}
	// TestCanonicalMIMEHeaderKey
	for _, s := range []string{
		"a-b-c", "a-1-c", "User-Agent", "uSER-aGENT", "user-agent", "USER-AGENT",
		"foo-bar_baz", "foo-bar$baz", "foo-bar~baz", "foo-bar*baz",
		"üser-agenT", "a B", "C Ontent-Transfer-Encoding", "foo bar",
	} {
		add("TestCanonicalMIMEHeaderKey", "canon", s)
	}
	// TestDotWriter family
	add("TestDotWriter", "dotenc", "abc\n.def\n..ghi\n.jkl\n.")
	add("TestDotWriterCloseEmptyWrite", "dotenc", "")
	add("TestDotWriterCloseNoWrite", "dotenc", "")
	// TestReadLine, TestReadLineLongLine
	add("TestReadLine", "line", "line1\nline2\n")
	add("TestReadLineLongLine", "line", strings.Repeat("12345", 10000)+"\r\n")
	// TestReadContinuedLine
	add("TestReadContinuedLine", "cont", "line1\nline\n 2\nline3\n")
	add("TestReadContinuedLine", "cont", "line\n 2\n")
	// TestReadCodeLine
	add("TestReadCodeLine", "code", "0\n123 hi\n")
	add("TestReadCodeLine", "code", "23\n234 bye\n")
	add("TestReadCodeLine", "code", "346\n345 no way\n")
	add("TestReadCodeLine", "code", "0\n")
	// TestReadDotLines, TestReadDotBytes: the first block
	add("TestReadDotLines", "dot", "dotlines\r\n.foo\r\n..bar\n...baz\nquux\r\n\r\n.\r\nanother\n")
	add("TestReadDotBytes", "dotb", "dotlines\r\n.foo\r\n..bar\n...baz\nquux\r\n\r\n.\r\nanot.her\r\n")
	// the MIME header tests
	add("TestReadMultiLineError", "resperr", "250\n550-5.1.1 The email account that you tried to reach does not exist. Please try\n"+
		"550-5.1.1 double-checking the recipient's email address for typos or\n"+
		"550-5.1.1 unnecessary spaces. Learn more at\n"+
		"Unexpected but legal text!\n"+
		"550 5.1.1 https://support.google.com/mail/answer/6596 h20si25154304pfd.166 - gsmtp\n")
	add("TestReadMIMEHeader", "mime", "my-key: Value 1  \r\nLong-key: Even \n Longer Value\r\nmy-Key: Value 2\r\n\n")
	add("TestReadMIMEHeaderSingle", "mime", "Foo: bar\n\n")
	add("TestReadMIMEHeaderNoKey", "mime", ": bar\ntest-1: 1\n\n")
	add("TestLargeReadMIMEHeader", "mime", "Cookie: "+strings.Repeat("x", 16*1024)+"\r\n\n")
	add("TestReadMIMEHeaderNonCompliant", "mime", "Foo: bar\r\n"+
		"Content-Language: en\r\n"+
		"SID : 0\r\n"+
		"Audio Mode : None\r\n"+
		"Privilege : 127\r\n\r\n")
	for _, s := range []string{
		"No colon first line\r\nFoo: foo\r\n\r\n",
		" No colon first line with leading space\r\nFoo: foo\r\n\r\n",
		"\tNo colon first line with leading tab\r\nFoo: foo\r\n\r\n",
		" First: line with leading space\r\nFoo: foo\r\n\r\n",
		"\tFirst: line with leading tab\r\nFoo: foo\r\n\r\n",
		"Foo: foo\r\nNo colon second line\r\n\r\n",
		"Foo-\n\tBar: foo\r\n\r\n",
		"Foo-\r\n\tBar: foo\r\n\r\n",
		"Foo\r\n\t: foo\r\n\r\n",
		"Foo-\n\tBar",
		"Foo \tBar: foo\r\n\r\n",
		": empty key\r\n\r\n",
	} {
		add("TestReadMIMEHeaderMalformed", "mime", s)
	}
	add("TestReadMIMEHeaderTrimContinued", "mime", "a:\n"+
		" 0 \r\n"+
		"b:1 \t\r\n"+
		"c: 2\r\n"+
		" 3\t\n"+
		"  \t 4  \r\n\n")
	// TestReadMIMEHeaderBytes: every byte in a key and in a value
	for i := 0; i <= 0xff; i++ {
		add("TestReadMIMEHeaderBytes", "mime", "Foo"+string(rune(i))+"Bar: foo\r\n\r\n")
	}
	for i := 0; i <= 0xff; i++ {
		add("TestReadMIMEHeaderBytes", "mime", "Foo: foo"+string(rune(i))+"bar\r\n\r\n")
	}
	// TestMIMEHeaderMultipleValues: Add two values, then Values
	add("TestMIMEHeaderMultipleValues", "hops", hopsArg(
		"a", "Set-Cookie", "cookie 1",
		"a", "Set-Cookie", "cookie 2",
		"g", "set-cookie", "",
	))
	ref, err := buildRef(root)
	check(err)
	args := make([]string, len(rows))
	for i, r := range rows {
		args[i] = r.kind + "\n" + r.arg
	}
	answers, err := ask(ref, args)
	check(err)
	for i := range rows {
		rows[i].want = answers[i]
	}
	out := corpus(rows)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "textprotorestgotests", "textprotorestgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "textprotorestgotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// hopsArg renders Add/Set/Del/Get operations as the goref's hops input:
// each op's fields hex encoded, joined by ":" and the ops by "\n".
func hopsArg(kv ...string) string {
	var ops []string
	for i := 0; i < len(kv); i += 3 {
		op, k, v := kv[i], kv[i+1], kv[i+2]
		f := op + ":" + hex.EncodeToString([]byte(k))
		if op != "d" {
			f += ":" + hex.EncodeToString([]byte(v))
		}
		ops = append(ops, f)
	}
	return strings.Join(ops, "\n")
}

// corpus renders the generated Xo test file.
func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/textprotorestgotests from Go's net/textproto\n")
	b.WriteString("// tests (go1.26.11; Go's tests are Copyright 2010 The Go Authors,\n")
	b.WriteString("// BSD-style license; task #1754): each case's arguments and Go's answer\n")
	b.WriteString("// through internal/goref/textproto, against std/textproto. Each case\n")
	b.WriteString("// carries its Go test: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Cited, with the reason: TestReaderUpcomingHeaderKeys (tests an\n")
	b.WriteString("// unexported function), TestReadMIMEHeaderAllocations (allocation\n")
	b.WriteString("// counts), TestReadMIMEHeaderShortLimitLongLine (readMIMEHeader's\n")
	b.WriteString("// internal read limit). TestReadDotLines and TestReadDotBytes run their\n")
	b.WriteString("// first block; their second call returns lines together with\n")
	b.WriteString("// ErrUnexpectedEOF, which a std TextErr result cannot carry.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/textprotorestgotests -write\n")
	b.WriteString("\nuse std/textproto\n\n")
	b.WriteString("/// (the Go test, the kind, the arguments, Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: run each case through std/textproto.
const machinery = `fn trt_hx(s: Str) -> Str { s.bytes().to_hex() }

fn trt_str(h: Str) -> Str {
  let b = Bytes.from_hex(h) ?? fault("hex")
  b.to_str() ?? fault("utf8")
}

fn trt_mime(s: Str) -> Str {
  var r = textproto.reader(s.bytes())
  let h = match r.read_header() {
    Ok(h) => h
    Err(_) => return "err"
  }
  var out = "ok"
  let keys = h.keys().sort()
  for k in keys {
    out += "\n" + trt_hx(k)
    for v in h.values(k) {
      out += " " + trt_hx(v)
    }
  }
  out
}

fn trt_one(kind: Str, s: Str) -> Str {
  var r = textproto.reader(s.bytes())
  match kind {
    "line" => match r.read_line() {
      Ok(v) => "ok " + trt_hx(v)
      Err(_) => "err"
    }
    "cont" => match r.read_continued_line() {
      Ok(v) => "ok " + trt_hx(v)
      Err(_) => "err"
    }
    "dot" => match r.read_dot_lines() {
      Ok(ls) => {
        var out = "ok"
        for l in ls {
          out += "\n" + trt_hx(l)
        }
        out
      }
      Err(_) => "err"
    }
    "dotb" => match r.read_dot_bytes() {
      Ok(b) => "ok " + b.to_hex()
      Err(_) => "err"
    }
    "resperr" => {
      let cut = s.find("\n") ?? fault("resperr arg")
      let expect = Int.parse(s[..cut]) ?? fault("expect")
      var r2 = textproto.reader(s[cut + 1..].bytes())
      match r2.read_response(expect) {
        Ok(_) => "ok"
        Err(e) => e.display()
      }
    }
    "code" => {
      let cut = s.find("\n") ?? fault("code arg")
      let expect = Int.parse(s[..cut]) ?? fault("code")
      var r2 = textproto.reader(s[cut + 1..].bytes())
      match r2.read_code_line(expect) {
        Ok(p) => "ok ${p.0} ${trt_hx(p.1)}"
        Err(_) => "err"
      }
    }
    _ => "unknown kind"
  }
}

fn trt_hops(ops: Str) -> Str {
  var h = textproto.header()
  var out: List[Str] = []
  for op in ops.split("\n") {
    let f = op.split(":")
    if f[0] == "a" {
      h = h.add(trt_str(f[1]), trt_str(f[2]))
    } else if f[0] == "s" {
      h = h.set(trt_str(f[1]), trt_str(f[2]))
    } else if f[0] == "d" {
      h = h.del(trt_str(f[1]))
    } else {
      let k = trt_str(f[1])
      let vs = h.values(k)
      var g = "none"
      if !vs.is_empty() {
        g = trt_hx(h.get(k) ?? "")
      }
      var line = "get ${f[1]} ${g}"
      for v in vs {
        line += " " + trt_hx(v)
      }
      out.push(line)
    }
  }
  let keys = h.keys().sort()
  var parts: List[Str] = []
  for k in keys {
    var vs: List[Str] = []
    for v in h.values(k) {
      vs.push(trt_hx(v))
    }
    parts.push("${trt_hx(k)}=${vs.join(",")}")
  }
  out.push("all ${parts.join(";")}")
  out.join("\n")
}

fn trt_answer(kind: Str, arg: Str) -> Str {
  match kind {
    "canon" => textproto.canonical_key(arg)
    "dotenc" => "enc " + textproto.dot_encode(arg.bytes()).to_hex()
    "mime" => trt_mime(arg)
    "hops" => trt_hops(arg)
    _ => trt_one(kind, arg)
  }
}

fn trt_check(cases: List[(Str, Str, Str, Str)]) -> List[Str] {
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in cases {
    let got = trt_answer(kind, arg)
    if got != want {
      bad.push("go: ${gtest}: ${kind}: got ${got} want ${want}")
    }
  }
  bad
}

test "std/textproto answers Go's tests as Go does (task #1754)" {
  let bad = trt_check(CASES)
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} cases differ: ${bad[..bad.len().min(8)].join(", ")}")
  }
}

test "the corpus catches a wrong answer (task #1754)" {
  let bad = trt_check(CASES.map(fn(c: (Str, Str, Str, Str)) -> (Str, Str, Str, Str) {
    (c.0, c.1, c.2, c.3 + "!")
  }))
  if bad.len() != CASES.len() {
    fault("${CASES.len() - bad.len()} of ${CASES.len()} corrupted answers were not caught")
  }
}
`

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "textprotorestgotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/textproto and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "textprotorestgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-textproto")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "textproto")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/textproto: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref over the requests, returning each answer line.
func ask(ref string, args []string) ([]string, error) {
	var in strings.Builder
	for i, a := range args {
		kind, arg, _ := strings.Cut(a, "\n")
		fmt.Fprintf(&in, "%d %s %s\n", i, kind, hex.EncodeToString([]byte(arg)))
	}
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader(in.String())
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("goref/textproto: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/textproto: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/textproto: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/textproto: bad hex %q", f[1])
		}
		ans[id] = string(b)
	}
	return ans, sc.Err()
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
		case r == '\n':
			b.WriteString("\\n")
		case r == '\r':
			b.WriteString("\\r")
		case r == '\t':
			b.WriteString("\\t")
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
