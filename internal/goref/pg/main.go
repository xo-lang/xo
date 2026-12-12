// Command pg is std/sql's PostgreSQL driver reference program (task #1519,
// decision 0764 stage F): each request `ID case HEX` in, where HEX is the
// hex of a JSON object {"msgs":["hex",...],"changed":bool}, answered
// `ID HEXANSWER`: the hex of what pgx v5.11.0's pgconn reads for
// `SELECT c0` from a loopback server that speaks the simple query protocol
// and then writes the case's messages (closing the connection after them
// when the case is a changed one, as TestPgFuzz's server did).
//
// The answer is decision 0609/0648 item 8's form ("types ..." and
// "Row{cols: [...], vals: [...]}"), or the error text
// scripts/pgdiff/gopgx prints, exactly as that program renders them.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func q(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		case 0:
			b.WriteString(`\0`)
		case utf8.RuneError:
			b.WriteString(`\u{FFFD}`)
		default:
			if r < 0x20 || r == 0x7f {
				b.WriteString(`\x` + strconv.FormatUint(uint64(r)>>4, 16) + strconv.FormatUint(uint64(r)&15, 16))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func elemOf(oid uint32) int64 {
	m := map[uint32]int64{1000: 16, 1001: 17, 1003: 19, 1005: 21, 1007: 23, 1016: 20, 1009: 25, 1014: 1042, 1015: 1043, 1021: 700, 1022: 701, 1028: 26, 199: 114, 3807: 3802, 1115: 1114, 1185: 1184}
	if e, ok := m[oid]; ok {
		return e
	}
	return -1
}

func xoFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "+Inf"
	case math.IsInf(f, -1):
		return "-Inf"
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eEn") {
		s += ".0"
	}
	return s
}

// pgTime is a timestamp's (1114) or timestamptz's (1184) text read
// through pgtype's public Scan, as pgconn's callers read it: its grammar,
// offsets with seconds or past 24 hours (parseOffset), microseconds
// rounded half to even. Xo's Time is int64 nanoseconds from 1970: a time
// outside it, or infinity, is Text in std/sql (spec/std.md 10.9;
// TestPgTimePastTime). Before task #2017 a hand parse (time.Parse
// RFC 3339) printed +00:00:12 and -48 as Text.
func pgTime(oid uint32, s string) (time.Time, bool) {
	var x time.Time
	m := pgtype.NewMap()
	if oid == 1184 {
		var v pgtype.Timestamptz
		if err := m.Scan(pgtype.TimestamptzOID, pgtype.TextFormatCode, []byte(s), &v); err != nil || !v.Valid || v.InfinityModifier != pgtype.Finite {
			return time.Time{}, false
		}
		x = v.Time
	} else {
		var v pgtype.Timestamp
		if err := m.Scan(pgtype.TimestampOID, pgtype.TextFormatCode, []byte(s), &v); err != nil || !v.Valid || v.InfinityModifier != pgtype.Finite {
			return time.Time{}, false
		}
		x = v.Time
	}
	if x.Before(time.Unix(0, math.MinInt64)) || x.After(time.Unix(0, math.MaxInt64)) {
		return time.Time{}, false
	}
	return x, true
}

func val(oid uint32, s string) string {
	switch oid {
	case 16:
		return fmt.Sprintf("Flag(b: %v)", s == "t")
	case 20, 21, 23, 26, 28, 29, 5069:
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return fmt.Sprintf("Integer(n: %d)", n)
		}
	case 700, 701:
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return "Real(f: " + xoFloat(f) + ")"
		}
	case 17:
		if strings.HasPrefix(s, `\x`) {
			if b, err := hex.DecodeString(s[2:]); err == nil {
				return "Blob(b: b" + q(string(b))[0:] + ")"
			}
		}
	case 114, 3802:
		return "JsonText(s: " + q(s) + ")"
	case 1184, 1114:
		if t, ok := pgTime(oid, s); ok {
			return "At(t: " + t.UTC().Format(time.RFC3339Nano) + ")"
		}
	}
	if e := elemOf(oid); e >= 0 {
		if a, ok := nestedArray(s, uint32(e)); ok {
			return a
		}
		if items, ok := parseArray(s, uint32(e)); ok {
			return "Array(items: [" + strings.Join(items, ", ") + "])"
		}
	}
	return "Text(s: " + q(s) + ")"
}

