// Command sqlitegotests writes the corpus that runs go-sqlite3's unit
// tests through std/sqlite (task #1745): each case's DSN or statement,
// and mattn/go-sqlite3's answer through internal/goref/sqlite. The corpus
// is internal/stdtest/testdata/corpus/sqlitegotests, which TestStdCorpora
// runs on every backend that links SQLite.
//
//	go run ./scripts/sqlitegotests          # print the corpus
//	go run ./scripts/sqlitegotests -write   # write it
//
// The tests ported here, as an operation both sides answer the same way:
//
//	TestOpen                          _txlock values (5 cases)
//	TestOpenWithVFS                   an unknown vfs
//	TestVersion                       SQLite's x.y.z
//	TestExtendedErrorCodes_Unique     the constraint SQLSTATEs
//	TestExtendedErrorCodes_ForeignKey
//	TestExtendedErrorCodes_NotNull
//	TestNotEnoughArgsErrorMessage     exec and query with too few args
//	TestExecWithoutArgsStopsAtMissingArgs
//	TestQueryCommentOnly              five comment-only queries
//
// The error classes are std/sql's variants (Param, Conn, Server), so the
// oracle classifies mattn's errors the same way; a constraint answer is
// the SQLSTATE std/sqlite reports.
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
	cite, kind, arg string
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
	// mattn's TestOpen: every _txlock value it accepts, and the one it
	// refuses
	for _, arg := range []string{
		":memory:",
		":memory:?_txlock=immediate",
		":memory:?_txlock=deferred",
		":memory:?_txlock=exclusive",
		":memory:?_txlock=bogus",
	} {
		add("TestOpen", "open", arg)
	}
	add("TestOpenWithVFS", "open", ":memory:?vfs=hello")
	add("TestVersion", "version", "")
	add("TestExtendedErrorCodes_Unique", "constraint", "unique")
	add("TestExtendedErrorCodes_ForeignKey", "constraint", "fk")
	add("TestExtendedErrorCodes_NotNull", "constraint", "notnull")
	add("TestNotEnoughArgsErrorMessage", "missingargs", "")
	add("TestExecWithoutArgsStopsAtMissingArgs", "stopmissing", "")
	add("TestQueryCommentOnly", "comment", "")
	ref, err := buildRef(root)
	check(err)
	args := make([]string, len(rows))
	for i, r := range rows {
		args[i] = r.kind + "\n" + r.arg
	}
	answers, err := ask(ref, args)
	check(err)
	out := corpus(rows, answers)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "sqlitegotests", "sqlitegotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "sqlitegotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// cited is the reason for each test the corpus does not run, naming the
// piece of go-sqlite3's API std/sqlite does not have.
var cited = []struct {
	why   string
	tests []string
}{
	{
		"no online backup API (a documented departure): a VACUUM INTO through Db.exec takes a one-shot snapshot of a live database",
		[]string{"TestBackupStepByStep", "TestBackupAllRemainingPages", "TestBackupError"},
	},
	{
		"no Deserialize (a documented departure): Serialize is a VACUUM INTO snapshot's file read back",
		[]string{"TestSerializeDeserialize"},
	},
	{
		"no sqlite3_interrupt: std's cancellation points are waits that return Canceled, a running step is not interrupted",
		[]string{"TestRowsContextCancelDuringStep", "TestRowsContextCancelAndClose",
			"TestExecContextCancel", "TestQueryRowContextCancel",
			"TestQueryRowContextCancelParallel", "TestBeginTxCancel"},
	},
	{
		"no LoadExtension or Extensions API",
		[]string{"TestExtensionsError", "TestLoadExtensionError"},
	},
	{
		"no CreateModule or VTab API",
		[]string{"TestVTabDestroyErrorThenClose", "TestCreateModule", "TestCreateModuleEponymousOnly"},
	},
	{
		"no Stmt.Readonly: the driver reads sqlite3_stmt_readonly internally for a transaction's first write",
		[]string{"TestStmtReadonly"},
	},
	{
		"no driver-level NamedValue or generic binding: sql.Stmt binds sql.SqlValue arguments and a named placeholder is Param",
		[]string{"TestRowsStepValues"},
	},
	{
		"an unsupported Go type cannot bind: sql.SqlValue is a closed enum, so every value binds as its own storage class",
		[]string{"TestBindErrorPaths"},
	},
	{
		"no connection handle to call after close: a Db's calls after close return Closed",
		[]string{"TestConnMethodsAfterClose"},
	},
	{
		"a file database needs a real Fs: a corpus test's Fs is the sandbox's, while the SQLite library opens the host path; std/sqlite_test.xo's sub Fs and read only Fs test covers both, under --real",
		[]string{"TestOpenNoCreate", "TestReadonly"},
	},
	{
		"an failed open is Conn or Server with PgError.system_errno, not Go's error type: std/sqlite_test.xo's read-only open of a missing file covers TestError_SystemErrno",
		[]string{"TestError_SystemErrno"},
	},
}

