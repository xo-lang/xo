// Command metrics is std/metrics' reference program (decision 0764 item
// 7, task #1366): each `ID KIND HEX` line in, prometheus/client_golang
// v1.23.2's answer out as `ID ANSWER`, the answer the hex of its bytes.
// The input is one registry and the operations on it, space separated
// tokens, strings as hex ("-" for empty), floats as their float64 bits in
// decimal (int64):
//
//	c NAME HELP NL L... (a counter vec) | g NAME HELP NL L... (a gauge vec)
//	h NAME HELP NL L... NB B... (a histogram vec, NB -1: DefBuckets)
//	s NAME HELP NL L... NO Q E... (a summary vec with NO objectives)
//	o I OP V NV VAL... (instrument I's series VAL...: OP add, set, obs)
//
// An instrument without labels has its one series from the start, as
// std/metrics' unlabelled instruments do. The registry also holds
// std/metrics' own xo_metrics_dropped_total counter at 0. KIND is
//
//   - om: the OpenMetrics 1.0 text (expfmt.MetricFamilyToOpenMetrics of
//     each gathered family, then FinalizeOpenMetrics), as promhttp writes
//     it with EnableOpenMetrics;
//   - pb: the delimited protobuf exposition (expfmt's FmtProtoDelim), with
//     each created_timestamp cleared: client_golang stamps a vec's series
//     with the time it was made, std/metrics' instruments carry none;
//   - text: the classic text exposition (expfmt.MetricFamilyToText of each
//     family), as promhttp writes it without OpenMetrics (the retired
//     corpus fuzz compared this one, task #1539);
//   - lin, exp, exprange: LinearBuckets, ExponentialBuckets and
//     ExponentialBucketsRange of two floats and a count, each bucket's
//     float64 bits in decimal, joined by "," (task #1647);
//   - family: the text exposition of one MetricFamily given as JSON
//     (scripts/metricsgotests; task #1647): name, help, type (counter,
//     gauge, untyped, histogram or summary), labels (the label names, in
//     the family's order), and samples (values one per label, value,
//     timestamp_ms, and a histogram's or summary's count, sum, buckets or
//     quantiles), then std/metrics' own xo_metrics_dropped_total at 0 as
//     a registry writes it (the family's name must sort before it).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"google.golang.org/protobuf/proto"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 3 {
			fmt.Fprintf(os.Stderr, "metrics: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		in, err := hex.DecodeString(f[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "metrics: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString(answer(f[1], string(in))))
	}
}

type toks struct{ t []string }

func (p *toks) more() bool { return len(p.t) > 0 }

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
		panic("bad string " + s)
	}
	return string(b)
}

func (p *toks) int() int {
	n, err := strconv.Atoi(p.next())
	if err != nil {
		panic(err)
	}
	return n
}

func (p *toks) float() float64 {
	n, err := strconv.ParseInt(p.next(), 10, 64)
	if err != nil {
		panic(err)
	}
	return math.Float64frombits(uint64(n))
}

func (p *toks) strs() []string {
	n := p.int()
	out := make([]string, n)
	for i := range out {
		out[i] = p.str()
	}
	return out
}

type inst struct {
	kind string
	c    *prometheus.CounterVec
	g    *prometheus.GaugeVec
	h    *prometheus.HistogramVec
	s    *prometheus.SummaryVec
}

