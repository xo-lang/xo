// Command yamlrestgotests writes the corpus that runs the yaml.v3 unit
// tests the existing yaml corpus does not cover (task #1752): each case's
// text, and yaml.v3's answer through internal/goref/yamlrest, against
// std/yaml. The corpus is
// internal/stdtest/testdata/corpus/yamlrestgotests, which TestStdCorpora
// runs on every backend.
//
//	go run ./scripts/yamlrestgotests          # print the corpus
//	go run ./scripts/yamlrestgotests -write   # write it
//
// The tests ported here:
//
//	TestNodeRoundtrip          parse then encode_node(indent 2), per
//	                           entry of nodeTests (the plain ones)
//	TestNodeZeroEncodeDecode   a zero Node encodes as "null\n" (the value
//	                           side, Node.Decode, has no equivalent)
//	TestDecoderErrors          a syntax error's text
//	TestUnmarshalFullTimestamp a time.Civil field keeps the timestamp
//	TestUnmarshalDurationInt   an int into a Duration is an error
//	TestUnmarshalKnownFields   strict rejects an unknown key
//	TestUnmarshalNaN           .NaN into a Float is NaN
//	TestUnmarshalNull          a null leaves an Int field zero
//
// Skipped, with the missing piece named:
//
//	TestMarshaler, TestMarshalerWholeDocument, TestMarshalerError,
//	  the Unmarshaler tests (InlinedField, PointerField, ValueField,
//	  WholeDocument, TypeError, TypeErrorProxying, Retry) and their
//	  Obsolete variants: no custom Marshaler or Unmarshaler interface;
//	  derive Yaml generates the reader and writer
//	TestNodeEncodeDecode: no Node.Encode or Node.Decode for Go values
//	TestDecoderSingleDocument: decodes into any; std decodes into a
//	  struct that derives Yaml
//	TestEncoderSingleDocument: the marshalTests values use Go's inline
//	  embedded fields and MapSlice
//	TestEncoderWriteError: no writer; encode_all returns the text
//	TestMarshalTypeCache: an internal type cache
//	TestUnmarshalPreservesData, TestUnmarshalSliceOnPreset: no decode
//	  into an existing value; decode returns a new T
//	TestNodeOmitEmpty: omitempty on a Node field is refused (decision
//	  0512 allows it on value kinds only)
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
	// TestNodeRoundtrip: nodeTests' plain inputs (the [decode] and
	// [encode] prefixed ones need the Node built by hand)
	for _, s := range nodeInputs(root) {
		if strings.HasPrefix(s, "[") {
			continue
		}
		add("TestNodeRoundtrip", "nodert", s)
	}
	add("TestNodeZeroEncodeDecode", "zero_node", "")
	// TestDecoderErrors: the syntax errors of unmarshalErrorTests
	for _, s := range []string{
		"v: [A,", "v:\n- [A,", "a:\n- b: *,", "a: *b\n",
	} {
		add("TestDecoderErrors", "decoder_err", s)
	}
	add("TestUnmarshalFullTimestamp", "ts", "t: 2015-02-24T18:19:39.123456789-03:00")
	add("TestUnmarshalDurationInt", "duration", "d: 123")
	add("TestUnmarshalKnownFields", "strict", "a: 1\nc: 2\n")
	add("TestUnmarshalKnownFields", "strict", "a: 1\nb: 2\n")
	add("TestUnmarshalNaN", "nan", "f: .NaN")
	add("TestUnmarshalNull", "nullmap", "s2: null\ns3: null")
	add("TestEncoderMultipleDocuments", "encmulti", "")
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
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "yamlrestgotests", "yamlrestgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "yamlrestgotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// nodeInputs is every nodeTests entry's YAML text.
func nodeInputs(root string) []string {
	dir, err := moduleDir(root)
	check(err)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, "node_test.go"), nil, 0)
	check(err)
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		named := false
		for _, id := range vs.Names {
			if id.Name == "nodeTests" {
				named = true
			}
		}
		if !named || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, el := range cl.Elts {
			row, ok := el.(*ast.CompositeLit)
			if !ok || len(row.Elts) == 0 {
				continue
			}
			lit, ok := row.Elts[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			s, err := strconv.Unquote(lit.Value)
			if err == nil {
				out = append(out, s)
			}
		}
		return false
	})
	return out
}

// moduleDir is gopkg.in/yaml.v3's source directory.
func moduleDir(root string) (string, error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "gopkg.in/yaml.v3")
	cmd.Dir = filepath.Join(root, "internal", "goref", "yamlrest")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list gopkg.in/yaml.v3: %v", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// corpus renders the generated Xo test file.
