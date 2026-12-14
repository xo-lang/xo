// Command log is std/log's reference program (task #1647 part 3): each
// `ID KIND HEX` line in, log/slog's answer out as `ID ANSWER`, the answer
// the hex of its text. KIND "json" takes a JSON document,
//
//	{"level":"WARN","with":[attr...],"group":"g",
//	 "records":[{"level":"INFO","msg":"m","attrs":[attr...]}]}
//
// and returns the lines slog's JSONHandler writes for the records, joined
// by "\n", its handler at level (INFO when "level" is empty), with the
// with attrs and group; a record its handler's Enabled refuses is left
// out, as std/log's handlers are called. An attr is
//
//	{"key":"a","kind":"string","str":"one"}
//
// with kind string (str), int (int), bool (bool), float (float), duration
// (dur, nanoseconds), time (unix nanoseconds), nan, pinf, ninf, nil, or
// group (group: a list of attrs).
//
// The recorded time is Unix's epoch, which std/log's corpus records also
// hold (std/log's Record time defaults to it).
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"os"
	"regexp"
	"strings"
	"time"
)

type attrSpec struct {
	Key   string     `json:"key"`
	Kind  string     `json:"kind"`
	Str   string     `json:"str"`
	Int   int64      `json:"int"`
	Bool  bool       `json:"bool"`
	Float float64    `json:"float"`
	Dur   int64      `json:"dur"`
	Time  int64      `json:"time"`
	Group []attrSpec `json:"group"`
}

type spec struct {
	Level   string     `json:"level"`
	With    []attrSpec `json:"with"`
	Group   string     `json:"group"`
	Records []struct {
		Level string     `json:"level"`
		Msg   string     `json:"msg"`
		Attrs []attrSpec `json:"attrs"`
	} `json:"records"`
}

// level parses slog's level names; "" is INFO.
func level(s string) slog.Level {
	switch s {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	}
	return slog.LevelInfo
}

func value(a attrSpec) slog.Value {
	switch a.Kind {
	case "string":
		return slog.StringValue(a.Str)
	case "int":
		return slog.Int64Value(a.Int)
	case "bool":
		return slog.BoolValue(a.Bool)
	case "float":
		return slog.Float64Value(a.Float)
	case "duration":
		return slog.DurationValue(time.Duration(a.Dur))
	case "time":
		return slog.TimeValue(time.Unix(0, a.Time).UTC())
	case "nan":
		return slog.Float64Value(math.NaN())
	case "pinf":
		return slog.Float64Value(math.Inf(1))
	case "ninf":
		return slog.Float64Value(math.Inf(-1))
	case "nil":
		return slog.AnyValue(nil)
	case "group":
		var as []slog.Attr
		for _, g := range a.Group {
			as = append(as, slog.Attr{Key: g.Key, Value: value(g)})
		}
		return slog.GroupValue(as...)
	}
	panic("log: bad attr kind " + a.Kind)
}

func attrs(as []attrSpec) []slog.Attr {
	var out []slog.Attr
	for _, a := range as {
		out = append(out, slog.Attr{Key: a.Key, Value: value(a)})
	}
	return out
}

var reTime = regexp.MustCompile(`"time":` + `"[^"]*"`)

func jsonOut(raw []byte) string {
	var s spec
	if err := json.Unmarshal(raw, &s); err != nil {
		panic(fmt.Sprintf("log: bad spec: %v", err))
	}
	var buf bytes.Buffer
	var h slog.Handler = slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: level(s.Level)})
	if len(s.With) > 0 {
		h = h.WithAttrs(attrs(s.With))
	}
	if s.Group != "" {
		h = h.WithGroup(s.Group)
	}
	for _, r := range s.Records {
		rec := slog.NewRecord(time.Unix(0, 0).UTC(), level(r.Level), r.Msg, 0)
		rec.AddAttrs(attrs(r.Attrs)...)
		if !h.Enabled(context.Background(), rec.Level) {
			continue
		}
		if err := h.Handle(context.Background(), rec); err != nil {
			panic(fmt.Sprintf("log: handle: %v", err))
		}
	}
	// The Xo property compares with the record's time replaced by "T"
	// (std/log's JSON is slog's order, task #1651/#1962), and this program
	// has no other consumer, so it answers in that form.
	return reTime.ReplaceAllString(strings.TrimSuffix(buf.String(), "\n"), `"time":"T"`)
}

func answer(kind string, in []byte) (string, bool) {
	if kind != "json" {
		return "", false
	}
	return jsonOut(in), true
	return "", false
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
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "log: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
