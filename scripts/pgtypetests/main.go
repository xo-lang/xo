// Command pgtypetests writes the text-format codec parity table of
// std/sql's PostgreSQL driver against pgx v5.11.0's pgtype (part 2 of task
// #1645): one value of a result's text format per row, decoded by the
// pgtype codec for its OID through internal/goref/pg (kind text), and by
// std/native/llrt/pg.xo's decode_text on the Xo side.
//
//	go run ./scripts/pgtypetests          # print the block
//	go run ./scripts/pgtypetests -write   # write it into pg_test.xo
//
// The rows are the text forms PostgreSQL itself emits for each OID (its
// output functions), the forms std/sql's decoder must read. pgtype's own
// tests are round trips through a live server (pgxtest.RunValueRoundTrip),
// not tables, so there is no Go table to copy; each answer here is pgtype's
// decoder, and the generator names that source instead of a Go test.
// Skipped, with reasons:
//
//	NULL values                  the driver never calls decode_text for one
//	JSON row spacing             pgtype re-encodes a parsed JSON value
//	                             (canonical compact rows only)
//	unparseable values           pgtype errors; std/sql keeps them as Text
//	                             (its documented fallback), so no row
//	numeric, uuid, inet, ranges  std/sql declares no codec for those OIDs
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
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

// row is an OID and the text format value PostgreSQL emits for it, or
// one from pgtype's own date/time tests (test names the Go test).
type row struct {
	oid  int
	text string
	test string
}

var rows = []row{
	{oid: 16, text: "t"}, {oid: 16, text: "f"},
	{oid: 20, text: "0"}, {oid: 20, text: "-1"}, {oid: 20, text: "9223372036854775807"}, {oid: 20, text: "-9223372036854775808"},
	{oid: 21, text: "32767"},
	{oid: 23, text: "2147483647"},
	{oid: 26, text: "42"},
	{oid: 28, text: "7"}, {oid: 29, text: "7"},
	{oid: 5069, text: "18446744073709551615"},
	{oid: 700, text: "1.5"},
	{oid: 701, text: "-0"}, {oid: 701, text: "NaN"}, {oid: 701, text: "Infinity"}, {oid: 701, text: "-Infinity"}, {oid: 701, text: "1e300"},
	{oid: 17, text: "\\x00ff"}, {oid: 17, text: "\\x"},
	{oid: 25, text: "abc"},
	{oid: 114, text: `{"a":1}`}, {oid: 3802, text: `{"b":2}`},
	{oid: 1184, text: "2024-01-02 03:04:05.123456+00"}, {oid: 1184, text: "2024-01-02 03:04:05+00"},
	{oid: 1114, text: "2024-01-02 03:04:05.123456"},
	{oid: 1007, text: "{1,2,3}"}, {oid: 1007, text: "{1,NULL}"}, {oid: 1007, text: "{}"},
	{oid: 1009, text: `{"a b",c}`},
	{oid: 1000, text: "{t,f}"},
}

