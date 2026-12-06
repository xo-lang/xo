// Command time is std/time's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's time answer out as `ID ANSWER`. The
// input is tab separated; KIND is
//
//   - dur: `NANOS`, time.Duration(NANOS).String();
//   - pdur: `TEXT`, time.ParseDuration: `ok NANOS` or `err`;
//   - round: `trunc|round<TAB>NANOS<TAB>D`, t.Truncate(D) or t.Round(D)
//     as Unix nanoseconds (Go's, on the time since its zero);
//   - zone: `NANOS<TAB>ZONE`, t.In(loc).Zone(): `OFF ABBR`;
//   - add: `NANOS<TAB>ADD<TAB>SUB`, t.Add(ADD) as Unix nanoseconds, and
//     t.Sub(SUB) as nanoseconds;
//   - date: `Y<TAB>MON<TAB>D<TAB>H<TAB>MI<TAB>S<TAB>NS<TAB>ZONE`,
//     time.Date(...) as Unix nanoseconds, or "wide" outside int64's range;
//   - fmt: `LAYOUT<TAB>NANOS<TAB>ZONE`, t.In(loc).Format(LAYOUT) (any Go
//     layout; the ZONE forms are below);
//   - parse: `LAYOUT<TAB>TEXT<TAB>ZONE`, ParseInLocation with std/time's
//     rules (a layout without a year reads 1970, a result outside 1677 to
//     2262 is an error): `ok NANOS` or `err TEXT` (Go's error text);
//   - parsego: the same with Go's own rules (a layout without a year reads
//     year 0, as std/timego reads it; a result outside 1677 to 2262 is
//     "err"): `ok NANOS`, `err TEXT` or `err`;
//   - text: `NANOS<TAB>ZONE`, t.In(loc).MarshalText() (RFC 3339 nano);
//   - unmarshaltext: `TEXT`, a Time's UnmarshalText: `ok NANOS` or `err`;
//   - json: `NANOS<TAB>ZONE`, t.In(loc).MarshalJSON(), the quoted text;
//   - civil: `NANOS<TAB>ZONE`, t.In(loc): `Y MON D H MI S NS OFFSEC ABBR`;
//   - unix: `NANOS`, t.Unix(), UnixMilli, UnixMicro and UnixNano;
//   - dround: `round|truncate<TAB>D<TAB>M`, Duration(D).Round(M) or
//     Truncate(M) as nanoseconds;
//   - dabs: `D`, Duration(D).Abs() as nanoseconds;
//   - sub: `A<TAB>B`, time.Unix(0,A).Sub(time.Unix(0,B)) (saturating);
//   - conv: `METHOD<TAB>D`, Duration(D).METHOD: Seconds, Minutes and Hours
//     as their Float bits, the integer ones as integers;
//   - loc: `NAME`, time.LoadLocation: "ok" or "err TEXT".
//
// LAYOUT is a Go layout. ZONE is "" or "UTC", "Local" (America/Los_Angeles,
// as the time package's tests force), "fixed:NAME:OFFSET" (a FixedZone) or
// an IANA name. The local zone is UTC.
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

// layoutConsts are Go's exported layout constants, by name.
var layoutConsts = map[string]string{
	"ANSIC":       time.ANSIC,
	"UnixDate":    time.UnixDate,
	"RubyDate":    time.RubyDate,
	"RFC822":      time.RFC822,
	"RFC822Z":     time.RFC822Z,
	"RFC850":      time.RFC850,
	"RFC1123":     time.RFC1123,
	"RFC1123Z":    time.RFC1123Z,
	"RFC3339":     time.RFC3339,
	"RFC3339Nano": time.RFC3339Nano,
	"Kitchen":     time.Kitchen,
	"Stamp":       time.Stamp,
	"StampMilli":  time.StampMilli,
	"StampMicro":  time.StampMicro,
	"StampNano":   time.StampNano,
	"DateTime":    time.DateTime,
	"DateOnly":    time.DateOnly,
	"TimeOnly":    time.TimeOnly,
}

// zone resolves std/time's zone rows: UTC, Local (the time package's own
// tests force US Pacific), a fixed zone spelled fixed:NAME:OFFSET, or an
// IANA name.
func zone(name string) *time.Location {
	if name == "Local" {
		z, err := time.LoadLocation("America/Los_Angeles")
		if err != nil {
			return nil
		}
		return z
	}
	if rest, ok := strings.CutPrefix(name, "fixed:"); ok {
		i := strings.LastIndexByte(rest, ':')
		if i < 0 {
			return nil
		}
		off, err := strconv.Atoi(rest[i+1:])
		if err != nil {
			return nil
		}
		return time.FixedZone(rest[:i], off)
	}
	return loc(name)
}

// hasYear reports whether a Go layout reads a year (std/time reads a
// layout without one as 1970, where Go reads year 0).
func hasYear(layout string) bool {
	return strings.Contains(layout, "2006") || strings.Contains(layout, "06")
}

// parseLayout is ParseInLocation with std/time's rules.
func parseLayout(layout, text, zoneName string) string {
	z := zone(zoneName)
	if z == nil {
		return "badzone"
	}
	t, err := time.ParseInLocation(layout, text, z)
	if err != nil {
		return "err " + err.Error()
	}
	if !hasYear(layout) {
		t = time.Date(1970, t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), z)
	}
	if t.Before(time.Unix(0, math.MinInt64)) || t.After(time.Unix(0, math.MaxInt64)) {
		return "err"
	}
	return fmt.Sprintf("ok %d", t.UnixNano())
}

