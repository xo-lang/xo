// Command metricsgotests writes the corpus that runs prometheus
// client_golang's own exported-API tables through std/metrics (task #1647):
// each case's input and client_golang's answer through internal/goref/metrics.
// The corpus is internal/stdtest/testdata/corpus/metricsgotests, which
// TestStdCorpora runs on every backend.
//
//	go run ./scripts/metricsgotests          # print the corpus
//	go run ./scripts/metricsgotests -write   # write it
//
// The families:
//
//	buckets   LinearBuckets, ExponentialBuckets and ExponentialBucketsRange
//	          of TestBuckets (histogram_test.go): every value's float64 bits
//	          (ExponentialBucketsRange within the test's own 1e-4);
//	family    one text exposition (expfmt.MetricFamilyToText) of a metric
//	          family the case names: the counter, gauge, histogram and
//	          summary samples of client_golang's own tests, plus the
//	          escaping cases of prometheus/common's expfmt TestCreate
//	          (client_golang's text writer), whose label values hold a
//	          newline, a backslash, a quote and non-ASCII, whose help does
//	          too, and whose values NaN, +Inf and 3.14e42 print as Go does.
//
// The text the generated file compares is std/metrics' Registry.text(),
// which always holds xo_metrics_dropped_total; goref/metrics writes that
// family after the case's, so the strings are compared whole.
//
// Skipped, with reasons (the generated header repeats them):
//
//	expvar.TestFloat, TestMapInit, TestMapDelete, TestMapCounter,
//	TestMapNil, TestFunc, TestHandler, TestNil, TestAppendJSONQuote
//	                                    std/metrics is Prometheus' registry
//	                                    and text exposition; it has no
//	                                    expvar API (Go's expvar is a
//	                                    separate package: a variable's
//	                                    JSON, Func and the /debug/vars
//	                                    handler), and stdaudit's map only
//	                                    files its tests under this module
//	TestNewDescInvalidLabelValues, TestNewDescNilLabelValues,
//	TestNewDescWithNilLabelValues_String, TestNewInvalidDesc_String,
//	TestCounterVecGetMetricWithInvalidLabelValues,
//	TestNewConstMetricInvalidLabelValues, TestSummaryWithQuantileLabel,
//	TestSummaryVecWithQuantileLabel, TestDeleteLabelValuesWithCollisions
//	                          label validation: client_golang returns a
//	                          Desc error (or a GetMetricWith error) where
//	                          std faults (metrics.xo's valid_name faults an
//	                          invalid or reserved label name; std's Registry
//	                          faults on misuse), and a test cannot catch a
//	                          fault; the valid names and the label values'
//	                          escaping are the exposition rows (TestCreate)
//	TestHistogramNonMonotonicBuckets,
//	TestAlreadyRegistered, TestAlreadyRegisteredCollision, TestRmForMemStats,
//	TestMemStatsEquivalence, TestExpectedRuntimeMetrics, TestNewMultiTRegistry,
//	TestCurryVec, TestNil, promhttp.TestMiddlewareAPI*,
//	promhttp.TestInterfaceUpgrade,
//	TestGetLe, TestFindBucket, TestBuildFQName, TestNewPidFileFn,
//	TestHandler, TestLabelCheck, TestLabels, TestClientMiddlewareAPI*,
//	TestUncheckedCollectors   they assert a panic, an error text of a Go
//	                          type, a Unix error or an unexported helper;
//	                          std/metrics faults where Go returns an error
//	                          (an Xo test cannot catch a fault), and its
//	                          own named cases in std/metrics_test.xo cover
//	                          the behaviour (currying, constraints,
//	                          collisions, the handler)
//	TestHistogramCreatedTimestamp, TestHistogramVecCreatedTimestamp,
//	TestHistogramVecCreatedTimestampWithDeletes,
//	TestCounterVecCreatedTimestampWithDeletes,
//	TestSummaryVecCreatedTimestampWithDeletes,
//	TestNewConstHistogramWithCreatedTimestamp,
//	TestNewConstMetricWithCreatedTimestamp, TestNewConstSummaryWithCreatedTimestamp
//	                          std/metrics' text exposition writes no created
//	                          timestamps (a Go 1.23 client_golang feature)
//	TestGoCollector_ExposedMetrics, TestGoCollectorGC, TestGoCollectorGoroutines,
//	TestGoCollectorConcurrency, TestGoCollectorMemStats, TestBatchHistogram
//	                          the Go runtime collector's (go_* / process)
//	                          metrics are the program's runtime, not a corpus
//	                          input; std's runtime_collector test reads them
//	TestCounterAddLarge's overflow, TestGaugeSetCurrentTime,
//	TestSummaryConcurrency, TestSummaryDecay, TestTimer*, TestGoCollector*,
//	TestProcessCollector, TestWindowsProcessCollector,
//	TestHistogramConcurrency, TestCounterVecEndToEndWithCollision   the
//	                          clock, goroutines, process state or a 64 bit
//	                          float counter's internal representation, not
//	                          an exposition; std/metrics' own tests read
//	                          the clock through a passed now
//	TestNativeHistogram*, TestWithExemplars*, TestCounterExemplar,
//	TestHistogramExemplar*    native histograms and exemplars are the
//	                          protobuf and OpenMetrics expositions;
//	                          corpus metrics and std/metrics_test compare
//	                          them already
//	TestDelete, TestDeleteLabelValues, TestDeleteWithConstraints,
//	TestDeletePartialMatch, TestMetricVecWithCollisions   the tests'
//	                          subject is Delete's Bool and its label
//	                          matching, not an exposition; std/
//	                          metrics_test.xo's remove and
//	                          delete_partial_match cases cover them
//	TestNegotiate*, TestNewEncoder_OpenMetricsVersionDispatch,
//	TestEncode  OpenMetrics 2.0 and the Accept negotiation table of
//	                          prometheus/common's expfmt (std writes 0.0.4
//	                          and OpenMetrics 1.0; its handler's encoding
//	                          negotiation is TestNegotiateEncodingWriter's
//	                          case in std/metrics_test.xo)
//	example_*_test.go, Benchmark*  runnable examples and benchmarks
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// sample is one series of a case's family.
type sample struct {
	Values      []string    `json:"values,omitempty"`
	Value       string      `json:"value,omitempty"`
	TimestampMS *int64      `json:"timestamp_ms,omitempty"`
	Count       int         `json:"count,omitempty"`
	Sum         string      `json:"sum,omitempty"`
	Buckets     [][2]string `json:"buckets,omitempty"`
	Quantiles   [][2]string `json:"quantiles,omitempty"`
}