// nestedArray is a multi-dimensional literal ({{1,2},{3,4}}) read through
// pgtype's public Scan (its elements and dimensions, parseUntypedTextArray),
// one Array per sub-array, as std/sql reads it since task #1776 (the
// drawn-result property failed on it at seed 202, task #2017). A literal
// with bounds ([1:2]={...}) or one pgtype refuses (ragged) is not one.
func nestedArray(s string, elem uint32) (string, bool) {
	if !strings.HasPrefix(s, "{{") {
		return "", false
	}
	var a pgtype.Array[pgtype.Text]
	if err := pgtype.NewMap().Scan(pgtype.TextArrayOID, pgtype.TextFormatCode, []byte(s), &a); err != nil || !a.Valid || len(a.Dims) < 2 {
		return "", false
	}
	items := make([]string, len(a.Elements))
	for i, e := range a.Elements {
		if e.Valid {
			items[i] = val(elem, e.String)
		} else {
			items[i] = "Null"
		}
	}
	var nest func(d, off int) (string, int)
	nest = func(d, off int) (string, int) {
		parts := make([]string, a.Dims[d].Length)
		for k := range parts {
			if d == len(a.Dims)-1 {
				parts[k] = items[off]
				off++
			} else {
				parts[k], off = nest(d+1, off)
			}
		}
		return "Array(items: [" + strings.Join(parts, ", ") + "])", off
	}
	out, _ := nest(0, 0)
	return out, true
}

func parseArray(s string, elem uint32) ([]string, bool) {
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return nil, false
	}
	out := []string{}
	if len(s) == 2 {
		return out, true
	}
	i := 1
	for i < len(s)-1 {
		if s[i] == '{' {
			return nil, false
		}
		var cur strings.Builder
		quoted := false
		if s[i] == '"' {
			quoted = true
			i++
			for i < len(s)-1 && s[i] != '"' {
				if s[i] == '\\' && i+1 < len(s) {
					i++
				}
				cur.WriteByte(s[i])
				i++
			}
			// a quoted element ends at its quote, then a comma or the
			// closing brace, as pgtype's arrayParseQuotedValue and std/sql
			// read it: {"x\\y#} (a changed case, task #2036, seed 206)
			// was read to the brace and kept as an array
			if i >= len(s)-1 || s[i] != '"' || (i+1 < len(s)-1 && s[i+1] != ',') {
				return nil, false
			}
			i++
		} else {
			for i < len(s)-1 && s[i] != ',' {
				cur.WriteByte(s[i])
				i++
			}
		}
		t := cur.String()
		if !quoted && t == "NULL" {
			out = append(out, "Null")
		} else {
			out = append(out, val(elem, t))
		}
		if i < len(s)-1 && s[i] == ',' {
			i++
		}
	}
	return out, true
}

// params is the text form of each argument of a case line (after " ;; ",
// separated by " | "): T:text, I:int, F:float, B:t or f, N (NULL),
// X:hex (bytea), J:json, D:RFC 3339 time, A:ints and S:strs (comma
// separated, N for NULL), as std/sql's driver sends them.

func readAll(mrr *pgconn.MultiResultReader) ([]*pgconn.Result, error) {
	var res []*pgconn.Result
	for mrr.NextResult() {
		rr := mrr.ResultReader()
		fds := append([]pgconn.FieldDescription(nil), rr.FieldDescriptions()...)
		r := rr.Read()
		if r.FieldDescriptions == nil && fds != nil {
			r.FieldDescriptions = fds
		}
		res = append(res, r)
	}
	err := mrr.Close()
	return res, err
}

// batchItems are a BATCH line's queries (decision 0648 item 15): items
// separated by " || ", each a query with " ;; " arguments, "N*" before
// one repeating it N times.

func printRows(r *pgconn.Result) {
	var cols []string
	for _, f := range r.FieldDescriptions {
		cols = append(cols, q(f.Name))
	}
	for _, row := range r.Rows {
		if len(row) != len(r.FieldDescriptions) {
			// pgconn keeps a DataRow of another width than the
			// RowDescription (a hostile server's, internal/stdtest
			// TestPgFuzz): there is no reference answer, and Xo must refuse
			fmt.Println("width pgconn")
			return
		}
	}
	fmt.Println(colTypes(r.FieldDescriptions))
	for _, row := range r.Rows {
		var vals []string
		for i, v := range row {
			if v == nil {
				vals = append(vals, "Null")
			} else {
				vals = append(vals, val(r.FieldDescriptions[i].DataTypeOID, string(v)))
			}
		}
		fmt.Printf("Row{cols: [%s], vals: [%s]}\n", strings.Join(cols, ", "), strings.Join(vals, ", "))
	}
}

