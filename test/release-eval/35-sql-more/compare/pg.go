package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Postgres cases (0.55.0's typed readers, decision 0679): one line each,
// "ID KIND FIELDS...", tokens N (NULL) or T:<hex> where text may hold
// spaces.

func tok(s string) string { return "T:" + hex.EncodeToString([]byte(s)) }

func untok(t string) *string {
	if t == "N" {
		return nil
	}
	b, err := hex.DecodeString(strings.TrimPrefix(t, "T:"))
	if err != nil {
		die("untok %q", t)
	}
	s := string(b)
	return &s
}

func randNumeric(r *rand.Rand) string {
	switch r.IntN(14) {
	case 0:
		return []string{"NaN", "Infinity", "-Infinity", "nan", "inf", "-inf", "+Infinity"}[r.IntN(7)]
	case 1:
		return []string{"0", "-0", "0.000", "1.50", "-1.50", "100", "1e3", "1E-3", "-1.5e+2", ".5", "5.", "+7", "1e", "1.2.3", "", " 1", "0x10", "1_000", "abc", "1e131072", "1e-16384", "1e-16383", "9e131071"}[r.IntN(23)]
	case 2:
		return "1" + strings.Repeat("0", r.IntN(200)) + "." + strings.Repeat("0", r.IntN(50)) + "1"
	case 3:
		return fmt.Sprintf("%de%d", r.IntN(1000), r.IntN(400)-200)
	}
	var b strings.Builder
	if r.IntN(3) == 0 {
		b.WriteByte('-')
	}
	n := 1 + r.IntN([]int{3, 18, 40, 120}[r.IntN(4)])
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + r.IntN(10)))
	}
	if r.IntN(2) == 0 {
		b.WriteByte('.')
		m := r.IntN(30)
		for i := 0; i < m; i++ {
			b.WriteByte(byte('0' + r.IntN(10)))
		}
	}
	return b.String()
}

var pgRangeTypes = []string{"int4", "int8", "num", "date", "ts", "tstz"}

func randRangeVal(r *rand.Rand, typ string) string {
	switch typ {
	case "int4":
		return strconv.FormatInt(r.Int64N(1<<32)-(1<<31), 10)
	case "int8":
		if r.IntN(4) == 0 {
			return strconv.FormatInt([]int64{math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, 0}[r.IntN(4)], 10)
		}
		return strconv.FormatInt(int64(r.Uint64()), 10)
	case "num":
		for {
			s := randNumeric(r)
			if _, err := strconv.ParseFloat(s, 64); err == nil && !strings.ContainsAny(s, "eExXnN_ ") && s != "" && !strings.HasPrefix(s, "+") && !strings.HasPrefix(s, ".") && !strings.HasSuffix(s, ".") {
				return s
			}
		}
	case "date":
		y := 1 + r.IntN(9999)
		if r.IntN(10) == 0 {
			y = -r.IntN(200) // 1 - n is n BC
		}
		return fmt.Sprintf("%d-%02d-%02d", y, 1+r.IntN(12), 1+r.IntN(28))
	}
	return strconv.FormatInt(randTime(r).Truncate(time.Microsecond).UnixNano(), 10)
}

var arrTypes = []string{"text", "int8", "numeric", "date", "bytea"}

var arrTexts = []string{"", " ", "NULL", "null", "a,b", "{x}", "\"q\"", "\\", "\\\\", "a b", " lead", "trail ", "\t", "\n", "'", "é😀", "}", "{", ",", "\"", "\\\"", "nul\x01l"}

