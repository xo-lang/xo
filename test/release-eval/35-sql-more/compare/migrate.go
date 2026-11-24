package main

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"example.com/sqlmore/gooseparser"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// std/migrate (spec 85) against goose v3.27.3: generated scenarios, each a
// directory "a" of migrations, then "b" (a's files and more, maybe one
// below the newest applied), and a plan of operations per phase.

var mgOps = []string{"up", "up", "up_by_one", "has_pending", "status", "version", "up_to"}

func mgStatement(r *rand.Rand, v, i int) (string, bool) {
	t := fmt.Sprintf("t%d_%d", v, i)
	switch r.IntN(9) {
	case 0:
		return fmt.Sprintf("CREATE TABLE %s (id INTEGER PRIMARY KEY, v TEXT);", t), false
	case 1:
		return fmt.Sprintf("CREATE TABLE %s (id INTEGER PRIMARY KEY, v TEXT);\nINSERT INTO %s (id, v) VALUES (1, 'x;y'), (2, '-- not a comment');", t, t), false
	case 2:
		// a statement holding ; at a line end needs StatementBegin/End
		return fmt.Sprintf("-- +goose StatementBegin\nCREATE TABLE %s (id INTEGER PRIMARY KEY, v TEXT DEFAULT 'a;\nb;');\n-- +goose StatementEnd", t), false
	case 3:
		return fmt.Sprintf("CREATE TABLE %s (\n  id INTEGER PRIMARY KEY, -- trailing; comment\n  v TEXT\n);", t), false
	case 4:
		return "INSERT INTO nope (x) VALUES (1);", true // fails
	case 5:
		return fmt.Sprintf("CREATE TABLE %s (id INTEGER);\nCREATE INDEX %s_i ON %s (id);", t, t, t), false
	case 6:
		return fmt.Sprintf("/* block\n   comment; */\nCREATE TABLE %s (id INTEGER);", t), false
	case 7:
		return fmt.Sprintf("CREATE TABLE %s (id INTEGER);   \n\n\n", t), false
	}
	return fmt.Sprintf("CREATE TABLE %s (id INTEGER, s TEXT);\nINSERT INTO %s VALUES (1, 'it''s');", t, t), false
}

func mgFile(r *rand.Rand, v int, failRate int) (string, string) {
	var b strings.Builder
	if r.IntN(5) == 0 {
		b.WriteString("-- +goose NO TRANSACTION\n")
	}
	b.WriteString("-- +goose Up\n")
	n := r.IntN(4)
	if r.IntN(10) == 0 {
		n = 0 // an empty migration
	}
	for i := 0; i < n; i++ {
		s, fails := mgStatement(r, v, i)
		if fails && r.IntN(failRate) != 0 {
			s, _ = mgStatement(r, v, i+10)
			if strings.Contains(s, "nope") {
				s = fmt.Sprintf("CREATE TABLE t%d_%d (id INTEGER);", v, i+20)
			}
		}
		b.WriteString(s + "\n")
	}
	if r.IntN(2) == 0 {
		b.WriteString("\n-- +goose Down\n")
		b.WriteString(fmt.Sprintf("DROP TABLE IF EXISTS t%d_0;\n", v))
	}
	names := []string{"init", "add_users", "x", "Mixed_Case", "a_b_c"}
	return fmt.Sprintf("%05d_%s.sql", v, names[r.IntN(len(names))]), b.String()
}

