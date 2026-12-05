// The case kind of std/sqlite's reference program (task #1539, the port of
// the sqlite corpus fuzz's random cases, scripts/stdcorpus/sqliteoracle,
// whose code from text to run is copied here): the input is hex fields
// joined by commas: "q" (a query) or "e" (an exec), the statement, the
// number of setup statements, the setup statements, then the arguments
// as the corpus spells them (i:N, r:BITS, t:TEXT, b:HEX, n). The answer is
// the oracle's result for the case on a fresh in-memory database, as text
// (invalid UTF-8 as U+FFFD).

package main

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	sqlite3 "github.com/mattn/go-sqlite3"
)

// text is std's Str of SQLite text: invalid UTF-8 becomes U+FFFD (spec
// std 66), as strings.ToValidUTF8 replaces each bad run... per byte, as
// Xo's lossy conversion does.
func text(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && n == 1 {
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteString(s[:n])
		}
		s = s[n:]
	}
	return b.String()
}

// show is a column value as both sides print it: I:int, R:the float's
// bits as an Int, T:quoted text, B:hex bytes, N.
func show(v any) string {
	switch t := v.(type) {
	case nil:
		return "N"
	case int64:
		return "I:" + strconv.FormatInt(t, 10)
	case float64:
		return "R:" + strconv.FormatInt(int64(math.Float64bits(t)), 10)
	case string:
		return "T:" + strconv.Quote(text(t))
	case []byte:
		return "B:" + hex.EncodeToString(t)
	}
	return fmt.Sprintf("?%T", v)
}

// codeName is std/native/sqlite.xo's code_name.
func codeName(c int) string {
	names := map[int]string{1: "SQLITE_ERROR", 5: "SQLITE_BUSY", 6: "SQLITE_LOCKED", 7: "SQLITE_NOMEM", 8: "SQLITE_READONLY",
		9: "SQLITE_INTERRUPT", 10: "SQLITE_IOERR", 11: "SQLITE_CORRUPT", 13: "SQLITE_FULL", 14: "SQLITE_CANTOPEN",
		17: "SQLITE_SCHEMA", 18: "SQLITE_TOOBIG", 19: "SQLITE_CONSTRAINT", 20: "SQLITE_MISMATCH", 21: "SQLITE_MISUSE",
		23: "SQLITE_AUTH", 25: "SQLITE_RANGE", 26: "SQLITE_NOTADB", 517: "SQLITE_BUSY_SNAPSHOT", 261: "SQLITE_BUSY_RECOVERY"}
	if n, ok := names[c]; ok {
		return n
	}
	return "SQLITE_" + strconv.Itoa(c)
}

// errText is an error as std/sql's variant: spec std 66's mapping of
// SQLite's extended code and message.
func errText(err error) string {
	var e sqlite3.Error
	if !errors.As(err, &e) {
		return "err other " + err.Error()
	}
	msg := e.Error()
	switch int(e.ExtendedCode) {
	case 2067, 1555: // CONSTRAINT_UNIQUE, CONSTRAINT_PRIMARYKEY
		return "err constraint 23505 " + msg
	case 787:
		return "err constraint 23503 " + msg
	case 1299:
		return "err constraint 23502 " + msg
	case 275:
		return "err constraint 23514 " + msg
	}
	if strings.HasPrefix(msg, "no such table: ") {
		return "err notable " + strings.TrimPrefix(msg, "no such table: ")
	}
	if strings.HasSuffix(msg, ": syntax error") {
		return "err syntax " + strings.TrimSuffix(msg, ": syntax error")
	}
	if strings.HasPrefix(msg, "incomplete input") {
		return "err syntax " + msg
	}
	return "err server " + codeName(int(e.ExtendedCode)) + " " + msg
}

// arg is a case's argument as the corpus spells it and as Go binds it.
type arg struct {
	spell string
	v     any
}

type kase struct {
	setup []string
	query bool
	stmt  string
	args  []arg
}

func run(db *sql.DB, k kase) string {
	for _, s := range k.setup {
		if _, err := db.Exec(s); err != nil {
			return "setup " + errText(err)
		}
	}
	vs := make([]any, len(k.args))
	for i, a := range k.args {
		vs[i] = a.v
	}
	if !k.query {
		r, err := db.Exec(k.stmt, vs...)
		if err != nil {
			return errText(err)
		}
		n, _ := r.RowsAffected()
		id, _ := r.LastInsertId()
		return fmt.Sprintf("exec %d %d", n, id)
	}
	rows, err := db.Query(k.stmt, vs...)
	if err != nil {
		return errText(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []string
	for rows.Next() {
		cells := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range cells {
			ptrs[i] = &cells[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return "scan " + err.Error()
		}
		var cs []string
		for _, c := range cells {
			cs = append(cs, show(c))
		}
		out = append(out, "("+strings.Join(cs, ",")+")")
	}
	if err := rows.Err(); err != nil {
		return errText(err)
	}
	return "rows " + strings.Join(out, " ")
}

// parseArg is an argument from its spelling.
func parseArg(s string) (arg, bool) {
	if s == "n" {
		return an(), true
	}
	if len(s) < 2 {
		return arg{}, false
	}
	v := s[2:]
	switch s[:2] {
	case "i:":
		n, err := strconv.ParseInt(v, 10, 64)
		return ai(n), err == nil
	case "r:":
		n, err := strconv.ParseInt(v, 10, 64)
		return ar(math.Float64frombits(uint64(n))), err == nil
	case "t:":
		return at(v), true
	case "b:":
		b, err := hex.DecodeString(v)
		return ab(b), err == nil
	}
	return arg{}, false
}

func ai(n int64) arg   { return arg{"i:" + strconv.FormatInt(n, 10), n} }
func ar(f float64) arg { return arg{"r:" + strconv.FormatInt(int64(math.Float64bits(f)), 10), f} }
func at(s string) arg  { return arg{"t:" + s, s} }
func ab(b []byte) arg  { return arg{"b:" + hex.EncodeToString(b), b} }
func an() arg          { return arg{"n", nil} }

// caseAnswer runs one case (the input's fields, decoded).
func caseAnswer(v []string) (string, bool) {
	if len(v) < 3 {
		return "", false
	}
	ns, err := strconv.Atoi(v[2])
	if err != nil || ns < 0 || 3+ns > len(v) {
		return "", false
	}
	k := kase{query: v[0] == "q", stmt: v[1], setup: v[3 : 3+ns]}
	for _, s := range v[3+ns:] {
		a, ok := parseArg(s)
		if !ok {
			return "", false
		}
		k.args = append(k.args, a)
	}
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return "", false
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	return text(run(db, k)), true
}
