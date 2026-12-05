// The metrics kind of the otlp reference (task #1473): a registry model
// from std/otlp's property, built into the ExportMetricsServiceRequest
// that std/otlp's encode_metrics must produce, and marshaled by
// protobuf-go v1.36.12 deterministically (opentelemetry-proto v1.11.1).
//
// The model is the registry's own state, not a replay of the instrument
// calls: each family's series carry their cells as the decimals of the
// 64 bit integers std/metrics keeps them in (cell 0 a counter's or
// gauge's float bits, 1 the count, 2 the sum's bits, 3 and on a
// histogram's per bucket counts), so the build below reads the same
// values std/native/otlp.xo family_msg reads without repeating the
// instruments' arithmetic.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"

	"google.golang.org/protobuf/proto"

	colmetricpb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricpb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
)

type mpoint struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
	Cells  []string `json:"cells"`
}

type mfamily struct {
	Name   string      `json:"name"`
	Help   string      `json:"help"`
	Kind   int         `json:"kind"`
	Labels []string    `json:"labels"`
	Bounds []float64   `json:"bounds"`
	Consts [][2]string `json:"consts"`
	Series []mpoint    `json:"series"`
}

type mrequest struct {
	Service    string      `json:"service"`
	Attributes [][2]string `json:"attributes"`
	Scope      string      `json:"scope"`
	Version    string      `json:"version"`
	StartMs    int64       `json:"start_ms"`
	NowMs      int64       `json:"now_ms"`
	Families   []mfamily   `json:"families"`
}

func strKV(key, val string) *commonpb.KeyValue {
	v := &commonpb.AnyValue{}
	if val != "" {
		v.Value = &commonpb.AnyValue_StringValue{StringValue: val}
	}
	return &commonpb.KeyValue{Key: key, Value: v}
}

func seriesAttrs(f mfamily, values []string) []*commonpb.KeyValue {
	var out []*commonpb.KeyValue
	for _, kv := range f.Consts {
		out = append(out, strKV(kv[0], kv[1]))
	}
	for i, l := range f.Labels {
		v := ""
		if i < len(values) {
			v = values[i]
		}
		out = append(out, strKV(l, v))
	}
	return out
}

func cells(s mpoint, n int) ([]int64, error) {
	if len(s.Cells) < n {
		return nil, fmt.Errorf("series %q has %d cells, needs %d", s.Key, len(s.Cells), n)
	}
	out := make([]int64, n)
	for i := 0; i < n; i++ {
		v, err := strconv.ParseInt(s.Cells[i], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("series %q cell %d: %v", s.Key, i, err)
		}
		out[i] = v
	}
	return out, nil
}

func bits(v int64) float64 { return math.Float64frombits(uint64(v)) }

