// Command sqlite is std/sqlite's reference program (decision 0764 item 7,
// task #1366): each `ID KIND HEX` line in, mattn/go-sqlite3 v1.14.53's
// answer out as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - dsn: the input is a DSN for an in memory database, opened by
//     mattn's driver: "err" when the open fails, else "ok" and one line per
//     PRAGMA the driver may set (PRAGMAS, read back from the connection,
//     `name=value`) and `begin=` the statement a transaction starts with
//     (the connection's txlock).
//   - case: a statement on a fresh in-memory database after its setup
//     statements (cases.go, task #1539).
package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unsafe"

	sqlite3 "github.com/mattn/go-sqlite3"
)

// PRAGMAS are the PRAGMAs mattn's DSN keys set that read back
// (case_sensitive_like does not).
var PRAGMAS = []string{"busy_timeout", "auto_vacuum", "cache_size", "defer_foreign_keys", "foreign_keys", "ignore_check_constraints", "journal_mode", "locking_mode", "query_only", "recursive_triggers", "secure_delete", "synchronous", "writable_schema"}

// answerTime is kind time: mattn's TestTimestamp procedure (task #1645):
// a JSON array of ["at"|"int"|"text", value] rows is inserted into a
// TIMESTAMP and a DATETIME column of a fresh in-memory database, read
// back by the driver, and each pair rendered as RFC 3339 (the instant
// and its zone: the location the driver scans back).
func answerTime(b []byte) (string, bool) {
	var rows [][2]string
	if err := json.Unmarshal(b, &rows); err != nil {
		return "err json", false
	}
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "err open", false
	}
	defer db.Close()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, "CREATE TABLE foo(id INTEGER, ts TIMESTAMP, dt DATETIME)"); err != nil {
		return "err create", false
	}
	for k, r := range rows {
		var v any
		switch r[0] {
		case "at":
			t, err := time.Parse(time.RFC3339Nano, r[1])
			if err != nil {
				return "err at", false
			}
			v = t
		case "int":
			n, err := strconv.ParseInt(r[1], 10, 64)
			if err != nil {
				return "err int", false
			}
			v = n
		case "text":
			v = r[1]
		default:
			return "err kind", false
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO foo(id, ts, dt) VALUES(?, ?, ?)", k, v, v); err != nil {
			return "err insert " + err.Error(), false
		}
	}
	rws, err := db.QueryContext(ctx, "SELECT id, ts, dt FROM foo ORDER BY id ASC")
	if err != nil {
		return "err select", false
	}
	defer rws.Close()
	var sb strings.Builder
	for rws.Next() {
		var id int
		var ts, dt time.Time
		if err := rws.Scan(&id, &ts, &dt); err != nil {
			return "err scan " + err.Error(), false
		}
		fmt.Fprintf(&sb, "%d %s %s\n", id, ts.Format(time.RFC3339Nano), dt.Format(time.RFC3339Nano))
	}
	return sb.String(), true
}

// answerTypes is kind types: the storage-class and boolean conversions of
// mattn's TestBooleanRoundtrip, TestBoolean, TestFloat32 and TestNull
// (task #1645): a fixed table and inserts, then the columns and literal
// selects, each value rendered as its storage class: null, int:N, real:N,
// text:S or blob:hex.
func answerTypes() string {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "err open"
	}
	defer db.Close()
	ctx := context.Background()
	stmts := []string{
		"CREATE TABLE foo(id INTEGER, b BOOLEAN, t TEXT, r REAL, bl BLOB, n)",
		"INSERT INTO foo(id, b, t, r, bl, n) VALUES (1, ?, ?, ?, ?, NULL)",
		"INSERT INTO foo(id, b, t, r, bl, n) VALUES (2, ?, ?, ?, ?, ?)",
		"INSERT INTO foo(id, b, t, r, bl, n) VALUES (3, ?, ?, ?, ?, ?)",
	}
	if _, err := db.ExecContext(ctx, stmts[0]); err != nil {
		return "err create " + err.Error()
	}
	if _, err := db.ExecContext(ctx, stmts[1], true, "x", 3.141592, []byte{0x00, 0xff}); err != nil {
		return "err insert " + err.Error()
	}
	if _, err := db.ExecContext(ctx, stmts[2], false, "", 0.0, []byte{}, "nonsense"); err != nil {
		return "err insert " + err.Error()
	}
	// TestNilAndEmptyBytes and TestInsertNilByteSlice: a nil blob is NULL;
	// TestStringContainingZero: a text with a NUL byte keeps it
	if _, err := db.ExecContext(ctx, stmts[3], nil, "a\x00b", nil, nil, nil); err != nil {
		return "err insert " + err.Error()
	}
	var sb strings.Builder
	qs := []string{
		"SELECT id, b, t, r, bl, n FROM foo ORDER BY id",
		"SELECT 3.141592",
		"SELECT 7",
		"SELECT 'abc'",
		"SELECT x'ff'",
		"SELECT NULL",
		"SELECT 1=1",
		"SELECT bl FROM foo WHERE id = 3",
		"SELECT t FROM foo WHERE id = 3",
		"SELECT x''",
	}
	for _, q := range qs {
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			return "err query " + err.Error()
		}
		var vals []string
		for rows.Next() {
			cols, err := rows.Columns()
			if err != nil {
				return "err columns " + err.Error()
			}
			dest := make([]any, len(cols))
			ptr := make([]any, len(cols))
			for i := range dest {
				ptr[i] = &dest[i]
			}
			if err := rows.Scan(ptr...); err != nil {
				return "err scan " + err.Error()
			}
			for _, v := range dest {
				vals = append(vals, renderAny(v))
			}
		}
		rows.Close()
		fmt.Fprintf(&sb, "%s -> %s\n", q, strings.Join(vals, ","))
	}
	return sb.String()
}

