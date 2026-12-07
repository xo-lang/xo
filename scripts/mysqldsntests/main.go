// Command mysqldsntests writes the corpus of std/sql's MySQL driver DSN
// parity with go-sql-driver/mysql v1.10.1 (task #1645): the inputs of
// dsn_test.go's testDSNs, TestDSNParserInvalid's invalidDSNs and
// TestDSNUnsafeCollation's DSNs, each answer asked of Go through
// internal/goref/mysql (kind dsn).
//
//	stdout                # print the corpus file
//	go run ./scripts/mysqldsntests -write   # write it
//
// Rows are skipped, with their reasons:
//
//	loc=Local                           std/sql refuses a local zone
//	allowOldPasswords=true              std/sql refuses the option
//	allowAllFiles, checkConnLiveness,
//	allowFallbackToPlaintext            go-sql-driver options std/sql does
//	                                    not declare
//	@protocol(...)                      std/sql dials tcp and unix only; Go
//	                                    passes any network name to net.Dial
//	""                                  Go accepts an empty DSN as the
//	                                    defaults; std/sql needs the slash
//	%2F in the database name            go-sql-driver unescapes it; std/sql
//	                                    keeps the text as written (gap)
//	gbk_chinese_ci, ascii_bin,
//	latin1_german1_ci collations        std/sql's collation table is
//	                                    partial (gap)
//
// The answer compares only the fields both declare: tls (std/sql's default
// is verified TLS where go-sql-driver's is none), charset and collation
// (go-sql-driver exports no collation id), compress and timeTruncate
// (unexported on its Config).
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

type row struct{ dsn, want string }

func main() {
	write := flag.Bool("write", false, "write the corpus file")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	dir, err := moduleDir(root)
	check(err)
	ref, err := buildRef(root)
	check(err)
	defer os.RemoveAll(filepath.Dir(ref))

	file := filepath.Join(dir, "dsn_test.go")
	dsns := packageStrings(file, "testDSNs")
	dsns = append(dsns, localStrings(file, "TestDSNParserInvalid", "invalidDSNs")...)
	dsns = append(dsns, callStrings(file, "TestDSNUnsafeCollation", "ParseDSN")...)
	var rows []row
	for _, d := range dsns {
		if skip(d) {
			continue
		}
		rows = append(rows, row{dsn: d})
	}
	answers := ask(ref, rows)
	for i := range rows {
		if answers[i] == "" {
			check(fmt.Errorf("%q: no answer", rows[i].dsn))
		}
		rows[i].want = answers[i]
	}
	out := render(rows)
	if *write {
		p := filepath.Join(root, "std", "native", "llrt", "mysql_test.xo")
		src, err := os.ReadFile(p)
		check(err)
		s2, err := replaceBlock(string(src), out)
		check(err)
		check(os.WriteFile(p, []byte(s2), 0o644))
		fmt.Fprintf(os.Stderr, "mysqldsntests: wrote %s (%d rows)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// skip names the rows std/sql's documented DSN differs on.
func skip(d string) bool {
	if d == "" || strings.Contains(d, "%2F") || strings.Contains(d, "@protocol(") {
		return true
	}
	for _, k := range []string{"loc=Local", "allowOldPasswords", "allowAllFiles", "checkConnLiveness",
		"allowFallbackToPlaintext", "collation=gbk", "collation=ascii_bin", "collation=latin1_german1_ci"} {
		if strings.Contains(d, k) {
			return true
		}
	}
	return false
}

// ask runs the reference once over every row.
func ask(ref string, rows []row) []string {
	cmd := exec.Command(ref)
	var in, out, errb bytes.Buffer
	for _, r := range rows {
		b, err := json.Marshal([]string{r.dsn})
		check(err)
		fmt.Fprintf(&in, "0 dsn %s\n", hex.EncodeToString(b))
	}
	cmd.Stdin = &in
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		check(fmt.Errorf("the reference: %v\n%s", err, errb.String()))
	}
	answers := make([]string, len(rows))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	i := 0
	for sc.Scan() && i < len(rows) {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			break
		}
		answers[i] = string(b)
		i++
	}
	return answers
}

// packageStrings reads the first string field of each row of a
// package-level table.
func packageStrings(path, name string) []string {
	var out []string
	rowsOf(path, name, func(r *ast.CompositeLit) {
		if len(r.Elts) > 0 {
			if s, ok := strLit(r.Elts[0]); ok {
				out = append(out, s)
			}
		}
	})
	return out
}

// localStrings reads a function-local table of strings.
func localStrings(path, fnName, name string) []string {
	var out []string
	ast.Inspect(parse(path), func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != fnName {
			return true
		}
		ast.Inspect(fd.Body, func(y ast.Node) bool {
			as, ok := y.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
				return true
			}
			id, ok := as.Lhs[0].(*ast.Ident)
			if !ok || id.Name != name {
				return true
			}
			cl, ok := as.Rhs[0].(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, e := range cl.Elts {
				if s, ok := strLit(e); ok {
					out = append(out, s)
				}
			}
			return false
		})
		return false
	})
	return out
}

