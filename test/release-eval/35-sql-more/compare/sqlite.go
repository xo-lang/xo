package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	_ "github.com/mattn/go-sqlite3"
)

// One table per declared type; the decltype decides how mattn reads a value
// (timestamp/datetime/date and boolean are special in rows.Next).
var sqDecls = []string{"INTEGER", "REAL", "TEXT", "BLOB", "BOOLEAN", "BOOL", "DATETIME", "DATE", "TIMESTAMP", "NUMERIC", ""}

func sqSchema() string {
	var b strings.Builder
	for i, d := range sqDecls {
		fmt.Fprintf(&b, "CREATE TABLE IF NOT EXISTS t%d (id INTEGER PRIMARY KEY, c %s);\n", i, d)
	}
	return b.String()
}

func seed() uint64 {
	if s := os.Getenv("SEED"); s != "" {
		return uint64(atoi(s))
	}
	return 35
}

// sqArg is one generated value: kind and canonical argument.
func sqArg(r *rand.Rand) (string, string) {
	switch k := r.IntN(12); k {
	case 0, 1:
		if r.IntN(2) == 0 {
			return "int", canon(intEdges[r.IntN(len(intEdges))])
		}
		return "int", canon(int64(r.Uint64()) >> r.IntN(64))
	case 2, 3:
		if r.IntN(2) == 0 {
			return "float", canon(floatEdges[r.IntN(len(floatEdges))])
		}
		f := math.Float64frombits(r.Uint64())
		if math.IsNaN(f) {
			f = 0.25
		}
		return "float", canon(f)
	case 4:
		return "nan", canon(math.NaN())
	case 5, 6:
		if r.IntN(2) == 0 {
			return "text", canon(textEdges[r.IntN(len(textEdges))])
		}
		return "text", canon(randText(r))
	case 7:
		b := invalidUTF8[r.IntN(len(invalidUTF8))]
		return "badutf8", "X:" + fmt.Sprintf("%x", b)
	case 8:
		n := []int{0, 1, 16, 255, 4096, 100000}[r.IntN(6)]
		return "blob", canon(randBytes(r, n))
	case 9:
		return "null", "N"
	case 10:
		return "bool", canon(r.IntN(2) == 0)
	}
	return "time", canon(randTime(r))
}

func sqOpen(path string) *sql.DB {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		die("open %s: %v", path, err)
	}
	db.SetMaxOpenConns(1)
	return db
}

func sqGen(dir string, n int) {
	r := rand.New(rand.NewPCG(seed(), 1))
	f, _ := os.Create(dir + "/sq_cases.txt")
	w := bufio.NewWriter(f)
	db := sqOpen(dir + "/sq_go.db")
	if _, err := db.Exec(sqSchema()); err != nil {
		die("schema: %v", err)
	}
	tx, _ := db.Begin()
	for id := 1; id <= n; id++ {
		t := r.IntN(len(sqDecls))
		kind, arg := sqArg(r)
		fmt.Fprintf(w, "%d %d %s %s\n", id, t, kind, arg)
		q := fmt.Sprintf("INSERT INTO t%d (id, c) VALUES (?, ?)", t)
		if arg[0] == 'X' {
			q = fmt.Sprintf("INSERT INTO t%d (id, c) VALUES (?, CAST(? AS TEXT))", t)
		}
		if _, err := tx.Exec(q, id, decode(arg)); err != nil {
			fmt.Fprintf(w, "# %d insert: %v\n", id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		die("commit: %v", err)
	}
	w.Flush()
	f.Close()
}

type sqCase struct {
	id, table int
	kind, arg string
}

func sqCases(path string) []sqCase {
	f, err := os.Open(path)
	if err != nil {
		die("%v", err)
	}
	defer f.Close()
	var cs []sqCase
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<22)
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		if len(p) != 4 || p[0] == "#" {
			continue
		}
		cs = append(cs, sqCase{atoi(p[0]), atoi(p[1]), p[2], p[3]})
	}
	return cs
}

