// Command crongotests writes the corpus that runs robfig/cron v3.0.1's
// table tests through std/cron (task #1737): each case's parser options,
// zone and spec, and Go's answer through internal/goref/cron. The corpus
// is internal/stdtest/testdata/corpus/crongotests, which TestStdCorpora
// runs on every backend.
//
//	go run ./scripts/crongotests          # print the corpus
//	go run ./scripts/crongotests -write   # write it
//
// The tables ported here:
//
//	TestParseSchedule             12 specs, each Next after three instants
//	TestParseScheduleErrors        5 specs and their error text
//	TestOptionalSecondSchedule     3 specs, each Next after three instants
//	TestConstantDelayNext         14 @every rows, Next after one instant
//
// The answer is the schedule's Next times (unix seconds), or the parse
// error's text, so the port tests what a Schedule can answer: std/cron is
// the parser and Next, not the Cron runner. A Next time is sent as
// "<unix>.<nanos>" so the sub-second instants of TestConstantDelayNext
// survive.
//
// Skipped, with reasons (the generated header repeats them): the runner
// (Cron, entries, start/stop, chains, recovery) and the parse internals
// (normalizeFields, range bits) std/cron does not expose.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// row is one corpus case.
type row struct {
	cite, kind, arg string
}

// std/cron's option bits, the same values as robfig's ParseOption.
const (
	second        = 1
	secondOption  = 2
	minute        = 4
	hour          = 8
	dom           = 16
	month         = 32
	dow           = 64
	dowOptional   = 128
	descriptor    = 256
	secondParser  = second | minute | hour | dom | month | dowOptional | descriptor
	standardParse = minute | hour | dom | month | dow | descriptor
	optionalParse = secondOption | minute | hour | dom | month | dow | descriptor
)