func pgGen(dir string, n int) {
	r := rand.New(rand.NewPCG(seed(), 4))
	var b strings.Builder
	for id := 1; id <= n; id++ {
		switch k := r.IntN(10); {
		case k < 2:
			fmt.Fprintf(&b, "%d num %s\n", id, tok(randNumeric(r)))
		case k < 4:
			typ := pgRangeTypes[r.IntN(len(pgRangeTypes))]
			if r.IntN(12) == 0 {
				fmt.Fprintf(&b, "%d range %s empty\n", id, typ)
				continue
			}
			lo, hi := randRangeVal(r, typ), randRangeVal(r, typ)
			if typ != "num" && typ != "date" {
				a, _ := strconv.ParseInt(lo, 10, 64)
				c, _ := strconv.ParseInt(hi, 10, 64)
				if a > c {
					lo, hi = hi, lo
				}
			}
			if typ == "num" {
				a, _ := new(big.Rat).SetString(lo)
				c, _ := new(big.Rat).SetString(hi)
				if a.Cmp(c) > 0 {
					lo, hi = hi, lo
				}
			}
			if typ == "date" && dateKey(lo) > dateKey(hi) {
				lo, hi = hi, lo
			}
			lt, ht := "IEU"[r.IntN(3)], "IEU"[r.IntN(3)]
			fmt.Fprintf(&b, "%d range %s %s %s %c %c\n", id, typ, lo, hi, lt, ht)
		case k < 6:
			typ := arrTypes[r.IntN(len(arrTypes))]
			m := r.IntN(6)
			fmt.Fprintf(&b, "%d arr %s %d", id, typ, m)
			for i := 0; i < m; i++ {
				if r.IntN(6) == 0 {
					b.WriteString(" N")
					continue
				}
				var v string
				switch typ {
				case "text":
					if r.IntN(2) == 0 {
						v = arrTexts[r.IntN(len(arrTexts))]
					} else {
						v = strings.ReplaceAll(randText(r), "\x00", "")
					}
				case "int8":
					v = strconv.FormatInt(intEdges[r.IntN(len(intEdges))], 10)
				case "numeric":
					v = randRangeVal(r, "num")
				case "date":
					v = randRangeVal(r, "date")
				case "bytea":
					v = string(randBytes(r, r.IntN(6)))
				}
				b.WriteString(" " + tok(v))
			}
			b.WriteString("\n")
		case k < 7:
			// comp (a int, b text, c numeric, d text[]): field texts
			fs := []string{strconv.Itoa(r.IntN(2000) - 1000), arrTexts[r.IntN(len(arrTexts))], randRangeVal(r, "num"), ""}
			var els []string
			for i := 0; i < r.IntN(3); i++ {
				els = append(els, pgArrayQuote(arrTexts[r.IntN(len(arrTexts))]))
			}
			fs[3] = "{" + strings.Join(els, ",") + "}"
			fmt.Fprintf(&b, "%d comp", id)
			for i, f := range fs {
				if r.IntN(8) == 0 && i > 0 {
					b.WriteString(" N")
				} else {
					b.WriteString(" " + tok(strings.ReplaceAll(f, "\x00", "")))
				}
			}
			b.WriteString("\n")
		case k < 9:
			q, names := randNamedQuery(r)
			strict := r.IntN(3) == 0
			fmt.Fprintf(&b, "%d named %v %s %d", id, strict, tok(q), len(names))
			for _, nm := range names {
				fmt.Fprintf(&b, " %s=%d", nm, r.IntN(100))
			}
			b.WriteString("\n")
		default:
			var ops []string
			for i := 0; i < 1+r.IntN(8); i++ {
				switch r.IntN(6) {
				case 0, 1:
					ops = append(ops, "w"+hex.EncodeToString(randBytes(r, []int{0, 1, 10, 3000, 70000}[r.IntN(5)])))
				case 2:
					ops = append(ops, fmt.Sprintf("s%d,%d", r.IntN(5000)-100, r.IntN(3)))
				case 3:
					ops = append(ops, fmt.Sprintf("r%d", []int{0, 1, 10, 5000, 100000}[r.IntN(5)]))
				case 4:
					ops = append(ops, fmt.Sprintf("t%d", r.IntN(4000)))
				default:
					ops = append(ops, "T")
				}
			}
			fmt.Fprintf(&b, "%d lo %s\n", id, strings.Join(ops, ";"))
		}
	}
	writeFile(dir+"/pg_cases.txt", b.String())
}

func pgDateText(s string) string {
	neg := strings.HasPrefix(s, "-")
	p := strings.Split(strings.TrimPrefix(s, "-"), "-")
	y, m, d := atoi(p[0]), atoi(p[1]), atoi(p[2])
	if neg {
		y = -y
	}
	if y <= 0 {
		return fmt.Sprintf("%04d-%02d-%02d BC", 1-y, m, d)
	}
	return fmt.Sprintf("%04d-%02d-%02d", y, m, d)
}

func dateKey(s string) int {
	neg := strings.HasPrefix(s, "-")
	p := strings.Split(strings.TrimPrefix(s, "-"), "-")
	y, m, d := atoi(p[0]), atoi(p[1]), atoi(p[2])
	if neg {
		y = -y
	}
	return y*10000 + m*100 + d
}

func pgArrayQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// randNamedQuery: @names in and out of strings, quoted identifiers,
// dollar quotes and comments.
func randNamedQuery(r *rand.Rand) (string, []string) {
	names := []string{"a", "id", "_x", "a1", "A", "b_c", "ab", "é"}
	parts := []string{"SELECT ", "@a", "@id", "@_x", "@a1", "@A", "@b_c", " '@a' ", " E'\\'@id' ", ` "@a" `, " $$@a$$ ", " $t$ @id $t$ ", " -- @a\n", " /* @id */ ", "@@a", " @ ", "@1", ",", " + ", "::text", "@ab", "@a@a", "'it''s @a'", "@é", "/* /* nested @a */ @id */", "$1", "@", "'unterminated @a"}
	var b strings.Builder
	for i := 0; i < 2+r.IntN(8); i++ {
		b.WriteString(parts[r.IntN(len(parts))])
	}
	var use []string
	for _, n := range names {
		if r.IntN(2) == 0 {
			use = append(use, n)
		}
	}
	return b.String(), use
}

func pgConn(dsn string) *pgx.Conn {
	c, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		die("pg connect: %v", err)
	}
	return c
}

const pgSchema = `DROP TABLE IF EXISTS rg, ar, cp, copysrc; DROP TYPE IF EXISTS comp;
CREATE TYPE comp AS (a int, b text, c numeric, d text[]);
CREATE TABLE cp (id int PRIMARY KEY, c comp);
CREATE TABLE ar (id int PRIMARY KEY, t text[], i int8[], n numeric[], d date[], b bytea[]);
CREATE TABLE copysrc (id int PRIMARY KEY, t text, n numeric, b bytea, a text[], ts timestamptz, f float8, j jsonb)`

var ctx = context.Background()

// pgNumParse: pgx's text parsing of a numeric (parseNumericString, then
// the scientific form, as pgtype's text decoder).
func pgNumParse(s string) (pgtype.Numeric, error) {
	var n pgtype.Numeric
	if err := n.Scan(s); err == nil {
		return n, nil
	}
	n = pgtype.Numeric{}
	err := n.ScanScientific(s)
	return n, err
}

func numCanon(n pgtype.Numeric) string {
	if !n.Valid {
		return "null"
	}
	v, err := n.Value()
	if err != nil {
		return "err"
	}
	return v.(string)
}

func edgeCanon[T any](t pgtype.BoundType, v T, f func(T) string) string {
	switch t {
	case pgtype.Inclusive:
		return "[" + f(v)
	case pgtype.Exclusive:
		return "(" + f(v)
	}
	return "U"
}

func rangeCanon[T any](rg pgtype.Range[T], f func(T) string) string {
	if !rg.Valid {
		return "null"
	}
	if rg.LowerType == pgtype.Empty {
		return "empty"
	}
	return edgeCanon(rg.LowerType, rg.Lower, f) + "," + edgeCanon(rg.UpperType, rg.Upper, f)
}

func dateCanon(d pgtype.Date) string {
	if d.InfinityModifier != pgtype.Finite {
		return "inf"
	}
	return fmt.Sprintf("%d-%02d-%02d", d.Time.Year(), int(d.Time.Month()), d.Time.Day())
}

// pgSetup makes the schema and copysrc's rows (the COPY TO cases read it).
func pgSetup(c *pgx.Conn) {
	if _, err := c.Exec(ctx, pgSchema); err != nil {
		die("schema: %v", err)
	}
	r := rand.New(rand.NewPCG(seed(), 5))
	for i := 1; i <= 400; i++ {
		var t any = arrTexts[r.IntN(len(arrTexts))] + randText(r)
		t = strings.ReplaceAll(t.(string), "\x00", "")
		if r.IntN(8) == 0 {
			t = nil
		}
		_, err := c.Exec(ctx, "INSERT INTO copysrc VALUES ($1, $2, $3::numeric, $4, $5, $6, $7, $8)", i, t, randRangeVal(r, "num"),
			randBytes(r, r.IntN(20)), []string{arrTexts[r.IntN(len(arrTexts))], "x"}, randTime(r), r.NormFloat64()*1e6, `{"k": "vé", "n": [1, 2.5]}`)
		if err != nil {
			die("copysrc: %v", err)
		}
	}
}