// familyMetric is std/native/otlp.xo's family_msg for a family of series
// (no scrape time readers, which the property does not generate).
func familyMetric(f mfamily, startMs, nowMs int64) (*metricpb.Metric, error) {
	ser := make([]mpoint, len(f.Series))
	copy(ser, f.Series)
	sort.Slice(ser, func(i, j int) bool { return ser[i].Key < ser[j].Key })
	start := uint64(startMs) * 1000000
	now := uint64(nowMs) * 1000000
	switch f.Kind {
	case 0: // a counter: a monotonic, cumulative Sum
		var pts []*metricpb.NumberDataPoint
		for _, s := range ser {
			c, err := cells(s, 2)
			if err != nil {
				return nil, err
			}
			pts = append(pts, &metricpb.NumberDataPoint{
				StartTimeUnixNano: start,
				TimeUnixNano:      now,
				Value:             &metricpb.NumberDataPoint_AsDouble{AsDouble: bits(c[0]) + float64(c[1])},
				Attributes:        seriesAttrs(f, s.Values),
			})
		}
		return &metricpb.Metric{Name: f.Name, Description: f.Help, Data: &metricpb.Metric_Sum{Sum: &metricpb.Sum{
			DataPoints:             pts,
			AggregationTemporality: metricpb.AggregationTemporality_AGGREGATION_TEMPORALITY_CUMULATIVE,
			IsMonotonic:            true,
		}}}, nil
	case 1: // a gauge
		var pts []*metricpb.NumberDataPoint
		for _, s := range ser {
			c, err := cells(s, 1)
			if err != nil {
				return nil, err
			}
			pts = append(pts, &metricpb.NumberDataPoint{
				TimeUnixNano: now,
				Value:        &metricpb.NumberDataPoint_AsDouble{AsDouble: bits(c[0])},
				Attributes:   seriesAttrs(f, s.Values),
			})
		}
		return &metricpb.Metric{Name: f.Name, Description: f.Help, Data: &metricpb.Metric_Gauge{Gauge: &metricpb.Gauge{DataPoints: pts}}}, nil
	case 2: // a histogram: per bucket counts, then the one above the last bound
		var pts []*metricpb.HistogramDataPoint
		for _, s := range ser {
			c, err := cells(s, 3+len(f.Bounds))
			if err != nil {
				return nil, err
			}
			counts := make([]uint64, 0, len(f.Bounds)+1)
			var below uint64
			for i := 0; i < len(f.Bounds); i++ {
				counts = append(counts, uint64(c[3+i]))
				below += uint64(c[3+i])
			}
			counts = append(counts, uint64(c[1])-below)
			sum := bits(c[2])
			pts = append(pts, &metricpb.HistogramDataPoint{
				StartTimeUnixNano: start,
				TimeUnixNano:      now,
				Count:             uint64(c[1]),
				Sum:               &sum,
				BucketCounts:      counts,
				ExplicitBounds:    f.Bounds,
				Attributes:        seriesAttrs(f, s.Values),
			})
		}
		return &metricpb.Metric{Name: f.Name, Description: f.Help, Data: &metricpb.Metric_Histogram{Histogram: &metricpb.Histogram{
			DataPoints:             pts,
			AggregationTemporality: metricpb.AggregationTemporality_AGGREGATION_TEMPORALITY_CUMULATIVE,
		}}}, nil
	case 3: // a summary: count and sum, no quantile values from a series
		var pts []*metricpb.SummaryDataPoint
		for _, s := range ser {
			c, err := cells(s, 3)
			if err != nil {
				return nil, err
			}
			pts = append(pts, &metricpb.SummaryDataPoint{
				StartTimeUnixNano: start,
				TimeUnixNano:      now,
				Count:             uint64(c[1]),
				Sum:               bits(c[2]),
				Attributes:        seriesAttrs(f, s.Values),
			})
		}
		return &metricpb.Metric{Name: f.Name, Description: f.Help, Data: &metricpb.Metric_Summary{Summary: &metricpb.Summary{DataPoints: pts}}}, nil
	}
	return nil, fmt.Errorf("family %q has kind %d, not 0 to 3", f.Name, f.Kind)
}

func metricsRequest(m mrequest) (*colmetricpb.ExportMetricsServiceRequest, error) {
	rattrs := []*commonpb.KeyValue{strKV("service.name", m.Service)}
	for _, kv := range m.Attributes {
		rattrs = append(rattrs, strKV(kv[0], kv[1]))
	}
	var mets []*metricpb.Metric
	for _, f := range m.Families {
		one, err := familyMetric(f, m.StartMs, m.NowMs)
		if err != nil {
			return nil, err
		}
		mets = append(mets, one)
	}
	sc := &metricpb.ScopeMetrics{Scope: &commonpb.InstrumentationScope{Name: m.Scope, Version: m.Version}, Metrics: mets}
	rm := &metricpb.ResourceMetrics{Resource: &resourcepb.Resource{Attributes: rattrs}, ScopeMetrics: []*metricpb.ScopeMetrics{sc}}
	return &colmetricpb.ExportMetricsServiceRequest{ResourceMetrics: []*metricpb.ResourceMetrics{rm}}, nil
}

// metricsAnswer builds the request a metrics model names and answers its
// deterministic marshal as hex.
func metricsAnswer(in []byte) string {
	var m mrequest
	if err := json.Unmarshal(in, &m); err != nil {
		return "err:model: " + err.Error()
	}
	req, err := metricsRequest(m)
	if err != nil {
		return "err:" + err.Error()
	}
	bin, err := proto.MarshalOptions{Deterministic: true}.Marshal(req)
	if err != nil {
		return "err:" + err.Error()
	}
	return "ok:" + hex.EncodeToString(bin)
}