// family is one exposition case.
type family struct {
	Name    string   `json:"name"`
	Help    string   `json:"help"`
	Type    string   `json:"type"`
	Labels  []string `json:"labels,omitempty"`
	Samples []sample `json:"samples"`
	cite    string
	desc    string
	// lines is the Xo program the case runs; empty: a collector over
	// Samples (see collectorLines)
	lines []string
}

// bucket is one helper case.
type bucket struct {
	cite, kind string
	a, b       string
	n          int
	epsilon    bool
}

// families are the text exposition cases, each from a Go test.
var families = []family{
	{
		Name: "name", Help: "docstring", Type: "counter",
		Labels: []string{"constname", "labelname"},
		Samples: []sample{
			{Values: []string{"constvalue", "val1"}, Value: "1"},
			{Values: []string{"constvalue", "val2"}, Value: "1"},
		},
		cite: "TestHandler", desc: "a counter with a const label and a label",
	},
	{
		Name: "complex", Help: "A metric to check collisions with _sum and _count.", Type: "summary",
		Samples: []sample{{
			Count:     0,
			Sum:       "0",
			Quantiles: [][2]string{{"0.5", "NaN"}, {"0.9", "NaN"}, {"0.99", "NaN"}},
		}},
		cite: "TestHandler", desc: "a summary with objectives and no observations",
	},
	{
		Name: "complex_bucket", Help: "externaldocstring", Type: "counter",
		Samples: []sample{{Value: "1"}},
		cite:    "TestHandler", desc: "a counter named for a summary's _bucket",
	},
	{
		Name: "name", Help: "two-line\n doc  str\\ing", Type: "counter",
		Labels: []string{"labelname", "basename"},
		Samples: []sample{
			{Values: []string{"val1", "basevalue"}, Value: "NaN"},
			{Values: []string{"val2", "basevalue"}, Value: "0.23", TimestampMS: int64p(1234567890)},
		},
		cite: "TestCreate", desc: "a counter's NaN and a timestamp, its help escaped",
	},
	{
		Name: "gauge_name", Help: "gauge\ndoc\nstr\"ing", Type: "gauge",
		Labels: []string{"name_1", "name_2"},
		Samples: []sample{
			{Values: []string{"val with\nnew line", "val with \\backslash and \"quotes\""}, Value: "+Inf"},
			{Values: []string{"Björn", "佖佥"}, Value: "3.14e42"},
		},
		cite: "TestCreate", desc: "a gauge's escaping, +Inf and non-ASCII labels",
	},
	{
		Name: "test", Help: "test help", Type: "counter",
		Samples: []sample{{Value: "67.42"}},
		cite:    "TestCounterAdd", desc: "Inc, Add(42) and Add(24.42)",
	},
	{
		Name: "test", Help: "test help", Type: "counter",
		Samples: []sample{{Value: "1.8446744073709552e19"}},
		cite:    "TestCounterAddLarge", desc: "an add past the uint64 range",
	},
	{
		Name: "test", Help: "test help", Type: "counter",
		Samples: []sample{{Value: "0.000000000001"}},
		cite:    "TestCounterAddSmall", desc: "a small add",
	},
	{
		Name: "test", Help: "test help", Type: "counter",
		Samples: []sample{{Value: "+Inf"}},
		cite:    "TestCounterAddInf", desc: "Inc, Add(+Inf) and Inc",
	},
	{
		Name: "test_name", Help: "test help", Type: "gauge",
		Labels:  []string{"a", "b"},
		Samples: []sample{{Values: []string{"1", "2"}, Value: "3.1415"}},
		cite:    "TestGaugeFunc", desc: "a gauge function's constant and labels",
		lines: []string{
			`let r = metrics.registry().wrap(labels: {"a": "1", "b": "2"})`,
			`r.gauge_func("test_name", "test help", fn() -> Float uses sync { 3.1415 })`,
		},
	},
	{
		Name: "summary_name", Help: "summary docstring", Type: "summary",
		Samples: []sample{{
			Count:     42,
			Sum:       "-3.4567",
			Quantiles: [][2]string{{"0.5", "-1.23"}, {"0.9", "0.2342354"}, {"0.99", "0"}},
		}},
		cite: "TestCreate", desc: "a summary's quantiles, sum and count",
	},
	{
		Name: "name", Help: "doc string", Type: "counter",
		Samples: []sample{{Value: "-Inf"}},
		cite:    "TestCreate", desc: "a family with no type is a counter, -Inf as its value",
	},
	{
		Name: "request_duration_microseconds", Help: "The response latency.", Type: "histogram",
		Samples: []sample{{
			Count: 2693,
			Sum:   "1756047.3",
			Buckets: [][2]string{
				{"100", "123"}, {"120", "412"}, {"144", "592"}, {"172.8", "1524"}, {"+Inf", "2693"},
			},
		}},
		cite: "TestCreate", desc: "a histogram's cumulative buckets and +Inf",
	},
	{
		Name: "test_metric", Help: "A test metric", Type: "gauge",
		Samples: []sample{{Value: "42"}},
		cite:    "TestCollectorFuncWithRegistry", desc: "a collector function's one metric",
	},
	{
		Name: "empty_objectives", Help: "Test help.", Type: "summary",
		Samples: []sample{{Count: 2, Sum: "3.14"}},
		cite:    "TestSummaryWithoutObjectives", desc: "a summary with no objectives",
		lines: []string{
			`let r = metrics.registry()`,
			`let s = r.summary("empty_objectives", "Test help.", [])`,
			`s.observe(3.0)`,
			`s.observe(0.14)`,
		},
	},
}