var typeMap = pgtype.NewMap()

// colTypes is pgx stdlib's Rows.ColumnType* for each field (decision
// 0609): ColumnTypeDatabaseTypeName, ColumnTypeLength and
// ColumnTypePrecisionScale as stdlib/sql.go computes them from the
// field's OID and modifier. "-" where stdlib says ok = false.
func colTypes(fs []pgconn.FieldDescription) string {
	var out []string
	for _, f := range fs {
		name := strconv.FormatInt(int64(f.DataTypeOID), 10)
		if dt, ok := typeMap.TypeForOID(f.DataTypeOID); ok {
			name = strings.ToUpper(dt.Name)
		}
		length := "-"
		switch f.DataTypeOID {
		case pgtype.TextOID, pgtype.ByteaOID:
			length = strconv.FormatInt(math.MaxInt64, 10)
		case pgtype.VarcharOID, pgtype.BPCharOID:
			length = strconv.FormatInt(int64(f.TypeModifier-4), 10)
		case pgtype.VarbitOID:
			length = strconv.FormatInt(int64(f.TypeModifier), 10)
		}
		ps := "-"
		if f.DataTypeOID == pgtype.NumericOID {
			mod := f.TypeModifier - 4
			ps = fmt.Sprintf("%d,%d", (mod>>16)&0xffff, mod&0xffff)
		}
		// Xo's Str holds UTF-8: each byte of a name that is not is a U+FFFD
		// there, as in the Row line ([]rune's rule; strings.ToValidUTF8 made
		// a run of them one, sql fuzz seed 351, task #2017)
		out = append(out, fmt.Sprintf("%s:%s:%s:%s", string([]rune(f.Name)), name, length, ps))
	}
	return "types " + strings.Join(out, " ")
}

// typed is a `TYPED KIND SELECT ...` line (decision 0679): each cell of
// the result scanned by pgx's pgtype from its text, as KIND (uuid, date,
// time, interval, inet), printed as std/sql's typed reader's value's

type pCase struct {
	Msgs    []string `json:"msgs"`
	Changed bool     `json:"changed"`
}

func be32(n int) []byte    { b := make([]byte, 4); binary.BigEndian.PutUint32(b, uint32(n)); return b }
func cstr(s string) []byte { return append([]byte(s), 0) }

// msg frames one backend message: its type byte and a length that counts
// the length itself and the body.
func msg(typ byte, body []byte) []byte {
	b := []byte{typ, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(b[1:], uint32(len(body)+4))
	return append(b, body...)
}

var hello = func() []byte {
	var w bytes.Buffer
	w.Write(msg('R', be32(0)))
	for _, kv := range [][2]string{{"server_version", "17.0"}, {"client_encoding", "UTF8"}, {"server_encoding", "UTF8"}, {"DateStyle", "ISO, MDY"}, {"integer_datetimes", "on"}, {"standard_conforming_strings", "on"}, {"TimeZone", "UTC"}} {
		w.Write(msg('S', append(cstr(kv[0]), cstr(kv[1])...)))
	}
	w.Write(msg('K', append(be32(1), be32(2)...)))
	w.Write(msg('Z', []byte{'I'}))
	return w.Bytes()
}()

var ready = msg('Z', []byte{'I'})

// serveCase answers one connection: the startup (a refused SSL or GSS
// request, then the version), the hello, and the case's messages for
// SELECT c0; a changed case ends the connection after them.
func serveCase(c net.Conn, msgs [][]byte, changed bool) {
	defer c.Close()
	br := bufio.NewReader(c)
	for {
		var hdr [8]byte
		if _, err := io.ReadFull(br, hdr[:]); err != nil {
			return
		}
		n := int(binary.BigEndian.Uint32(hdr[:4]))
		code := binary.BigEndian.Uint32(hdr[4:])
		if n < 8 || n > 1<<16 {
			return
		}
		if _, err := io.CopyN(io.Discard, br, int64(n-8)); err != nil {
			return
		}
		if code == 80877103 || code == 80877104 {
			if _, err := c.Write([]byte{'N'}); err != nil {
				return
			}
			continue
		}
		if code != 196608 {
			return
		}
		break
	}
	if _, err := c.Write(hello); err != nil {
		return
	}
	for {
		typ, err := br.ReadByte()
		if err != nil {
			return
		}
		var lb [4]byte
		if _, err := io.ReadFull(br, lb[:]); err != nil {
			return
		}
		n := int(binary.BigEndian.Uint32(lb[:]))
		if n < 4 || n > 1<<20 {
			return
		}
		body := make([]byte, n-4)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}
		switch typ {
		case 'X':
			return
		case 'Q':
			q := strings.TrimRight(string(body), "\x00")
			if strings.HasPrefix(q, "--") {
				if _, err := c.Write(append(msg('I', nil), ready...)); err != nil {
					return
				}
				continue
			}
			if !strings.HasPrefix(q, "SELECT c0") {
				if _, err := c.Write(append(msg('E', append(cstr("C"), cstr("42601")...)), ready...)); err != nil {
					return
				}
				continue
			}
			var out bytes.Buffer
			for _, m := range msgs {
				out.Write(m)
			}
			if _, err := c.Write(out.Bytes()); err != nil {
				return
			}
			if changed {
				return
			}
		}
	}
}

