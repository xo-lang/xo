// Command otlp is std/otlp's reference program (task #1448): each request
// `ID KIND HEX` in, answered as `ID ANSWER` on one line.
//
// KIND traces (HEX is `<RESOURCE JSON>\t<SPANS JSON>` as the removed
// scripts/stdcorpus/otlporacle (task #1519) wrote its `c` line, the resource in
// std/otlp's Resource form, the spans in std/trace's derive Json form) is
// answered as `ok:<hex>` with the ExportTraceServiceRequest
// go.opentelemetry.io/proto/otlp v1.11.1 makes of them, marshaled by
// protobuf-go v1.36.12 deterministically, or `err:<MSG>`.
//
// KIND metrics (HEX is the registry model of metrics.go, a JSON of the
// families' series and their cells) is answered as `ok:<hex>` with the
// ExportMetricsServiceRequest std/otlp's encode_metrics must write (task
// #1473), or `err:<MSG>`.
//
// The build of the trace request from the model (span ids from SHA-256 of
// the request id as std/otlp documents them, the root span's kind and
// parent, the HTTP status attribute and status) is
// scripts/stdcorpus/otlporacle's spanMsg and request, copied (the oracle
// removed with the port, task #1519).
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

type attr struct {
	Key   string         `json:"key"`
	Value map[string]any `json:"value"`
	// the value the encoder sees
	v any
}

type event struct {
	Name   string `json:"name"`
	TimeNs int64  `json:"time_ns"`
	Attrs  []attr `json:"attributes"`
}

type span struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	StartMs       int64   `json:"start_ms"`
	Micros        int64   `json:"micros"`
	Status        int64   `json:"status"`
	TraceID       string  `json:"trace_id"`
	SpanID        string  `json:"span_id"`
	ParentID      string  `json:"parent_id"`
	Kind          *string `json:"kind"`
	Attrs         []attr  `json:"attributes"`
	Events        []event `json:"events"`
	StatusCode    *string `json:"status_code"`
	StatusMessage string  `json:"status_message"`
	StartNs       int64   `json:"start_ns"`
	EndNs         int64   `json:"end_ns"`
	Scope         string  `json:"scope"`
	ScopeVersion  string  `json:"scope_version"`
	SchemaURL     string  `json:"schema_url"`
}

type resource struct {
	Service    string      `json:"service"`
	Attributes [][2]string `json:"attributes"`
	Scope      string      `json:"scope"`
	Version    string      `json:"version"`
}

var kinds = []string{"Unspecified", "Internal", "Server", "Client", "Producer", "Consumer"}

var codes = []string{"Unset", "Ok", "Error"}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// unhex_text: whole hex pairs, either case.
func unhex(t string) ([]byte, bool) {
	if len(t)%2 != 0 {
		return nil, false
	}
	for i := 0; i < len(t); i++ {
		if !isHex(t[i]) {
			return nil, false
		}
	}
	b, _ := hex.DecodeString(t)
	if b == nil {
		b = []byte{}
	}
	return b, true
}

func sum(s string, n int) []byte { h := sha256.Sum256([]byte(s)); return h[:n] }

func traceID(id string) []byte {
	if len(id) == 32 {
		if b, ok := unhex(id); ok {
			return b
		}
	}
	return sum(id, 16)
}

func rootID(id string) []byte { return sum(id+"/request", 8) }

// value decodes an attribute the way the encoder sees it: the JSON forms
// of std/trace's AttrValue (Str, Int, Float, Bool).
func value(raw map[string]any) (any, error) {
	for k, x := range raw {
		m, ok := x.(map[string]any)
		if !ok {
			continue
		}
		switch k {
		case "Str":
			return m["v"], nil
		case "Int":
			n, ok := m["v"].(float64)
			if !ok {
				return nil, fmt.Errorf("attribute Int is not a number")
			}
			return int64(n), nil
		case "Float":
			f, ok := m["v"].(float64)
			if !ok {
				return nil, fmt.Errorf("attribute Float is not a number")
			}
			return f, nil
		case "Bool":
			b, ok := m["v"].(bool)
			if !ok {
				return nil, fmt.Errorf("attribute Bool is not a boolean")
			}
			return b, nil
		}
	}
	return nil, fmt.Errorf("attribute has no value")
}

func attrs(as []attr) ([]attr, error) {
	out := make([]attr, 0, len(as))
	for _, a := range as {
		v, err := value(a.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, attr{Key: a.Key, Value: a.Value, v: v})
	}
	return out, nil
}

func anyValue(v any) *commonpb.AnyValue {
	switch x := v.(type) {
	case string:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: x}}
	case int64:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: x}}
	case float64:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_DoubleValue{DoubleValue: x}}
	case bool:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_BoolValue{BoolValue: x}}
	}
	panic(fmt.Sprintf("anyValue: %T", v))
}

func kvs(as []attr) []*commonpb.KeyValue {
	var out []*commonpb.KeyValue
	for _, a := range as {
		out = append(out, &commonpb.KeyValue{Key: a.Key, Value: anyValue(a.v)})
	}
	return out
}

func index(xs []string, x string) int {
	for i, y := range xs {
		if y == x {
			return i
		}
	}
	return 0
}

