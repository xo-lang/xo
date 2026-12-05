// Command trace is std/trace's W3C trace context reference (task #1474):
// go.opentelemetry.io/otel v1.47.0's propagation.TraceContext and
// trace.ParseTraceState answer what std/trace's traceparent and tracestate
// parse and format must say.
//
// Requests are one per line, `ID KIND HEX` (HEX is the input bytes), and
// answers one per line, `ID ANSWER`:
//
//	ID tcparse HEX      HEX is `<traceparent>\t<tracestate>`: "invalid"
//	                    when Go's TraceContext.Extract yields no valid span
//	                    context, else "ok <trace_id> <span_id> <flags>
//	                    <tracestate>"
//	ID tcformat HEX     HEX is `<trace_id>\t<span_id>\t<flags>`: "none"
//	                    when Go's Inject writes no header (an invalid id),
//	                    else "h <traceparent>"
//	ID tctracestate HEX HEX is a tracestate header: "ok" or "invalid" as
//	                    Go's trace.ParseTraceState reads it
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type carrier map[string]string

func (c carrier) Get(k string) string { return c[k] }
func (c carrier) Set(k, v string)     { c[k] = v }
func (c carrier) Keys() []string {
	out := make([]string, 0, len(c))
	for k := range c {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// tcparse answers Go's TraceContext.Extract for a header and its tracestate.
func tcparse(in []byte) string {
	tp, ts, _ := strings.Cut(string(in), "\t")
	ctx := propagation.TraceContext{}.Extract(context.Background(), carrier{
		"traceparent": tp,
		"tracestate":  ts,
	})
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return "invalid"
	}
	ans := "ok " + sc.TraceID().String() + " " + sc.SpanID().String() + " " + strconv.Itoa(int(sc.TraceFlags()))
	if ts := sc.TraceState().String(); ts != "" {
		ans += " " + ts
	}
	return ans
}

// tcformat answers Go's TraceContext.Inject for the ids and flags.
func tcformat(in []byte) string {
	parts := strings.Split(string(in), "\t")
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	tid, err := trace.TraceIDFromHex(parts[0])
	if err != nil {
		return "none"
	}
	sid, err := trace.SpanIDFromHex(parts[1])
	if err != nil {
		return "none"
	}
	flags, err := strconv.Atoi(parts[2])
	if err != nil {
		return "none"
	}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    tid,
		SpanID:     sid,
		TraceFlags: trace.TraceFlags(flags),
	})
	c := carrier{}
	propagation.TraceContext{}.Inject(trace.ContextWithSpanContext(context.Background(), sc), c)
	if c["traceparent"] == "" {
		return "none"
	}
	return "h " + c["traceparent"]
}

// tctracestate answers Go's trace.ParseTraceState.
func tctracestate(in []byte) string {
	if _, err := trace.ParseTraceState(string(in)); err != nil {
		return "invalid"
	}
	return "ok"
}

func answer(kind string, in []byte) string {
	switch kind {
	case "tcparse":
		return tcparse(in)
	case "tcformat":
		return tcformat(in)
	case "tctracestate":
		return tctracestate(in)
	}
	return "err:unknown kind " + kind
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if line == "" {
			continue
		}
		id, rest, _ := strings.Cut(line, " ")
		kind, h, _ := strings.Cut(rest, " ")
		var in []byte
		if h != "" {
			var err error
			in, err = hex.DecodeString(h)
			if err != nil {
				fmt.Fprintf(w, "%s err:input hex: %v\n", id, err)
				continue
			}
		}
		fmt.Fprintf(w, "%s %s\n", id, answer(kind, in))
	}
}