// buckets are the helper cases of TestBuckets.
var buckets = []bucket{
	{cite: "TestBuckets", kind: "lin", a: "-15", b: "5", n: 6},
	{cite: "TestBuckets", kind: "exp", a: "100", b: "1.2", n: 3},
	{cite: "TestBuckets", kind: "exprange", a: "1", b: "100", n: 10, epsilon: true},
}

func int64p(n int64) *int64 { return &n }

func main() {
	write := flag.Bool("write", false, "write the corpus file (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)

	text, err := corpus(ref)
	check(err)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "metricsgotests", "metricsgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "metricsgotests: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(text)
}

// corpus renders the generated Xo test file.
func corpus(ref string) (string, error) {
	var b strings.Builder
	b.WriteString("// Generated by scripts/metricsgotests from prometheus/client_golang\n")
	b.WriteString("// v1.23.2's and prometheus/common v0.73.0's expfmt exported-API tests\n")
	b.WriteString("// (Apache License 2.0): each case's input and client_golang's answer through\n")
	b.WriteString("// internal/goref/metrics (task #1647): TestBuckets' three helper calls and\n")
	b.WriteString("// the text exposition (expfmt.MetricFamilyToText) of families the tests\n")
	b.WriteString("// hold, against std/metrics' Registry.text(). Each case carries its Go test\n")
	b.WriteString("// name: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   expvar's tests: std/metrics is a Prometheus registry and text exposition;\n")
	b.WriteString("//     it has no expvar API, and stdaudit's map only files expvar's tests here\n")
	b.WriteString("//   panic, error-text, Unix, process, clock, goroutine, native histogram,\n")
	b.WriteString("//     exemplar and OpenMetrics 2.0 cases: std faults where Go errors (a test\n")
	b.WriteString("//     cannot catch a fault), and std/metrics_test.xo's own named cases cover\n")
	b.WriteString("//     currying, constraints, collisions, timestamps, exemplars and the handler\n")
	b.WriteString("//   TestNewDescInvalidLabelValues, TestNewDescNilLabelValues,\n")
	b.WriteString("//     TestNewDescWithNilLabelValues_String, TestNewInvalidDesc_String,\n")
	b.WriteString("//     TestCounterVecGetMetricWithInvalidLabelValues,\n")
	b.WriteString("//     TestNewConstMetricInvalidLabelValues, TestSummaryWithQuantileLabel,\n")
	b.WriteString("//     TestSummaryVecWithQuantileLabel, TestDeleteLabelValuesWithCollisions:\n")
	b.WriteString("//     label validation, where client_golang returns a Desc or GetMetricWith\n")
	b.WriteString("//     error and std faults (valid_name faults an invalid or reserved label\n")
	b.WriteString("//     name; a test cannot catch a fault); the valid names and the label\n")
	b.WriteString("//     values' escaping are the exposition rows (TestCreate)\n")
	b.WriteString("//   TestMemStatsEquivalence, TestExpectedRuntimeMetrics,\n")
	b.WriteString("//     TestNewMultiTRegistry, TestCurryVec, TestNil, promhttp.TestMiddlewareAPI*,\n")
	b.WriteString("//     promhttp.TestInterfaceUpgrade: unexported helpers (the FQName join,\n")
	b.WriteString("//     the bucket index, runtime metric names) and promhttp's HTTP\n")
	b.WriteString("//     middleware; std/metrics has no HTTP surface and no unexported helper\n")
	b.WriteString("//   Delete, DeleteLabelValues, DeleteWithConstraints, DeletePartialMatch,\n")
	b.WriteString("//     MetricVecWithCollisions: Delete's Bool and label matching, not an\n")
	b.WriteString("//     exposition; std/metrics_test.xo covers remove and delete_partial_match\n")
	b.WriteString("//   examples and benchmarks\n")
	b.WriteString(citeReasons)
	b.WriteString("// Do not edit: regenerate with go run ./scripts/metricsgotests -write\n")
	b.WriteString("\nuse std/metrics\n\n")

	// one test a family
	firstWant := ""
	for i, f := range families {
		js, err := json.Marshal(f)
		if err != nil {
			return "", err
		}
		want := ask(ref, "family", js)
		if i == 0 {
			firstWant = want
		}
		fmt.Fprintf(&b, "test \"go: %s: %s (task #1647)\" {\n", f.cite, f.desc)
		if len(f.lines) == 0 {
			b.WriteString("\tlet r = metrics.registry()\n")
			fmt.Fprintf(&b, "\tr.collector(%s, %s, metrics.Kind.%s, %s, fn() -> List[metrics.Sample] uses sync {\n",
				xoStr(f.Name), xoStr(f.Help), kindName(f.Type), xoList(f.Labels))
			b.WriteString("\t\t[")
			for i, s := range f.Samples {
				if i > 0 {
					b.WriteString(",\n\t\t ")
				}
				b.WriteString(sampleLit(s))
			}
			b.WriteString("]\n\t})\n")
		} else {
			for _, line := range f.lines {
				b.WriteString("\t" + line + "\n")
			}
		}
		fmt.Fprintf(&b, "\texpect(r.text()) == %s\n}\n\n", xoStr(want))
	}

	// one test a bucket helper
	for _, k := range buckets {
		in := []byte(xfBits(k.a) + " " + xfBits(k.b) + " " + strconv.Itoa(k.n))
		ans := ask(ref, k.kind, in)
		fmt.Fprintf(&b, "test \"go: %s: %s buckets (task #1647)\" {\n", k.cite, bucketName(k.kind))
		switch k.kind {
		case "lin":
			fmt.Fprintf(&b, "\tlet got = metrics.linear_buckets(%s, %s, %d)\n", xoLit(k.a), xoLit(k.b), k.n)
		case "exp":
			fmt.Fprintf(&b, "\tlet got = metrics.exponential_buckets(%s, %s, %d)\n", xoLit(k.a), xoLit(k.b), k.n)
		default:
			fmt.Fprintf(&b, "\tlet got = metrics.exponential_buckets_range(%s, %s, %d)\n", xoLit(k.a), xoLit(k.b), k.n)
		}
		if k.epsilon {
			// Go's TestBuckets compares these within 1e-4
			vals := strings.Split(ans, ",")
			b.WriteString("\tlet want: List[Float] = [")
			for i, v := range vals {
				if i > 0 {
					b.WriteString(", ")
				}
				bits, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					return "", err
				}
				b.WriteString(xoLit(strconv.FormatFloat(floatBits(bits), 'g', -1, 64)))
			}
			b.WriteString("]\n")
			b.WriteString("\texpect(got.len()) == want.len()\n")
			b.WriteString("\tfor i in 0..got.len() {\n\t\texpect((got[i] - want[i]).abs() <= 0.0001) == true\n\t}\n")
		} else {
			b.WriteString("\tlet want: List[Int] = [")
			for i, v := range strings.Split(ans, ",") {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString(v)
			}
			b.WriteString("]\n")
			b.WriteString("\texpect(got.map(fn(x) -> Int { x.to_bits() })) == want\n")
		}
		b.WriteString("}\n\n")
	}

	// the negative control: the first family's answer with a byte appended
	// must differ from what std/metrics writes
	first := families[0]
	var firstSamples []string
	for _, sm := range first.Samples {
		firstSamples = append(firstSamples, sampleLit(sm))
	}
	fmt.Fprintf(&b, `test "the corpus catches a wrong answer (task #1647)" {
	let r = metrics.registry()
	r.collector(%s, %s, metrics.Kind.%s, %s, fn() -> List[metrics.Sample] uses sync {
		[%s]
	})
	// the first case's answer, then the same with a byte appended: the
	// generated comparison is not vacuous
	expect(r.text()) == %s
	expect(r.text() != %s) == true
}
`, xoStr(first.Name), xoStr(first.Help), kindName(first.Type), xoList(first.Labels), strings.Join(firstSamples, ",\n\t\t "),
		xoStr(firstWant), xoStr(firstWant+"!"))
	return b.String(), nil
}

