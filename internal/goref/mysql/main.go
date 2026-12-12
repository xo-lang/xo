// Command mysql is std/sql's MySQL driver reference program (task #1519,
// decision 0764 stage F): each request `ID case HEX` in, where HEX is the
// hex of a JSON object {"packets":["hex",...],"close":bool}, answered
// `ID HEXANSWER`: the hex of what go-sql-driver/mysql v1.10.1's client
// reads for `SELECT c0` from a loopback server that speaks MySQL's
// handshake (mysql_native_password, classic EOF packets) and then writes
// the case's result-set packets, closing the connection after them when
// the case says so.
//
// The answer is decision 0648 item 8's form ("types NAME:TYPE:P,S:NULL
// ..." and "Row{cols: [...], vals: [...]}"), or decision 0648 item 9's
// error ("error conn", "error Server ..." and the rest), as
// scripts/mysqldiff/gomysql prints them; "panic go-sql-driver" when the
// driver panics on a malformed packet, as that program reports it.
package main

import (
	"bufio"
	"bytes"
	"database/sql"
	"database/sql/driver"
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

	"github.com/go-sql-driver/mysql"
)

type mCase struct {
	Packets []string `json:"packets"`
	Close   bool     `json:"close"`
}

// q is Xo's Debug text of a Str (std/rt show.go quote).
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

func blob(b []byte) string { return "Blob(b: b" + q(string(b)) + ")" }

// Time's range in Xo: int64 nanoseconds since 1970.
var minTime, maxTime = time.Unix(0, math.MinInt64), time.Unix(0, math.MaxInt64)

// mysqlText is the server's text of a DATE, DATETIME or TIMESTAMP that
// go-sql-driver parsed (parseTime=true).
func mysqlText(t string, x time.Time, dec int64) string {
	if t == "DATE" {
		if x.IsZero() {
			return "0000-00-00"
		}
		return x.Format("2006-01-02")
	}
	layout, zero := "2006-01-02 15:04:05", "0000-00-00 00:00:00"
	if dec > 0 && dec <= 6 {
		layout += "." + strings.Repeat("0", int(dec))
		zero += "." + strings.Repeat("0", int(dec))
	}
	if x.IsZero() {
		return zero
	}
	return x.Format(layout)
}

// val is decision 0648 item 8's value of what go-sql-driver scanned.
func val(c *sql.ColumnType, v any) string {
	t := c.DatabaseTypeName()
	switch x := v.(type) {
	case nil:
		return "Null"
	case int64:
		return fmt.Sprintf("Integer(n: %d)", x)
	case uint64:
		if x > math.MaxInt64 {
			return "Text(s: " + q(strconv.FormatUint(x, 10)) + ")"
		}
		return fmt.Sprintf("Integer(n: %d)", x)
	case float32:
		return "Real(f: " + xoFloat(float64(x)) + ")"
	case float64:
		return "Real(f: " + xoFloat(x) + ")"
	case time.Time:
		if x.Before(minTime) || x.After(maxTime) {
			dec, _, _ := c.DecimalSize()
			return "Text(s: " + q(mysqlText(t, x, dec)) + ")"
		}
		return "At(t: " + x.UTC().Format(time.RFC3339Nano) + ")"
	case []byte:
		switch t {
		case "BIT", "GEOMETRY", "BINARY", "VARBINARY", "TINYBLOB", "BLOB", "MEDIUMBLOB", "LONGBLOB":
			return blob(x)
		case "JSON":
			return "JsonText(s: " + q(string(x)) + ")"
		}
		return "Text(s: " + q(string(x)) + ")"
	}
	return "Text(s: " + q(fmt.Sprint(v)) + ")"
}

func quotedAfter(msg, prefix string) string {
	i := strings.Index(msg, prefix+"'")
	if i < 0 {
		return ""
	}
	name, _, _ := strings.Cut(msg[i+len(prefix)+1:], "'")
	return name
}

