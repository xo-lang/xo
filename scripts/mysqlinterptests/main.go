// Command mysqlinterptests writes the interpolation parity table of
// std/sql's MySQL driver against go-sql-driver/mysql v1.10.1 (task #1645):
// go-sql-driver's own TestInterpolateParams and
// TestInterpolateParamsWithComments cases plus the value kinds its
// interpolateParams handles, each answer asked of Go through
// internal/goref/mysql (kind interp: the statement the driver actually
// sends, captured by a fake server).
//
//	go run ./scripts/mysqlinterptests          # print the block
//	go run ./scripts/mysqlinterptests -write   # write it into mysql_test.xo
//
// Skipped, with reasons:
//
//	json.RawMessage cases         std/sql has no raw JSON argument type
//	uint64 arguments              SqlValue has no unsigned integer
//	fewer arguments than ?s       go-sql-driver falls back to a prepared
//	                              statement; std/sql reports the count
//	time.Time arguments           put in the next batch (zones, truncation)
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// b, i, s: backslash-escaped bytes, integer, string.
func b(h string) [2]string  { return [2]string{"bytes", h} }
func i(n string) [2]string  { return [2]string{"int", n} }
func s(v string) [2]string  { return [2]string{"str", v} }
func f(v string) [2]string  { return [2]string{"float", v} }
func bl(v string) [2]string { return [2]string{"bool", v} }
func nl() [2]string         { return [2]string{"null", ""} }

type row struct {
	query string
	args  [][2]string
	nb    bool
}

var rows = []row{
	// TestInterpolateParamsWithComments, but the case with fewer
	// arguments than placeholders (go-sql-driver falls back)
	{"SELECT 1 -- ?\n, ?", [][2]string{i("42")}, false},
	{"SELECT 1 # ?\n, ?", [][2]string{i("42")}, false},
	{"SELECT /* ? */ ?", [][2]string{i("42")}, false},
	{"SELECT '?', ?", [][2]string{i("42")}, false},
	{"SELECT `?`, ?", [][2]string{i("42")}, false},
	{"SELECT 'C:\\path\\?x.txt', ?", [][2]string{i("42")}, false},
	{"SELECT '\\'?', col FROM tbl WHERE id = ? AND desc = 'foo\\'bar?'", [][2]string{i("42")}, false},
	{"SELECT ?--1", [][2]string{i("2")}, false},
	{"SELECT /* comment */* ?, ?", [][2]string{i("1"), i("2")}, false},
	{"SELECT /* c1 */*/* c2 */ ?, ?", [][2]string{i("1"), i("2")}, false},
	// TestInterpolateParams
	{"SELECT ?+?", [][2]string{i("42"), s("gopher")}, false},
	// the value kinds interpolateParams writes
	{"SELECT ?", [][2]string{s("a'b")}, false},
	{"SELECT ?", [][2]string{s("a\"b")}, false},
	{"SELECT ?", [][2]string{s("a\\b")}, false},
	{"SELECT ?", [][2]string{s("nul\x00end")}, false},
	{"SELECT ?", [][2]string{s("line\nnext")}, false},
	{"SELECT ?", [][2]string{s("ctrl\x1a")}, false},
	{"SELECT ?", [][2]string{s("emoji \U0001F600")}, false},
	{"SELECT ?", [][2]string{b("00ff27105c0a0d1a2f")}, false},
	{"SELECT ?", [][2]string{b("272227")}, false},
	{"SELECT ?", [][2]string{bl("true")}, false},
	{"SELECT ?", [][2]string{bl("false")}, false},
	{"SELECT ?", [][2]string{f("1.5")}, false},
	{"SELECT ?", [][2]string{f("-2.25")}, false},
	{"SELECT ?", [][2]string{f("1e300")}, false},
	{"SELECT ?", [][2]string{i("-9223372036854775808")}, false},
	{"SELECT ?", [][2]string{i("9223372036854775807")}, false},
	{"SELECT ?", [][2]string{nl()}, false},
	{"INSERT INTO t VALUES(?,?,?)", [][2]string{i("7"), s("x"), b("00")}, false},
	{"SELECT ?, ?, ?", [][2]string{s("q"), nl(), bl("true")}, false},
	// NO_BACKSLASH_ESCAPES (the server status flag)
	{"SELECT ?", [][2]string{s("a'b")}, true},
	{"SELECT ?", [][2]string{s("a\\b")}, true},
	{"SELECT ?", [][2]string{s("nul\x00end")}, true},
	{"SELECT ?", [][2]string{s("line\nnext")}, true},
	{"SELECT ?", [][2]string{b("00ff27105c0a0d1a2f")}, true},
	{"SELECT ?", [][2]string{b("272227")}, true},
}