// sampleLit is one Sample literal.
func sampleLit(s sample) string {
	var parts []string
	parts = append(parts, "values: "+xoList(s.Values))
	if s.Value != "" {
		parts = append(parts, "value: "+xoLit(s.Value))
	}
	if s.TimestampMS != nil {
		parts = append(parts, fmt.Sprintf("timestamp: Some(Time.from_unix_millis(%d))", *s.TimestampMS))
	}
	if s.Count != 0 {
		parts = append(parts, fmt.Sprintf("count: %d", s.Count))
	}
	if s.Sum != "" {
		parts = append(parts, "sum: "+xoLit(s.Sum))
	}
	if len(s.Buckets) > 0 {
		var bs []string
		for _, bk := range s.Buckets {
			bs = append(bs, "("+xoLit(bk[0])+", "+bk[1]+")")
		}
		parts = append(parts, "buckets: ["+strings.Join(bs, ", ")+"]")
	}
	if len(s.Quantiles) > 0 {
		var qs []string
		for _, q := range s.Quantiles {
			qs = append(qs, "("+xoLit(q[0])+", "+xoLit(q[1])+")")
		}
		parts = append(parts, "quantiles: ["+strings.Join(qs, ", ")+"]")
	}
	return "metrics.Sample{" + strings.Join(parts, ", ") + "}"
}