// errLine is decision 0648 item 9's SqlErr of a server error.
func errLine(err error) string {
	var me *mysql.MySQLError
	if !errors.As(err, &me) {
		return "error conn"
	}
	state := string(me.SQLState[:])
	msg := fmt.Sprintf("Error %d (%s): %s", me.Number, state, me.Message)
	switch me.Number {
	case 1062, 1586, 1451, 1452, 1216, 1217, 1048, 1364, 3819:
		return "error Constraint " + state + " " + msg
	case 1064, 1149:
		return "error Syntax " + msg
	case 1146:
		return "error NoTable " + quotedAfter(me.Message, "Table ")
	case 1317, 3024:
		return "error Canceled"
	}
	return "error Server " + state + " " + msg
}

func colTypes(cts []*sql.ColumnType) string {
	var out []string
	for _, c := range cts {
		ps := "-"
		if c.DatabaseTypeName() == "DECIMAL" {
			if p, s, ok := c.DecimalSize(); ok {
				ps = fmt.Sprintf("%d,%d", p, s)
			}
		}
		null := "-"
		if n, ok := c.Nullable(); ok {
			null = strconv.FormatBool(n)
		}
		out = append(out, fmt.Sprintf("%s:%s:%s:%s", string([]rune(c.Name())), c.DatabaseTypeName(), ps, null))
	}
	return strings.Join(out, " ")
}