// probes are the instants every schedule is asked about, as
// "<unix>.<nanos>" (2012-07-09 14:45 UTC, 2012-07-10 08:00 UTC, and
// 2025-01-01 00:00 UTC).
var probes = []string{"1341845100.000000000", "1341907200.000000000", "1735689600.000000000"}

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	var rows []row
	addNext := func(cite string, options int, spec string) {
		rows = append(rows, row{
			cite: cite,
			kind: "pnext",
			arg:  fmt.Sprintf("%d\n\n%s\n%s", options, spec, strings.Join(probes, " ")),
		})
	}
	// TestParseSchedule: the second and standard parsers; the zone of a
	// TZ= or CRON_TZ= prefix is carried by the spec, and the default is UTC
	for _, r := range []struct {
		options int
		spec    string
	}{
		{secondParser, "0 5 * * * *"},
		{standardParse, "5 * * * *"},
		{secondParser, "CRON_TZ=UTC  0 5 * * * *"},
		{standardParse, "CRON_TZ=UTC  5 * * * *"},
		{secondParser, "CRON_TZ=Asia/Tokyo 0 5 * * * *"},
		{secondParser, "@every 5m"},
		{secondParser, "@midnight"},
		{secondParser, "TZ=UTC  @midnight"},
		{secondParser, "TZ=Asia/Tokyo @midnight"},
		{secondParser, "@yearly"},
		{secondParser, "@annually"},
		{secondParser, "* 5 * * * *"},
	} {
		addNext("TestParseSchedule", r.options, r.spec)
	}
	// TestParseScheduleErrors: the second parser's error text
	for _, spec := range []string{
		"* 5 j * * *",
		"@every Xm",
		"@unrecognized",
		"* * * *",
		"",
	} {
		rows = append(rows, row{
			cite: "TestParseScheduleErrors",
			kind: "perr",
			arg:  fmt.Sprintf("%d\n\n%s", secondParser, spec),
		})
	}
	// TestOptionalSecondSchedule
	for _, spec := range []string{
		"0 5 * * * *",
		"5 5 * * * *",
		"5 * * * *",
	} {
		addNext("TestOptionalSecondSchedule", optionalParse, spec)
	}
	// TestStandardSpecSchedule: ParseStandard's rows, the same parser
	// std/cron's parse uses (a Next table and two error texts)
	addNext("TestStandardSpecSchedule", standardParse, "5 * * * *")
	addNext("TestStandardSpecSchedule", standardParse, "@every 5m")
	for _, spec := range []string{"5 j * * *", "* * * *"} {
		rows = append(rows, row{
			cite: "TestStandardSpecSchedule",
			kind: "perr",
			arg:  fmt.Sprintf("%d\n\n%s", standardParse, spec),
		})
	}
	// TestNoDescriptorParser: a parser without Descriptor refuses @every
	rows = append(rows, row{
		cite: "TestNoDescriptorParser",
		kind: "perr",
		arg:  fmt.Sprintf("%d\n\n%s", minute|hour, "@every 1m"),
	})
	// TestNextWithTz: ParseStandard, the fields read in the input time's
	// +05:30 clock (std calls this parse with a fixed zone)
	rows = append(rows, row{
		cite: "TestNextWithTz",
		kind: "pnext",
		arg:  fmt.Sprintf("%d\nfixed:+0530:19800\n%s\n%s", standardParse, "14 14 * * *", "1451806743.000000000 1451810343.000000000"),
	})
	rows = append(rows, row{
		cite: "TestNextWithTz",
		kind: "pnext",
		arg:  fmt.Sprintf("%d\nfixed:+0530:19800\n%s\n%s", standardParse, "14 14 * * ?", "1451774343.000000000 1451809800.000000000"),
	})
	// TestConstantDelayNext: one instant per row, sub-second where the
	// row has it; the delay goes through @every, which rounds it as Every
	constant := []struct {
		time  string
		delay string
	}{
		{"1341845100.000000000", "15m50ns"},
		{"1341845940.000000000", "15m"},
		{"1341845999.000000000", "15m"},
		{"1341848700.000000000", "35m"},
		{"1341877560.000000000", "14m"},
		{"1341877500.000000000", "35m"},
		{"1341876951.000000000", "44m24s"},
		{"1341876951.000000000", "25h44m24s"},
		{"1341876900.000000000", "2184h25m"},
		{"1356998385.000000000", "15s"},
		{"1341845100.000000000", "15m50ns"},
		{"1341845100.000000000", "15ms"},
		{"1341845100.005000000", "15m"},
		{"1341845100.005000000", "15m50ns"},
	}
	for _, c := range constant {
		rows = append(rows, row{
			cite: "TestConstantDelayNext",
			kind: "pnext",
			arg:  fmt.Sprintf("%d\n\n@every %s\n%s", secondParser, c.delay, c.time),
		})
	}
	ref, err := buildRef(root)
	check(err)
	args := make([]string, len(rows))
	for i, r := range rows {
		args[i] = r.kind + "\n" + r.arg
	}
	answers, err := ask(ref, args)
	check(err)
	var want []string
	for _, a := range answers {
		want = append(want, a)
	}
	out := corpus(rows, want)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "crongotests", "crongotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "crongotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// corpus renders the generated Xo test file.