// parseAnyTime: the instant a stored time text names, by RFC 3339 or
// mattn's formats.
func parseAnyTime(s string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	s = strings.TrimSuffix(s, "Z")
	for _, f := range []string{"2006-01-02 15:04:05.999999999-07:00", "2006-01-02T15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999", "2006-01-02T15:04:05.999999999"} {
		if t, err := time.ParseInLocation(f, s, time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// sqDump prints each row's storage class and exact value, independent of
// any driver's read rules (the CASE hides the decltype from mattn).
func sqDump(casesPath string, dbs []string) {
	kinds := map[int]string{}
	for _, c := range sqCases(casesPath) {
		kinds[c.id] = c.kind
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, p := range dbs {
		db := sqOpen(p)
		for t := range sqDecls {
			rows, err := db.Query(fmt.Sprintf("SELECT id, typeof(c), CASE WHEN 1 THEN c END FROM t%d", t))
			if err != nil {
				continue // a chunk's file without the table
			}
			for rows.Next() {
				var id int
				var ty string
				var v any
				if err := rows.Scan(&id, &ty, &v); err != nil {
					die("dump scan: %v", err)
				}
				s := canon(v)
				if kinds[id] == "time" {
					if str, ok := v.(string); ok {
						if tm, ok := parseAnyTime(str); ok {
							s = canon(tm)
						}
					}
				}
				fmt.Fprintf(w, "%d S %s %s\n", id, ty, s)
			}
			rows.Close()
		}
		db.Close()
	}
}

func mattnTime(s string) (time.Time, bool) {
	s = strings.TrimSuffix(s, "Z")
	for _, f := range mattnFormats {
		if t, err := time.ParseInLocation(f, s, time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

var mattnFormats = []string{"2006-01-02 15:04:05.999999999-07:00", "2006-01-02T15:04:05.999999999-07:00",
	"2006-01-02 15:04:05.999999999", "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05",
	"2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02T15:04", "2006-01-02"}

// lossy is Xo's Text of SQLite text: each byte of an invalid sequence
// becomes U+FFFD (spec 66: "invalid UTF-8 replaced by U+FFFD"; checked
// against Go's range decoding).
func lossy(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(r)
	}
	return b.String()
}

const xoMinTime = -9223372036854775808
const xoMaxTime = 9223372036854775807

func inXoRange(t time.Time) bool {
	// Xo's Time is Int nanoseconds since the epoch.
	lo := time.Unix(0, math.MinInt64)
	hi := time.Unix(0, math.MaxInt64)
	return !t.Before(lo) && !t.After(hi)
}

// sqRead: mattn's view of the Go file, and from it what spec 66 says Xo's
// values and accessors give.
func sqRead(casesPath, dbPath string) {
	db := sqOpen(dbPath)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, c := range sqCases(casesPath) {
		decl := strings.ToLower(sqDecls[c.table])
		var mv, raw any
		err := db.QueryRow(fmt.Sprintf("SELECT c, CASE WHEN 1 THEN c END FROM t%d WHERE id = ?", c.table), c.id).Scan(&mv, &raw)
		if err != nil {
			fmt.Fprintf(w, "%d V err\n", c.id)
			continue
		}
		boolean := decl == "boolean"
		timeish := decl == "datetime" || decl == "date" || decl == "timestamp"
		mis := "err:Mismatch"
		xv := raw
		if s, ok := raw.(string); ok {
			xv = lossy(s)
		}
		iv, fv, sv, bv, yv, tv := mis, mis, mis, mis, mis, mis
		switch x := raw.(type) {
		case int64:
			if boolean {
				xv = x > 0
				bv = "ok:" + canon(x > 0)
			} else {
				iv = "ok:" + canon(x)
				fv = "ok:" + canon(float64(x))
			}
		case float64:
			fv = "ok:" + canon(x)
		case string:
			sv = "ok:" + canon(lossy(x))
			// the accessors' shared rule (spec 10.9): float reads a Text
			// that parses as a Float
			if f, err := strconv.ParseFloat(x, 64); err == nil {
				fv = "ok:" + canon(f)
			}
			// and time reads a time Text in any column (sqlite.xo: the
			// formats mattn reads in DATE/DATETIME/TIMESTAMP columns)
			if tm, ok := mattnTime(x); ok && inXoRange(tm) {
				tv = "ok:" + canon(tm)
			}
		case []byte:
			yv = "ok:" + canon(x)
		}
		if tm, ok := mv.(time.Time); ok && timeish && raw != nil {
			// mattn: the zero time when no format parses; Xo has no
			// zero time and answers Mismatch then.
			x, isInt := raw.(int64)
			overflow := isInt && (x > 1e12 || x < -1e12) && (x > math.MaxInt64/1000000 || x < math.MinInt64/1000000)
			if !tm.IsZero() && inXoRange(tm) && !overflow {
				tv = "ok:" + canon(tm)
			}
		}
		fmt.Fprintf(w, "%d V %s\n", c.id, canon(xv))
		fmt.Fprintf(w, "%d A int=%s float=%s str=%s bool=%s bytes=%s time=%s\n", c.id, iv, fv, sv, bv, yv, tv)
	}
}

// sqFeatQueries: FTS5, math functions, percentile aggregates (0.55.1) and
// a few core SQL shapes, on a schema both sides build.
func sqFeatQueries(r *rand.Rand) (string, []string) {
	var setup strings.Builder
	setup.WriteString("CREATE TABLE pv (g INTEGER, v);\n")
	for g := 0; g < 40; g++ {
		n := r.IntN(12)
		for i := 0; i < n; i++ {
			var v string
			switch r.IntN(6) {
			case 0:
				v = "NULL"
			case 1:
				v = fmt.Sprintf("%d", r.IntN(200)-100)
			case 2:
				v = fmt.Sprintf("'%d'", r.IntN(50))
			default:
				v = fmt.Sprintf("%g", r.NormFloat64()*1000)
			}
			fmt.Fprintf(&setup, "INSERT INTO pv VALUES (%d, %s);\n", g, v)
		}
	}
	words := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta", "naïve", "café", "日本", "o'neil", "x-ray", "abc123"}
	setup.WriteString("CREATE VIRTUAL TABLE docs USING fts5(title, body);\n")
	for i := 0; i < 60; i++ {
		var t, b []string
		for j := 0; j < 1+r.IntN(3); j++ {
			t = append(t, words[r.IntN(len(words))])
		}
		for j := 0; j < 3+r.IntN(20); j++ {
			b = append(b, words[r.IntN(len(words))])
		}
		fmt.Fprintf(&setup, "INSERT INTO docs (rowid, title, body) VALUES (%d, '%s', '%s');\n", i+1,
			strings.ReplaceAll(strings.Join(t, " "), "'", "''"), strings.ReplaceAll(strings.Join(b, " "), "'", "''"))
	}
	var qs []string
	nums := []string{"0", "-0.0", "1", "-1", "0.5", "2", "10", "1e308", "-1e308", "9e999", "-9e999", "1e-320", "3.5", "-2.5", "100", "0.1", "'abc'", "NULL", "'12'", "7", "-7"}
	rnd := func() string {
		if r.IntN(3) == 0 {
			return nums[r.IntN(len(nums))]
		}
		return fmt.Sprintf("%.17g", r.NormFloat64()*float64([]int{1, 10, 1000, 1e6}[r.IntN(4)]))
	}
	fns1 := []string{"sin", "cos", "tan", "asin", "acos", "atan", "sinh", "cosh", "tanh", "asinh", "acosh", "atanh",
		"exp", "ln", "log", "log2", "log10", "sqrt", "ceil", "ceiling", "floor", "trunc", "degrees", "radians", "abs", "round", "sign"}
	fns2 := []string{"atan2", "pow", "power", "mod", "log", "round"}
	for i := 0; i < 250; i++ {
		x := rnd()
		var cols []string
		for _, f := range fns1 {
			cols = append(cols, fmt.Sprintf("%s(%s)", f, x))
		}
		y := rnd()
		for _, f := range fns2 {
			cols = append(cols, fmt.Sprintf("%s(%s, %s)", f, x, y))
		}
		cols = append(cols, "pi()")
		qs = append(qs, "SELECT "+strings.Join(cols, ", "))
	}
	ps := []string{"0", "50", "100", "25", "99.9", "33.3333", "-1", "101", "NULL", "'x'", "0.5"}
	for g := 0; g < 40; g++ {
		p := ps[r.IntN(len(ps))]
		f := []string{"0", "0.5", "1", "0.25", "0.999", "1.5", "-0.1", "NULL"}[r.IntN(8)]
		qs = append(qs, fmt.Sprintf("SELECT median(v), percentile(v, %s), percentile_cont(v, %s), percentile_disc(v, %s), count(v) FROM pv WHERE g = %d", p, f, f, g))
	}
	qs = append(qs, "SELECT g, median(v), percentile(v, 90) FROM pv GROUP BY g ORDER BY g",
		"SELECT g, v, median(v) OVER (PARTITION BY g ORDER BY rowid ROWS BETWEEN 2 PRECEDING AND CURRENT ROW) FROM pv ORDER BY g, rowid",
		"SELECT percentile(v, g) FROM pv",
		"SELECT percentile(v, 50, 1) FROM pv")
	terms := []string{"alpha", "beta OR gamma", "alpha AND NOT beta", "\"alpha beta\"", "al*", "NEAR(alpha beta, 2)", "title:gamma",
		"café", "cafe", "日本", "o'neil", "\"o'neil\"", "x-ray", "\"x-ray\"", "abc123", "(", "alpha AND", "^alpha", "body:zeta*", "NOT", "\"\"", "{title}: beta"}
	for i := 0; i < 50; i++ {
		t := terms[r.IntN(len(terms))]
		q := strings.ReplaceAll(t, "'", "''")
		switch r.IntN(4) {
		case 0:
			qs = append(qs, fmt.Sprintf("SELECT rowid FROM docs WHERE docs MATCH '%s' ORDER BY rowid", q))
		case 1:
			qs = append(qs, fmt.Sprintf("SELECT rowid, round(bm25(docs), 6) FROM docs WHERE docs MATCH '%s' ORDER BY bm25(docs), rowid LIMIT 5", q))
		case 2:
			qs = append(qs, fmt.Sprintf("SELECT rowid, highlight(docs, 1, '[', ']') FROM docs WHERE docs MATCH '%s' ORDER BY rowid LIMIT 3", q))
		default:
			qs = append(qs, fmt.Sprintf("SELECT rowid, snippet(docs, -1, '<', '>', '...', 4) FROM docs WHERE docs MATCH '%s' ORDER BY rowid LIMIT 3", q))
		}
	}
	qs = append(qs,
		"SELECT count(*) FROM docs('alpha')",
		"SELECT json_object('a', 1, 'b', 'x', 'c', NULL)",
		"SELECT value FROM json_each('[1, 2.5, \"x\", null, true]')",
		"SELECT printf('%5.2f|%d|%s|%q', 3.14159, 42, 'hi', 'it''s')",
		"SELECT unixepoch('2024-01-02 03:04:05'), datetime(1700000000, 'unixepoch'), julianday('2000-01-01')",
		"SELECT x, sum(x) OVER (ORDER BY x) FROM (SELECT 1 AS x UNION ALL SELECT 2 UNION ALL SELECT 3)",
		"WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM c WHERE n < 5) SELECT group_concat(n, '-') FROM c",
		"SELECT 9223372036854775807 + 1",
		"SELECT -9223372036854775808 - 1",
		"SELECT 1/0, 1.0/0, 5 % 0",
		"SELECT CAST('9223372036854775808' AS INTEGER), CAST(1e19 AS INTEGER), CAST(-1e19 AS INTEGER)",
		"SELECT zeroblob(3), length(randomblob(0)), hex(x'00ff')",
		"SELECT char(0, 65, 0x1F600), unicode('é'), length(char(0)), octet_length('é')",
		"SELECT abs(-9223372036854775808)",
		"SELECT iif(1, 'a', 'b'), coalesce(NULL, NULL, 3), nullif(1, 1)",
		"SELECT * FROM no_such_table",
		"SELEC 1",
		"SELECT unhex('zz'), unhex('00ff'), concat_ws('-', 'a', NULL, 'b'), format('%d', 7)",
		"SELECT timediff('2024-03-01', '2024-01-31'), strftime('%J', '2000-01-01')")
	return setup.String(), qs
}

func sqFeat(dir, mode string) {
	r := rand.New(rand.NewPCG(seed(), 2))
	setup, qs := sqFeatQueries(r)
	if mode == "gen" {
		writeFile(dir+"/sq_feat_setup.sql", setup)
		writeFile(dir+"/sq_feat.sql", strings.Join(qs, "\n")+"\n")
		return
	}
	db := sqOpen(":memory:")
	if _, err := db.Exec(setup); err != nil {
		die("feat setup: %v", err)
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for i, q := range qs {
		fmt.Fprintf(w, "%d %s\n", i+1, sqQueryCanon(db, q))
	}
}

func sqQueryCanon(db *sql.DB, q string) string {
	rows, err := db.Query(q)
	if err != nil {
		return "err"
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []string
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return "err"
		}
		var cells []string
		for _, v := range vals {
			cells = append(cells, canon(v))
		}
		out = append(out, strings.Join(cells, ","))
	}
	if rows.Err() != nil {
		return "err"
	}
	return "ok " + strings.Join(out, ";")
}

// sqConc: concurrent writers on one WAL file through mattn, the reference
// for Xo's busy handling.
func sqConc(path string) {
	db, err := sql.Open("sqlite3", "file:"+path+"?_busy_timeout=5000&_journal_mode=wal")
	if err != nil {
		die("%v", err)
	}
	db.SetMaxOpenConns(16)
	if _, err := db.Exec("CREATE TABLE w (k INTEGER, n INTEGER)"); err != nil {
		die("%v", err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	errs := 0
	for k := 0; k < 8; k++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			for n := 0; n < 50; n++ {
				tx, err := db.Begin()
				if err == nil {
					_, err = tx.Exec("INSERT INTO w VALUES (?, ?)", k, n)
					if err == nil {
						err = tx.Commit()
					} else {
						tx.Rollback()
					}
				}
				if err != nil {
					mu.Lock()
					errs++
					mu.Unlock()
				}
			}
		}(k)
	}
	wg.Wait()
	var c int
	db.QueryRow("SELECT count(*) FROM w").Scan(&c)
	fmt.Printf("conc rows=%d errors=%d\n", c, errs)
}