// renderAny is one scanned driver value as its storage class.
func renderAny(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "bool:true"
		}
		return "bool:false"
	case int64:
		return "int:" + strconv.FormatInt(x, 10)
	case float64:
		return "real:" + strconv.FormatFloat(x, 'g', -1, 64)
	case string:
		return "text:" + x
	case []byte:
		return "blob:" + hex.EncodeToString(x)
	default:
		return fmt.Sprintf("other:%T", v)
	}
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		in, err := hex.DecodeString(h)
		ok := err == nil && (f[1] == "dsn" || f[1] == "case" || f[1] == "time" || f[1] == "types" ||
			f[1] == "open" || f[1] == "readonly" || f[1] == "version" || f[1] == "missingargs" ||
			f[1] == "stopmissing" || f[1] == "comment" || f[1] == "constraint")
		var a string
		if ok && f[1] == "dsn" {
			a = answer(string(in))
		} else if ok && f[1] == "open" {
			a = answerOpen(string(in))
		} else if ok && f[1] == "readonly" {
			a = answerReadonly()
		} else if ok && f[1] == "version" {
			v, _, _ := sqlite3.Version()
			a = v
		} else if ok && f[1] == "missingargs" {
			a = answerMissingArgs()
		} else if ok && f[1] == "stopmissing" {
			a = answerStopMissing()
		} else if ok && f[1] == "comment" {
			a = answerComment()
		} else if ok && f[1] == "constraint" {
			a = answerConstraint(string(in))
		} else if ok && f[1] == "time" {
			a, ok = answerTime(in)
		} else if ok && f[1] == "types" {
			a = answerTypes()
		} else if ok {
			var v []string
			for _, x := range strings.Split(string(in), ",") {
				b, err := hex.DecodeString(x)
				ok = ok && err == nil
				v = append(v, string(b))
			}
			if ok {
				a, ok = caseAnswer(v)
			}
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "sqlite: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

// classify maps a mattn open error to the class the parity corpus uses
// (std/sql's variants: Param, Conn, Server).
func classify(err error) string {
	s := err.Error()
	switch {
	case strings.Contains(s, "_txlock"):
		return "param"
	case strings.Contains(s, "no such vfs"), strings.Contains(s, "unable to open"), strings.Contains(s, "no such file"):
		return "conn"
	}
	return "server"
}

// answerOpen is kind open: open and ping a DSN, "ok" or "err <class>".
func answerOpen(dsn string) string {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return "err " + classify(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return "err " + classify(err)
	}
	return "ok"
}

// answerReadonly is kind readonly: a table written by one connection, then
// an insert and a select through a mode=ro connection.
func answerReadonly() string {
	dir, err := os.MkdirTemp("", "sqlitegotests-")
	if err != nil {
		return "err temp"
	}
	defer os.RemoveAll(dir)
	name := filepath.Join(dir, "ro.db")
	db, err := sql.Open("sqlite3", "file:"+name)
	if err != nil {
		return "err open"
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE t (x INT)"); err != nil {
		return "err create " + err.Error()
	}
	if _, err := db.Exec("INSERT INTO t VALUES (1)"); err != nil {
		return "err insert " + err.Error()
	}
	ro, err := sql.Open("sqlite3", "file:"+name+"?mode=ro")
	if err != nil {
		return "err ro open"
	}
	defer ro.Close()
	ins := "ok"
	if _, err := ro.Exec("INSERT INTO t VALUES (2)"); err != nil {
		if e, ok := err.(sqlite3.Error); ok && e.Code == sqlite3.ErrReadonly {
			ins = "err readonly"
		} else {
			ins = "err other"
		}
	}
	var n int
	if err := ro.QueryRow("SELECT count(*) FROM t").Scan(&n); err != nil {
		return ins + " err select"
	}
	return fmt.Sprintf("%s %d", ins, n)
}

// answerMissingArgs is kind missingargs: exec and query with fewer
// arguments than the placeholders (mattn's TestNotEnoughArgsErrorMessage).
func answerMissingArgs() string {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "err open"
	}
	defer db.Close()
	call := func(err error) string {
		if err != nil {
			return "err"
		}
		return "ok"
	}
	var out []string
	_, e1 := db.Exec("SELECT ?; SELECT ?", "hello")
	_, e2 := db.Exec("SELECT ?")
	_, e3 := db.Query("SELECT ?; SELECT ?", "hello")
	out = append(out, call(e1), call(e2), call(e3))
	return strings.Join(out, " ")
}

