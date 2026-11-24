// Command timego is std/timego's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's time answer out as `ID ANSWER`, the
// answer the hex of its text. The input is tab separated; KIND is
//
//   - fmt: `LAYOUT<TAB>UNIX_NANOS<TAB>OFFSET_SECS`, time.Unix(0,
//     ns).In(z).Format(layout), z UTC for offset 0 and FixedZone("ZZ",
//     off) otherwise;
//   - parse: `LAYOUT<TAB>TEXT`, time.Parse(layout, text): `ok` and the
//     Unix nanoseconds (std/timego's Time keeps no offset), `range` for a
//     time outside an int64 of nanoseconds since 1970 (decision 0364:
//     1677 to 2262), or `err` and Go's error text, newlines as \n.
//
// It is the removed internal/stdtest/timeref oracle in this form. The
// local zone is UTC, as std/timego parses with time.utc().
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func answer(kind string, in string) string {
	f := strings.SplitN(in, "\t", 3)
	switch kind {
	case "fmt":
		ns, _ := strconv.ParseInt(f[1], 10, 64)
		off, _ := strconv.Atoi(f[2])
		z := time.FixedZone("ZZ", off)
		if off == 0 {
			z = time.UTC
		}
		return time.Unix(0, ns).In(z).Format(f[0])
	case "parse":
		text := strings.Join(f[1:], "\t")
		t, err := time.Parse(f[0], text)
		if err != nil {
			return "err " + strings.ReplaceAll(err.Error(), "\n", "\\n")
		}
		if t.Before(time.Unix(0, math.MinInt64)) || t.After(time.Unix(0, math.MaxInt64)) {
			return "range"
		}
		return fmt.Sprintf("ok %d", t.UnixNano())
	}
	fmt.Fprintf(os.Stderr, "timego: unknown kind %q\n", kind)
	os.Exit(2)
	return ""
}

func main() {
	time.Local = time.UTC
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
			fmt.Fprintf(os.Stderr, "timego: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], string(b)))))
	}
}