func mgGen(dir string, n int) {
	r := rand.New(rand.NewPCG(seed(), 6))
	root := filepath.Join(dir, "mg")
	for k := 1; k <= n; k++ {
		sc := filepath.Join(root, fmt.Sprintf("sc%d", k))
		os.MkdirAll(filepath.Join(sc, "a"), 0o755)
		os.MkdirAll(filepath.Join(sc, "b"), 0o755)
		var vs []int
		v := 0
		for i := 0; i < r.IntN(5); i++ {
			v += 1 + r.IntN(3)
			vs = append(vs, v)
		}
		files := map[int][2]string{}
		for _, v := range vs {
			name, text := mgFile(r, v, 4)
			files[v] = [2]string{name, text}
			writeFile(filepath.Join(sc, "a", name), text)
			writeFile(filepath.Join(sc, "b", name), text)
		}
		// b: more migrations after a's, and maybe one in a gap below
		for i := 0; i < r.IntN(3); i++ {
			v += 1 + r.IntN(3)
			name, text := mgFile(r, v, 4)
			writeFile(filepath.Join(sc, "b", name), text)
		}
		if len(vs) > 1 && r.IntN(3) == 0 && vs[len(vs)-1]-vs[0] > len(vs)-1 {
			for g := vs[0] + 1; g < vs[len(vs)-1]; g++ {
				if _, ok := files[g]; !ok {
					name, text := mgFile(r, g, 6)
					writeFile(filepath.Join(sc, "b", name), text)
					break
				}
			}
		}
		if r.IntN(15) == 0 && len(vs) > 0 {
			// a duplicate version in b
			writeFile(filepath.Join(sc, "b", fmt.Sprintf("%05d_dup.sql", vs[0])), "-- +goose Up\nSELECT 1;\n")
		}
		var plan []string
		for _, ph := range []string{"a", "b"} {
			allow := r.IntN(2) == 0
			for i := 0; i < 1+r.IntN(4); i++ {
				op := mgOps[r.IntN(len(mgOps))]
				if op == "up_to" {
					op = fmt.Sprintf("up_to:%d", r.IntN(v+2))
				}
				plan = append(plan, fmt.Sprintf("%s %s %v", ph, op, allow))
			}
		}
		writeFile(filepath.Join(sc, "plan"), strings.Join(plan, "\n")+"\n")
	}
	mgCorpus(r, filepath.Join(dir, "mgparse"))
}

// mgCorpus: files for the parser alone, annotations in odd places.
func mgCorpus(r *rand.Rand, dir string) {
	os.MkdirAll(dir, 0o755)
	pieces := []string{"-- +goose Up\n", "-- +goose Down\n", "-- +goose StatementBegin\n", "-- +goose StatementEnd\n",
		"-- +goose NO TRANSACTION\n", "--+goose Up\n", "-- +goose up\n", "-- +goose  Up\n", "-- +goose UP\n", "  -- +goose Up\n",
		"-- +goose ENVSUB ON\n", "-- +goose ENVSUB OFF\n", "-- +goose Unknown\n", "SELECT 1;\n", "SELECT 2\n", "SELECT ';';\n",
		"SELECT 'a;\nb';\n", "SELECT 3; -- c\n", "SELECT 4; ;\n", "-- plain comment\n", "\n", "   \n", "SELECT 5;\r\n",
		"CREATE FUNCTION f() RETURNS int AS $$ BEGIN RETURN 1; END; $$ LANGUAGE plpgsql;\n", "SELECT '$HOME ${X:-d}';\n",
		"/* c; */ SELECT 6;\n", "SELECT 7;;\n", "\ufeffSELECT 8;\n", "SELECT 9 -- trailing;\n", "  SELECT 10;  \n"}
	for i := 1; i <= 400; i++ {
		var b strings.Builder
		if r.IntN(4) > 0 {
			b.WriteString("-- +goose Up\n")
		}
		for j := 0; j < 1+r.IntN(8); j++ {
			b.WriteString(pieces[r.IntN(len(pieces))])
		}
		writeFile(filepath.Join(dir, fmt.Sprintf("%05d_c.sql", i)), b.String())
	}
}