// kindName maps a family type to std/metrics' Kind.
func kindName(t string) string {
	switch t {
	case "gauge":
		return "Gauge"
	case "untyped":
		return "Untyped"
	case "histogram":
		return "Histogram"
	case "summary":
		return "Summary"
	}
	return "Counter"
}

// bucketName is the helper's name.
func bucketName(kind string) string {
	switch kind {
	case "lin":
		return "linear"
	case "exp":
		return "exponential"
	}
	return "exponential range"
}

// xoLit is a float as an Xo literal.
func xoLit(s string) string {
	switch s {
	case "NaN":
		return "(0.0 / 0.0)"
	case "+Inf", "Inf":
		return "(1.0 / 0.0)"
	case "-Inf":
		return "(-1.0 / 0.0)"
	}
	f, err := strconv.ParseFloat(s, 64)
	check(err)
	t := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(t, ".eE") {
		t += ".0"
	}
	return t
}

// xfBits is a float as the decimal of its float64 bits (goref's input).
func xfBits(s string) string {
	f, err := strconv.ParseFloat(s, 64)
	check(err)
	return strconv.FormatInt(int64(math.Float64bits(f)), 10)
}

// xoList is a List[Str] literal.
func xoList(ss []string) string {
	var parts []string
	for _, s := range ss {
		parts = append(parts, xoStr(s))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString("\\n")
		case r == '\t':
			b.WriteString("\\t")
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			b, _ := os.ReadFile(filepath.Join(p, "go.mod"))
			if strings.Contains(string(b), "module github.com/xo-lang/xo") {
				return p, nil
			}
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

// buildRef builds internal/goref/metrics and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "metricsgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-metrics")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "metrics")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/metrics: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref on one kind and input, returning the answer's text.
func ask(ref, kind string, in []byte) string {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "metricsgotests: goref/metrics %s: %v\n", kind, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		fmt.Fprintf(os.Stderr, "metricsgotests: goref/metrics %s: no answer\n", kind)
		os.Exit(1)
	}
	f := strings.Fields(sc.Text())
	if len(f) < 2 {
		fmt.Fprintf(os.Stderr, "metricsgotests: goref/metrics %s: bad answer %q\n", kind, sc.Text())
		os.Exit(1)
	}
	b, err := hex.DecodeString(f[1])
	check(err)
	return string(b)
}

// floatBits is a float64's bits.
func floatBits(bits int64) float64 { return math.Float64frombits(uint64(bits)) }

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "metricsgotests:", err)
		os.Exit(1)
	}
}