// parseGoLayout is ParseInLocation with Go's own rules (year 0 for a
// layout without a year, as std/timego reads it), then std/time's Time
// range: a result outside 1677 to 2262 is "err".
func parseGoLayout(layout, text, zoneName string) string {
	z := zone(zoneName)
	if z == nil {
		return "badzone"
	}
	t, err := time.ParseInLocation(layout, text, z)
	if err != nil {
		return "err " + err.Error()
	}
	if t.Before(time.Unix(0, math.MinInt64)) || t.After(time.Unix(0, math.MaxInt64)) {
		return "err"
	}
	return fmt.Sprintf("ok %d", t.UnixNano())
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
	case "add":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		ad, _ := strconv.ParseInt(f[1], 10, 64)
		sub, _ := strconv.ParseInt(f[2], 10, 64)
		t := time.Unix(0, ns)
		return fmt.Sprintf("%d %d", t.Add(time.Duration(ad)).UnixNano(), t.Sub(time.Unix(0, sub)).Nanoseconds())
	case "date":
		var v [7]int
		for i := 0; i < 7; i++ {
			v[i], _ = strconv.Atoi(f[i])
		}
		z := zone(f[7])
		if z == nil {
			return "badzone"
		}
		t := time.Date(v[0], time.Month(v[1]), v[2], v[3], v[4], v[5], v[6], z)
		ns := t.UnixNano()
		if !time.Unix(0, ns).Equal(t) {
			return "wide"
		}
		return fmt.Sprintf("ok %d", ns)
	case "fmt":
		ns, _ := strconv.ParseInt(f[1], 10, 64)
		z := zone(f[2])
		if z == nil {
			return "badzone"
		}
		return time.Unix(0, ns).In(z).Format(f[0])
	case "parse":
		return parseLayout(f[0], f[1], f[2])
	case "parsego":
		return parseGoLayout(f[0], f[1], f[2])
	case "text":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		z := zone(f[1])
		if z == nil {
			return "badzone"
		}
		b, err := time.Unix(0, ns).In(z).MarshalText()
		if err != nil {
			return "err"
		}
		return string(b)
	case "unmarshaltext":
		var t time.Time
		if err := t.UnmarshalText([]byte(f[0])); err != nil {
			return "err"
		}
		// a Time holds Int nanoseconds (decision 0364): a text outside
		// 1677 to 2262 is an error here, as std's parse_rfc3339 refuses it
		if t.Before(time.Unix(0, math.MinInt64)) || t.After(time.Unix(0, math.MaxInt64)) {
			return "err"
		}
		return fmt.Sprintf("ok %d", t.UnixNano())
	case "json":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		z := zone(f[1])
		if z == nil {
			return "badzone"
		}
		b, err := time.Unix(0, ns).In(z).MarshalJSON()
		if err != nil {
			return "err"
		}
		return string(b)
	case "civil":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		z := zone(f[1])
		if z == nil {
			return "badzone"
		}
		t := time.Unix(0, ns).In(z)
		y, mon, d := t.Date()
		h, mi, s := t.Clock()
		name, off := t.Zone()
		return fmt.Sprintf("%d %d %d %d %d %d %d %d %s", y, int(mon), d, h, mi, s, t.Nanosecond(), off, name)
	case "unix":
		ns, _ := strconv.ParseInt(f[0], 10, 64)
		t := time.Unix(0, ns)
		return fmt.Sprintf("%d %d %d %d", t.Unix(), t.UnixMilli(), t.UnixMicro(), t.UnixNano())
	case "dround":
		d, _ := strconv.ParseInt(f[1], 10, 64)
		m, _ := strconv.ParseInt(f[2], 10, 64)
		x := time.Duration(d)
		if f[0] == "round" {
			return fmt.Sprintf("%d", x.Round(time.Duration(m)))
		}
		return fmt.Sprintf("%d", x.Truncate(time.Duration(m)))
	case "dabs":
		d, _ := strconv.ParseInt(f[0], 10, 64)
		return fmt.Sprintf("%d", time.Duration(d).Abs())
	case "sub":
		a, _ := strconv.ParseInt(f[0], 10, 64)
		b, _ := strconv.ParseInt(f[1], 10, 64)
		return fmt.Sprintf("%d", time.Unix(0, a).Sub(time.Unix(0, b)))
	case "conv":
		d, _ := strconv.ParseInt(f[1], 10, 64)
		x := time.Duration(d)
		switch f[0] {
		case "Seconds":
			return fmt.Sprintf("%d", int64(math.Float64bits(x.Seconds())))
		case "Minutes":
			return fmt.Sprintf("%d", int64(math.Float64bits(x.Minutes())))
		case "Hours":
			return fmt.Sprintf("%d", int64(math.Float64bits(x.Hours())))
		case "Nanoseconds":
			return fmt.Sprintf("%d", x.Nanoseconds())
		case "Microseconds":
			return fmt.Sprintf("%d", x.Microseconds())
		case "Milliseconds":
			return fmt.Sprintf("%d", x.Milliseconds())
		}
	case "loc":
		if _, err := time.LoadLocation(f[0]); err != nil {
			return "err " + err.Error()
		}
		return "ok"
	case "layout":
		if l, ok := layoutConsts[f[0]]; ok {
			return l
		}
		return "?"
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