func answer(kind, in string) (out []byte) {
	defer func() {
		if r := recover(); r != nil {
			out = []byte(fmt.Sprintf("panic %v", r))
		}
	}()
	switch kind {
	case "lin", "exp", "exprange":
		return bucketList(kind, in)
	case "family":
		return familyText([]byte(in))
	}
	p := &toks{t: strings.Fields(in)}
	reg := prometheus.NewRegistry()
	var insts []inst
	for p.more() {
		k := p.next()
		if k == "o" {
			i := p.int()
			op := p.next()
			v := p.float()
			vals := p.strs()
			x := insts[i]
			switch {
			case x.kind == "c":
				x.c.WithLabelValues(vals...).Add(v)
			case x.kind == "g" && op == "set":
				x.g.WithLabelValues(vals...).Set(v)
			case x.kind == "g":
				x.g.WithLabelValues(vals...).Add(v)
			case x.kind == "h":
				x.h.WithLabelValues(vals...).Observe(v)
			default:
				x.s.WithLabelValues(vals...).Observe(v)
			}
			continue
		}
		name, help := p.str(), p.str()
		ls := p.strs()
		x := inst{kind: k}
		var col prometheus.Collector
		switch k {
		case "c":
			x.c = prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, ls)
			col = x.c
		case "g":
			x.g = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: name, Help: help}, ls)
			col = x.g
		case "h":
			nb := p.int()
			var bs []float64
			if nb < 0 {
				bs = prometheus.DefBuckets
			} else {
				bs = make([]float64, nb)
				for i := range bs {
					bs[i] = p.float()
				}
			}
			x.h = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help, Buckets: bs}, ls)
			col = x.h
		case "s":
			no := p.int()
			obj := map[float64]float64{}
			for i := 0; i < no; i++ {
				q := p.float()
				obj[q] = p.float()
			}
			x.s = prometheus.NewSummaryVec(prometheus.SummaryOpts{Name: name, Help: help, Objectives: obj}, ls)
			col = x.s
		default:
			panic("bad instrument " + k)
		}
		reg.MustRegister(col)
		if len(ls) == 0 {
			switch k {
			case "c":
				x.c.WithLabelValues()
			case "g":
				x.g.WithLabelValues()
			case "h":
				x.h.WithLabelValues()
			case "s":
				x.s.WithLabelValues()
			}
		}
		insts = append(insts, x)
	}
	reg.MustRegister(prometheus.NewCounter(prometheus.CounterOpts{Name: "xo_metrics_dropped_total", Help: "Series dropped past the per instrument limit."}))
	mfs, err := reg.Gather()
	if err != nil {
		return []byte("err " + err.Error())
	}
	var b bytes.Buffer
	switch kind {
	case "om":
		for _, mf := range mfs {
			if _, err := expfmt.MetricFamilyToOpenMetrics(&b, mf); err != nil {
				return []byte("err " + err.Error())
			}
		}
		if _, err := expfmt.FinalizeOpenMetrics(&b); err != nil {
			return []byte("err " + err.Error())
		}
	case "text":
		for _, mf := range mfs {
			if _, err := expfmt.MetricFamilyToText(&b, mf); err != nil {
				return []byte("err " + err.Error())
			}
		}
	case "pb":
		enc := expfmt.NewEncoder(&b, expfmt.NewFormat(expfmt.TypeProtoDelim))
		for _, mf := range mfs {
			clearCreated(mf)
			if err := enc.Encode(mf); err != nil {
				return []byte("err " + err.Error())
			}
		}
	default:
		panic("bad kind " + kind)
	}
	return b.Bytes()
}

func clearCreated(mf *dto.MetricFamily) {
	for _, m := range mf.Metric {
		if m.Counter != nil {
			m.Counter.CreatedTimestamp = nil
		}
		if m.Histogram != nil {
			m.Histogram.CreatedTimestamp = nil
		}
		if m.Summary != nil {
			m.Summary.CreatedTimestamp = nil
		}
	}
}

// bucketList is LinearBuckets, ExponentialBuckets or
// ExponentialBucketsRange of the input's two floats and count.
func bucketList(kind, in string) []byte {
	p := &toks{t: strings.Fields(in)}
	a, b, n := p.float(), p.float(), p.int()
	var vs []float64
	switch kind {
	case "lin":
		vs = prometheus.LinearBuckets(a, b, n)
	case "exp":
		vs = prometheus.ExponentialBuckets(a, b, n)
	default:
		vs = prometheus.ExponentialBucketsRange(a, b, n)
	}
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = strconv.FormatInt(int64(math.Float64bits(v)), 10)
	}
	return []byte(strings.Join(parts, ","))
}