func pgRun(dsn, casesPath string) {
	c := pgConn(dsn)
	defer c.Close(ctx)
	pgSetup(c)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	f, err := os.Open(casesPath)
	if err != nil {
		die("%v", err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<22)
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		id := p[0]
		switch p[1] {
		case "num":
			s := *untok(p[2])
			n, err := pgNumParse(s)
			if err != nil {
				fmt.Fprintf(w, "%s N parse=err\n", id)
				continue
			}
			// read back from the server's text, as Xo's driver does
			// (pgx's binary numeric drops the scale of a zero: 0.000)
			var srv string
			back := pgtype.Numeric{}
			err = c.QueryRow(ctx, "SELECT $1::numeric::text", n).Scan(&srv)
			if err != nil {
				srv = "err"
			} else {
				back, _ = pgNumParse(srv)
			}
			fl := pgFloat(n)
			iv, ierr := n.Int64Value()
			is := "none"
			if ierr == nil && iv.Valid {
				is = strconv.FormatInt(iv.Int64, 10)
			}
			fmt.Fprintf(w, "%s N parse=%s srv=%s back=%s f=%s i=%s\n", id, numCanon(n), srv, numCanon(back), canon(fl.Float64), is)
		case "range":
			pgRangeCase(c, w, id, p[2:])
		case "arr":
			pgArrCase(c, w, id, p[2:])
		case "comp":
			args := []any{}
			for _, t := range p[2:] {
				args = append(args, untok(t))
			}
			var a, b2, cc, d *string
			err := c.QueryRow(ctx, "SELECT (x).a::text, (x).b, (x).c::text, (x).d::text FROM (SELECT ROW($1::int, $2::text, $3::numeric, $4::text[])::comp AS x) s", args...).Scan(&a, &b2, &cc, &d)
			if err != nil {
				fmt.Fprintf(w, "%s C err\n", id)
				continue
			}
			var out []string
			for _, v := range []*string{a, b2, cc, d} {
				if v == nil {
					out = append(out, "N")
				} else {
					out = append(out, tok(*v))
				}
			}
			fmt.Fprintf(w, "%s C %s\n", id, strings.Join(out, ","))
			// Row.fields of the composite: each field's text as the
			// server writes it
			fmt.Fprintf(w, "%s F %s\n", id, strings.Join(out, ","))
		case "named":
			fmt.Fprintf(w, "%s Q %s\n", id, pgNamed(p))
		case "lo":
			fmt.Fprintf(w, "%s L %s\n", id, pgLo(c, p[2]))
		}
	}
}

