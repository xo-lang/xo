package main

// Part 4 of task #1643: golang.org/x/net/http2/hpack's table tests through
// std/http's HPACK coder (std/native/llrt/hpack.xo). The blocks of
// TestDecoderDecode and of the RFC 7541 appendix C series
// (TestDecodeC3_NoHuffman to TestDecodeC6_ResponsesHuffman, one Decoder
// over each series), and the field lists of TestEncoderWriteField (one
// Encoder over its cases) and TestEncoderTableSizeUpdate, are read from
// the module cache's hpack_test.go and encode_test.go with go/ast and
// answered by internal/goref/hpack (x/net's Decoder and Encoder), whose
// payloads and rendering std/native/llrt/hpack_test.xo's task #1494
// property already uses. The rows go into a marked block of that test
// file, run through hp_decode_answer and hp_encode_answer.

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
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

type hpRow struct {
	T, Kind string
	Limit   int
	Blocks  [][]byte      // decode
	Upd     [][]int       // encode: per job
	Fields  [][][2]string // encode: per job
	Want    string
}

// hpackDir is x/net's http2/hpack in the module cache, at the version
// internal/goref/hpack requires.
func hpackDir(root string) (string, string, error) {
	mod, err := os.ReadFile(filepath.Join(root, "internal", "goref", "hpack", "go.mod"))
	if err != nil {
		return "", "", err
	}
	var ver string
	for _, l := range strings.Split(string(mod), "\n") {
		f := strings.Fields(l)
		if len(f) >= 3 && f[0] == "require" && f[1] == "golang.org/x/net" {
			ver = f[2]
		}
	}
	if ver == "" {
		return "", "", fmt.Errorf("internal/goref/hpack/go.mod requires no golang.org/x/net")
	}
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		return "", "", err
	}
	return filepath.Join(strings.TrimSpace(string(out)), "golang.org", "x", "net@"+ver, "http2", "hpack"), ver, nil
}

// hpBytes folds dehex(LIT) and []byte(LIT).
func hpBytes(e ast.Expr) ([]byte, bool) {
	ce, ok := e.(*ast.CallExpr)
	if !ok || len(ce.Args) != 1 {
		return nil, false
	}
	s, ok := strExpr(ce.Args[0])
	if !ok {
		return nil, false
	}
	if id, ok := ce.Fun.(*ast.Ident); ok && id.Name == "dehex" {
		b, err := hex.DecodeString(strings.NewReplacer(" ", "", "\n", "").Replace(s))
		return b, err == nil
	}
	if _, ok := ce.Fun.(*ast.ArrayType); ok {
		return []byte(s), true
	}
	return nil, false
}

// hpPairs is a []HeaderField literal's pair(n, v) and {n, v, ...} fields.
func hpPairs(e ast.Expr) ([][2]string, bool) {
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	var out [][2]string
	for _, x := range cl.Elts {
		var args []ast.Expr
		switch x := x.(type) {
		case *ast.CallExpr:
			args = x.Args
		case *ast.CompositeLit:
			args = x.Elts
		}
		if len(args) < 2 {
			return nil, false
		}
		n, ok1 := strExpr(args[0])
		v, ok2 := strExpr(args[1])
		if !ok1 || !ok2 {
			return nil, false
		}
		out = append(out, [2]string{n, v})
	}
	return out, true
}

func funcBody(f *ast.File, name string) *ast.BlockStmt {
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
			return fd.Body
		}
	}
	return nil
}

// testsLit is the `tests := LIT` of a function body.
func testsLit(body *ast.BlockStmt) *ast.CompositeLit {
	var out *ast.CompositeLit
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
			if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == "tests" {
				out, _ = as.Rhs[0].(*ast.CompositeLit)
				return false
			}
		}
		return out == nil
	})
	return out
}

