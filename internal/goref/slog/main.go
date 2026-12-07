// Command slog is std/log's reference program (decision 0764 item 7,
// task #1366): each `ID KIND HEX` line in, Go's log/slog answer out as
// `ID ANSWER`, the answer the hex of its text. The input is one record:
// space separated tokens, strings as hex ("-" for empty):
//
//	LEVEL MSG [WITHGROUP] then fields, each one of
//	  s KEY VAL | i KEY INT | f KEY BITS (the float64's bits as a decimal int64) | b KEY 0|1 | g KEY N (N fields follow)
//	  | t KEY NS (a Time: Unix 1970 plus NS nanoseconds, UTC) | d KEY NS (a Duration)
//
// WITHGROUP is "w NAME" (Logger.WithGroup) or "-". KIND is
//
//   - text: TextHandler's line without time, level and msg (ReplaceAttr
//     drops them), so the answer is the attrs as slog writes them;
//   - json: JSONHandler's line with time as "T", its keys sorted (decoded
//     with UseNumber and encoded again, as std/log's JSON sorts them).
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 3 {
			fmt.Fprintf(os.Stderr, "slog: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		in, err := hex.DecodeString(f[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "slog: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], string(in)))))
	}
}

type toks struct{ t []string }

func (p *toks) next() string {
	s := p.t[0]
	p.t = p.t[1:]
	return s
}

func (p *toks) str() string {
	s := p.next()
	if s == "-" {
		return ""
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func (p *toks) attr() slog.Attr {
	k := p.next()
	key := p.str()
	switch k {
	case "s":
		return slog.String(key, p.str())
	case "i":
		n, _ := strconv.ParseInt(p.next(), 10, 64)
		return slog.Int64(key, n)
	case "f":
		n, _ := strconv.ParseInt(p.next(), 10, 64)
		return slog.Float64(key, math.Float64frombits(uint64(n)))
	case "b":
		return slog.Bool(key, p.next() == "1")
	case "g":
		n, _ := strconv.Atoi(p.next())
		var as []any
		for i := 0; i < n; i++ {
			as = append(as, p.attr())
		}
		return slog.Group(key, as...)
	case "t":
		n, _ := strconv.ParseInt(p.next(), 10, 64)
		return slog.Time(key, time.Unix(0, n).UTC())
	case "d":
		n, _ := strconv.ParseInt(p.next(), 10, 64)
		return slog.Duration(key, time.Duration(n))
	}
	panic("bad kind " + k)
}

func answer(kind, in string) string {
	p := &toks{strings.Fields(in)}
	var lv slog.Level
	switch p.next() {
	case "DEBUG":
		lv = slog.LevelDebug
	case "INFO":
		lv = slog.LevelInfo
	case "WARN":
		lv = slog.LevelWarn
	default:
		lv = slog.LevelError
	}
	msg := p.str()
	wg := ""
	if p.next() == "w" {
		wg = p.str()
	}
	var as []any
	for len(p.t) > 0 {
		as = append(as, p.attr())
	}
	var buf bytes.Buffer
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	var h slog.Handler
	if kind == "text" {
		opts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && (a.Key == slog.TimeKey || a.Key == slog.LevelKey || a.Key == slog.MessageKey) {
				return slog.Attr{}
			}
			return a
		}
		h = slog.NewTextHandler(&buf, opts)
	} else {
		h = slog.NewJSONHandler(&buf, opts)
	}
	l := slog.New(h)
	if wg != "" {
		l = l.WithGroup(wg)
	}
	l.Log(context.Background(), lv, msg, as...)
	out := strings.TrimSuffix(buf.String(), "\n")
	if kind == "text" {
		return out
	}
	// the time is the one field a replay cannot know, so it is cut out of
	// the text: slog's JSONHandler writes "time" first, and every other
	// byte, key order and number text included, stays slog's (a decode and
	// re-encode through a map sorted the keys, which loggotests compares
	// byte for byte; task #1672)
	return redactTime(out)
}

// redactTime replaces the value of the first "time" key with "T", the same
// cut std/testing_test.xo's slog property makes.
func redactTime(s string) string {
	const key = `{"time":`
	if !strings.HasPrefix(s, key) {
		return s
	}
	i := len(key)
	if i >= len(s) || s[i] != '"' {
		return s
	}
	j := i + 1
	for j < len(s) {
		if s[j] == '\\' {
			j += 2
			continue
		}
		if s[j] == '"' {
			break
		}
		j++
	}
	if j >= len(s) {
		return s
	}
	return s[:i] + `"T"` + s[j+1:]
}