func pgRangeCase(c *pgx.Conn, w *bufio.Writer, id string, p []string) {
	typ := p[0]
	sqlType := map[string]string{"int4": "int4range", "int8": "int8range", "num": "numrange", "date": "daterange", "ts": "tsrange", "tstz": "tstzrange"}[typ]
	bt := func(s string) pgtype.BoundType {
		return map[string]pgtype.BoundType{"I": pgtype.Inclusive, "E": pgtype.Exclusive, "U": pgtype.Unbounded}[s]
	}
	empty := p[1] == "empty"
	var arg any
	var lt, ht pgtype.BoundType
	if !empty {
		lt, ht = bt(p[3]), bt(p[4])
	}
	mk := func(l, u any) {}
	_ = mk
	ts := func(s string) time.Time { n, _ := strconv.ParseInt(s, 10, 64); return time.Unix(0, n).UTC() }
	dt := func(s string) pgtype.Date {
		neg := strings.HasPrefix(s, "-")
		q := strings.Split(strings.TrimPrefix(s, "-"), "-")
		y := atoi(q[0])
		if neg {
			y = -y
		}
		return pgtype.Date{Time: time.Date(y, time.Month(atoi(q[1])), atoi(q[2]), 0, 0, 0, 0, time.UTC), Valid: true}
	}
	num := func(s string) pgtype.Numeric { var n pgtype.Numeric; n.Scan(s); return n }
	switch typ {
	case "int4", "int8":
		rg := pgtype.Range[pgtype.Int8]{Valid: true}
		if empty {
			rg.LowerType, rg.UpperType = pgtype.Empty, pgtype.Empty
		} else {
			a, _ := strconv.ParseInt(p[1], 10, 64)
			b, _ := strconv.ParseInt(p[2], 10, 64)
			rg.Lower, rg.Upper, rg.LowerType, rg.UpperType = pgtype.Int8{Int64: a, Valid: true}, pgtype.Int8{Int64: b, Valid: true}, lt, ht
		}
		arg = rg
	case "num":
		rg := pgtype.Range[pgtype.Numeric]{Valid: true}
		if empty {
			rg.LowerType, rg.UpperType = pgtype.Empty, pgtype.Empty
		} else {
			rg.Lower, rg.Upper, rg.LowerType, rg.UpperType = num(p[1]), num(p[2]), lt, ht
		}
		arg = rg
	case "date":
		rg := pgtype.Range[pgtype.Date]{Valid: true}
		if empty {
			rg.LowerType, rg.UpperType = pgtype.Empty, pgtype.Empty
		} else {
			rg.Lower, rg.Upper, rg.LowerType, rg.UpperType = dt(p[1]), dt(p[2]), lt, ht
		}
		arg = rg
	case "ts":
		rg := pgtype.Range[pgtype.Timestamp]{Valid: true}
		if empty {
			rg.LowerType, rg.UpperType = pgtype.Empty, pgtype.Empty
		} else {
			rg.Lower, rg.Upper, rg.LowerType, rg.UpperType = pgtype.Timestamp{Time: ts(p[1]), Valid: true}, pgtype.Timestamp{Time: ts(p[2]), Valid: true}, lt, ht
		}
		arg = rg
	case "tstz":
		rg := pgtype.Range[pgtype.Timestamptz]{Valid: true}
		if empty {
			rg.LowerType, rg.UpperType = pgtype.Empty, pgtype.Empty
		} else {
			rg.Lower, rg.Upper, rg.LowerType, rg.UpperType = pgtype.Timestamptz{Time: ts(p[1]), Valid: true}, pgtype.Timestamptz{Time: ts(p[2]), Valid: true}, lt, ht
		}
		arg = rg
	}
	q := fmt.Sprintf("SELECT $1::%s::text, $1::%s", sqlType, sqlType)
	var srv string
	var back string
	var err error
	switch typ {
	case "int4", "int8":
		var rg pgtype.Range[pgtype.Int8]
		err = c.QueryRow(ctx, q, arg).Scan(&srv, &rg)
		back = rangeCanon(rg, func(v pgtype.Int8) string { return strconv.FormatInt(v.Int64, 10) })
	case "num":
		// the text format, as Xo's driver reads it: pgx's binary numeric
		// drops a zero's scale (0.000 reads as 0)
		var rg pgtype.Range[pgtype.Numeric]
		err = c.QueryRow(ctx, q, pgx.QueryExecModeSimpleProtocol, arg).Scan(&srv, &rg)
		back = rangeCanon(rg, numCanon)
	case "date":
		var rg pgtype.Range[pgtype.Date]
		err = c.QueryRow(ctx, q, arg).Scan(&srv, &rg)
		back = rangeCanon(rg, dateCanon)
	case "ts":
		var rg pgtype.Range[pgtype.Timestamp]
		err = c.QueryRow(ctx, q, arg).Scan(&srv, &rg)
		back = rangeCanon(rg, func(v pgtype.Timestamp) string { return strconv.FormatInt(v.Time.UnixNano(), 10) })
	case "tstz":
		var rg pgtype.Range[pgtype.Timestamptz]
		err = c.QueryRow(ctx, q, arg).Scan(&srv, &rg)
		back = rangeCanon(rg, func(v pgtype.Timestamptz) string { return strconv.FormatInt(v.Time.UnixNano(), 10) })
	}
	if err != nil {
		fmt.Fprintf(w, "%s R err:%s\n", id, pgCode(err))
		return
	}
	fmt.Fprintf(w, "%s R srv=%s back=%s\n", id, tok(srv), back)
}

func pgCode(err error) string {
	s := err.Error()
	if i := strings.Index(s, "SQLSTATE "); i >= 0 {
		return strings.TrimRight(s[i+9:], ")")
	}
	return "driver"
}