func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/yamlrestgotests from gopkg.in/yaml.v3's unit\n")
	b.WriteString("// tests (v3.0.1; MIT, Copyright (c) 2011-2019 Canonical Ltd; task\n")
	b.WriteString("// #1752): each case's text, and yaml.v3's answer through\n")
	b.WriteString("// internal/goref/yamlrest, against std/yaml. Each case carries its Go\n")
	b.WriteString("// test: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with the missing piece named:\n")
	b.WriteString("//   TestMarshaler, TestMarshalerWholeDocument, TestMarshalerError,\n")
	b.WriteString("//   TestUnmarshalerInlinedField, TestUnmarshalerPointerField,\n")
	b.WriteString("//   TestUnmarshalerValueField, TestUnmarshalerWholeDocument,\n")
	b.WriteString("//   TestUnmarshalerTypeError, TestUnmarshalerTypeErrorProxying,\n")
	b.WriteString("//   TestUnmarshalerRetry, TestObsoleteUnmarshalerError,\n")
	b.WriteString("//   TestObsoleteUnmarshalerRetry, TestObsoleteUnmarshalerTypeError,\n")
	b.WriteString("//   TestObsoleteUnmarshalerTypeErrorProxying: no custom Marshaler or\n")
	b.WriteString("//   Unmarshaler interface; derive Yaml generates the reader and writer\n")
	b.WriteString("//   TestNodeEncodeDecode: no Node.Encode or Node.Decode for Go values\n")
	b.WriteString("//   TestDecoderSingleDocument: decodes into any; std needs a struct\n")
	b.WriteString("//   that derives Yaml\n")
	b.WriteString("//   TestEncoderSingleDocument: marshalTests uses Go inline fields and\n")
	b.WriteString("//   MapSlice\n")
	b.WriteString("//   TestEncoderWriteError: no writer; encode_all returns the text\n")
	b.WriteString("//   TestMarshalTypeCache: an internal type cache\n")
	b.WriteString("//   TestUnmarshalPreservesData, TestUnmarshalSliceOnPreset: no decode\n")
	b.WriteString("//   into an existing value; decode returns a new T\n")
	b.WriteString("//   TestNodeOmitEmpty: omitempty on a Node field is refused\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/yamlrestgotests -write\n")
	b.WriteString("\nuse std/yaml\nuse std/time\n\n")
	b.WriteString("struct Ts {\n  t: time.Civil\n} derive Yaml\n\n")
	b.WriteString("struct Dur {\n  d: Duration\n} derive Yaml\n\n")
	b.WriteString("struct Known {\n  a: Int\n  b: Int\n} derive Yaml\n\n")
	b.WriteString("struct NanF {\n  f: Float\n} derive Yaml\n\n")
	b.WriteString("struct Nulls {\n  s1: Int\n  s2: Int\n  s3: Int\n} derive Yaml\n\n")
	b.WriteString("struct Doc {\n  a as \"a,omitempty\": Str\n  c as \"c,omitempty\": Str\n} derive Yaml\n\n")
	b.WriteString("/// (the Go test, the kind, the text, yaml.v3's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: run each case through std/yaml.
const machinery = `fn yrt_answer(kind: Str, arg: Str) -> Str {
  match kind {
    "nodert" => match yaml.parse(arg) {
      Ok(n) => yaml.encode_node(n, indent: 2) ?? e => fault(e.display())
      Err(_) => "err"
    }
    "zero_node" => yaml.encode_node(yaml.zero_node()) ?? e => fault(e.display())
    "decoder_err" => match yaml.parse(arg) {
      Ok(_) => "ok"
      Err(e) => e.display()
    }
    "ts" => match yaml.decode[Ts](arg) {
      Ok(v) => v.t.format("{year}-{month}-{day}T{hour}:{minute}:{second}{frac}{offset}")
      Err(_) => "err"
    }
    "duration" => match yaml.decode[Dur](arg) {
      Ok(_) => "ok"
      Err(e) => e.display()
    }
    "strict" => match yaml.decode[Known](arg, strict: true) {
      Ok(_) => "ok"
      Err(e) => "err ${e.line}"
    }
    "nan" => match yaml.decode[NanF](arg) {
      Ok(v) => if v.f.is_nan() { "nan" } else { "notnan" }
      Err(_) => "err"
    }
    "nullmap" => match yaml.decode[Nulls](arg) {
      Ok(v) => "${v.s1} ${v.s2} ${v.s3}"
      Err(_) => "err"
    }
    "encmulti" => yaml.encode_all([Doc{a: "b", c: ""}, Doc{a: "", c: "d"}]) ?? e => fault(e.display())
    _ => "unknown kind"
  }
}

test "std/yaml answers yaml.v3's unit tests as yaml.v3 does (task #1752)" {
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in CASES {
    let got = yrt_answer(kind, arg)
    if got != want {
      bad.push("go: ${gtest}: ${kind}: got ${got} want ${want}")
    }
    // the negative control: a want with a byte appended must not match
    if want + "!" == got {
      bad.push("go: ${gtest}: ${kind}: a corrupted answer passed")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} cases differ: ${bad[..bad.len().min(8)].join(", ")}")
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
		fmt.Fprintln(os.Stderr, "yamlrestgotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/yamlrest and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "yamlrestgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-yamlrest")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "yamlrest")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/yamlrest: %v\n%s", err, out)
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
		return nil, fmt.Errorf("goref/yamlrest: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 || len(f) > 2 {
			return nil, fmt.Errorf("goref/yamlrest: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/yamlrest: bad id %q", f[0])
		}
		h := ""
		if len(f) == 2 {
			h = f[1]
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			return nil, fmt.Errorf("goref/yamlrest: bad hex %q", h)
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
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
