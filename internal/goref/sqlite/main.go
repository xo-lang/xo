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
		ok := err == nil && (f[1] == "dsn" || f[1] == "case" || f[1] == "time" || f[1] == "types")
		var a string
		if ok && f[1] == "dsn" {
			a = answer(string(in))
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