// callStrings reads every string literal passed to fnName inside fnName's
// function.
func callStrings(path, fnName, call string) []string {
	var out []string
	ast.Inspect(parse(path), func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != fnName {
			return true
		}
		ast.Inspect(fd.Body, func(y ast.Node) bool {
			ce, ok := y.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := ce.Fun.(*ast.Ident); ok && id.Name == call {
				for _, a := range ce.Args {
					if s, ok := strLit(a); ok {
						out = append(out, s)
					}
				}
			}
			return true
		})
		return false
	})
	return out
}

// rowsOf calls fn for each row of the package var.
func rowsOf(path, name string, fn func(*ast.CompositeLit)) {
	ast.Inspect(parse(path), func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range cl.Elts {
			if r, ok := e.(*ast.CompositeLit); ok {
				fn(r)
			}
		}
		return false
	})
}

func parse(path string) *ast.File {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	check(err)
	return f
}

// strLit evaluates a string literal.
func strLit(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// render is the corpus file.
func render(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/mysqldsntests from go-sql-driver/mysql v1.10.1's\n")
	b.WriteString("// dsn_test.go (MIT): testDSNs, TestDSNParserInvalid's invalidDSNs and\n")
	b.WriteString("// TestDSNUnsafeCollation's DSNs, each answer asked of Go through\n")
	b.WriteString("// internal/goref/mysql (kind dsn). Skipped, with reasons: loc=Local\n")
	b.WriteString("// (std/sql refuses a local zone), allowOldPasswords (refused), and the\n")
	b.WriteString("// go-sql-driver options std/sql does not declare (allowAllFiles,\n")
	b.WriteString("// checkConnLiveness, allowFallbackToPlaintext). The answer compares\n")
	b.WriteString("// only the fields both declare: not tls (std/sql defaults to verified\n")
	b.WriteString("// TLS), not charset or collation (go-sql-driver exports no collation\n")
	b.WriteString("// id), not compress or timeTruncate (unexported on its Config).\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/mysqldsntests -write\n")
	b.WriteString("/// go: TestDSNParser\n/// go: TestDSNParserInvalid\n/// go: TestDSNUnsafeCollation\n")
	b.WriteString("const MYSQL_DSN: List[(Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t(%s, %s),\n", xoStr(r.dsn), xoStr(r.want))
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

// interp is the corpus test.
const interp = `/// The Config as the reference renders it (the shared fields).
fn dsn_text(c: Config) -> Str {
  var attrs: List[Str] = []
  for (k, v) in c.attrs {
    attrs.push("${k}:${v}")
  }
  var vars: List[Str] = []
  for (k, v) in c.vars {
    vars.push("${k}=${v}")
  }
  [
    c.user, c.password, c.net, c.addr, c.database,
    "${c.parse_time}", c.loc,
    "${c.allow_native}", "${c.allow_cleartext}", c.server_pub_key,
    "${c.multi_statements}", "${c.interpolate}",
    "${c.client_found_rows}", "${c.columns_with_alias}", "${c.reject_read_only}",
    "${c.max_allowed_packet}",
    "${c.dial_timeout.nanos()}", "${c.read_timeout.nanos()}", "${c.write_timeout.nanos()}",
    attrs.sort().join(","), vars.sort().join(","),
  ].join("|")
}

test "go-sql-driver's DSN tables answer as its config does (task #1645)" {
  var bad: List[Str] = []
  for (dsn, want) in MYSQL_DSN {
    let got = match config(dsn) {
      Ok(c) => "ok " + dsn_text(c)
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("dsn ${dsn.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${MYSQL_DSN.len()} cases differ, first: ${bad[0]}")
  }
}
`

// begin and end mark the generated block in mysql_test.xo.
const (
	begin = "// BEGIN GENERATED scripts/mysqldsntests: go-sql-driver/mysql v1.10.1's DSN tables"
	end   = "// END GENERATED scripts/mysqldsntests"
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

// moduleDir is the pinned mysql module's directory.
func moduleDir(root string) (string, error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/go-sql-driver/mysql")
	cmd.Dir = filepath.Join(root, "internal", "goref", "mysql")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list of github.com/go-sql-driver/mysql: %v", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// buildRef builds internal/goref/mysql.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "mysqldsntests-ref-")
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
		fmt.Fprintln(os.Stderr, "mysqldsntests:", err)
		os.Exit(1)
	}
}
