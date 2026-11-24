package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
)

// The column types of the MySQL value cases, one table each (t0, t1, ...).
var myTypes = []string{"TINYINT", "SMALLINT", "INT", "BIGINT", "BIGINT UNSIGNED", "TINYINT UNSIGNED", "FLOAT", "DOUBLE",
	"DECIMAL(65,30)", "DECIMAL(10,2)", "BIT(1)", "BIT(64)", "CHAR(10)", "VARCHAR(300)", "TEXT", "BINARY(8)",
	"VARBINARY(300)", "BLOB", "JSON", "DATE", "DATETIME", "DATETIME(6)", "TIMESTAMP(6)", "TIME(6)", "YEAR",
	"ENUM('a','b','it''s')", "SET('x','y')", "MEDIUMBLOB", "TINYINT(1)", "VARCHAR(50) CHARACTER SET latin1"}

func myBinaryType(t string) bool {
	switch t {
	case "BINARY", "VARBINARY", "BLOB", "TINYBLOB", "MEDIUMBLOB", "LONGBLOB", "BIT", "GEOMETRY":
		return true
	}
	return false
}

// The DSN parameters of each mode; a case runs in one.
var myModes = []string{
	"parseTime=true",
	"parseTime=true&interpolateParams=true",
	"parseTime=true&interpolateParams=true&sql_mode=%27NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES%27",
	"parseTime=true&sql_mode=%27%27",
	"sql_mode=%27%27",
}

var myTexts = []string{"0", "-1", "123.456", "1e400", "-0.0", "99999999.995", "18446744073709551615", "18446744073709551616",
	"9223372036854775808", " 42", "0x10", "0000-00-00", "0000-00-00 00:00:00", "2024-02-30", "2024-02-29 23:59:59.9999995",
	"1000-01-01", "9999-12-31 23:59:59.999999", "0999-12-31", "838:59:59", "-838:59:59.000001", "839:00:00", "12:34:56.789",
	"{\"a\": 1, \"b\": [true, null]}", "[1, 2.50, \"x\"]", "not json", "\"str\"", "1e999", "a", "b", "it's", "x,y", "y,x", "c",
	"\\0", "\\'", "\\\\", "\\", "'", "''", "\\'; DROP TABLE t13; -- ", "' OR '1'='1", "\x00", "a\x00b", "\x1a", "\"",
	"%", "_", "?", "??", "/*", "*/", "-- ", "#", "😀", "𝄞 é 日本", "\U0010FFFF", strings.Repeat("y", 300), strings.Repeat("z", 301)}

func myArg(r *rand.Rand) (string, string) {
	switch r.IntN(11) {
	case 0, 1:
		if r.IntN(2) == 0 {
			return "int", canon(intEdges[r.IntN(len(intEdges))])
		}
		return "int", canon(int64(r.Uint64()) >> r.IntN(64))
	case 2:
		if r.IntN(3) > 0 {
			return "float", canon(floatEdges[r.IntN(len(floatEdges))])
		}
		f := math.Float64frombits(r.Uint64())
		if math.IsNaN(f) {
			f = 2.5
		}
		return "float", canon(f)
	case 3, 4:
		if r.IntN(3) > 0 {
			return "text", canon(myTexts[r.IntN(len(myTexts))])
		}
		return "text", canon(randText(r))
	case 5:
		n := []int{0, 1, 8, 9, 255, 300, 70000}[r.IntN(7)]
		return "blob", canon(randBytes(r, n))
	case 6:
		return "null", "N"
	case 7:
		return "bool", canon(r.IntN(2) == 0)
	case 8:
		return "nan", canon(math.NaN())
	}
	t := randTime(r)
	if r.IntN(2) == 0 {
		t = t.Truncate(time.Second)
	}
	return "time", canon(t)
}

func myGen(dir string, n int) {
	r := rand.New(rand.NewPCG(seed(), 3))
	var b strings.Builder
	for id := 1; id <= n; id++ {
		kind, arg := myArg(r)
		mode := r.IntN(len(myModes))
		if kind == "nan" {
			// a NaN DOUBLE parameter: what the server stores depends on
			// the NaN's payload (not compared); interpolated, spec 10.10
			// says Param
			mode = 1 + r.IntN(2)
		}
		fmt.Fprintf(&b, "%d %d %s %s %d\n", id, r.IntN(len(myTypes)), kind, arg, mode)
	}
	writeFile(dir+"/my_cases.txt", b.String())
}

