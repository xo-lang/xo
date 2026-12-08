// Command netipgotests writes the corpus that runs Go's net/netip table
// tests through std/netip (task #1735): each case's operands, and Go's
// answer through internal/goref/netip. The corpus is
// internal/stdtest/testdata/corpus/netipgotests, which TestStdCorpora runs
// on every backend.
//
//	go run ./scripts/netipgotests          # print the corpus
//	go run ./scripts/netipgotests -write   # write it
//
// The tables ported here:
//
//	TestPrefixContains   netip_pkg_test.go's 24 rows
//	TestPrefixValid      netip_pkg_test.go's 16 rows
//	TestPrefixString     netip_test.go's 3 rows
//	TestPrefixMasking    netip_test.go's subtests: Addr.Prefix(bits)
//
// An operand is written as a spec that both sides build the same value
// from: a prefix is "pzero" or "<addr>|<bits>" (PrefixFrom), an address is
// "zero", "t:<text>" (ParseAddr) or "z:<addr>:<zone>". The kinds are
// internal/goref/netip's pcontains, pvalid, pstring and aprefix.
//
// Skipped, with reasons (the generated header repeats them):
//
//	TestPrefixCompare    no Compare method in std/netip (a gap)
//	the Marshal/Unmarshal tests, TestAddrAppendText, TestAddrFrom16,
//	TestAs4, TestBitsSetFrom and TestBitsClearedFrom  no encoding.TextMarshaler,
//	  BinaryMarshaler, AppendText, As4 or bit API in std/netip (gaps)
//	TestPrefixUnmarshalTextNonZero  no UnmarshalText
//	TestAddrStringAllocs, TestParsePrefixAllocs  allocation counts
//	the net package's dial, listen and DNS tests  std/net's API, not std/netip's
//	net's TestIPMask, TestIPNetContains and the like  net.IP methods std/net
//	  may reach through std/netip; not std/netip's own tests
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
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