// mgRun DRIVER DSNPATTERN DIR: every scenario under DIR/mg; DSNPATTERN
// has %d for the scenario (a sqlite file, or a Postgres search_path).
func mgRun(driver, pattern, dir string) {
	ents, _ := os.ReadDir(filepath.Join(dir, "mg"))
	var ks []int
	for _, e := range ents {
		k, _ := strconv.Atoi(strings.TrimPrefix(e.Name(), "sc"))
		ks = append(ks, k)
	}
	sort.Ints(ks)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, k := range ks {
		sc := filepath.Join(dir, "mg", fmt.Sprintf("sc%d", k))
		dsn := strings.ReplaceAll(pattern, "%d", strconv.Itoa(k))
		db, err := sql.Open(driver, dsn)
		if err != nil {
			die("open: %v", err)
		}
		db.SetMaxOpenConns(1)
		dialect := goose.DialectSQLite3
		if driver == "pgx" {
			dialect = goose.DialectPostgres
		}
		plan, _ := os.ReadFile(filepath.Join(sc, "plan"))
		for i, line := range strings.Split(strings.TrimSpace(string(plan)), "\n") {
			f := strings.Fields(line)
			ph, op, allow := f[0], f[1], f[2] == "true"
			res := mgGoOp(db, dialect, os.DirFS(filepath.Join(sc, ph)), op, allow)
			fmt.Fprintf(w, "%d %d %s %s => %s\n", k, i, ph, op, res)
			fmt.Fprintf(w, "%d %d db %s\n", k, i, mgDump(db, driver))
		}
		db.Close()
	}
}

func mgGoOp(db *sql.DB, dialect goose.Dialect, fsys fs.FS, op string, allow bool) string {
	opts := []goose.ProviderOption{}
	if allow {
		opts = append(opts, goose.WithAllowOutofOrder(true))
	}
	p, err := goose.NewProvider(dialect, db, fsys, opts...)
	if err != nil {
		return mgErr(err)
	}
	vers := func(rs []*goose.MigrationResult) string {
		var v []string
		for _, r := range rs {
			v = append(v, strconv.FormatInt(r.Source.Version, 10))
		}
		return "[" + strings.Join(v, ",") + "]"
	}
	switch {
	case op == "up":
		rs, err := p.Up(ctx)
		if err != nil {
			return mgErr(err)
		}
		return "ok " + vers(rs)
	case strings.HasPrefix(op, "up_to:"):
		v, _ := strconv.ParseInt(op[6:], 10, 64)
		rs, err := p.UpTo(ctx, v)
		if err != nil {
			return mgErr(err)
		}
		return "ok " + vers(rs)
	case op == "up_by_one":
		r, err := p.UpByOne(ctx)
		if err != nil {
			return mgErr(err)
		}
		return fmt.Sprintf("ok %d", r.Source.Version)
	case op == "has_pending":
		b, err := p.HasPending(ctx)
		if err != nil {
			return mgErr(err)
		}
		return fmt.Sprintf("ok %v", b)
	case op == "status":
		ss, err := p.Status(ctx)
		if err != nil {
			return mgErr(err)
		}
		var v []string
		for _, s := range ss {
			v = append(v, fmt.Sprintf("%d:%v", s.Source.Version, s.State == goose.StateApplied))
		}
		return "ok [" + strings.Join(v, ",") + "]"
	case op == "version":
		v, err := p.GetDBVersion(ctx)
		if err != nil {
			return mgErr(err)
		}
		return fmt.Sprintf("ok %d", v)
	}
	return "bad op"
}

func mgErr(err error) string {
	var pe *goose.PartialError
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, goose.ErrNoMigrations):
		return "err NoMigrations"
	case errors.Is(err, goose.ErrNoNextVersion):
		return "err NoNext"
	case errors.As(err, &pe):
		return fmt.Sprintf("err Failed:%d", pe.Failed.Source.Version)
	case strings.Contains(err.Error(), "missing (out-of-order)"):
		return "err Missing:" + tok(err.Error())
	case strings.Contains(err.Error(), "duplicate"):
		return "err Duplicate"
	}
	return "err other:" + tok(err.Error())
}

