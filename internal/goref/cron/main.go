// Command cron is std/cron's reference program (decision 0764 item 7,
// task #1394): each `ID next HEX` line holds a JSON request
// {"spec": ..., "start": unix seconds, "n": ...}; the answer is the hex
// of "err" when robfig/cron v3.0.1's ParseStandard refuses the spec,
// else of "ok" and the next n fire times as unix seconds, "none" where
// Next finds none in its five years.
//
// Two kinds answer the table tests of task #1737, with OPTIONS in
// std/cron's bit values (the same as robfig's ParseOption) and ZONE the
// parser's default zone ("" is UTC):
//
//   - pnext: OPTIONS \n ZONE \n SPEC \n TIMES, where TIMES is space
//     separated unix seconds; the answer is each Next time, or "none";
//   - perr: OPTIONS \n ZONE \n SPEC; the answer is "ok" or "err: TEXT"
//     with the parse error's text.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// parser builds Go's parser for std/cron's option bits.
func parser(options int) cron.Parser {
	return cron.NewParser(cron.ParseOption(options))
}

// withZone gives spec the parser's default zone, as std/cron's parse
// takes it: a TZ= prefix when zone names one; "" is UTC already, and a
// fixed: zone leaves the spec's default (Go's time.Local, UTC here; the
// fixed zone is applied to the input times, as Next takes t's location
// when the schedule's is Local).
func withZone(spec, zone string) string {
	if zone == "" || strings.HasPrefix(zone, "fixed:") || strings.HasPrefix(spec, "TZ=") || strings.HasPrefix(spec, "CRON_TZ=") {
		return spec
	}
	return "TZ=" + zone + " " + spec
}

// zoneLoc is the input time's location for ZONE: UTC for "", a fixed
// zone for "fixed:NAME:SECONDS", else the named zone.
func zoneLoc(zone string) (*time.Location, bool) {
	if zone == "" {
		return time.UTC, true
	}
	if rest, ok := strings.CutPrefix(zone, "fixed:"); ok {
		name, secs, ok := strings.Cut(rest, ":")
		if !ok {
			return nil, false
		}
		off, err := strconv.Atoi(secs)
		if err != nil {
			return nil, false
		}
		return time.FixedZone(name, off), true
	}
	loc, err := time.LoadLocation(zone)
	return loc, err == nil
}

func args(w []string, i int) string {
	if i < len(w) {
		return w[i]
	}
	return ""
}

// pnext answers a table case's next times: one per input unix second.
func pnext(w []string) string {
	options, _ := strconv.Atoi(args(w, 0))
	sched, err := parser(options).Parse(withZone(args(w, 2), args(w, 1)))
	if err != nil {
		return "err: " + err.Error()
	}
	var out []string
	loc, ok := zoneLoc(args(w, 1))
	if !ok {
		return "badzone"
	}
	for _, s := range strings.Fields(args(w, 3)) {
		// "<unix>.<nanos>", so sub-second instants survive
		us, ns, _ := strings.Cut(s, ".")
		u, err := strconv.ParseInt(us, 10, 64)
		var nano int64
		if err == nil && ns != "" {
			nano, err = strconv.ParseInt(ns, 10, 64)
		}
		if err != nil {
			out = append(out, "badtime")
			continue
		}
		if n := sched.Next(time.Unix(u, nano).In(loc)); n.IsZero() {
			out = append(out, "none")
		} else {
			out = append(out, strconv.FormatInt(n.Unix(), 10))
		}
	}
	return strings.Join(out, " ")
}

// perr answers a table case's parse result: "ok" or the error's text.
func perr(w []string) string {
	options, _ := strconv.Atoi(args(w, 0))
	if _, err := parser(options).Parse(withZone(args(w, 2), args(w, 1))); err != nil {
		return "err: " + err.Error()
	}
	return "ok"
}

type request struct {
	Spec  string `json:"spec"`
	Start int64  `json:"start"`
	N     int    `json:"n"`
}

// next is the answer for r: "err", or "ok" and the fire times.
func next(r request) string {
	sched, err := cron.ParseStandard(r.Spec)
	if err != nil {
		return "err"
	}
	t := time.Unix(r.Start, 0).UTC()
	var out []string
	for i := 0; i < r.N; i++ {
		nx := sched.Next(t)
		if nx.IsZero() {
			out = append(out, "none")
			break
		}
		out = append(out, strconv.FormatInt(nx.Unix(), 10))
		t = nx
	}
	return "ok " + strings.Join(out, ",")
}

func main() {
	// the corpus's default zone is std/cron's time.utc()
	os.Setenv("TZ", "UTC")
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
		// the table kinds of task #1737: OPTIONS \n ZONE \n SPEC ...
		if f[1] == "pnext" || f[1] == "perr" {
			h := ""
			if len(f) > 2 {
				h = f[2]
			}
			b, err := hex.DecodeString(h)
			if err != nil {
				fmt.Fprintf(os.Stderr, "cron: bad line %q\n", sc.Text())
				os.Exit(2)
			}
			parts := strings.Split(string(b), "\n")
			ans := perr(parts)
			if f[1] == "pnext" {
				ans = pnext(parts)
			}
			fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		var r request
		if err == nil {
			err = json.Unmarshal(b, &r)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "cron: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(next(r))))
	}
}
