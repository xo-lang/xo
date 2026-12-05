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
//     corpus fuzz compared this one, task #1539).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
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