func pgArrCase(c *pgx.Conn, w *bufio.Writer, id string, p []string) {
	typ := p[0]
	els := []*string{}
	for _, t := range p[2:] {
		e := untok(t)
		if e != nil && typ == "date" {
			// pgx's Date encoder refuses years before 1: send the
			// server's own text ("0153-03-25 BC") and cast
			d := pgDateText(*e)
			e = &d
		}
		els = append(els, e)
	}
	var arg any
	switch typ {
	case "bytea":
		bs := [][]byte{}
		for _, e := range els {
			if e == nil {
				bs = append(bs, nil)
			} else {
				bs = append(bs, []byte(*e))
			}
		}
		arg = bs
	default:
		arg = els
	}
	var srv string
	cast := ""
	if typ == "date" {
		cast = "::text[]"
	}
	err := c.QueryRow(ctx, fmt.Sprintf("SELECT $1%s::%s[]::text", cast, typ), arg).Scan(&srv)
	if err != nil {
		fmt.Fprintf(w, "%s A err:%s\n", id, pgCode(err))
		return
	}
	// read back: each element's text as pgx scans it into its type
	var out []string
	switch typ {
	case "text":
		var a []*string
		err = c.QueryRow(ctx, "SELECT $1::text[]", arg).Scan(&a)
		for _, e := range a {
			if e == nil {
				out = append(out, "N")
			} else {
				out = append(out, tok(*e))
			}
		}
	case "int8":
		var a []pgtype.Int8
		err = c.QueryRow(ctx, "SELECT $1::int8[]", arg).Scan(&a)
		for _, e := range a {
			if !e.Valid {
				out = append(out, "N")
			} else {
				out = append(out, canon(e.Int64))
			}
		}
	case "numeric":
		var a []*string
		err = c.QueryRow(ctx, "SELECT $1::numeric[]::text[]", arg).Scan(&a)
		for _, e := range a {
			if e == nil {
				out = append(out, "N")
			} else {
				n, _ := pgNumParse(*e)
				out = append(out, numCanon(n))
			}
		}
	case "date":
		var a []pgtype.Date
		err = c.QueryRow(ctx, "SELECT $1::text[]::date[]", arg).Scan(&a)
		for _, e := range a {
			if !e.Valid {
				out = append(out, "N")
			} else {
				out = append(out, dateCanon(e))
			}
		}
	case "bytea":
		var a [][]byte
		err = c.QueryRow(ctx, "SELECT $1::bytea[]", arg).Scan(&a)
		for _, e := range a {
			if e == nil {
				out = append(out, "N")
			} else {
				out = append(out, canon(e))
			}
		}
	}
	if err != nil {
		fmt.Fprintf(w, "%s A err:%s\n", id, pgCode(err))
		return
	}
	fmt.Fprintf(w, "%s A srv=%s back=%s\n", id, tok(srv), strings.Join(out, ","))
}

// pgLo runs the ops in one transaction on a new large object: w<hex>
// write, s<off>,<whence> seek, r<n> read, t<size> truncate, T tell.
func pgLo(c *pgx.Conn, ops string) string {
	tx, err := c.Begin(ctx)
	if err != nil {
		return "begin-err"
	}
	defer tx.Rollback(ctx)
	los := tx.LargeObjects()
	oid, err := los.Create(ctx, 0)
	if err != nil {
		return "create-err"
	}
	lo, err := los.Open(ctx, oid, pgx.LargeObjectModeRead|pgx.LargeObjectModeWrite)
	if err != nil {
		return "open-err"
	}
	var out []string
	for _, op := range strings.Split(ops, ";") {
		var res string
		switch op[0] {
		case 'w':
			b, _ := hex.DecodeString(op[1:])
			n, err := lo.Write(b)
			res = fmt.Sprintf("w%d", n)
			if err != nil {
				res += ":" + pgCode(err)
			}
		case 's':
			a, b, _ := strings.Cut(op[1:], ",")
			n, err := lo.Seek(int64(atoi(a)), atoi(b))
			res = fmt.Sprintf("s%d", n)
			if err != nil {
				res = "s:" + pgCode(err)
			}
		case 'r':
			buf := make([]byte, atoi(op[1:]))
			n, err := lo.Read(buf)
			sum := sha256.Sum256(buf[:n])
			res = fmt.Sprintf("r%d:%x", n, sum[:6])
			if err != nil && err.Error() != "EOF" {
				res += ":" + pgCode(err)
			}
		case 't':
			err := lo.Truncate(int64(atoi(op[1:])))
			res = "t"
			if err != nil {
				res = "t:" + pgCode(err)
			}
		case 'T':
			n, err := lo.Tell()
			res = fmt.Sprintf("T%d", n)
			if err != nil {
				res = "T:" + pgCode(err)
			}
		}
		out = append(out, res)
		if strings.Contains(res, ":") && !strings.HasPrefix(res, "r") {
			break // the transaction is aborted
		}
	}
	return strings.Join(out, ";")
}

