package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestParseScalingList: the list's fields, and the errors a scaling
// program's author sees for a bad line.
func TestParseScalingList(t *testing.T) {
	cs, err := parseScalingList("json_deep n=1000 guard\n\ncsv_line n=50000 stream\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 || cs[0] != (scalingCase{"json_deep", 1000, false, true}) || cs[1] != (scalingCase{"csv_line", 50000, true, false}) {
		t.Fatalf("got %+v", cs)
	}
	for _, c := range []struct{ text, want string }{
		{"", "names no case"},
		{"a n=0", "not a positive count"},
		{"a guard", "needs n=N"},
		{"a n=5 mem=2", "unknown field"},
	} {
		if _, err := parseScalingList(c.text); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.text, err, c.want)
		}
	}
}

// TestScalingJudge: each of decision 0769's bars fails alone at its edge.
func TestScalingJudge(t *testing.T) {
	c := scalingCase{name: "x", n: 1000, stream: true}
	ms := int64(1_000_000)
	at1 := scalingRun{input: 1000, workNs: 10 * ms, peak: 10 << 20}
	for _, k := range []struct {
		name  string
		at1   scalingRun
		at10  scalingRun
		bytes scalingRun
		want  string
	}{
		{"pass", at1, scalingRun{10000, 150 * ms, 150 << 20}, scalingRun{workNs: 40 * ms}, ""},
		{"floor", scalingRun{1000, 10*ms - 1, 10 << 20}, scalingRun{10000, 100 * ms, 10 << 20}, scalingRun{workNs: 10 * ms}, "the n run took"},
		{"time", at1, scalingRun{10000, 150*ms + 1, 10 << 20}, scalingRun{workNs: 10 * ms}, "time grew 15.0x"},
		{"memory", at1, scalingRun{10000, 100 * ms, 150<<20 + 1}, scalingRun{workNs: 10 * ms}, "peak memory grew"},
		{"stream", at1, scalingRun{10000, 100 * ms, 10 << 20}, scalingRun{workNs: 40*ms + 1}, "1-byte writes took 4.0x"},
	} {
		by := k.bytes
		line, _, fails := scalingJudge(c, k.at1, k.at10, &by)
		if k.want == "" {
			if len(fails) != 0 || !strings.HasSuffix(line, ", pass") {
				t.Errorf("%s: %q %v", k.name, line, fails)
			}
			continue
		}
		if len(fails) != 1 || !strings.HasPrefix(fails[0], k.want) || !strings.Contains(line, "FAIL") {
			t.Errorf("%s: %q %v, want one failure %q", k.name, line, fails, k.want)
		}
	}
}

// TestScalingGuards: a guard case needs its "scaling guard: NAME" test,
// and a program needs at least one guard case (decision 0769).
func TestScalingGuards(t *testing.T) {
	cs := []scalingCase{{name: "deep", n: 1, guard: true}, {name: "flat", n: 1}}
	if f := scalingGuards(cs, `test "nesting stays linear (scaling guard: deep)" {}`); len(f) != 0 {
		t.Errorf("guard present: %v", f)
	}
	if f := scalingGuards(cs, `test "nesting" {}`); len(f) != 1 || !strings.Contains(f[0], "guard case deep") {
		t.Errorf("guard missing: %v", f)
	}
	if f := scalingGuards(cs[1:], ""); len(f) != 1 || !strings.Contains(f[0], "no case is marked guard") {
		t.Errorf("no guard case: %v", f)
	}
}

// TestScalingPlantedQuadraticFails (task #873, from #351): the kind
// catches a planted quadratic loop and passes the same program's linear
// cases at 0769's bars, on the native backend with the checkout's xo.
func TestScalingPlantedQuadraticFails(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	xo := filepath.Join(root, "bin", "xo")
	if _, err := os.Stat(xo); err != nil {
		t.Skip("no bin/xo (go run ./scripts/xobuild)")
	}
	lines, worst, ok, err := scalingCheck(xo, filepath.Join("scripts", "stdproven", "testdata", "scalingplant"), t.TempDir(), `test "x (scaling guard: linear)" {}`)
	if err != nil {
		t.Fatal(err)
	}
	if ok || len(lines) != 3 || worst != "quadratic" {
		t.Fatalf("ok %v, worst %s, lines:\n%s", ok, worst, strings.Join(lines, "\n"))
	}
	for _, l := range lines {
		if strings.HasPrefix(l, "- quadratic:") {
			if !strings.Contains(l, "FAIL (time grew") {
				t.Errorf("the planted quadratic loop passed: %s", l)
			}
		} else if !strings.HasSuffix(l, ", pass") {
			t.Errorf("a linear case failed: %s", l)
		}
	}
}

// TestModuleTestSrcNative: a native module's tests (std/native/MODULE_test.xo)
// count for the guard check; std/protobuf's guard was reported missing
// (task #874).
func TestModuleTestSrcNative(t *testing.T) {
	root := t.TempDir()
	for f, text := range map[string]string{
		"std/m_test.xo":        `test "a (scaling guard: one)" {}`,
		"std/native/m_test.xo": `test "b (scaling guard: two)" {}`,
		"std/m/x_test.xo":      `test "c (scaling guard: three)" {}`,
	} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src := moduleTestSrc(root, "m")
	for _, g := range []string{"one", "two", "three"} {
		if !strings.Contains(src, "scaling guard: "+g) {
			t.Errorf("moduleTestSrc misses the guard %q:\n%s", g, src)
		}
	}
}
