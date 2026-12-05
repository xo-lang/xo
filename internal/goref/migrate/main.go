// Command migrate is std/migrate's reference (decision 0764 item 7, task
// #1441): each `ID KIND HEX` line in, pressly/goose v3.27.3's sqlparser
// (copied) and NumericComponent's answer out. Kinds:
//
//   - parse: the migration file's text, "err", or "ok" and the transaction
//     mode (0 or 1), the Up statements and the Down statements, each list
//     the statements joined by a NUL byte and hex encoded ("-" when empty);
//   - version: a file name, goose's NumericComponent version, 0 when it has
//     none.
//
// ENVSUB lines read this process's environment; the test passes the same
// keys in the environment it hands std/migrate.parse.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"migrate/sqlparser"
)

// The environment the property's migrations expand from (ENV is also in
// the test).
var ENV = map[string]string{"XO_MF_A": "alpha", "XO_MF_B": "b$x", "XO_MF_EMPTY": ""}

func hexJoin(ss []string) string {
	if len(ss) == 0 {
		return "-"
	}
	return hex.EncodeToString([]byte(strings.Join(ss, "\x00")))
}

// numericComponent is goose v3.27.3's NumericComponent (migration.go),
// copied to keep goose's database drivers out of this module. Copyright
// (c) 2012 Liam Staskawicz, MIT license.
func numericComponent(filename string) (int64, error) {
	base := filepath.Base(filename)
	if ext := filepath.Ext(base); ext != ".go" && ext != ".sql" {
		return 0, fmt.Errorf("migration file does not have .sql or .go file extension")
	}
	before, _, ok := strings.Cut(base, "_")
	if !ok {
		return 0, fmt.Errorf("no filename separator '_' found")
	}
	n, err := strconv.ParseInt(before, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse version from migration file: %s: %w", base, err)
	}
	if n < 1 {
		return 0, fmt.Errorf("migration version must be greater than zero")
	}
	return n, nil
}

func answer(kind string, in []byte) (string, bool) {
	src := string(in)
	switch kind {
	case "parse":
		up, tx, err := sqlparser.ParseSQLMigration(strings.NewReader(src), sqlparser.DirectionUp, false)
		if err != nil {
			return "err", true
		}
		down, _, err := sqlparser.ParseSQLMigration(strings.NewReader(src), sqlparser.DirectionDown, false)
		if err != nil {
			return "err", true
		}
		t := "0"
		if tx {
			t = "1"
		}
		return "ok " + t + " " + hexJoin(up) + " " + hexJoin(down), true
	case "version":
		if v, err := numericComponent(src); err == nil && filepath.Ext(src) == ".sql" {
			return strconv.FormatInt(v, 10), true
		}
		return "0", true
	}
	return "", false
}

func main() {
	for k, v := range ENV {
		os.Setenv(k, v)
	}
	os.Unsetenv("XO_MF_MISSING")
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
		b, err := hex.DecodeString(h)
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "migrate: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