// row is one corpus case.
type row struct {
	cite, kind, arg, want string
}

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	dir := filepath.Join(runtime.GOROOT(), "src", "net", "netip")
	var rows []row
	add := func(cite, kind, arg string) {
		rows = append(rows, row{cite: cite, kind: kind, arg: arg})
	}
	// the four tables, read from the Go source
	addTable(&rows, dir, "netip_pkg_test.go", "TestPrefixContains", "pcontains", 2, add)
	addTable(&rows, dir, "netip_pkg_test.go", "TestPrefixValid", "pvalid", 1, add)
	addTable(&rows, dir, "netip_test.go", "TestPrefixString", "pstring", 1, add)
	// TestParseAddrPort: in string, want AddrPort (valid) or wantErr
	for _, r := range namedRows(dir, "netip_pkg_test.go", "TestParseAddrPort") {
		if text, ok := strOf(r["in"]); ok {
			add("TestParseAddrPort", "addrport", text)
		}
	}
	// TestAddrPortMarshalTextString: mustIPPort("...") -> String
	for _, text := range callArgs(dir, "netip_test.go", "TestAddrPortMarshalTextString") {
		add("TestAddrPortMarshalTextString", "addrport", text)
	}
	// TestAddrFrom16: [16]byte -> String
	for _, r := range namedRows(dir, "netip_test.go", "TestAddrFrom16") {
		if h, ok := bytes16Hex(r["in"]); ok {
			add("TestAddrFrom16", "from16", h)
		}
	}
	// TestPrefixMasking's subtests: ip, bits
	mask := []struct {
		cite, addr string
		bits       int
	}{
		{"TestPrefixMasking", "zero", 255},
		{"TestPrefixMasking", "zero", 16},
		{"TestPrefixMasking", "t:192.0.2.0", 255},
		{"TestPrefixMasking", "t:192.0.2.0", 16},
		{"TestPrefixMasking", "t:255.255.255.255", 20},
		{"TestPrefixMasking", "t:100.98.156.66", 10},
		{"TestPrefixMasking", "t:2001:db8::1", 255},
		{"TestPrefixMasking", "t:2001:db8::1", 32},
		{"TestPrefixMasking", "t:fe80::dead:beef:dead:beef", 96},
		{"TestPrefixMasking", "t:aaaa::", 4},
		{"TestPrefixMasking", "t:::", 63},
		{"TestPrefixMasking", "z:2001:db8::1:eth0", 255},
		{"TestPrefixMasking", "z:2001:db8::1:eth0", 32},
		{"TestPrefixMasking", "z:fe80::dead:beef:dead:beef:eth0", 96},
		{"TestPrefixMasking", "z:aaaa:::eth0", 4},
		{"TestPrefixMasking", "z::::eth0", 63},
	}
	for _, m := range mask {
		add("TestPrefixMasking", "aprefix", fmt.Sprintf("%s\n%d", m.addr, m.bits))
	}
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
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "netipgotests", "netipgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "netipgotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// addTable reads one Go test table's rows: each row's first n elements are
// the operands (a Prefix and, for contains, an Addr), evaluated to specs.
// The function's `x := MustParseAddr("...")` locals are resolved.
func addTable(rows *[]row, dir, file, test, kind string, n int, add func(cite, kind, arg string)) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	var fd *ast.FuncDecl
	for _, d := range f.Decls {
		if x, ok := d.(*ast.FuncDecl); ok && x.Name.Name == test {
			fd = x
			break
		}
	}
	if fd == nil {
		check(fmt.Errorf("%s: %s not found", file, test))
	}
	locals := map[string]string{}
	ast.Inspect(fd.Body, func(x ast.Node) bool {
		as, ok := x.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		id, ok := as.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		if s, ok := addrSpecOf(as.Rhs[0], map[string]string{}); ok {
			locals[id.Name] = s
		}
		return true
	})
	ast.Inspect(fd.Body, func(x ast.Node) bool {
		cl, ok := x.(*ast.CompositeLit)
		if !ok || len(cl.Elts) != n+1 {
			return true
		}
		// a row: the first element is a Prefix, the second (contains) an Addr
		var parts []string
		for i := 0; i < n; i++ {
			e, ok := cl.Elts[i].(ast.Expr)
			if !ok {
				return true
			}
			var s string
			var ok2 bool
			if i == 0 {
				s, ok2 = prefixSpecOf(e, locals)
			} else {
				s, ok2 = addrSpecOf(e, locals)
			}
			if !ok2 {
				return true
			}
			parts = append(parts, s)
		}
		add(test, kind, strings.Join(parts, "\n"))
		return true
	})
}

// prefixSpecOf evaluates a Prefix expression: Prefix{addr, len} (positional
// or the zero value), PrefixFrom(addr, n), or mustPrefix/MustParsePrefix.
func prefixSpecOf(e ast.Expr, locals map[string]string) (string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		s, ok := locals[x.Name]
		return s, ok
	case *ast.CompositeLit:
		if len(x.Elts) == 0 {
			return "pzero", true
		}
		if len(x.Elts) != 2 {
			return "", false
		}
		a, ok := addrSpecOf(x.Elts[0].(ast.Expr), locals)
		if !ok {
			return "", false
		}
		n, ok := intOf(x.Elts[1].(ast.Expr))
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s|%d", a, n), true
	case *ast.CallExpr:
		fn, ok := x.Fun.(*ast.Ident)
		if !ok || len(x.Args) != 2 {
			// mustPrefix("...")
			if ok && (fn.Name == "mustPrefix" || fn.Name == "MustParsePrefix") && len(x.Args) == 1 {
				if s, ok := strOf(x.Args[0]); ok {
					return "t:" + s, true
				}
			}
			return "", false
		}
		if fn.Name != "PrefixFrom" {
			return "", false
		}
		a, ok := addrSpecOf(x.Args[0], locals)
		if !ok {
			return "", false
		}
		n, ok := intOf(x.Args[1])
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s|%d", a, n), true
	}
	return "", false
}

