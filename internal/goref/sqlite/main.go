// Command sqlite is std/sqlite's reference program (decision 0764 item 7,
// task #1366): each `ID KIND HEX` line in, mattn/go-sqlite3 v1.14.53's
// answer out as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - dsn: the input is a DSN for an in memory database, opened by
//     mattn's driver: "err" when the open fails, else "ok" and one line per
//     PRAGMA the driver may set (PRAGMAS, read back from the connection,
//     `name=value`) and `begin=` the statement a transaction starts with
//     (the connection's txlock).
package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"reflect"
	"strings"
	"unsafe"

	sqlite3 "github.com/mattn/go-sqlite3"
)

// PRAGMAS are the PRAGMAs mattn's DSN keys set that read back
// (case_sensitive_like does not).
var PRAGMAS = []string{"busy_timeout", "auto_vacuum", "cache_size", "defer_foreign_keys", "foreign_keys", "ignore_check_constraints", "journal_mode", "locking_mode", "query_only", "recursive_triggers", "secure_delete", "synchronous", "writable_schema"}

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
		if err != nil || f[1] != "dsn" {
			fmt.Fprintf(os.Stderr, "sqlite: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(string(in)))))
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