// answerStopMissing is kind stopmissing: a multi statement exec stops at
// the statement whose argument is missing (mattn's
// TestExecWithoutArgsStopsAtMissingArgs).
func answerStopMissing() string {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "err open"
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE t (x INTEGER)"); err != nil {
		return "err create"
	}
	if _, err := db.Exec("INSERT INTO t VALUES (7); INSERT INTO t VALUES (?); INSERT INTO t VALUES (9)"); err == nil {
		return "err no error"
	}
	var s string
	if err := db.QueryRow("SELECT group_concat(coalesce(x, 'NULL')) FROM t").Scan(&s); err != nil {
		return "err select"
	}
	return s
}

// answerComment is kind comment: each query that holds only comments
// returns no rows and no error (mattn's TestQueryCommentOnly).
func answerComment() string {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "err open"
	}
	defer db.Close()
	var out []string
	for _, q := range []string{"", "   ", "-- comment", "---- comment\n", "/* block */"} {
		var x int
		qr := "noRows"
		if err := db.QueryRow(q).Scan(&x); err != sql.ErrNoRows {
			qr = "unexpected"
		}
		n := -1
		if rows, err := db.Query(q); err == nil {
			n = 0
			if rows.Next() {
				n = 1
			}
			rows.Close()
		}
		ex := "ok"
		if _, err := db.Exec(q); err != nil {
			ex = "unexpected"
		}
		out = append(out, fmt.Sprintf("%s %d %s", qr, n, ex))
	}
	return strings.Join(out, " | ")
}

// answerConstraint is kind constraint: the SQLSTATE std/sqlite reports for
// mattn's extended constraint code (unique, fk or notnull).
func answerConstraint(kind string) string {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "err open"
	}
	defer db.Close()
	setup := []string{
		"PRAGMA foreign_keys=ON",
		"CREATE TABLE p (id INTEGER PRIMARY KEY)",
		"CREATE TABLE c (id INTEGER PRIMARY KEY, pid INTEGER NOT NULL REFERENCES p(id), u TEXT UNIQUE, n TEXT NOT NULL)",
		"INSERT INTO p VALUES (1)",
		"INSERT INTO c VALUES (1, 1, 'a', 'x')",
	}
	for _, s := range setup {
		if _, err := db.Exec(s); err != nil {
			return "err setup " + err.Error()
		}
	}
	var q string
	switch kind {
	case "unique":
		q = "INSERT INTO c VALUES (2, 1, 'a', 'x')"
	case "fk":
		q = "INSERT INTO c VALUES (2, 9, 'b', 'x')"
	case "notnull":
		q = "INSERT INTO c VALUES (2, 1, 'c', NULL)"
	default:
		return "bad kind"
	}
	_, err = db.Exec(q)
	e, ok := err.(sqlite3.Error)
	if !ok {
		return "unexpected"
	}
	switch e.ExtendedCode {
	case sqlite3.ErrConstraintUnique:
		return "23505"
	case sqlite3.ErrConstraintForeignKey:
		return "23503"
	case sqlite3.ErrConstraintNotNull:
		return "23502"
	}
	return "unexpected"
}

func answer(dsn string) string {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return "err"
	}
	defer db.Close()
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		return "err"
	}
	defer c.Close()
	var b strings.Builder
	b.WriteString("ok\n")
	for _, p := range PRAGMAS {
		var v any
		if err := c.QueryRowContext(ctx, "PRAGMA "+p).Scan(&v); err != nil {
			return "err pragma " + p
		}
		if bs, ok := v.([]byte); ok {
			v = string(bs)
		}
		fmt.Fprintf(&b, "%s=%v\n", p, v)
	}
	var txlock string
	c.Raw(func(dc any) error {
		f := reflect.ValueOf(dc.(*sqlite3.SQLiteConn)).Elem().FieldByName("txlock")
		txlock = reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().String()
		return nil
	})
	fmt.Fprintf(&b, "begin=%s\n", txlock)
	return b.String()
}