func corpus(rows []row, want []string) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/crongotests from robfig/cron v3.0.1's table\n")
	b.WriteString("// tests (Copyright (C) 2012 Rob Figueiredo, MIT license; task #1737):\n")
	b.WriteString("// each case's parser options, zone and spec, and the schedule's Next\n")
	b.WriteString("// times (or the parse error's text) through internal/goref/cron,\n")
	b.WriteString("// against std/cron. Each case carries its Go test: the // go:\n")
	b.WriteString("// citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons: the runner's tests (TestNoEntries,\n")
	b.WriteString("// TestStopCausesJobsToNotRun, TestAddBeforeRunning, TestAddWhileRunning,\n")
	b.WriteString("// TestAddWhileRunningWithDelay, TestRemoveBeforeRunning,\n")
	b.WriteString("// TestRemoveWhileRunning, TestSnapshotEntries, TestMultipleEntries,\n")
	b.WriteString("// TestRunningJobTwice, TestRunningMultipleSchedules, TestStopWithoutStart,\n")
	b.WriteString("// TestInvalidJobSpec, TestBlockingRun, TestStartNoop, TestJob,\n")
	b.WriteString("// TestScheduleAfterRemoval, TestJobWithZeroTimeDoesNotRun,\n")
	b.WriteString("// TestStopAndWait, TestMultiThreadedStartAndStop, TestWithLocation,\n")
	b.WriteString("// TestWithParser, TestWithVerboseLogger, TestJobPanicRecovery): std/cron\n")
	b.WriteString("// is pure, with no Cron, entries, start/stop, or job recovery; running\n")
	b.WriteString("// jobs stays with the caller (sleep until next, run, ask again).\n")
	b.WriteString("//   TestChain, TestChainRecover, TestChainDelayIfStillRunning,\n")
	b.WriteString("// TestChainSkipIfStillRunning: no JobWrapper chain.\n")
	b.WriteString("//   TestFuncPanicRecovery, TestRange, TestAll, TestBits,\n")
	b.WriteString("// TestNormalizeFields, TestNormalizeFields_Errors, TestLocalTimezone,\n")
	b.WriteString("// TestNonLocalTimezone: internals (unexported normalizeFields, range bit\n")
	b.WriteString("// helpers, FuncJob panic recovery, local zone loading) std/cron does not\n")
	b.WriteString("// expose; its parse tests read the same fields through Next.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/crongotests -write\n")
	b.WriteString("\nuse std/cron\nuse std/time\n\n")
	b.WriteString("/// (the Go test, the kind, the operands, Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for i, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(want[i]))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: parse the spec and answer in the same words
// as internal/goref/cron.
const machinery = `fn cgt_time(spec: Str) -> Time {
  let dot = spec.find(".") ?? fault("time ${spec}")
  let u = Int.parse(spec[..dot]) ?? fault("unix ${spec}")
  let ns = Int.parse(spec[dot + 1..]) ?? fault("nanos ${spec}")
  Time.from_unix(u) + Duration.from_nanos(ns)
}

fn cgt_zone(name: Str) -> time.Zone {
  // a constant name embeds only that zone's data
  match name {
    "" => time.utc()
    "Asia/Tokyo" => time.zone("Asia/Tokyo") ?? e => fault("Tokyo: ${e.display()}")
    _ => {
      let rest = name[6..]
      let i = rest.find(":") ?? fault("zone ${name}")
      time.fixed(rest[..i], Duration.from_secs_int(Int.parse(rest[i + 1..]) ?? fault("offset")))
    }
  }
}

fn cgt_answer(kind: Str, arg: Str) -> Str {
  let lines = arg.split("\n")
  let p = cron.parser(Int.parse(lines[0]) ?? fault("options"))
  let z = cgt_zone(lines[1])
  if kind == "perr" {
    return match p.parse(lines[2], z) {
      Ok(_) => "ok"
      Err(e) => "err: " + e.display()
    }
  }
  let s = p.parse(lines[2], z) ?? e => fault(e.display())
  var out: List[Str] = []
  for spec in lines[3].split(" ") {
    match s.next(cgt_time(spec)) {
      Some(t) => out.push("${t.unix()}")
      None => out.push("none")
    }
  }
  out.join(" ")
}

test "std/cron answers robfig/cron's table tests as robfig does (task #1737)" {
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in CASES {
    let got = cgt_answer(kind, arg)
    if got != want {
      bad.push("go: ${gtest}: ${kind}: got ${got} want ${want}")
    }
    // the negative control: a want with a byte appended must not match
    if want + "!" == got {
      bad.push("go: ${gtest}: ${kind}: a corrupted answer passed")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
  }
}
`

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "crongotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/cron and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "crongotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-cron")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "cron")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/cron: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref over the requests, returning each answer line.
func ask(ref string, args []string) ([]string, error) {
	var in strings.Builder
	for i, a := range args {
		kind, arg, _ := strings.Cut(a, "\n")
		fmt.Fprintf(&in, "%d %s %s\n", i, kind, hex.EncodeToString([]byte(arg)))
	}
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader(in.String())
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("goref/cron: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/cron: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/cron: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/cron: bad hex %q", f[1])
		}
		ans[id] = strings.TrimSuffix(string(b), "\n")
	}
	return ans, sc.Err()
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
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
