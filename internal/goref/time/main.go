// Command time is std/time's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's time answer out as `ID ANSWER`. The
// input is tab separated; KIND is
//
//   - dur: `NANOS`, time.Duration(NANOS).String();
//   - pdur: `TEXT`, time.ParseDuration: `ok NANOS` or `err`;
//   - round: `trunc|round<TAB>NANOS<TAB>D`, t.Truncate(D) or t.Round(D)
//     as Unix nanoseconds (Go's, on the time since its zero);
//   - zone: `NANOS<TAB>ZONE`, t.In(loc).Zone(): `OFF ABBR`;
//   - fmt: `LAYOUT<TAB>NANOS<TAB>ZONE`, t.In(loc).Format(goLayout);
//   - parse: `LAYOUT<TAB>TEXT<TAB>ZONE`, time.ParseInLocation (the whole
//     text, as std/time's strict parse): `ok NANOS` or `err`;
//   - add: `NANOS<TAB>ADD<TAB>SUB`, t.Add(ADD) as Unix nanoseconds, and
//     t.Sub(SUB) as nanoseconds.
//
// LAYOUT is an index into layouts below, the Go layout of std/time's
// constant of the same index. The local zone is UTC.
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

var layouts = []string{
	"2006-01-02T15:04:05.999999999Z07:00", // std/time RFC3339
	"2006-01-02",                          // DATE
	"15:04:05",                            // TIME
	"2006-01-02 15:04:05",                 // DATE_TIME
	"Mon, 02 Jan 2006 15:04:05 MST",       // RFC1123
	"Mon, 02 Jan 2006 15:04:05 -0700",     // RFC1123Z
}

func loc(name string) *time.Location {
	if name == "" || name == "UTC" {
		return time.UTC
	}
	z, err := time.LoadLocation(name)
	if err != nil {
		return nil
	}
	return z
}

func answer(kind string, in string) string {
	f := strings.Split(in, "\t")
	switch kind {
	case "dur":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		return time.Duration(ns).String()
	case "pdur":
		// std/time's Duration.parse trims (its spec)
		d, err := time.ParseDuration(strings.TrimSpace(f[0]))
		if err != nil {
			return "err"
		}
		return fmt.Sprintf("ok %d", int64(d))
	case "round":
		ns, _ := strconv.ParseInt(f[1], 10, 64)
		d, _ := strconv.ParseInt(f[2], 10, 64)
		t := time.Unix(0, ns)
		if f[0] == "round" {
			return fmt.Sprintf("%d", t.Round(time.Duration(d)).UnixNano())
		}
		return fmt.Sprintf("%d", t.Truncate(time.Duration(d)).UnixNano())
	case "zone":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		z := loc(f[1])
		if z == nil {
			return "badzone"
		}
		name, off := time.Unix(0, ns).In(z).Zone()
		return fmt.Sprintf("%d %s", off, name)
	case "fmt":
		idx, _ := strconv.Atoi(f[0])
		ns, _ := strconv.ParseInt(f[1], 10, 64)
		z := loc(f[2])
		if z == nil || idx < 0 || idx >= len(layouts) {
			return "badzone"
		}
		return time.Unix(0, ns).In(z).Format(layouts[idx])
	case "parse":
		idx, _ := strconv.Atoi(f[0])
		z := loc(f[2])
		if z == nil || idx < 0 || idx >= len(layouts) {
			return "badzone"
		}
		t, err := time.ParseInLocation(layouts[idx], f[1], z)
		if err != nil {
			return "err"
		}
		// std/time reads a text without a year as 1970, where Go reads
		// year 0 (spec/std.md, differences from Go)
		if idx == 2 {
			t = time.Date(1970, t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), z)
		}
		// std/time refuses a text outside 1677 to 2262 as a parse
		// error; Go parses it and cannot hold it
		if t.Before(time.Unix(0, math.MinInt64)) || t.After(time.Unix(0, math.MaxInt64)) {
			return "err"
		}
		return fmt.Sprintf("ok %d", t.UnixNano())
	case "add":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		ad, _ := strconv.ParseInt(f[1], 10, 64)
		sub, _ := strconv.ParseInt(f[2], 10, 64)
		t := time.Unix(0, ns)
		return fmt.Sprintf("%d %d", t.Add(time.Duration(ad)).UnixNano(), t.Sub(time.Unix(0, sub)).Nanoseconds())
	}
	return "badkind"
}

func main() {
	time.Local = time.UTC
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		line := sc.Text()
		i := strings.IndexByte(line, ' ')
		if i < 0 {
			continue
		}
		id, rest := line[:i], line[i+1:]
		j := strings.IndexByte(rest, ' ')
		if j < 0 {
			continue
		}
		kind := rest[:j]
		b, err := hex.DecodeString(strings.TrimSpace(rest[j+1:]))
		if err != nil {
			fmt.Fprintf(w, "%s badhex\n", id)
			continue
		}
		fmt.Fprintf(w, "%s %s\n", id, hex.EncodeToString([]byte(answer(kind, string(b)))))
	}
}