type myCase struct {
	id, table int
	kind, arg string
	mode      int
}

func myCases(path string) []myCase {
	f, err := os.Open(path)
	if err != nil {
		die("%v", err)
	}
	defer f.Close()
	var cs []myCase
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<22)
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		cs = append(cs, myCase{atoi(p[0]), atoi(p[1]), p[2], p[3], atoi(p[4])})
	}
	return cs
}

func myErr(err error) string {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return fmt.Sprintf("err:%d", me.Number)
	}
	return "err:driver"
}

// myExpect: the canonical value spec 10.11 says Xo gives for what
// go-sql-driver read (v) from a column of database type dt; text is the
// server's CAST(c AS CHAR).
func myExpect(v any, dt string, text *string) string {
	switch x := v.(type) {
	case nil:
		return "N"
	case uint64:
		if x > math.MaxInt64 {
			return canon(strconv.FormatUint(x, 10))
		}
		return canon(int64(x))
	case float32:
		return canon(float64(x))
	case []byte:
		if myBinaryType(dt) {
			return canon(x)
		}
		if dt == "JSON" {
			return "J:" + canon(string(x))[2:]
		}
		return canon(string(x))
	case time.Time:
		// a zero date, or a year outside Time, stays the server's text
		if x.IsZero() || !inXoRange(x) {
			if text != nil {
				return canon(*text)
			}
			return "T:?"
		}
		return canon(x)
	}
	return canon(v)
}

func myOpen(dsn string) *sql.DB {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		die("open: %v", err)
	}
	return db
}

// myRun BASE CASES (BASE: user:pw@tcp(host:port)/): makes the databases
// xg (Go's) and xx (Xo's) with a table per type, runs every case on xg
// and prints the lines Xo must print for it.
func myRun(base, casesPath, _ string) {
	admin := myOpen(base + "?multiStatements=true")
	defer admin.Close()
	var sch strings.Builder
	sch.WriteString("DROP DATABASE IF EXISTS xg; DROP DATABASE IF EXISTS xx; CREATE DATABASE xg; CREATE DATABASE xx;")
	for _, d := range []string{"xg", "xx"} {
		for i, t := range myTypes {
			fmt.Fprintf(&sch, "CREATE TABLE %s.t%d (id INT PRIMARY KEY, c %s);", d, i, t)
		}
	}
	if _, err := admin.Exec(sch.String()); err != nil {
		die("schema: %v", err)
	}
	dbs := map[int]*sql.DB{}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, c := range myCases(casesPath) {
		db := dbs[c.mode]
		if db == nil {
			db = myOpen(base + "xg?tls=skip-verify&" + myModes[c.mode])
			db.SetMaxIdleConns(1)
			dbs[c.mode] = db
		}
		a := decode(c.arg)
		if f, ok := a.(float64); ok && (c.mode == 1 || c.mode == 2) && (math.IsNaN(f) || math.IsInf(f, 0)) {
			// spec 10.10: interpolated, NaN and the infinities are Param
			// (go-sql-driver writes NaN or +Inf into the text)
			fmt.Fprintf(w, "%d I err:Param\n%d T none\n%d B none\n", c.id, c.id, c.id)
			continue
		}
		_, err := db.Exec(fmt.Sprintf("INSERT INTO t%d (id, c) VALUES (?, ?)", c.table), c.id, a)
		if err != nil {
			fmt.Fprintf(w, "%d I %s\n", c.id, myErr(err))
		} else {
			fmt.Fprintf(w, "%d I ok\n", c.id)
		}
		var text *string
		db.QueryRow(fmt.Sprintf("SELECT CAST(c AS CHAR) FROM t%d WHERE id = %d", c.table, c.id)).Scan(&text)
		for _, proto := range []string{"T", "B"} {
			var rows *sql.Rows
			if proto == "T" {
				rows, err = db.Query(fmt.Sprintf("SELECT c FROM t%d WHERE id = %d", c.table, c.id))
			} else {
				rows, err = db.Query(fmt.Sprintf("SELECT c FROM t%d WHERE id = ?", c.table), c.id)
			}
			if err != nil {
				fmt.Fprintf(w, "%d %s %s\n", c.id, proto, myErr(err))
				continue
			}
			cts, _ := rows.ColumnTypes()
			got := "none"
			for rows.Next() {
				var v any
				if err := rows.Scan(&v); err != nil {
					got = myErr(err)
					break
				}
				got = myExpect(v, cts[0].DatabaseTypeName(), text)
			}
			if err := rows.Err(); err != nil {
				got = myErr(err)
			}
			rows.Close()
			fmt.Fprintf(w, "%d %s %s\n", c.id, proto, got)
		}
	}
}