// rowsInto is printRows, to a builder (a DataRow of another width than the
// RowDescription is "width pgconn", as that program prints it).
func rowsInto(sb *strings.Builder, r *pgconn.Result) {
	var cols []string
	for _, f := range r.FieldDescriptions {
		cols = append(cols, q(f.Name))
	}
	for _, row := range r.Rows {
		if len(row) != len(r.FieldDescriptions) {
			sb.WriteString("\nwidth pgconn")
			return
		}
	}
	for _, row := range r.Rows {
		var vals []string
		for i, v := range row {
			if v == nil {
				vals = append(vals, "Null")
			} else {
				vals = append(vals, val(r.FieldDescriptions[i].DataTypeOID, string(v)))
			}
		}
		sb.WriteString(fmt.Sprintf("\nRow{cols: [%s], vals: [%s]}", strings.Join(cols, ", "), strings.Join(vals, ", ")))
	}
}

func answerCase(b []byte) (out string) {
	var cs pCase
	if err := json.Unmarshal(b, &cs); err != nil {
		return "err json"
	}
	msgs := make([][]byte, len(cs.Msgs))
	for i, h := range cs.Msgs {
		x, err := hex.DecodeString(h)
		if err != nil {
			return "err hex"
		}
		msgs[i] = x
	}
	l, err := listenCase()
	if err != nil {
		return "err listen"
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		c, err := l.Accept()
		if err != nil {
			return
		}
		serveCase(c, msgs, cs.Changed)
	}()
	defer l.Close()
	ctx := context.Background()
	c, err := pgconn.Connect(ctx, "postgres://app@"+l.Addr().String()+"/app?sslmode=disable")
	if err != nil {
		return "error connect"
	}
	defer func() {
		if p := recover(); p != nil {
			out = "panic pgconn"
		}
		c.Close(ctx)
		l.Close()
		<-done
	}()
	res, err := readAll(c.Exec(ctx, "SELECT c0"))
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) {
			return "error " + pe.Code + " " + pe.Message
		}
		return "error " + err.Error()
	}
	if len(res) == 0 {
		return "error no result"
	}
	r := res[len(res)-1]
	var sb strings.Builder
	sb.WriteString(colTypes(r.FieldDescriptions))
	rowsInto(&sb, r)
	return sb.String()
}