// addrSpecOf evaluates an Addr expression: Addr{} is "zero",
// mustIP/MustParseAddr("...") is "t:...", and a WithZone call is "z:...".
func addrSpecOf(e ast.Expr, locals map[string]string) (string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		s, ok := locals[x.Name]
		return s, ok
	case *ast.CompositeLit:
		if len(x.Elts) == 0 {
			return "zero", true
		}
		return "", false
	case *ast.CallExpr:
		fn, ok := x.Fun.(*ast.Ident)
		if !ok {
			return "", false
		}
		if (fn.Name == "mustIP" || fn.Name == "MustParseAddr") && len(x.Args) == 1 {
			if s, ok := strOf(x.Args[0]); ok {
				return "t:" + s, true
			}
		}
		return "", false
	case *ast.SelectorExpr:
		if x.Sel.Name != "WithZone" {
			return "", false
		}
		call, ok := x.X.(*ast.CallExpr)
		if !ok {
			return "", false
		}
		fn, ok := call.Fun.(*ast.Ident)
		if !ok || (fn.Name != "mustIP" && fn.Name != "MustParseAddr") || len(call.Args) != 1 {
			return "", false
		}
		s, ok := strOf(call.Args[0])
		return "z:" + s, ok
	}
	return "", false
}

func strOf(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func intOf(e ast.Expr) (int, bool) {
	neg := false
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		neg = true
		e = u.X
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	n, err := strconv.Atoi(lit.Value)
	if err != nil {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

// testBody finds a Test* function's body.
func testBody(dir, file, test string) *ast.BlockStmt {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	for _, d := range f.Decls {
		if x, ok := d.(*ast.FuncDecl); ok && x.Name.Name == test {
			return x.Body
		}
	}
	check(fmt.Errorf("%s: %s not found", file, test))
	return nil
}

// namedRows reads a table's rows as maps of field name to expression.
func namedRows(dir, file, test string) []map[string]ast.Expr {
	var out []map[string]ast.Expr
	ast.Inspect(testBody(dir, file, test), func(x ast.Node) bool {
		cl, ok := x.(*ast.CompositeLit)
		if !ok {
			return true
		}
		m := map[string]ast.Expr{}
		for _, el := range cl.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			id, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			m[id.Name] = kv.Value
		}
		if len(m) > 0 {
			out = append(out, m)
		}
		return true
	})
	return out
}

// callArgs reads every mustIPPort("<text>") call in a test's body.
func callArgs(dir, file, test string) []string {
	var out []string
	ast.Inspect(testBody(dir, file, test), func(x ast.Node) bool {
		call, ok := x.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		fn, ok := call.Fun.(*ast.Ident)
		if !ok || (fn.Name != "mustIPPort" && fn.Name != "MustParseAddrPort") {
			return true
		}
		if s, ok := strOf(call.Args[0]); ok {
			out = append(out, s)
		}
		return true
	})
	return out
}

// bytes16Hex reads a [16]byte composite literal: {15: 1} and {10: 0xff}.
func bytes16Hex(e ast.Expr) (string, bool) {
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return "", false
	}
	var b [16]byte
	for _, el := range cl.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return "", false
		}
		k, ok := intOf(kv.Key)
		if !ok || k < 0 || k > 15 {
			return "", false
		}
		v, ok := intOf(kv.Value)
		if !ok || v < 0 || v > 255 {
			return "", false
		}
		b[k] = byte(v)
	}
	return hex.EncodeToString(b[:]), true
}

