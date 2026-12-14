// Command debug is std/debug's reference program (task #2177, from the
// test-oracle audit): each `ID HEX` line in, Go's answer out as `ID ANSWER`.
//
// The HEX is a raw URL query string as it goes on the wire (the query of
// GET /profile?...). The answer is the number of seconds net/http/pprof's
// Profile handler would sleep for it, read with Go's own code:
//
//	sec, err := strconv.ParseInt(r.FormValue("seconds"), 10, 64)
//	if sec <= 0 || err != nil { sec = 30 }
//	configureWriteDeadline(w, r, float64(sec))  // clamps the write deadline
//
// (net/http/pprof/pprof.go, Profile). r.FormValue is url.ParseQuery over
// r.URL.Query(), whose first value of "seconds" wins, plus ParseMultipartForm
// for a POST body (a GET has none). configureWriteDeadline does
//
//	if d, ok := w.(interface{ SetWriteDeadline(time.Time) error }); ok {
//		w.SetWriteDeadline(time.Now().Add(d))
//	}
//
// but std/debug's clock records the sleep length itself, and its handler
// clamps to 1..300 (std/debug.xo), so this reports the seconds the handler
// asks for after std/debug's clamp: max(1, min(300, sec)). Reporting the raw
// sec would compare against a value the route never sleeps.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/pprof"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// seconds is what std/debug's /profile handler sleeps for a raw query, using
// Go's parse and clamp rules.
func seconds(raw string) int64 {
	// url.ParseQuery is what r.FormValue reads for a GET; a bad pair is
	// dropped by Go itself, which is the behaviour under test.
	q, _ := url.ParseQuery(raw)
	sec, err := strconv.ParseInt(q.Get("seconds"), 10, 64)
	if sec <= 0 || err != nil {
		sec = 30
	}
	// std/debug's documented cap ("at most 300", std/debug.xo). No floor of 1
	// here: Go's rule above already turns every value of 0 or less into 30,
	// and std/debug's clamp(query_int(...), 1, 300) turns them into 1. Leaving
	// the floor out is what lets the property SEE that divergence instead of
	// asserting the route's behaviour and calling it Go's.
	if sec > 300 {
		sec = 300
	}
	return sec
}

// keep the pprof import honest: the rule above is pprof.Profile's, and if
// that handler is ever removed this build fails rather than silently
// checking a rule nothing implements.
var _ = pprof.Profile
var _ = http.DefaultServeMux

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 8<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		// the protocol's line is "ID KIND HEX" (the kind is the word the
		// test passed to g.expect, "seconds" here)
		f := strings.SplitN(line, " ", 3)
		if len(f) != 3 {
			fmt.Fprintf(os.Stderr, "debugref: bad line %q\n", line)
			os.Exit(2)
		}
		id, kind, hexQuery := f[0], f[1], f[2]
		if kind != "seconds" {
			fmt.Fprintf(os.Stderr, "debugref: unknown kind %q\n", kind)
			os.Exit(2)
		}
		raw, err := hex.DecodeString(hexQuery)
		if err != nil {
			fmt.Fprintf(os.Stderr, "debugref: %q: %v\n", line, err)
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %d\n", id, seconds(string(raw)))
	}
}