// mgDump: goose_db_version's applied versions in order, then each user
// table and its row count.
func mgDump(db *sql.DB, driver string) string {
	var out []string
	rows, err := db.Query("SELECT version_id, is_applied FROM goose_db_version ORDER BY id")
	if err != nil {
		out = append(out, "no-version-table")
	} else {
		var vs []string
		for rows.Next() {
			var v int64
			var a bool
			rows.Scan(&v, &a)
			vs = append(vs, fmt.Sprintf("%d:%v", v, a))
		}
		rows.Close()
		out = append(out, "["+strings.Join(vs, ",")+"]")
	}
	q := "SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 't%' ORDER BY name"
	if driver == "pgx" {
		q = "SELECT table_name FROM information_schema.tables WHERE table_schema = current_schema() AND table_name LIKE 't%' ORDER BY table_name"
	}
	rows, err = db.Query(q)
	if err == nil {
		var ts []string
		for rows.Next() {
			var t string
			rows.Scan(&t)
			ts = append(ts, t)
		}
		rows.Close()
		for _, t := range ts {
			var n int
			db.QueryRow("SELECT count(*) FROM " + t).Scan(&n)
			out = append(out, fmt.Sprintf("%s=%d", t, n))
		}
	}
	return strings.Join(out, " ")
}

// mgParse FILELIST: goose's parser on each file (up and down).
func mgParse(list string) {
	data, _ := os.ReadFile(list)
	for _, p := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		text, err := os.ReadFile(p)
		if err != nil {
			die("%v", err)
		}
		up, tx, err1 := gooseparser.ParseSQLMigration(strings.NewReader(string(text)), gooseparser.DirectionUp, false)
		down, _, err2 := gooseparser.ParseSQLMigration(strings.NewReader(string(text)), gooseparser.DirectionDown, false)
		if err1 != nil || err2 != nil {
			fmt.Printf("%s err\n", filepath.Base(p))
			continue
		}
		var u, d []string
		for _, s := range up {
			u = append(u, tok(s))
		}
		for _, s := range down {
			d = append(d, tok(s))
		}
		fmt.Printf("%s ok tx=%v up=[%s] down=[%s]\n", filepath.Base(p), tx, strings.Join(u, ","), strings.Join(d, ","))
	}
}

// mgCmp GO XO: scenarios whose lines differ; a scenario is known when its
// first differing line matches a filed pattern (later lines follow from
// it). Prints "known NAME K" and "diff K: go=... xo=...".
func mgCmp(goPath, xoPath string) {
	gb, _ := os.ReadFile(goPath)
	xb, _ := os.ReadFile(xoPath)
	if len(strings.TrimSpace(string(gb))) == 0 || len(strings.TrimSpace(string(xb))) == 0 {
		fmt.Printf("diff empty output: go=%d xo=%d bytes\n", len(gb), len(xb))
		return
	}
	gl := strings.Split(strings.TrimSpace(string(gb)), "\n")
	xl := strings.Split(strings.TrimSpace(string(xb)), "\n")
	seen := map[string]bool{}
	for i := 0; i < len(gl); i++ {
		x := ""
		if i < len(xl) {
			x = xl[i]
		}
		if gl[i] == x {
			continue
		}
		k := strings.Fields(gl[i])[0]
		if seen[k] {
			continue
		}
		seen[k] = true
		g := gl[i]
		if !strings.Contains(g, "=>") && i > 0 {
			g = gl[i-1] // a db line: the operation before it
		}
		switch {
		case strings.Contains(g, " up_to:"):
			// see bugs/b97-migrate-upto-haspending: goose's Provider.UpTo
			// runs HasPending first (all versions, making the version
			// table): nothing pending is [] even for 0, and a missing
			// version above `to` is its error, without "with target
			// version"; Xo checks `to` first and resolves with it
			fmt.Printf("known migrate-upto-haspending %s\n", k)
		case strings.Contains(g, "=> err Duplicate") && strings.Contains(x, "=> ok"):
			// see bugs/b98-migrate-duplicate-unchecked
			fmt.Printf("known migrate-duplicate-unchecked %s\n", k)
		default:
			fmt.Printf("diff %s: go={%s} xo={%s}\n", k, gl[i], x)
		}
	}
	if len(gl) != len(xl) {
		fmt.Printf("diff lines: go=%d xo=%d\n", len(gl), len(xl))
	}
}