// corpus renders the generated Xo test file.
func corpus(rows []row, want []string) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/sqlitegotests from mattn/go-sqlite3's unit\n")
	b.WriteString("// tests (v1.14.53; MIT, Copyright (c) 2014 Yasuhiro Matsumoto; task\n")
	b.WriteString("// #1745): each case's DSN or statement, and mattn's answer through\n")
	b.WriteString("// internal/goref/sqlite, against std/sqlite. Each case carries its Go\n")
	b.WriteString("// test: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with the API std/sqlite does not have:\n")
	for _, c := range cited {
		for _, line := range wrap("//   ", "//     ", strings.Join(c.tests, ", ")+":", 78) {
			b.WriteString(line + "\n")
		}
		for _, line := range wrap("//     ", "//     ", c.why, 78) {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("// Do not edit: regenerate with go run ./scripts/sqlitegotests -write\n")
	b.WriteString("\nuse std/sql\nuse std/sqlite\n\n")
	b.WriteString("/// (the Go test, the kind, the operand, mattn's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for i, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(want[i]))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: run each scenario through std/sqlite and
// answer in mattn's words.
const machinery = `test "std/sqlite answers go-sqlite3's unit tests as mattn does (task #1745)" {
  let d = sqlite.driver(os.fs)
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in CASES {
    let got = match kind {
      "open" => match sql.open_driver(os.net, d, arg) {
        Ok(_) => "ok"
        Err(e) => "err " + match e {
          Param(_) => "param"
          Conn(_) => "conn"
          Server(_) => "server"
          _ => "other"
        }
      }
      "version" => sqlite.version()
      "missingargs" => {
        let db = sql.open_driver(os.net, d, ":memory:") ?? e => fault(e.display())
        let f = fn(r: Result[sql.ExecResult, sql.SqlErr]) -> Str {
          match r {
            Ok(_) => "ok"
            Err(_) => "err"
          }
        }
        let a = f(db.exec("SELECT ?; SELECT ?", [sql.str("hello")]))
        let b = f(db.exec("SELECT ?", []))
        let c = match db.query("SELECT ?; SELECT ?", [sql.str("hello")]) {
          Ok(_) => "ok"
          Err(_) => "err"
        }
        "${a} ${b} ${c}"
      }
      "stopmissing" => {
        let db = sql.open_driver(os.net, d, ":memory:") ?? e => fault(e.display())
        let _ = db.exec("CREATE TABLE t (x INTEGER)", []) ?? e => fault(e.display())
        match db.exec("INSERT INTO t VALUES (7); INSERT INTO t VALUES (?); INSERT INTO t VALUES (9)", []) {
          Ok(_) => fault("the exec without its argument succeeded")
          Err(_) => {}
        }
        match db.query("SELECT group_concat(coalesce(x, 'NULL')) FROM t", []) {
          Ok(rows) => match rows[0].values()[0] {
            Text(s) => s
            _ => "?"
          }
          Err(_) => "err select"
        }
      }
      "comment" => {
        let db = sql.open_driver(os.net, d, ":memory:") ?? e => fault(e.display())
        var out: List[Str] = []
        for q in ["", "   ", "-- comment", "---- comment\n", "/* block */"] {
          let qr = match db.query(q, []) {
            Ok(rows) => if rows.is_empty() { "noRows" } else { "rows" }
            Err(_) => "unexpected"
          }
          let n = match db.query(q, []) {
            Ok(rows) => "${rows.len()}"
            Err(_) => "-1"
          }
          let ex = match db.exec(q, []) {
            Ok(_) => "ok"
            Err(_) => "unexpected"
          }
          out.push("${qr} ${n} ${ex}")
        }
        out.join(" | ")
      }
      _ => {
        // constraint: the SQLSTATE std/sqlite reports for the violation
        let db = sql.open_driver(os.net, d, ":memory:") ?? e => fault(e.display())
        let _ = db.exec("PRAGMA foreign_keys=ON", []) ?? e => fault(e.display())
        let _ = db.exec("CREATE TABLE p (id INTEGER PRIMARY KEY)", []) ?? e => fault(e.display())
        let _ = db.exec("CREATE TABLE c (id INTEGER PRIMARY KEY, pid INTEGER NOT NULL REFERENCES p(id), u TEXT UNIQUE, n TEXT NOT NULL)", []) ?? e => fault(e.display())
        let _ = db.exec("INSERT INTO p VALUES (1)", []) ?? e => fault(e.display())
        let _ = db.exec("INSERT INTO c VALUES (1, 1, 'a', 'x')", []) ?? e => fault(e.display())
        let q = match arg {
          "unique" => "INSERT INTO c VALUES (2, 1, 'a', 'x')"
          "fk" => "INSERT INTO c VALUES (2, 9, 'b', 'x')"
          _ => "INSERT INTO c VALUES (2, 1, 'c', NULL)"
        }
        match db.exec(q, []) {
          Ok(_) => "unexpected"
          Err(Constraint(_, code, _)) => code
          Err(_) => "unexpected"
        }
      }
    }
    if got != want {
      bad.push("go: ${gtest}: ${kind} ${arg}: got ${got} want ${want}")
    }
    // the negative control: a want with a byte appended must not match
    if want + "!" == got {
      bad.push("go: ${gtest}: ${kind} ${arg}: a corrupted answer passed")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
  }
}
`

// wrap splits s into lines no wider than width, with first and cont as
// each line's prefix (cont for the lines after the first).
func wrap(first, cont, s string, width int) []string {
	var out []string
	prefix := first
	line := prefix
	for _, w := range strings.Fields(s) {
		if len(line)+1+len(w) > width && len(line) > len(prefix) {
			out = append(out, line)
			prefix = cont
			line = prefix
		}
		if len(line) > len(prefix) {
			line += " "
		}
		line += w
	}
	out = append(out, line)
	return out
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
		fmt.Fprintln(os.Stderr, "sqlitegotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/sqlite and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "sqlitegotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-sqlite")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "sqlite")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/sqlite: %v\n%s", err, out)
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
		return nil, fmt.Errorf("goref/sqlite: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/sqlite: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/sqlite: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/sqlite: bad hex %q", f[1])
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