func main() {
	write := flag.Bool("write", false, "write the block into mysql_test.xo")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	defer os.RemoveAll(filepath.Dir(ref))
	wants := ask(ref, rows)
	out := render(rows, wants)
	if *write {
		p := filepath.Join(root, "std", "native", "llrt", "mysql_test.xo")
		src, err := os.ReadFile(p)
		check(err)
		s2, err := replaceBlock(string(src), out)
		check(err)
		check(os.WriteFile(p, []byte(s2), 0o644))
		fmt.Fprintf(os.Stderr, "mysqlinterptests: wrote %s (%d rows)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// ask runs the reference over every row in one process.
func ask(ref string, rows []row) []string {
	var in bytes.Buffer
	for _, r := range rows {
		cs := map[string]any{"query": r.query, "args": r.args, "noBackslash": r.nb}
		b, err := json.Marshal(cs)
		check(err)
		fmt.Fprintf(&in, "0 interp %s\n", hex.EncodeToString(b))
	}
	cmd := exec.Command(ref)
	cmd.Stdin = &in
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		check(fmt.Errorf("the reference: %v\n%s", err, errb.String()))
	}
	wants := make([]string, len(rows))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	k := 0
	for sc.Scan() && k < len(rows) {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		if f[1] == "" {
			wants[k] = "none"
		} else {
			wants[k] = f[1]
		}
		k++
	}
	if k != len(rows) {
		check(fmt.Errorf("the reference answered %d of %d rows", k, len(rows)))
	}
	return wants
}

// begin and end mark the generated block in mysql_test.xo.
const (
	begin = "// BEGIN GENERATED scripts/mysqlinterptests: go-sql-driver/mysql v1.10.1's interpolation"
	end   = "// END GENERATED scripts/mysqlinterptests"
)

// replaceBlock puts out between the markers, appending the block when the
// file has none.
func replaceBlock(src, out string) (string, error) {
	i := strings.Index(src, begin)
	j := strings.Index(src, end)
	if i < 0 || j < i {
		return src + "\n" + begin + "\n" + out + end + "\n", nil
	}
	return src[:i] + begin + "\n" + out + end + src[j+len(end):], nil
}

// render is the generated block.
func render(rows []row, wants []string) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/mysqlinterptests from go-sql-driver/mysql v1.10.1's\n")
	b.WriteString("// interpolation (MIT): TestInterpolateParams, TestInterpolateParamsWithComments\n")
	b.WriteString("// and the value kinds its interpolateParams writes, each answer the statement\n")
	b.WriteString("// the driver sends, captured by internal/goref/mysql's fake server. Skipped,\n")
	b.WriteString("// with reasons: the json.RawMessage cases (std/sql has no raw JSON argument),\n")
	b.WriteString("// uint64 arguments (no unsigned SqlValue), rows with fewer arguments than\n")
	b.WriteString("// placeholders (go-sql-driver falls back to a prepared statement), and\n")
	b.WriteString("// time.Time arguments (zones and truncation; next batch).\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/mysqlinterptests -write\n\n")
	b.WriteString("/// (query, (arg kind, value) pairs, NO_BACKSLASH_ESCAPES, the statement's hex)\n")
	b.WriteString("const MYSQL_INTERP: List[(Str, List[(Str, Str)], Bool, Str)] = [\n")
	for k, r := range rows {
		var args []string
		for _, a := range r.args {
			args = append(args, fmt.Sprintf("(%s, %s)", xoStr(a[0]), xoStr(a[1])))
		}
		fmt.Fprintf(&b, "\t(%s, [%s], %t, %s),\n", xoStr(r.query), strings.Join(args, ", "), r.nb, xoStr(wants[k]))
	}
	b.WriteString("]\n\n")
	b.WriteString(interp)
	return b.String()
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

// interp is the generated test.
const interp = `fn interp_arg(k: Str, v: Str) -> sql.SqlValue {
  match k {
    "int" => sql.int(Int.parse(v) ?? 0)
    "float" => sql.float(Float.parse(v) ?? 0.0)
    "str" => sql.str(v)
    "bytes" => sql.bytes(Bytes.from_hex(v) ?? b"")
    "bool" => sql.bool(v == "true")
    _ => sql.null()
  }
}

test "go-sql-driver's interpolated statements agree (task #1645)" {
  var bad: List[Str] = []
  for (q, args, nb, want) in MYSQL_INTERP {
    var a: List[sql.SqlValue] = []
    for (k, v) in args {
      a.push(interp_arg(k, v))
    }
    let got = match interpolate_bytes(q, a, nb) {
      Ok(b) => b.to_hex()
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("interp ${q.quote()} nb=${nb}: got ${got} want ${want}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${MYSQL_INTERP.len()} cases differ, first: ${bad[0]}")
  }
}
`

// buildRef builds internal/goref/mysql.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "mysqlinterptests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-mysql")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "mysql")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/mysql: %v\n%s", err, out)
	}
	return bin, nil
}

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
		fmt.Fprintln(os.Stderr, "mysqlinterptests:", err)
		os.Exit(1)
	}
}