func hpackInputs(dir string) ([]hpRow, int, error) {
	fset := token.NewFileSet()
	ht, err := parser.ParseFile(fset, filepath.Join(dir, "hpack_test.go"), nil, 0)
	if err != nil {
		return nil, 0, err
	}
	et, err := parser.ParseFile(fset, filepath.Join(dir, "encode_test.go"), nil, 0)
	if err != nil {
		return nil, 0, err
	}
	var rows []hpRow
	skippedN := 0
	body := funcBody(ht, "TestDecoderDecode")
	tl := testsLit(body)
	if tl == nil {
		return nil, 0, fmt.Errorf("TestDecoderDecode has no tests literal")
	}
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		if b, ok := hpBytes(field(el, "in", 1)); ok {
			rows = append(rows, hpRow{T: "TestDecoderDecode", Kind: "decode", Limit: 4096, Blocks: [][]byte{b}})
		} else {
			skippedN++
		}
	}
	for _, name := range []string{"TestDecodeC3_NoHuffman", "TestDecodeC4_Huffman", "TestDecodeC5_ResponsesNoHuff", "TestDecodeC6_ResponsesHuffman"} {
		body := funcBody(ht, name)
		if body == nil {
			return nil, 0, fmt.Errorf("hpack_test.go has no %s", name)
		}
		found := false
		ast.Inspect(body, func(n ast.Node) bool {
			ce, ok := n.(*ast.CallExpr)
			if !ok || len(ce.Args) != 3 {
				return true
			}
			if id, ok := ce.Fun.(*ast.Ident); !ok || id.Name != "testDecodeSeries" {
				return true
			}
			lit, ok := ce.Args[1].(*ast.BasicLit)
			steps, ok2 := ce.Args[2].(*ast.CompositeLit)
			if !ok || !ok2 {
				return true
			}
			size, err := strconv.Atoi(lit.Value)
			if err != nil {
				return true
			}
			r := hpRow{T: name, Kind: "decode", Limit: size}
			for _, s := range steps.Elts {
				b, ok := hpBytes(s.(*ast.CompositeLit).Elts[0])
				if !ok {
					return true
				}
				r.Blocks = append(r.Blocks, b)
			}
			rows = append(rows, r)
			found = true
			return false
		})
		if !found {
			return nil, 0, fmt.Errorf("%s: no testDecodeSeries call with literal steps", name)
		}
	}
	// TestEncoderWriteField: one Encoder over its cases
	tl = testsLit(funcBody(et, "TestEncoderWriteField"))
	if tl == nil {
		return nil, 0, fmt.Errorf("TestEncoderWriteField has no tests literal")
	}
	wf := hpRow{T: "TestEncoderWriteField", Kind: "encode", Limit: 4096}
	for _, e := range tl.Elts {
		ps, ok := hpPairs(e.(*ast.CompositeLit).Elts[0])
		if !ok {
			return nil, 0, fmt.Errorf("TestEncoderWriteField: a case's fields are not literal")
		}
		wf.Upd = append(wf.Upd, nil)
		wf.Fields = append(wf.Fields, ps)
	}
	rows = append(rows, wf)
	// TestEncoderTableSizeUpdate: two size updates, then :method GET
	tl = testsLit(funcBody(et, "TestEncoderTableSizeUpdate"))
	if tl == nil {
		return nil, 0, fmt.Errorf("TestEncoderTableSizeUpdate has no tests literal")
	}
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		var sz []int
		for _, x := range el.Elts[:2] {
			if l, ok := x.(*ast.BasicLit); ok {
				if v, err := strconv.Atoi(l.Value); err == nil {
					sz = append(sz, v)
				}
			}
		}
		if len(sz) != 2 {
			skippedN++
			continue
		}
		rows = append(rows, hpRow{T: "TestEncoderTableSizeUpdate", Kind: "encode", Limit: 4096, Upd: [][]int{sz}, Fields: [][][2]string{{{":method", "GET"}}}})
	}
	return rows, skippedN, nil
}

const hpMaxStr = 1 << 20

func le(b *bytes.Buffer, v int) {
	var x [4]byte
	binary.LittleEndian.PutUint32(x[:], uint32(v))
	b.Write(x[:])
}

// hpPayload is the row's goref payload, as hp_decode_input and
// hp_encode_input write it.
func hpPayload(r hpRow) []byte {
	var b bytes.Buffer
	if r.Kind == "decode" {
		le(&b, r.Limit)
		le(&b, hpMaxStr)
		le(&b, len(r.Blocks))
		for _, blk := range r.Blocks {
			le(&b, len(blk))
			b.Write(blk)
		}
		return b.Bytes()
	}
	le(&b, r.Limit)
	le(&b, len(r.Fields))
	for i, fs := range r.Fields {
		le(&b, len(r.Upd[i]))
		for _, u := range r.Upd[i] {
			le(&b, u)
		}
		le(&b, len(fs))
		for _, f := range fs {
			le(&b, len(f[0]))
			le(&b, len(f[1]))
			b.WriteString(f[0])
			b.WriteString(f[1])
		}
	}
	return b.Bytes()
}

func hpackAnswers(root string, rows []hpRow) error {
	var in bytes.Buffer
	for i, r := range rows {
		fmt.Fprintf(&in, "%d %s %s\n", i, r.Kind, hex.EncodeToString(hpPayload(r)))
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "hpack")
	cmd.Stdin = &in
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("internal/goref/hpack: %v\n%s", err, stderr.String())
	}
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		id, ans, ok := strings.Cut(l, " ")
		i, err := strconv.Atoi(id)
		if !ok || err != nil || i < 0 || i >= len(rows) {
			return fmt.Errorf("internal/goref/hpack: bad line %q", l)
		}
		rows[i].Want = ans
		n++
	}
	if n != len(rows) {
		return fmt.Errorf("internal/goref/hpack answered %d of %d", n, len(rows))
	}
	return nil
}

const hpBegin = "// BEGIN scripts/httpgotests hpack rows"
const hpEnd = "// END scripts/httpgotests hpack rows"