// myDump BASE CASES DB: what the server stored for each case, by id.
func myDump(base, casesPath, dbName string) {
	db := myOpen(base + dbName + "?tls=skip-verify")
	defer db.Close()
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for i, t := range myTypes {
		expr := "HEX(CAST(c AS CHAR))"
		base := strings.Fields(strings.Split(t, "(")[0])[0]
		if myBinaryType(base) {
			expr = "HEX(c)"
		}
		rows, err := db.Query(fmt.Sprintf("SELECT id, c IS NULL, %s FROM t%d", expr, i))
		if err != nil {
			die("dump t%d: %v", i, err)
		}
		for rows.Next() {
			var id int
			var isNull bool
			var h *string
			rows.Scan(&id, &isNull, &h)
			s := "N"
			if !isNull && h != nil {
				s = *h
			}
			fmt.Fprintf(w, "%d S %s\n", id, s)
		}
		rows.Close()
	}
	_ = casesPath
}

// myCmp CASES GO XO KIND: ids whose lines differ, each either known (a
// documented difference or a filed bug, by a stable pattern) or not.
// Prints "known NAME ID" and "diff ID" lines.
func myCmp(casesPath, goPath, xoPath string) {
	cases := map[string]myCase{}
	for _, c := range myCases(casesPath) {
		cases[strconv.Itoa(c.id)] = c
	}
	load := func(p string) map[string][]string {
		m := map[string][]string{}
		f, err := os.Open(p)
		if err != nil {
			die("%v", err)
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			id, rest, _ := strings.Cut(sc.Text(), " ")
			m[id] = append(m[id], rest)
		}
		return m
	}
	g, x := load(goPath), load(xoPath)
	for id, gl := range g {
		xl, ok := x[id]
		if !ok {
			continue // crashed or hung: reported apart
		}
		if strings.Join(gl, "|") == strings.Join(xl, "|") {
			continue
		}
		c := cases[id]
		typ := myTypes[c.table]
		a := decode(c.arg)
		switch {
		case c.kind == "time" && a.(time.Time).Nanosecond()%1000 != 0:
			// spec 10.10: an At argument is sent to microseconds;
			// go-sql-driver v1.10.1 sends nanoseconds (the server
			// rounds), so the stored value can differ
			fmt.Printf("known time-microseconds %s\n", id)
		case typ == "FLOAT" && myFloatClose(gl, xl):
			// see bugs/b95-mysql-float-not-float32
			fmt.Printf("known mysql-float-not-float32 %s\n", id)
		case (c.mode == 1 || c.mode == 2) && c.kind == "blob" && !utf8.Valid(a.([]byte)):
			// see bugs/b93-mysql-interpolate-blob-lossy
			fmt.Printf("known mysql-interpolate-blob-lossy %s\n", id)
		case (c.mode == 1 || c.mode == 2) && c.kind == "float" && myTextType(typ):
			// see bugs/b93-mysql-interpolate-blob-lossy (a Real in Xo's
			// display form, "1.0")
			fmt.Printf("known mysql-interpolate-real-text %s\n", id)
		default:
			fmt.Printf("diff %s\n", id)
		}
	}
}

func myTextType(t string) bool {
	return !strings.Contains(t, "INT") && !strings.Contains(t, "FLOAT") && !strings.Contains(t, "DOUBLE") && !strings.Contains(t, "DECIMAL") && t != "YEAR"
}