// familyText is one MetricFamily's text exposition, then the dropped
// counter std/metrics' registries always hold.
func familyText(in []byte) []byte {
	var spec struct {
		Name    string   `json:"name"`
		Help    string   `json:"help"`
		Type    string   `json:"type"`
		Labels  []string `json:"labels"`
		Samples []struct {
			Values      []string    `json:"values"`
			Value       string      `json:"value"`
			TimestampMS *int64      `json:"timestamp_ms"`
			Count       int         `json:"count"`
			Sum         string      `json:"sum"`
			Buckets     [][2]string `json:"buckets"`
			Quantiles   [][2]string `json:"quantiles"`
		} `json:"samples"`
	}
	if err := json.Unmarshal(in, &spec); err != nil {
		return []byte("err " + err.Error())
	}
	mt := dto.MetricType_COUNTER
	switch spec.Type {
	case "counter":
	case "gauge":
		mt = dto.MetricType_GAUGE
	case "untyped":
		mt = dto.MetricType_UNTYPED
	case "histogram":
		mt = dto.MetricType_HISTOGRAM
	case "summary":
		mt = dto.MetricType_SUMMARY
	default:
		return []byte("err bad metric type " + spec.Type)
	}
	mf := &dto.MetricFamily{Name: proto.String(spec.Name), Help: proto.String(spec.Help), Type: mt.Enum()}
	for _, s := range spec.Samples {
		m := &dto.Metric{TimestampMs: s.TimestampMS}
		for i, v := range s.Values {
			if i < len(spec.Labels) {
				m.Label = append(m.Label, &dto.LabelPair{Name: proto.String(spec.Labels[i]), Value: proto.String(v)})
			}
		}
		switch mt {
		case dto.MetricType_COUNTER:
			m.Counter = &dto.Counter{Value: proto.Float64(xf(s.Value))}
		case dto.MetricType_GAUGE:
			m.Gauge = &dto.Gauge{Value: proto.Float64(xf(s.Value))}
		case dto.MetricType_UNTYPED:
			m.Untyped = &dto.Untyped{Value: proto.Float64(xf(s.Value))}
		case dto.MetricType_HISTOGRAM:
			h := &dto.Histogram{SampleCount: proto.Uint64(uint64(s.Count)), SampleSum: proto.Float64(xf(s.Sum))}
			for _, bk := range s.Buckets {
				h.Bucket = append(h.Bucket, &dto.Bucket{CumulativeCount: proto.Uint64(uint64(xf(bk[1]))), UpperBound: proto.Float64(xf(bk[0]))})
			}
			m.Histogram = h
		case dto.MetricType_SUMMARY:
			sm := &dto.Summary{SampleCount: proto.Uint64(uint64(s.Count)), SampleSum: proto.Float64(xf(s.Sum))}
			for _, q := range s.Quantiles {
				sm.Quantile = append(sm.Quantile, &dto.Quantile{Quantile: proto.Float64(xf(q[0])), Value: proto.Float64(xf(q[1]))})
			}
			m.Summary = sm
		}
		mf.Metric = append(mf.Metric, m)
	}
	// std/metrics' series order: by the series' label values
	sort.SliceStable(mf.Metric, func(i, j int) bool {
		return labelKey(mf.Metric[i]) < labelKey(mf.Metric[j])
	})
	var b bytes.Buffer
	if _, err := expfmt.MetricFamilyToText(&b, mf); err != nil {
		return []byte("err " + err.Error())
	}
	b.WriteString("# HELP xo_metrics_dropped_total Series dropped past the per instrument limit.\n")
	b.WriteString("# TYPE xo_metrics_dropped_total counter\n")
	b.WriteString("xo_metrics_dropped_total 0\n")
	return b.Bytes()
}

// labelKey orders a family's series as std/metrics does: its label
// values joined by the separator std keeps between them.
func labelKey(m *dto.Metric) string {
	var vs []string
	for _, l := range m.Label {
		vs = append(vs, l.GetValue())
	}
	return strings.Join(vs, "\x1f")
}

// xf is a float the corpus writes as text, NaN and the infinities
// included (JSON has no NaN).
func xf(s string) float64 {
	switch s {
	case "NaN":
		return math.NaN()
	case "+Inf", "Inf":
		return math.Inf(1)
	case "-Inf":
		return math.Inf(-1)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("bad float " + s)
	}
	return f
}