func selectLines(db *sql.DB, stmt string) (out []string, err error) {
	rows, err := db.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cts, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	out = []string{"types " + colTypes(cts)}
	var cols []string
	for _, c := range cts {
		cols = append(cols, q(c.Name()))
	}
	for rows.Next() {
		vs := make([]any, len(cts))
		ps := make([]any, len(cts))
		for i := range vs {
			ps[i] = &vs[i]
		}
		if err := rows.Scan(ps...); err != nil {
			return nil, err
		}
		var vals []string
		for i, v := range vs {
			vals = append(vals, val(cts[i], v))
		}
		out = append(out, fmt.Sprintf("Row{cols: [%s], vals: [%s]}", strings.Join(cols, ", "), strings.Join(vals, ", ")))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

var myOK = []byte{0, 0, 0, 2, 0, 0, 0}

func writePacket(w io.Writer, seq int, payload []byte) error {
	h := []byte{byte(len(payload)), byte(len(payload) >> 8), byte(len(payload) >> 16), byte(seq)}
	_, err := w.Write(append(h, payload...))
	return err
}

func readPacket(r *bufio.Reader) ([]byte, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, err
	}
	n := int(h[0]) | int(h[1])<<8 | int(h[2])<<16
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}

// serveCase answers one connection: MySQL's greeting, the client's
// handshake response and OK, then the case's packets for SELECT c0.
func serveCase(c net.Conn, packets [][]byte, closeAfter bool) {
	defer c.Close()
	const caps = 1 | 2 | 4 | 8 | 0x200 | 0x2000 | 0x8000 | 0x10000 | 0x20000 | 0x40000 | 0x80000 | 0x200000
	hs := []byte{10}
	hs = append(hs, []byte("8.4.0-fuzz\x00")...)
	hs = binary.LittleEndian.AppendUint32(hs, 7)
	hs = append(hs, []byte("abcdefgh\x00")...)
	hs = binary.LittleEndian.AppendUint16(hs, uint16(caps&0xffff))
	hs = append(hs, 255)
	hs = binary.LittleEndian.AppendUint16(hs, 2)
	hs = binary.LittleEndian.AppendUint16(hs, uint16(caps>>16))
	hs = append(hs, 21)
	hs = append(hs, make([]byte, 10)...)
	hs = append(hs, []byte("ijklmnopqrst\x00")...)
	hs = append(hs, []byte("mysql_native_password\x00")...)
	r := bufio.NewReader(c)
	if writePacket(c, 0, hs) != nil {
		return
	}
	if _, err := readPacket(r); err != nil {
		return
	}
	if writePacket(c, 2, myOK) != nil {
		return
	}
	for {
		cmd, err := readPacket(r)
		if err != nil || len(cmd) == 0 || cmd[0] == 1 { // COM_QUIT
			return
		}
		if cmd[0] != 3 || !strings.HasPrefix(string(cmd[1:]), "SELECT c0") {
			if writePacket(c, 1, myOK) != nil {
				return
			}
			continue
		}
		var buf bytes.Buffer
		for k, p := range packets {
			writePacket(&buf, 1+k, p)
		}
		if _, err := c.Write(buf.Bytes()); err != nil || closeAfter {
			return
		}
	}
}

// answerCase runs one case through go-sql-driver and renders the result.
func answerCase(b []byte) (out string) {
	var cs mCase
	if err := json.Unmarshal(b, &cs); err != nil {
		return "err json"
	}
	pk := make([][]byte, len(cs.Packets))
	for i, h := range cs.Packets {
		x, err := hex.DecodeString(h)
		if err != nil {
			return "err hex"
		}
		pk[i] = x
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
		serveCase(c, pk, cs.Close)
	}()
	defer l.Close()
	db, err := sql.Open("mysql", "root@tcp("+l.Addr().String()+")/db?tls=false&parseTime=true")
	if err != nil {
		return "error conn"
	}
	defer func() {
		if p := recover(); p != nil {
			// go-sql-driver panics on some malformed packets, as
			// scripts/mysqldiff/gomysql reports it
			out = "panic go-sql-driver"
		}
		db.Close()
		l.Close()
		<-done
	}()
	lines, err := selectLines(db, "SELECT c0")
	if err != nil {
		return errLine(err)
	}
	return strings.Join(lines, "\n")
}

// dsnAnswer is kind dsn: a JSON array [DSN] in, mysql.ParseDSN's
// configuration as "ok A|B|..." (user, password, net, addr, database,
// parseTime, loc, allowNativePasswords, allowCleartextPasswords,
// serverPubKey, multiStatements, interpolateParams, clientFoundRows,
// columnsWithAlias, rejectReadOnly, maxAllowedPacket, timeout,
// readTimeout, writeTimeout, connectionAttributes,
// sorted "k=v" params), or "err <message>". The fields std/sql's MySQL
// driver does not declare are left out (tls: std defaults to verified
// TLS; charset and collation: go-sql-driver exports no collation id;
// allowAllFiles, allowOldPasswords, checkConnLiveness,
// allowFallbackToPlaintext; compress and timeTruncate are unexported).
func dsnAnswer(b []byte) string {
	var f []string
	if err := json.Unmarshal(b, &f); err != nil || len(f) != 1 {
		return "bad"
	}
	c, err := mysql.ParseDSN(f[0])
	if err != nil {
		return "err " + err.Error()
	}
	var params []string
	for k, v := range c.Params {
		params = append(params, k+"="+v)
	}
	sort.Strings(params)
	attrs := []string{}
	if c.ConnectionAttributes != "" {
		attrs = append(attrs, strings.Split(c.ConnectionAttributes, ",")...)
	}
	sort.Strings(attrs)
	return "ok " + strings.Join([]string{
		c.User, c.Passwd, c.Net, c.Addr, c.DBName,
		strconv.FormatBool(c.ParseTime), c.Loc.String(),
		strconv.FormatBool(c.AllowNativePasswords), strconv.FormatBool(c.AllowCleartextPasswords),
		c.ServerPubKey,
		strconv.FormatBool(c.MultiStatements), strconv.FormatBool(c.InterpolateParams),
		strconv.FormatBool(c.ClientFoundRows), strconv.FormatBool(c.ColumnsWithAlias),
		strconv.FormatBool(c.RejectReadOnly),
		strconv.Itoa(c.MaxAllowedPacket),
		strconv.FormatInt(int64(c.Timeout), 10), strconv.FormatInt(int64(c.ReadTimeout), 10),
		strconv.FormatInt(int64(c.WriteTimeout), 10),
		strings.Join(attrs, ","),
		strings.Join(params, ","),
	}, "|")
}

type interpCase struct {
	Query       string      `json:"query"`
	Args        [][2]string `json:"args"`
	NoBackslash bool        `json:"noBackslash"`
}

// serveInterp answers one connection: the greeting (with
// SERVER_STATUS_NO_BACKSLASH_ESCAPES when the case asks), the handshake
// OK, then the one COM_QUERY the client interpolates, captured.
func serveInterp(c net.Conn, noBackslash bool, got chan<- string) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	const caps = 1 | 2 | 4 | 8 | 0x200 | 0x2000 | 0x8000 | 0x10000 | 0x20000 | 0x40000 | 0x80000 | 0x200000
	status := uint16(2) // SERVER_STATUS_AUTOCOMMIT
	if noBackslash {
		status |= 0x200 // SERVER_STATUS_NO_BACKSLASH_ESCAPES
	}
	hs := []byte{10}
	hs = append(hs, []byte("8.4.0-interp\x00")...)
	hs = binary.LittleEndian.AppendUint32(hs, 7)
	hs = append(hs, []byte("abcdefgh\x00")...)
	hs = binary.LittleEndian.AppendUint16(hs, uint16(caps&0xffff))
	hs = append(hs, 255)
	hs = binary.LittleEndian.AppendUint16(hs, status)
	hs = binary.LittleEndian.AppendUint16(hs, uint16(caps>>16))
	hs = append(hs, 21)
	hs = append(hs, make([]byte, 10)...)
	hs = append(hs, []byte("ijklmnopqrst\x00")...)
	hs = append(hs, []byte("mysql_native_password\x00")...)
	r := bufio.NewReader(c)
	ok := []byte{0x00, 0, 0, byte(status), byte(status >> 8), 0, 0}
	if writePacket(c, 0, hs) != nil {
		return
	}
	if _, err := readPacket(r); err != nil {
		return
	}
	if writePacket(c, 2, ok) != nil {
		return
	}
	cmd, err := readPacket(r)
	if err != nil || len(cmd) == 0 {
		got <- "none"
		return
	}
	if cmd[0] == 3 {
		got <- string(cmd[1:])
	} else {
		got <- fmt.Sprintf("cmd %d", cmd[0])
	}
	writePacket(c, 1, ok)
}