// myFloatClose: both sides read Reals that agree to float32 precision.
func myFloatClose(gl, xl []string) bool {
	if len(gl) != len(xl) {
		return false
	}
	for i := range gl {
		if gl[i] == xl[i] {
			continue
		}
		gp, xp := strings.Fields(gl[i]), strings.Fields(xl[i])
		if len(gp) != 2 || len(xp) != 2 || !strings.HasPrefix(gp[1], "R:") || !strings.HasPrefix(xp[1], "R:") {
			return false
		}
		gf, xf := decode(gp[1]).(float64), decode(xp[1]).(float64)
		if math.Abs(gf-xf) > 1e-6*math.Abs(gf) {
			return false
		}
	}
	return true
}

// myMisc BASE: the lines of Xo's mymisc that compare with go-sql-driver
// ("info colt", "info sets", "info first"), and Go's cancellation for the
// report.
func myMisc(base string) {
	db := myOpen(base + "xo?tls=skip-verify&parseTime=true&multiStatements=true")
	defer db.Close()
	var cols []string
	for i, t := range myTypes {
		nn := ""
		if i%2 == 0 {
			nn = " NOT NULL"
		}
		cols = append(cols, fmt.Sprintf("c%d %s%s", i, t, nn))
	}
	if _, err := db.Exec("DROP TABLE IF EXISTS ct; CREATE TABLE ct (" + strings.Join(cols, ", ") + ")"); err != nil {
		die("ct: %v", err)
	}
	rows, err := db.Query("SELECT * FROM ct")
	if err != nil {
		die("ct: %v", err)
	}
	cts, _ := rows.ColumnTypes()
	for _, c := range cts {
		p, s, ok := c.DecimalSize()
		// spec 10.11 gives a DECIMAL's precision and scale only;
		// go-sql-driver also answers for FLOAT, DOUBLE and the
		// fractional seconds of DATETIME, TIMESTAMP and TIME
		if !ok || c.DatabaseTypeName() != "DECIMAL" {
			p, s = -1, -1
		}
		n, _ := c.Nullable()
		fmt.Printf("info colt %s %s %d/%d %v\n", c.Name(), c.DatabaseTypeName(), p, s, n)
	}
	rows.Close()
	db.Exec("DROP TABLE IF EXISTS ms; CREATE TABLE ms (id INT PRIMARY KEY AUTO_INCREMENT, v VARCHAR(10))")
	script := "SELECT 1 AS a; SELECT 'x' AS b, NULL AS c UNION ALL SELECT 'y', 2; INSERT INTO ms (v) VALUES ('q'); SELECT v FROM ms WHERE 0; DO 0; SELECT COUNT(*) AS n FROM ms"
	fmt.Printf("info sets %s\n", mySets(db, script, true))
	fmt.Printf("info first ok %s\n", mySets(db, "SELECT 5 AS a; SELECT 6 AS b", false))
	// cancellation, for the report: go-sql-driver closes the connection
	// and the server runs the statement on
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	t0 := time.Now()
	_, err = db.QueryContext(ctx, "SELECT SLEEP(3) AS z")
	took := time.Since(t0)
	cancel()
	time.Sleep(500 * time.Millisecond)
	var n int
	db.QueryRow("SELECT COUNT(*) FROM information_schema.processlist WHERE info LIKE 'SELECT SLEEP(3)%'").Scan(&n)
	fmt.Printf("go cancel: %v after %.1fs, still running on the server: %d\n", err, took.Seconds(), n)
	_, err = db.Exec("INSERT INTO ms (v) VALUES (?)", make([]byte, 33554432+100))
	fmt.Printf("go over-max-allowed-packet: %v\n", err)
}

func mySets(db *sql.DB, q string, all bool) string {
	rows, err := db.Query(q)
	if err != nil {
		return myErr(err)
	}
	defer rows.Close()
	var out strings.Builder
	for {
		cols, _ := rows.Columns()
		cts, _ := rows.ColumnTypes()
		var rs []string
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			rows.Scan(ptrs...)
			var cells []string
			for i, v := range vals {
				cells = append(cells, myExpect(v, cts[i].DatabaseTypeName(), nil))
			}
			rs = append(rs, strings.Join(cells, ","))
		}
		if all {
			fmt.Fprintf(&out, "[%s:%s]", strings.Join(cols, ","), strings.Join(rs, ";"))
		} else {
			out.WriteString(strings.Join(rs, ";"))
		}
		if !all || !rows.NextResultSet() {
			break
		}
	}
	return out.String()
}