func main() {
	write := flag.Bool("write", false, "write the block into pg_test.xo")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	dir, err := moduleDir(root)
	check(err)
	rows = withTables(rows, dir)
	ref, err := buildRef(root)
	check(err)
	defer os.RemoveAll(filepath.Dir(ref))
	wants, errs := ask(ref)
	var kept []row
	var keptWants []string
	var fallback []row
	for k, r := range rows {
		if errs[k] {
			fallback = append(fallback, r)
			continue
		}
		kept = append(kept, r)
		keptWants = append(keptWants, wants[k])
	}
	out := render(kept, keptWants, fallback)
	if *write {
		p := filepath.Join(root, "std", "native", "llrt", "pg_test.xo")
		src, err := os.ReadFile(p)
		check(err)
		s2, err := replaceBlock(string(src), out)
		check(err)
		check(os.WriteFile(p, []byte(s2), 0o644))
		fmt.Fprintf(os.Stderr, "pgtypetests: wrote %s (%d rows)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// ask runs the reference over every row in one process.
func ask(ref string) ([]string, []bool) {
	var in bytes.Buffer
	for _, r := range rows {
		j, err := json.Marshal(map[string]any{"oid": r.oid, "hex": hex.EncodeToString([]byte(r.text))})
		check(err)
		fmt.Fprintf(&in, "0 text %s\n", hex.EncodeToString(j))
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
	errs := make([]bool, len(rows))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	k := 0
	for sc.Scan() && k < len(rows) {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		b, err := hex.DecodeString(f[1])
		check(err)
		w := string(b)
		if strings.HasPrefix(w, "OK:") {
			wants[k] = strings.TrimPrefix(w, "OK:")
		} else if strings.HasPrefix(w, "ERR:") {
			errs[k] = true
		} else {
			check(fmt.Errorf("row %d: the reference answered %q", k, w))
		}
		k++
	}
	if k != len(rows) {
		check(fmt.Errorf("the reference answered %d of %d rows", k, len(rows)))
	}
	return wants, errs
}

// begin and end mark the generated block in pg_test.xo.
const (
	begin = "// BEGIN GENERATED scripts/pgtypetests: pgx v5.11.0 pgtype's text decoders"
	end   = "// END GENERATED scripts/pgtypetests"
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
func render(kept []row, wants []string, fallback []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/pgtypetests from pgx v5.11.0 pgtype's text\n")
	b.WriteString("// decoders, through internal/goref/pg (kind text). The rows are the text\n")
	b.WriteString("// forms PostgreSQL's output functions emit for each OID; pgtype's own tests\n")
	b.WriteString("// round trip through a live server, so its decoder answers the rows here;\n")
	b.WriteString("// the rows cited // go: are pgtype's own date/time test inputs (task #1668).\n")
	b.WriteString("// Skipped from those tables, with reasons: BC dates (before Time's\n")
	b.WriteString("// range) and years wider than RFC 3339's four digits (std keeps\n")
	b.WriteString("// their text); rows pgtype refuses are in PG_TEXT_FALLBACK below.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/pgtypetests -write\n\n")
	b.WriteString("/// (oid, the text format value as hex, go's decoded value)\n")
	b.WriteString("const PG_TEXT: List[(Int, Str, Str)] = [\n")
	for k, r := range kept {
		if r.test != "" {
			fmt.Fprintf(&b, "\t// go: %s\n", r.test)
		}
		fmt.Fprintf(&b, "\t(%d, %s, %s),\n", r.oid, xoStr(hex.EncodeToString([]byte(r.text))), xoStr(wants[k]))
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (oid, the text format value as hex): a value pgtype's codec refuses\n")
	b.WriteString("const PG_TEXT_FALLBACK: List[(Int, Str)] = [\n")
	for _, r := range fallback {
		if r.test != "" {
			fmt.Fprintf(&b, "\t// go: %s\n", r.test)
		}
		fmt.Fprintf(&b, "\t(%d, %s),\n", r.oid, xoStr(hex.EncodeToString([]byte(r.text))))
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
const interp = `fn pgtext_render(v: sql.SqlValue) -> Str {
  match v {
    Null => "NULL"
    Integer(n) => "${n}"
    Real(f) => f.to_general(-1)
    Flag(b) => if b { "t" } else { "f" }
    Blob(b) => b.to_hex()
    Text(s) => s
    JsonText(s) => s
    At(t) => t.format_rfc3339()
    Array(items) => "{" + items.map(fn(e) { pgtext_render(e) }).join(",") + "}"
  }
}

test "text-format results decode as pgx's pgtype codecs (task #1645)" {
  var bad: List[Str] = []
  for (oid, h, want) in PG_TEXT {
    let s = (Bytes.from_hex(h) ?? b"").to_str_lossy()
    let got = pgtext_render(decode_text(oid, s))
    if got != want {
      bad.push("oid ${oid} ${s.quote()}: got ${got} want ${want}")
    }
  }
  if !bad.is_empty() {
    let n = if bad.len() < 8 { bad.len() } else { 8 }
    fault("${bad.len()} of ${PG_TEXT.len()} rows differ, first ${n}: ${bad[0..n].join("; ")}")
  }
}

test "text-format results pgtype refuses stay their text (task #1668)" {
  var bad: List[Str] = []
  for (oid, h) in PG_TEXT_FALLBACK {
    let s = (Bytes.from_hex(h) ?? b"").to_str_lossy()
    match decode_text(oid, s) {
      Text(t) => if t != s { bad.push("oid ${oid} ${s.quote()}: got text ${t.quote()}") }
      v => bad.push("oid ${oid} ${s.quote()}: got ${pgtext_render(v)}")
    }
  }
  if !bad.is_empty() {
    let n = if bad.len() < 8 { bad.len() } else { 8 }
    fault("${bad.len()} of ${PG_TEXT_FALLBACK.len()} rows differ, first ${n}: ${bad[0..n].join("; ")}")
  }
}
`

// textTables are the pgtype date/time tests whose string tables are ported.
// date_test.go is skipped: std/sql declares no DATE (1082) codec, so a date
// reads as its text (the documentation's fallback), not as a Time.
var textTables = []struct{ file, fn string }{
	{"datetime_text_test.go", "TestParseTextDateTime"},
	{"datetime_text_test.go", "TestParseTextDateTimeRoundsFraction"},
	{"datetime_text_test.go", "TestParseTextDateTimeErrors"},
	{"datetime_text_test.go", "TestParseTextDateTimeYearWidth"},
	{"timestamp_test.go", "TestTimestampCodecDecodeText"},
	{"timestamp_test.go", "TestTimestampCodecDecodeTextInvalid"},
	{"timestamptz_test.go", "TestTimestamptzCodecDecodeText"},
	{"timestamptz_test.go", "TestTimestamptzCodecDecodeTextInvalid"},
}

// withTables appends each table string once per timestamp OID (1114 and
// 1184), the two std/sql decodes as At. Skipped, with reasons (see the
// generated block's header): BC dates and years wider than RFC 3339's four
// digits cannot be a Time, so std keeps their text.
func withTables(base []row, dir string) []row {
	seen := map[string]bool{}
	for _, r := range base {
		seen[fmt.Sprintf("%d\x00%s", r.oid, r.text)] = true
	}
	out := base
	for _, t := range textTables {
		for _, src := range srcsIn(dir, t.file, t.fn) {
			if strings.HasSuffix(src, " BC") || !fourDigitYear(src) {
				continue
			}
			for _, oid := range []int{1114, 1184} {
				k := fmt.Sprintf("%d\x00%s", oid, src)
				if seen[k] {
					continue
				}
				seen[k] = true
				out = append(out, row{oid: oid, text: src, test: t.fn})
			}
		}
	}
	return out
}

// fourDigitYear reports whether the table string's year field is four
// digits (RFC 3339's width).
func fourDigitYear(s string) bool {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i == 4 && i < len(s) && s[i] == '-'
}

// srcsIn is the first table of strings in a test function: each element of
// a []string range (the string), or the first field of each struct row.
func srcsIn(dir, file, fn string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	var out []string
	ast.Inspect(f, func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != fn || fd.Body == nil {
			return true
		}
		ast.Inspect(fd.Body, func(y ast.Node) bool {
			rs, ok := y.(*ast.RangeStmt)
			if !ok {
				return true
			}
			cl, ok := rs.X.(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, e := range cl.Elts {
				if row, ok := e.(*ast.CompositeLit); ok && len(row.Elts) > 0 {
					e = row.Elts[0]
				}
				if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					s, err := strconv.Unquote(lit.Value)
					if err == nil {
						out = append(out, s)
					}
				}
			}
			return false
		})
		return false
	})
	return out
}

// moduleDir is the pgx module's source directory, as the reference's
// go.mod pins it.
func moduleDir(root string) (string, error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/jackc/pgx/v5")
	cmd.Dir = filepath.Join(root, "internal", "goref", "pg")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list of github.com/jackc/pgx/v5: %v", err)
	}
	return filepath.Join(strings.TrimSpace(string(out)), "pgtype"), nil
}

// buildRef builds internal/goref/pg.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "pgtypetests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-pg")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "pg")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/pg: %v\n%s", err, out)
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
		fmt.Fprintln(os.Stderr, "pgtypetests:", err)
		os.Exit(1)
	}
}