const citeReasons = `//
// Cite only, with reasons: each named test exercises a Go API, mode or type
// std/metrics does not have.
//   TestFloat: expvar's variable JSON; std/metrics is a Prometheus registry with no expvar API (stdaudit files expvar's tests here)
//   TestMapInit: expvar.Map; no expvar API
//   TestMapDelete: expvar.Map.Delete; no expvar API
//   TestMapCounter: expvar.Map counters; no expvar API
//   TestMapNil: expvar.Map's nil handling; no expvar API
//   TestFunc: expvar.Func; no expvar API
//   TestDescribeByCollect: client_golang's DescribeByCollect reflection; std's Registry.collector takes samples directly
//   TestCollectorFunc: CollectorFunc and DescribeByCollect; std's collector function returns samples (TestCollectorFuncWithRegistry's row)
//   TestCounterVecCreatedTimestampWithDeletes: created timestamps across a vec child's delete and reuse; std's remove drops the series
//   TestGaugeConcurrency: a race-detector stress of Gauge; the corpus compares values, not interleavings
//   TestGaugeVecConcurrency: a race-detector stress of GaugeVec; the corpus compares values, not interleavings
//   TestGaugeSetCurrentTime: Gauge.SetToCurrentTime; std's Gauge has set, with the clock left to the caller
//   TestGoCollectorMemStats: the Go runtime collector's MemStats; std/metrics has no Go runtime collector
//   TestGoCollector_ExposedMetrics: the Go runtime collector's metric names; no Go runtime collector
//   TestBatchHistogram: client_golang's batch histogram helper; std observes samples directly
//   TestGoCollectorConcurrency: the Go runtime collector under concurrency; no Go runtime collector
//   TestGoCollectorGoroutines: the Go collector's goroutine metric; no Go runtime collector
//   TestGoCollectorGC: the Go collector's GC metrics; no Go runtime collector
//   TestHistogramNonMonotonicBuckets: client_golang rejects a bucket list out of order as a Desc error; std's histogram takes its bounds as given (a fault is uncatchable), and std/metrics_test.xo checks the exposure
//   TestHistogramConcurrency: a race-detector stress of Histogram; the corpus compares values, not interleavings
//   TestHistogramVecConcurrency: a race-detector stress of HistogramVec; the corpus compares values, not interleavings
//   TestHistogramAtomicObserve: Observe with atomic native histogram updates; std builds its NativeHistogram at collection time
//   TestNativeHistogram: ported to std/metrics_test.xo (its 25 scenarios, Registry.histogram native; task #2360), which reads the series' state, not a dto.Histogram
//   TestNativeHistogramConcurrency: a live native histogram under concurrency; std builds one at collection
//   TestHistogramCreatedTimestamp: client_golang's x_time created timestamp on a histogram; std sets Sample.created on observe, covered by std/metrics_test.xo
//   TestHistogramVecCreatedTimestamp: created timestamps on HistogramVec children; std sets Sample.created per series
//   TestHistogramVecCreatedTimestampWithDeletes: created timestamps across vec deletes; std's remove drops the series
//   TestNewConstHistogramWithCreatedTimestamp: NewConstHistogram's created time; std has no const constructor, its collector samples carry created
//   TestNativeHistogramExemplar: ported to std/metrics_test.xo (task #2360): NativeOpts max_exemplars and exemplar_ttl
//   TestWithExemplarsMetric: prometheus.NewMetricWithExemplars; std attaches exemplars with add_with_exemplar and observe_with_exemplar
//   TestWithExemplarsNativeHistogramMetric: exemplars on a native histogram metric; std has no native histogram exemplar
//   TestProcessCollector: the Unix process collector; std/metrics has no process collector
//   TestDescribeAndCollectAlignment: client_golang's Describe and Collect alignment; std collects samples directly, with no Describe phase
//   TestWindowsProcessCollector: the Windows process collector; std/metrics has no process collector
//   TestWindowsDescribeAndCollectAlignment: the Windows collector's Describe and Collect; none
//   TestRegisterUnregisterCollector: MustRegister and Unregister; std's registry takes its families at construction and has no unregister
//   TestHistogramVecRegisterGatherConcurrency: register and gather concurrency stress; the corpus compares values, not interleavings
//   TestWriteToTextfile: client_golang's textfile writer; std's Registry.text returns the text to write
//   TestCheckMetricConsistency: an unexported expfmt consistency check; std's text writer builds its strings directly
//   TestGatherDoesNotLeakGoroutines: a goroutine leak check; not an answer std can produce
//   TestSummaryWithDefaultObjectives: client_golang's DEFAULT_OBJECTIVES (0.5, 0.9, 0.99); std's summary takes its objectives explicitly and defaults to none
//   TestSummaryConcurrency: a race-detector stress of Summary; the corpus compares values, not interleavings
//   TestSummaryVecConcurrency: a race-detector stress of SummaryVec; the corpus compares values, not interleavings
//   TestSummaryDecay: time-based decay on a live clock; std's summary ages by timestamp (max_age, age_buckets), covered by std/metrics_test.xo
//   TestSummaryVecCreatedTimestampWithDeletes: created timestamps across summary vec deletes; std's remove drops the series
//   TestNewConstSummaryWithCreatedTimestamp: NewConstSummary's created time; std's collector samples carry created, with no const constructor
//   TestTimerObserve: prometheus.NewTimer and Timer.ObserveDuration; std/metrics has no Timer helper, a caller times and observes
//   TestTimerObserveWithExemplar: Timer.ObserveDuration with an exemplar; no Timer helper (observe_with_exemplar observes directly)
//   TestTimerEmpty: an empty Timer; no Timer helper
//   TestTimerConditionalTiming: Timer's conditional timing; no Timer helper
//   TestTimerByOutcome: timing by outcome label; no Timer helper
//   TestNewConstMetricWithCreatedTimestamp: NewConstMetric's created time; std's collector samples carry created, with no const constructor
//   TestDeleteWithCollisions: Delete with hashed label collisions; std's remove matches label strings
//   TestMetricVec: MetricVec.GetMetricWithLabelValues and its errors; std's child() and must_curry_with
//   TestMetricVecWithCollisions: hash collisions inside MetricVec; std matches label values, not hashes
//   TestCounterVecEndToEndWithCollision: a counter vec end to end with collisions; none
//   TestCurryVecWithCollisions: currying collisions; std's curry_with matches label values
//   TestWrapCollector: WrapRegistererWith and its duplicate-label error; std's Registry.wrap prefixes and adds const labels with no error path
//   TestResponseWriterDelegatorUnwrap: promhttp's response writer delegator; std/metrics has no HTTP surface
//   TestHandlerErrorHandling: promhttp's handler error handling; no HTTP surface
//   TestInstrumentMetricHandler: promhttp's instrumentation; no HTTP surface
//   TestHandlerMaxRequestsInFlight: ported to std/metrics_test.xo (task #2360): Registry.handler max_requests_in_flight
//   TestHandlerTimeout: promhttp's handler timeout; no HTTP surface
//   TestInstrumentMetricHandlerWithCompression: promhttp with compression; no HTTP surface
//   TestInstrumentTimeToFirstWrite: promhttp's time to first write; no HTTP surface
`