// corpus renders the generated Xo test file.
func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/netipgotests from Go's net/netip table tests\n")
	b.WriteString("// (go1.26.11; Go's tests are Copyright 2009 The Go Authors, BSD-style\n")
	b.WriteString("// license; task #1735): each case's operands and Go's answer through\n")
	b.WriteString("// internal/goref/netip, against std/netip. Each case carries its Go test:\n")
	b.WriteString("// the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   TestPrefixCompare: no Compare method in std/netip (a gap)\n")
	b.WriteString("//   the Marshal/Unmarshal tests, TestAddrAppendText, TestAddrFrom16,\n")
	b.WriteString("//   TestAs4, TestBitsSetFrom, TestBitsClearedFrom: no TextMarshaler,\n")
	b.WriteString("//   BinaryMarshaler, AppendText, As4 or bit API in std/netip (gaps)\n")
	b.WriteString("//   TestPrefixUnmarshalTextNonZero: no UnmarshalText\n")
	b.WriteString("//   TestAddrStringAllocs, TestParsePrefixAllocs: allocation counts\n")
	b.WriteString("//   the net package's dial, listen and DNS tests: std/net's API\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/netipgotests -write\n")
	b.WriteString("\nuse std/netip\n\n")
	b.WriteString("/// (the Go test, the kind, the operands, Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: build the operands and ask std/netip.
const machinery = `fn ngt_prefix(spec: Str) -> netip.Prefix {
	if spec == "pzero" {
		return netip.Prefix{addr: netip.Addr{bits: 0, hi: 0, lo: 0, zone: ""}, len: 0}
	}
	let bar = spec.rfind("|") ?? -1
	if bar >= 0 {
		let addr = ngt_addr(spec[..bar])
		let bits = spec[bar + 1..]
		let n = Int.parse(bits) ?? fault("bits")
		// Go's PrefixFrom keeps an invalid length; std's prefix_from
		// refuses it, so build the same Prefix from its parts
		return match netip.prefix_from(addr, n) {
			Some(p) => p
			None => netip.Prefix{addr: addr, len: n}
		}
	}
	netip.parse_prefix(spec[2..]) ?? e => fault(e.display())
}

fn ngt_addr(spec: Str) -> netip.Addr {
	if spec == "zero" {
		return netip.Addr{bits: 0, hi: 0, lo: 0, zone: ""}
	}
	if spec.starts_with("t:") {
		return netip.parse_addr(spec[2..]) ?? e => fault(e.display())
	}
	// z:<addr>:<zone>
	let rest = spec[2..]
	let i = rest.rfind(":") ?? fault("zone spec")
	(netip.parse_addr(rest[..i]) ?? e => fault(e.display())).with_zone(rest[i + 1..])
}

fn ngt_answer(kind: Str, arg: Str) -> Str {
	let lines = arg.split("\n")
	match kind {
		"pcontains" => {
			let p = ngt_prefix(lines[0])
			let a = ngt_addr(lines[1])
			if p.contains(a) { "1" } else { "0" }
		}
		"pvalid" => if ngt_prefix(lines[0]).is_valid() { "1" } else { "0" }
		"pstring" => ngt_prefix(lines[0]).display()
		"addrport" => match netip.parse_addr_port(lines[0]) {
			Ok(ap) => "ok " + ap.display()
			Err(_) => "err"
		}
		"from16" => {
			let b = Bytes.from_hex(lines[0]) ?? fault("hex")
			let a = netip.addr_from_bytes(b) ?? fault("from16")
			a.display()
		}
		_ => {
			// aprefix: Addr.Prefix(bits)
			let a = ngt_addr(lines[0])
			match a.prefix(Int.parse(lines[1]) ?? fault("bits")) {
				Ok(p) => "ok " + p.display()
				Err(_) => "err"
			}
		}
	}
}

fn ngt_check(cases: List[(Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (gtest, kind, arg, want) in cases {
		let got = ngt_answer(kind, arg)
		if got != want {
			bad.push("go: ${gtest}: ${kind} ${arg}: got ${got} want ${want}")
		}
	}
	bad
}

test "std/netip answers Go's table tests as Go does (task #1735)" {
	let bad = ngt_check(CASES)
	if !bad.is_empty() {
		fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
	}
}

test "the corpus catches a wrong answer (task #1735)" {
	// the negative control: each answer with a byte appended must differ
	let bad = ngt_check(CASES.map(fn(c: (Str, Str, Str, Str)) -> (Str, Str, Str, Str) {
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
		fmt.Fprintln(os.Stderr, "netipgotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/netip and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "netipgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-netip")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "netip")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/netip: %v\n%s", err, out)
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
		return nil, fmt.Errorf("goref/netip: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/netip: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/netip: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/netip: bad hex %q", f[1])
		}
		ans[id] = strings.TrimSuffix(string(b), "\n")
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
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