// pgFeat DSN: COPY TO in text, csv and binary of copysrc (and a failing
// one): length and sha256 of what pgconn's CopyTo wrote.
func pgFeat(dsn, out string) {
	writeFile(out, strings.Join(pgCopyQueries, "\n")+"\n")
	c := pgConn(dsn)
	defer c.Close(ctx)
	for _, q := range pgCopyQueries {
		var buf bytes.Buffer
		tag, err := c.PgConn().CopyTo(ctx, &buf, q)
		if err != nil {
			fmt.Printf("copy %s err:%s len=%d\n", tok(q), pgCode(err), buf.Len())
			continue
		}
		sum := sha256.Sum256(buf.Bytes())
		fmt.Printf("copy %s rows=%d len=%d sha=%x\n", tok(q), tag.RowsAffected(), buf.Len(), sum[:8])
	}
}

var pgCopyQueries = []string{
	"COPY copysrc TO STDOUT",
	"COPY (SELECT * FROM copysrc ORDER BY id) TO STDOUT",
	"COPY (SELECT * FROM copysrc ORDER BY id) TO STDOUT WITH (FORMAT csv, HEADER true)",
	"COPY (SELECT * FROM copysrc ORDER BY id) TO STDOUT WITH (FORMAT binary)",
	"COPY (SELECT id, t FROM copysrc WHERE t IS NULL ORDER BY id) TO STDOUT WITH (FORMAT csv, NULL 'NULL', QUOTE '''')",
	"COPY (SELECT * FROM copysrc WHERE false) TO STDOUT",
	"COPY (SELECT g, repeat('x', 1000) FROM generate_series(1, 20000) g) TO STDOUT",
	"COPY (SELECT 1/(id - 200) FROM copysrc ORDER BY id) TO STDOUT",
	"COPY no_such TO STDOUT",
}

// pgDump is unused (kept for the dispatch table).
func pgDump(string, string, string) {}

func pgNamed(p []string) string {
	q := *untok(p[3])
	m := map[string]any{}
	for _, kv := range p[5:] {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = int64(atoi(v))
	}
	var q2 string
	var a2 []any
	var err error
	if p[2] == "true" {
		q2, a2, err = pgx.StrictNamedArgs(m).RewriteQuery(ctx, nil, q, nil)
	} else {
		q2, a2, err = pgx.NamedArgs(m).RewriteQuery(ctx, nil, q, nil)
	}
	if err != nil {
		return "err"
	}
	var as []string
	for _, a := range a2 {
		as = append(as, canon(a))
	}
	return tok(q2) + " " + strings.Join(as, ",")
}

// pgPure CASES: what needs no server (named args, numeric parsing): the
// part the Go backend can run too.
func pgPure(casesPath string) {
	data, _ := os.ReadFile(casesPath)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		p := strings.Fields(line)
		switch p[1] {
		case "named":
			fmt.Printf("%s Q %s\n", p[0], pgNamed(p))
		case "num":
			n, err := pgNumParse(*untok(p[2]))
			if err != nil {
				fmt.Printf("%s P err\n", p[0])
				continue
			}
			fl := pgFloat(n)
			iv, ierr := n.Int64Value()
			is := "none"
			if ierr == nil && iv.Valid {
				is = strconv.FormatInt(iv.Int64, 10)
			}
			fmt.Printf("%s P %s f=%s i=%s\n", p[0], numCanon(n), canon(fl.Float64), is)
		}
	}
}

// pgFloat: pgx's Float64Value, except that a value past Float's range is
// the infinity (pgx returns an error and 0 there; Xo's to_float answers
// +-Inf, its doc: "the nearest Float")
func pgFloat(n pgtype.Numeric) pgtype.Float8 {
	fl, err := n.Float64Value()
	if err != nil {
		v, _ := strconv.ParseFloat(numCanon(n), 64)
		return pgtype.Float8{Float64: v, Valid: true}
	}
	return fl
}
