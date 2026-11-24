// Reference side of tests/35-sql-more: mattn/go-sqlite3 (the same SQLite,
// 3.54.1, as std/sqlite), go-sql-driver/mysql v1.10.1 (what spec 10.10 was
// checked against), jackc/pgx v5 and pressly/goose v3.27.3 (spec 85).
// Each command writes the cases and Go's answers in a canonical text the
// Xo side (../main.xo) prints too:
//
//	N null, I:<int>, R:<IEEE bits as a signed Int>, T:<hex>, B:<hex>, F:<bool>,
//	@:<unix nanos>, and for an accessor ok:<value> or err:<SqlErr variant>.
package main

import (
	"encoding/hex"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"
)

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

func canon(v any) string {
	switch x := v.(type) {
	case nil:
		return "N"
	case int64:
		return "I:" + strconv.FormatInt(x, 10)
	case float64:
		if math.IsNaN(x) {
			return "R:NaN" // a NaN's payload is not compared
		}
		return "R:" + strconv.FormatInt(int64(math.Float64bits(x)), 10)
	case string:
		return "T:" + hex.EncodeToString([]byte(x))
	case []byte:
		return "B:" + hex.EncodeToString(x)
	case bool:
		return "F:" + strconv.FormatBool(x)
	case time.Time:
		return "@:" + strconv.FormatInt(x.UnixNano(), 10)
	}
	die("canon: %T", v)
	return ""
}

// decode reads a canonical argument back into a Go value.
func decode(s string) any {
	if s == "N" {
		return nil
	}
	k, p, _ := strings.Cut(s, ":")
	switch k {
	case "I":
		n, _ := strconv.ParseInt(p, 10, 64)
		return n
	case "R":
		if p == "NaN" {
			return math.NaN()
		}
		b, _ := strconv.ParseInt(p, 10, 64)
		return math.Float64frombits(uint64(b))
	case "T", "X":
		b, _ := hex.DecodeString(p)
		if k == "X" {
			return b
		}
		return string(b)
	case "B":
		b, _ := hex.DecodeString(p)
		if b == nil {
			b = []byte{}
		}
		return b
	case "F":
		return p == "true"
	case "@":
		n, _ := strconv.ParseInt(p, 10, 64)
		return time.Unix(0, n).UTC()
	}
	die("decode %q", s)
	return nil
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		die("atoi %q", s)
	}
	return n
}

func writeFile(path, s string) {
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		die("%v", err)
	}
}

// Shared value pools for the generators.
var intEdges = []int64{0, 1, -1, 2, 127, -128, 255, 256, 32767, -32768, 65535, 2147483647, -2147483648,
	4294967295, 4294967296, 1<<53 - 1, 1 << 53, 1<<53 + 1, -(1 << 53), math.MaxInt64, math.MinInt64,
	math.MaxInt64 - 1, math.MinInt64 + 1, 1e12, 1e12 + 1, -1e12 - 1, 1700000000, 1700000000123}

var floatEdges = []float64{0, math.Copysign(0, -1), 1, -1, 0.1, 0.5, 1.5, 1e15, 1e16, 1e300, -1e300,
	math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, 2.2250738585072014e-308,
	math.Inf(1), math.Inf(-1), 9007199254740993, 1e-7, 123456789.125, 3.141592653589793,
	float64(math.MaxInt64), float64(math.MinInt64)}

var textEdges = []string{"", " ", "a", "hello world", "O'Brien", `say "hi"`, `back\slash`, "\\", "\\'", "'", "''",
	"a\x00b", "\x00", "\x00\x00tail", "tab\there", "line\nbreak", "cr\r\n", "é", "日本語", "😀", "\U0010FFFF",
	"\ufeffbom", "123", " 12 ", "-0", "1e3", "0x10", "1.5", "NaN", "Infinity", "true", "false", "NULL", "null",
	"2024-01-02", "2024-01-02 03:04:05", "2024-01-02T03:04:05Z", "2024-01-02 03:04:05.123456789+05:30",
	"2024-01-02T03:04", "2024-13-45", "1969-12-31 23:59:59.999", "9999-12-31 23:59:59", "0001-01-01",
	"'; DROP TABLE t0; --", "%_", "$1", "?", "@a", ":a", strings.Repeat("x", 70000), strings.Repeat("é", 5000)}

var invalidUTF8 = [][]byte{{0xff}, {0x61, 0xff, 0x62}, {0xc3}, {0xe2, 0x82}, {0xed, 0xa0, 0x80},
	{0xf4, 0x90, 0x80, 0x80}, {0xc0, 0x80}, {0x80, 0x80, 0x80}, {0xf0, 0x9f, 0x98}, {0x61, 0x00, 0xfe}}

func randText(r *rand.Rand) string {
	var b strings.Builder
	n := r.IntN(20)
	pools := []string{"abcxyz", "'\"\\%_;$?@:", "\x00\t\n\r", "éßñ", "日本語中文", "😀🎉👍", "\u0300\u200d\ufeff"}
	for i := 0; i < n; i++ {
		p := []rune(pools[r.IntN(len(pools))])
		b.WriteRune(p[r.IntN(len(p))])
	}
	return b.String()
}

func randBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.IntN(256))
	}
	return b
}

// randTime: an instant inside Xo's Time (1677-09-21 .. 2262-04-11).
func randTime(r *rand.Rand) time.Time {
	switch r.IntN(5) {
	case 0:
		return time.Unix(r.Int64N(4e9)-2e9, 0).UTC()
	case 1:
		return time.Unix(r.Int64N(4e9)-2e9, r.Int64N(1e9)).UTC()
	case 2:
		return time.Unix(0, r.Int64N(math.MaxInt64)).UTC()
	case 3:
		return time.Unix(0, -r.Int64N(math.MaxInt64)).UTC()
	}
	return time.Unix(r.Int64N(1e9), r.Int64N(1000)*1e6).UTC()
}

func main() {
	if len(os.Args) < 2 {
		die("usage: compare CMD ...")
	}
	a := os.Args[2:]
	switch os.Args[1] {
	case "sqgen":
		sqGen(a[0], atoi(a[1]))
	case "sqdump":
		sqDump(a[0], a[1:])
	case "sqread":
		sqRead(a[0], a[1])
	case "sqfeat":
		sqFeat(a[0], a[1])
	case "sqconc":
		sqConc(a[0])
	case "mygen":
		myGen(a[0], atoi(a[1]))
	case "myrun":
		myRun(a[0], a[1], a[2])
	case "mycmp":
		myCmp(a[0], a[1], a[2])
	case "mymisc":
		myMisc(a[0])
	case "mydump":
		myDump(a[0], a[1], a[2])
	case "pggen":
		pgGen(a[0], atoi(a[1]))
	case "pgrun":
		pgRun(a[0], a[1])
	case "pgdump":
		pgDump(a[0], a[1], a[2])
	case "pgfeat":
		pgFeat(a[0], a[1])
	case "mggen":
		mgGen(a[0], atoi(a[1]))
	case "mgparse":
		mgParse(a[0])
	case "pgpure":
		pgPure(a[0])
	case "mgcmp":
		mgCmp(a[0], a[1])
	case "mgrun":
		mgRun(a[0], a[1], a[2])
	default:
		die("unknown command %s", os.Args[1])
	}
}