func hpBlock(rows []hpRow, skippedN int, ver string) string {
	var b strings.Builder
	b.WriteString(hpBegin + "\n")
	fmt.Fprintf(&b, `// golang.org/x/net/http2/hpack's table tests (%s; Go's x/net tests are
// Copyright 2014 The Go Authors, BSD-style license) through this coder
// (task #1643, part 4): TestDecoderDecode's blocks and the RFC 7541
// appendix C series (one decoder over each), TestEncoderWriteField's
// field lists (one encoder over them) and TestEncoderTableSizeUpdate's
// size updates, each answered by internal/goref/hpack as the task #1494
// property above. %d table elements whose input is built at run time are
// not here. Do not edit: regenerate with go run ./scripts/httpgotests -write.

/// (Go test, kind, the table size or encoder cap, blocks hex joined by
/// "," for decode; jobs as "UPD;UPD|NAME=VALUE;..." hex joined by "," for
/// encode, Go's answer)
const HP_GO: List[(Str, Str, Int, Str, Str)] = [
`, ver, skippedN)
	for _, r := range rows {
		var in []string
		if r.Kind == "decode" {
			for _, blk := range r.Blocks {
				in = append(in, hex.EncodeToString(blk))
			}
		} else {
			for i, fs := range r.Fields {
				var us, ps []string
				for _, u := range r.Upd[i] {
					us = append(us, strconv.Itoa(u))
				}
				for _, f := range fs {
					ps = append(ps, hex.EncodeToString([]byte(f[0]))+"="+hex.EncodeToString([]byte(f[1])))
				}
				in = append(in, strings.Join(us, ";")+"|"+strings.Join(ps, ";"))
			}
		}
		fmt.Fprintf(&b, "  // go: %s\n  (%s, %s, %d, %s, %s),\n", r.T, xoStr(r.T), xoStr(r.Kind), r.Limit, xoStr(strings.Join(in, ",")), xoStr(r.Want))
	}
	fmt.Fprintf(&b, `]

fn hp_go_hex(s: Str) -> Str { hp_str(Bytes.from_hex(s).or_fault("hex")) }

/// The rows whose answer is not x/net's.
fn hp_go_check(rows: List[(Str, Str, Int, Str, Str)]) -> List[Str] {
  var bad: List[Str] = []
  for r in rows {
    let got = if r.1 == "decode" {
      hp_decode_answer(r.2, %d, r.3.split(",").map(fn(h) { hp_go_hex(h) }))
    } else {
      var jobs: List[HpJob] = []
      for j in r.3.split(",") {
        let (u, fs) = match j.find("|") {
          Some(i) => (j[..i], j[i + 1..])
          None => (j, "")
        }
        var job = HpJob{}
        for x in u.split(";") {
          if !x.is_empty() {
            job.upd.push(Int.parse(x) ?? 0)
          }
        }
        for f in fs.split(";") {
          if let Some(i) = f.find("=") {
            job.fields.push((hp_go_hex(f[..i]), hp_go_hex(f[i + 1..])))
          }
        }
        jobs.push(job)
      }
      hp_encode_answer(r.2, jobs)
    }
    if got != r.4 {
      bad.push("${r.0} ${r.1} ${r.3}: got ${got}, Go ${r.4}")
    }
  }
  bad
}

test "x/net/http2/hpack's table tests agree with the coder (task #1643)" {
  let bad = hp_go_check(HP_GO)
  if !bad.is_empty() {
    fault("${bad.len()} of ${HP_GO.len()} cases differ:\n${bad.join("\n")}")
  }
}

test "the HPACK rows catch a wrong answer: every corrupted want differs (task #1643)" {
  let bad = HP_GO.map(fn(r) -> (Str, Str, Int, Str, Str) { (r.0, r.1, r.2, r.3, r.4 + "!") })
  let diff = hp_go_check(bad)
  if diff.len() != HP_GO.len() {
    fault("${HP_GO.len() - diff.len()} of ${HP_GO.len()} corrupted wants were not caught")
  }
}
`, hpMaxStr)
	b.WriteString(hpEnd + "\n")
	return b.String()
}

// runHpack writes the hpack rows into std/native/llrt/hpack_test.xo's
// marked block (appended the first time).
func runHpack(root string, write bool) error {
	dir, ver, err := hpackDir(root)
	if err != nil {
		return err
	}
	rows, skippedN, err := hpackInputs(dir)
	if err != nil {
		return err
	}
	if err := hpackAnswers(root, rows); err != nil {
		return err
	}
	block := hpBlock(rows, skippedN, "x/net "+ver)
	if !write {
		fmt.Print(block)
		return nil
	}
	p := filepath.Join(root, "std", "native", "llrt", "hpack_test.xo")
	old, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(old)
	i, j := strings.Index(s, hpBegin), strings.Index(s, hpEnd)
	switch {
	case i < 0 && j < 0:
		s = strings.TrimRight(s, "\n") + "\n\n" + block
	case i >= 0 && j > i:
		s = s[:i] + block + s[j+len(hpEnd)+1:]
	default:
		return fmt.Errorf("%s: unbalanced %q markers", p, hpBegin)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}