func spanMsg(s span) *tracepb.Span {
	root := s.Name == "request" && s.ParentID == ""
	tid := traceID(s.ID)
	if s.TraceID != "" {
		if b, ok := unhex(s.TraceID); ok {
			tid = b
		}
	}
	var sid []byte
	if s.SpanID != "" {
		if b, ok := unhex(s.SpanID); ok {
			sid = b
		}
	}
	if sid == nil {
		if root {
			sid = rootID(s.ID)
		} else {
			sid = sum(s.ID+"/"+s.Name+"/"+strconv.FormatInt(s.StartMs, 10)+"/"+strconv.FormatInt(s.Micros, 10), 8)
		}
	}
	var parent []byte
	switch {
	case s.ParentID == "root":
	case s.ParentID == "":
		if !root {
			parent = rootID(s.ID)
		}
	default:
		if b, ok := unhex(s.ParentID); ok {
			parent = b
		} else {
			parent = rootID(s.ID)
		}
	}
	kind := 1
	if s.Kind != nil {
		if k := index(kinds, *s.Kind); k != 0 {
			kind = k
		}
	} else if root {
		kind = 2
	}
	start := s.StartMs * 1000000
	if s.StartNs > 0 {
		start = s.StartNs
	}
	end := start + s.Micros*1000
	if s.EndNs > 0 {
		end = s.EndNs
	}
	httpStatus := s.Status > 0 && s.Name == "request" && s.ParentID == ""
	var outAttrs []*commonpb.KeyValue
	if httpStatus {
		outAttrs = append(outAttrs, &commonpb.KeyValue{Key: "http.response.status_code", Value: anyValue(s.Status)})
	}
	outAttrs = append(outAttrs, kvs(s.Attrs)...)
	var events []*tracepb.Span_Event
	for _, e := range s.Events {
		events = append(events, &tracepb.Span_Event{TimeUnixNano: uint64(e.TimeNs), Name: e.Name, Attributes: kvs(e.Attrs)})
	}
	var st *tracepb.Status
	if s.StatusCode != nil {
		c := index(codes, *s.StatusCode)
		st = &tracepb.Status{Code: tracepb.Status_StatusCode(c)}
		if c == 2 {
			st.Message = s.StatusMessage
		}
	} else if httpStatus {
		st = &tracepb.Status{Code: tracepb.Status_STATUS_CODE_OK}
		if s.Status >= 500 {
			st.Code = tracepb.Status_STATUS_CODE_ERROR
		}
	}
	otel := s.SpanID != ""
	var flags uint32
	if otel {
		flags = 257
		if st == nil {
			st = &tracepb.Status{}
		}
	}
	return &tracepb.Span{TraceId: tid, SpanId: sid, ParentSpanId: parent, Name: s.Name, Kind: tracepb.Span_SpanKind(kind),
		StartTimeUnixNano: uint64(start), EndTimeUnixNano: uint64(end), Attributes: outAttrs, Events: events, Status: st, Flags: flags}
}

func request(res resource, spans []span) *coltracepb.ExportTraceServiceRequest {
	rattrs := []*commonpb.KeyValue{}
	for _, kv := range append([][2]string{{"service.name", res.Service}}, res.Attributes...) {
		v := &commonpb.AnyValue{}
		if kv[1] != "" {
			v.Value = &commonpb.AnyValue_StringValue{StringValue: kv[1]}
		}
		rattrs = append(rattrs, &commonpb.KeyValue{Key: kv[0], Value: v})
	}
	var groups []*tracepb.ScopeSpans
	if len(spans) == 0 {
		groups = append(groups, &tracepb.ScopeSpans{Scope: &commonpb.InstrumentationScope{Name: res.Scope, Version: res.Version}})
	}
	for _, s := range spans {
		n, v := res.Scope, res.Version
		if s.Scope != "" {
			n, v = s.Scope, s.ScopeVersion
		}
		at := -1
		for i, g := range groups {
			if g.Scope.Name == n && g.Scope.Version == v && g.SchemaUrl == s.SchemaURL {
				at = i
				break
			}
		}
		if at < 0 {
			groups = append(groups, &tracepb.ScopeSpans{Scope: &commonpb.InstrumentationScope{Name: n, Version: v}, SchemaUrl: s.SchemaURL})
			at = len(groups) - 1
		}
		groups[at].Spans = append(groups[at].Spans, spanMsg(s))
	}
	return &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{Resource: &resourcepb.Resource{Attributes: rattrs}, ScopeSpans: groups}}}
}

// answer dispatches a request of KIND to its builder.
func answer(kind string, in []byte) string {
	switch kind {
	case "traces":
		return tracesAnswer(in)
	case "metrics":
		return metricsAnswer(in)
	}
	return "err:unknown kind " + kind
}

// tracesAnswer builds and marshals the request of a `<resource>\t<spans>` input.
func tracesAnswer(in []byte) string {
	parts := strings.SplitN(string(in), "\t", 2)
	if len(parts) != 2 {
		return "err:input is not RESOURCE<TAB>SPANS"
	}
	var res resource
	if err := json.Unmarshal([]byte(parts[0]), &res); err != nil {
		return "err:resource: " + err.Error()
	}
	var spans []span
	if err := json.Unmarshal([]byte(parts[1]), &spans); err != nil {
		return "err:spans: " + err.Error()
	}
	for i := range spans {
		as, err := attrs(spans[i].Attrs)
		if err != nil {
			return "err:span " + strconv.Itoa(i) + ": " + err.Error()
		}
		spans[i].Attrs = as
		for j := range spans[i].Events {
			as, err := attrs(spans[i].Events[j].Attrs)
			if err != nil {
				return "err:span " + strconv.Itoa(i) + " event " + strconv.Itoa(j) + ": " + err.Error()
			}
			spans[i].Events[j].Attrs = as
		}
	}
	bin, err := proto.MarshalOptions{Deterministic: true}.Marshal(request(res, spans))
	if err != nil {
		return "err:" + err.Error()
	}
	return "ok:" + hex.EncodeToString(bin)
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
		kind := f[1]
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "otlp: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], answer(kind, b))
	}
}