// answerInterp is kind interp: a JSON object {"query","args":[["kind",
// "value"],...],"noBackslash"} in, the statement go-sql-driver sends for
// InterpolateParams (the hex of its bytes), or "cmd N" when the driver
// fell back to the prepared protocol, "skip" for driver.ErrSkip.
func answerInterp(b []byte) (out string) {
	defer func() {
		if p := recover(); p != nil {
			out = "panic go-sql-driver"
		}
	}()
	var cs interpCase
	if err := json.Unmarshal(b, &cs); err != nil {
		return "err json"
	}
	var args []any
	for _, a := range cs.Args {
		if len(a[0]) == 0 {
			return "err arg"
		}
		switch a[0] {
		case "int":
			n, err := strconv.ParseInt(a[1], 10, 64)
			if err != nil {
				return "err arg"
			}
			args = append(args, n)
		case "float":
			f, err := strconv.ParseFloat(a[1], 64)
			if err != nil {
				return "err arg"
			}
			args = append(args, f)
		case "str":
			args = append(args, a[1])
		case "bytes":
			h, err := hex.DecodeString(a[1])
			if err != nil {
				return "err arg"
			}
			args = append(args, h)
		case "bool":
			args = append(args, a[1] == "true")
		case "null":
			args = append(args, nil)
		default:
			return "err arg kind"
		}
	}
	l, err := listenCase()
	if err != nil {
		return "err listen"
	}
	defer l.Close()
	got := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			got <- "none"
			return
		}
		serveInterp(c, cs.NoBackslash, got)
	}()
	db, err := sql.Open("mysql", "root@tcp("+l.Addr().String()+")/db?tls=false&parseTime=true&interpolateParams=true")
	if err != nil {
		return "err conn"
	}
	defer db.Close()
	_, err = db.Exec(cs.Query, args...)
	if err != nil && errors.Is(err, driver.ErrSkip) {
		return "skip"
	}
	select {
	case s := <-got:
		return s
	case <-time.After(10 * time.Second):
		return "timeout"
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
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mysql: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		var ans string
		if f[1] == "case" {
			ans = answerCase(b)
		} else if f[1] == "dsn" {
			ans = dsnAnswer(b)
		} else if f[1] == "interp" {
			ans = answerInterp(b)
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