// answerText is kind text: one value of a result's text format decoded by
// pgx's pgtype codec for its OID (part 2 of task #1645): a JSON object
// {"oid":N,"hex":"..."} in, the rendered value or "ERR:<text>".
func answerText(b []byte) string {
	var in struct {
		OID uint32 `json:"oid"`
		Hex string `json:"hex"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return "ERR:json"
	}
	src, err := hex.DecodeString(in.Hex)
	if err != nil {
		return "ERR:hex"
	}
	m := pgtype.NewMap()
	t, ok := m.TypeForOID(in.OID)
	if !ok {
		return "ERR:unknown oid"
	}
	v, err := t.Codec.DecodeValue(m, in.OID, 0, src)
	if err != nil {
		return "ERR:" + err.Error()
	}
	return "OK:" + renderPG(in.OID, v)
}

// renderPG renders a pgtype value in the corpus's form: digits, t/f, the
// bytes' hex, a time as RFC 3339 in UTC, an array as {a,b}, NULL, or the
// text as it came.
func renderPG(oid uint32, v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case bool:
		if x {
			return "t"
		}
		return "f"
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case pgtype.InfinityModifier:
		return x.String()
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float32:
		return strconv.FormatFloat(float64(x), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case []byte:
		return hex.EncodeToString(x)
	case string:
		return x
	case time.Time:
		return x.UTC().Format(time.RFC3339Nano)
	case map[string]any:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprintf("ERR:render %T", v)
		}
		return string(b)
	case []any:
		var sb strings.Builder
		sb.WriteByte('{')
		for i, e := range x {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(renderPG(0, e))
		}
		sb.WriteByte('}')
		return sb.String()
	default:
		return fmt.Sprintf("ERR:render %T", v)
	}
}

// answerConfig is kind config: pgconn.ParseConfig with the environment's
// PG* variables unset (std/sql reads no environment, decision 0278), the
// fields std/sql's Config declares answered as a JSON object: user,
// password, db, hosts, ports and the sorted runtime parameters. An
// unparsable string answers "ERR:<text>".
func answerConfig(b []byte) string {
	for _, k := range []string{"PGHOST", "PGPORT", "PGUSER", "PGPASSWORD", "PGDATABASE", "PGSSLMODE",
		"PGAPPNAME", "PGSERVICE", "PGSERVICEFILE", "PGPASSFILE", "PGSSLCERT", "PGSSLKEY",
		"PGSSLROOTCERT", "PGTARGETSESSIONATTRS", "PGCONNECT_TIMEOUT", "PGOPTIONS", "PGREQUIRESSL"} {
		os.Unsetenv(k)
	}
	cfg, err := pgconn.ParseConfig(string(b))
	if err != nil {
		return "ERR:" + err.Error()
	}
	hosts := []string{cfg.Host}
	ports := []int{int(cfg.Port)}
	for _, f := range cfg.Fallbacks {
		hosts = append(hosts, f.Host)
		ports = append(ports, int(f.Port))
	}
	var params []string
	for k, v := range cfg.RuntimeParams {
		params = append(params, k+"="+v)
	}
	sort.Strings(params)
	out, err := json.Marshal(map[string]any{
		"user":     cfg.User,
		"password": cfg.Password,
		"db":       cfg.Database,
		"hosts":    hosts,
		"ports":    ports,
		"params":   params,
		// the dial timeout connect_timeout gives, in whole seconds
		"timeout": int(cfg.ConnectTimeout / time.Second),
	})
	if err != nil {
		return "ERR:marshal"
	}
	return string(out)
}

// answerArray is kind parray: a text array literal read through pgtype's
// public Scan (Map.Scan with the text[] OID and text format), rendered as
// "ok " and each element's text in hex, comma separated, or "err " and the
// error text.
func answerArray(src string) string {
	var dst []string
	if err := pgtype.NewMap().Scan(pgtype.TextArrayOID, pgtype.TextFormatCode, []byte(src), &dst); err != nil {
		return "err " + err.Error()
	}
	parts := make([]string, len(dst))
	for i, e := range dst {
		parts[i] = hex.EncodeToString([]byte(e))
	}
	return "ok " + strings.Join(parts, ",")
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
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "pg: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		var ans string
		if f[1] == "case" {
			ans = answerCase(b)
		} else if f[1] == "text" {
			ans = answerText(b)
		} else if f[1] == "config" {
			ans = answerConfig(b)
		} else if f[1] == "parray" {
			ans = answerArray(string(b))
		} else {
			ans = "err kind"
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
}

// lastPort is the port the case before this one listened on (task #2038):
// each case listened on a new port, which with the client's and the
// TIME_WAIT left by every case ran a long property row out of ports (sql
// fuzz seed 225 failed after 115000 cases with this side answering "err
// listen"), as Xo's peer_listen did before task #2034. A case listens on
// the port the one before it closed (SO_REUSEADDR, which Go sets), and on
// any free port when that fails.
var lastPort = "0"

// listenCase is one case's listener, closed by the case as before.
func listenCase() (net.Listener, error) {
	l, err := net.Listen("tcp", "127.0.0.1:"+lastPort)
	if err != nil && lastPort != "0" {
		l, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err == nil {
		_, lastPort, _ = net.SplitHostPort(l.Addr().String())
	}
	return l, err
}
