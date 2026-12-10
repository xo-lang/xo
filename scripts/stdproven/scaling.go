package main

// The scaling kind (decision 0769 item 2, task #873; it replaces task
// #351's scale kind, which no module had run): each main operation of a
// module timed at input sizes n and 10n, on hostile shapes as well as
// typical ones. A module's scaling program,
// std/evidence/MODULE/scaling/main.xo, names its cases and runs one at a
// time:
//
//	main list                 one line a case: NAME n=N [stream] [guard] [twin]
//	main NAME N one|bytes     runs the case on an input of size N (one
//	                          write, or 1-byte writes for a stream case)
//	                          and prints input=BYTES work_ns=T, T the
//	                          time of the work alone (not the input's
//	                          generation)
//
// For each case the runner runs N and 10N, each the best of 3, on the
// native backend, and fails when:
//   - the work at N takes under 10 ms (0769: n is chosen so the small run
//     takes at least that; raise n),
//   - the work at 10N takes over 15 times the work at N,
//   - the peak resident set at 10N is over 15 times the one at N,
//   - a stream case's 1-byte writes take over scalingStreamRatio times its
//     one write.
//
// A case marked twin has a Go twin of the same work at
// std/evidence/MODULE/scaling/twin (a Go module whose main runs
// `twin NAME N one|bytes` and prints input=BYTES work_ns=T like the Xo
// program). Its time is judged against the twin measured in the same run,
// medians of 3 on both sides with the four runs (each side at N and 10N)
// interleaved round by round, and fails only when Xo's growth from N to
// 10N is over 1.5 times the twin's (lead 2026-12-09, task #1898: std/embed
// paths/read growth is the runtime map's cache behaviour at 2 to 4
// million entries, and Go's own map grew 23.1x where Xo's read grew
// 15.0x). The fixed 15x bar stays for every case without a twin; the peak
// memory bar stays for both.
//
// 0769 also asks for a test in the module's tests that keeps the worst
// shape as a time budget guard: a case marked guard names it, and the
// module's tests (std/MODULE_test.xo, std/MODULE/*_test.xo) must have a
// test whose name contains "scaling guard: NAME". A run needs at least one
// guard case.

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	scalingFactor      = 10
	scalingTimeRatio   = 15.0
	scalingTwinRatio   = 1.5
	scalingMemRatio    = 15.0
	scalingStreamRatio = 4.0
	scalingMinWork     = 10 * time.Millisecond
	scalingRuns        = 3
)

// scalingCase is one line of a scaling program's list.
type scalingCase struct {
	name   string
	n      int
	stream bool
	guard  bool
	twin   bool
}

// scalingRun is one run of a case: the input's size, the work's time and
// the process's peak resident set in bytes.
type scalingRun struct {
	input, workNs, peak int64
}

// parseScalingList reads a scaling program's list output.
func parseScalingList(text string) ([]scalingCase, error) {
	var cs []scalingCase
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		c := scalingCase{name: f[0]}
		for _, w := range f[1:] {
			k, v, _ := strings.Cut(w, "=")
			switch k {
			case "n":
				n, err := strconv.Atoi(v)
				if err != nil || n <= 0 {
					return nil, fmt.Errorf("case %s: n=%q is not a positive count", c.name, v)
				}
				c.n = n
			case "stream":
				c.stream = true
			case "guard":
				c.guard = true
			case "twin":
				c.twin = true
			default:
				return nil, fmt.Errorf("case %s: unknown field %q (want n=N [stream] [guard] [twin])", c.name, w)
			}
		}
		if c.n == 0 {
			return nil, fmt.Errorf("case %s: needs n=N", c.name)
		}
		cs = append(cs, c)
	}
	if len(cs) == 0 {
		return nil, errors.New("the list names no case")
	}
	return cs, nil
}

// parseScalingRun reads input=BYTES work_ns=T from a case run's output.
func parseScalingRun(text string) (scalingRun, error) {
	var r scalingRun
	seen := 0
	for _, w := range strings.Fields(text) {
		k, v, ok := strings.Cut(w, "=")
		if !ok {
			continue
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			continue
		}
		switch k {
		case "input":
			r.input, seen = n, seen|1
		case "work_ns":
			r.workNs, seen = n, seen|2
		}
	}
	if seen != 3 {
		return r, fmt.Errorf("no input=BYTES work_ns=T in %q", strings.TrimSpace(text))
	}
	return r, nil
}

// scalingJudge applies the kind's bars to a case's runs at N and 10N (and
// a stream case's 1-byte run at N); it returns the evidence line, the time
// ratio and the failures. twinAt1 and twinAt10 are the Go twin's runs at N
// and 10N for a case marked twin, else nil: the twin's own growth is the
// time bar then, so a growth that the platform's map or allocator also
// shows is not read as the module's cost.
func scalingJudge(c scalingCase, at1, at10 scalingRun, bytes *scalingRun, twinAt1, twinAt10 *scalingRun) (string, float64, []string) {
	var fails []string
	if at1.workNs < int64(scalingMinWork) {
		fails = append(fails, fmt.Sprintf("the n run took %s, under %s (raise n)", time.Duration(at1.workNs).Round(time.Microsecond), scalingMinWork))
	}
	tr := float64(at10.workNs) / float64(max(at1.workNs, 1))
	hasTwin := twinAt1 != nil && twinAt10 != nil
	twinRatio := 0.0
	if hasTwin {
		twinRatio = float64(twinAt10.workNs) / float64(max(twinAt1.workNs, 1))
		if tr > scalingTwinRatio*twinRatio {
			fails = append(fails, fmt.Sprintf("time grew %.1fx from n to 10n (over %.1fx the Go twin's %.1fx)", tr, scalingTwinRatio, twinRatio))
		}
	} else if tr > scalingTimeRatio {
		fails = append(fails, fmt.Sprintf("time grew %.1fx from n to 10n (over %.0fx)", tr, scalingTimeRatio))
	}
	mr := float64(at10.peak) / float64(max(at1.peak, 1))
	if mr > scalingMemRatio {
		fails = append(fails, fmt.Sprintf("peak memory grew %.1fx from n to 10n (over %.0fx)", mr, scalingMemRatio))
	}
	line := fmt.Sprintf("- %s: n=%d %s %d MB, 10n %s %d MB: time %.1fx, peak memory %.1fx", c.name, c.n,
		time.Duration(at1.workNs).Round(time.Microsecond), at1.peak>>20,
		time.Duration(at10.workNs).Round(time.Microsecond), at10.peak>>20, tr, mr)
	if hasTwin {
		line += fmt.Sprintf(", Go twin %s/%s %.1fx", time.Duration(twinAt1.workNs).Round(time.Microsecond), time.Duration(twinAt10.workNs).Round(time.Microsecond), twinRatio)
	}
	if bytes != nil {
		sr := float64(bytes.workNs) / float64(max(at1.workNs, 1))
		if sr > scalingStreamRatio {
			fails = append(fails, fmt.Sprintf("1-byte writes took %.1fx the one write (over %.0fx)", sr, scalingStreamRatio))
		}
		line += fmt.Sprintf(", 1-byte writes %.1fx the one write", sr)
	}
	if c.guard {
		line += ", guard test"
	}
	if len(fails) > 0 {
		line += ", FAIL (" + strings.Join(fails, "; ") + ")"
	} else {
		line += ", pass"
	}
	return line, tr, fails
}

// peakRSS is a finished process's peak resident set in bytes (getrusage's
// ru_maxrss: KiB on Linux, bytes on darwin).
func peakRSS(ps *os.ProcessState) int64 {
	ru, ok := ps.SysUsage().(*syscall.Rusage)
	if !ok {
		return 0
	}
	if runtime.GOOS == "darwin" {
		return int64(ru.Maxrss)
	}
	return int64(ru.Maxrss) * 1024
}

// scalingOnce runs bin on one case, the best (least work time, least
// peak) of scalingRuns runs.
func scalingOnce(bin string, c scalingCase, n int, mode string) (scalingRun, error) {
	var best scalingRun
	for i := 0; i < scalingRuns; i++ {
		cmd := exec.Command(bin, c.name, strconv.Itoa(n), mode)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return best, fmt.Errorf("%s %s %d %s: %v\n%s", filepath.Base(bin), c.name, n, mode, err, out)
		}
		r, err := parseScalingRun(string(out))
		if err != nil {
			return best, fmt.Errorf("%s %d %s: %v", c.name, n, mode, err)
		}
		r.peak = peakRSS(cmd.ProcessState)
		if i == 0 || r.workNs < best.workNs {
			best.workNs = r.workNs
		}
		if i == 0 || r.peak < best.peak {
			best.peak = r.peak
		}
		best.input = r.input
	}
	return best, nil
}

// scalingSample runs bin on one case once.
func scalingSample(bin string, c scalingCase, n int, mode string) (scalingRun, error) {
	var r scalingRun
	cmd := exec.Command(bin, c.name, strconv.Itoa(n), mode)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return r, fmt.Errorf("%s %s %d %s: %v\n%s", filepath.Base(bin), c.name, n, mode, err, out)
	}
	r, err = parseScalingRun(string(out))
	if err != nil {
		return r, fmt.Errorf("%s %d %s: %v", c.name, n, mode, err)
	}
	r.peak = peakRSS(cmd.ProcessState)
	return r, nil
}

// scalingMedian is the run with the median work time (its own peak).
func scalingMedian(rs []scalingRun) scalingRun {
	s := append([]scalingRun(nil), rs...)
	sort.Slice(s, func(i, j int) bool { return s[i].workNs < s[j].workNs })
	return s[len(s)/2]
}

// scalingGuards checks the guard cases against the module's tests: each
// needs a test named "... scaling guard: NAME ...". testSrc is the text of
// the module's test files.
func scalingGuards(cs []scalingCase, testSrc string) []string {
	var fails []string
	n := 0
	for _, c := range cs {
		if !c.guard {
			continue
		}
		n++
		if !strings.Contains(testSrc, "scaling guard: "+c.name) {
			fails = append(fails, fmt.Sprintf("guard case %s: no test named \"... scaling guard: %s ...\" in the module's tests", c.name, c.name))
		}
	}
	if n == 0 {
		fails = append(fails, "no case is marked guard: the worst shape keeps a time budget test in the module's tests (decision 0769)")
	}
	return fails
}

// moduleTestSrc: the text of std/MODULE_test.xo, std/native/MODULE_test.xo
// (a native module's tests, std/protobuf's: its guard went unseen, task
// #874) and std/MODULE/*_test.xo.
func moduleTestSrc(root, module string) string {
	var b strings.Builder
	files, _ := filepath.Glob(filepath.Join(root, "std", module, "*_test.xo"))
	files = append([]string{filepath.Join(root, "std", module+"_test.xo"), filepath.Join(root, "std", "native", module+"_test.xo")}, files...)
	for _, f := range files {
		if data, err := os.ReadFile(f); err == nil {
			b.Write(data)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// scalingCheck builds the scaling program in dir and judges every case;
// it returns the evidence lines, the worst case's name and whether every
// case passed. testSrc is the module's test text for the guard check.
func scalingCheck(xo, dir, tmp, testSrc string) ([]string, string, bool, error) {
	bin := filepath.Join(tmp, "scaling")
	nb := nativeBackend(runtime.GOARCH)
	if out, err := exec.Command(xo, "build", "--backend="+nb, "-o", bin, dir).CombinedOutput(); err != nil {
		return nil, "", false, fmt.Errorf("xo build --backend=%s %s: %v\n%s", nb, dir, err, out)
	}
	out, err := exec.Command(bin, "list").CombinedOutput()
	if err != nil {
		return nil, "", false, fmt.Errorf("%s list: %v\n%s", dir, err, out)
	}
	cs, err := parseScalingList(string(out))
	if err != nil {
		return nil, "", false, fmt.Errorf("%s list: %v", dir, err)
	}
	// a case marked twin is judged against the Go twin in the same run:
	// script/stdproven builds <dir>/twin once, then runs it like the Xo
	// program
	twinBin := ""
	for _, c := range cs {
		if c.twin {
			twinBin = filepath.Join(tmp, "twin")
			break
		}
	}
	if twinBin != "" {
		twinDir := filepath.Join(dir, "twin")
		if _, err := os.Stat(filepath.Join(twinDir, "go.mod")); err != nil {
			return nil, "", false, fmt.Errorf("%s: a case is marked twin, so %s needs a Go module (go.mod and main.go)", dir, twinDir)
		}
		cmd := exec.Command("go", "build", "-o", twinBin, ".")
		cmd.Dir = twinDir
		if out, err := cmd.CombinedOutput(); err != nil {
			return nil, "", false, fmt.Errorf("go build %s: %v\n%s", twinDir, err, out)
		}
	}
	var lines []string
	ok := true
	worst, worstR := "", -1.0
	for _, c := range cs {
		var at1, at10 scalingRun
		var twinAt1, twinAt10 *scalingRun
		if c.twin {
			// the four runs are interleaved round by round, so a host
			// that slows in one phase cannot make Xo's or the twin's
			// ratio alone
			var xs1, xs10, ts1, ts10 []scalingRun
			for i := 0; i < scalingRuns; i++ {
				r, err := scalingSample(bin, c, c.n, "one")
				if err != nil {
					return nil, "", false, err
				}
				xs1 = append(xs1, r)
				r, err = scalingSample(bin, c, scalingFactor*c.n, "one")
				if err != nil {
					return nil, "", false, err
				}
				xs10 = append(xs10, r)
				r, err = scalingSample(twinBin, c, c.n, "one")
				if err != nil {
					return nil, "", false, err
				}
				ts1 = append(ts1, r)
				r, err = scalingSample(twinBin, c, scalingFactor*c.n, "one")
				if err != nil {
					return nil, "", false, err
				}
				ts10 = append(ts10, r)
			}
			at1, at10 = scalingMedian(xs1), scalingMedian(xs10)
			t1, t10 := scalingMedian(ts1), scalingMedian(ts10)
			twinAt1, twinAt10 = &t1, &t10
		} else {
			var err error
			at1, err = scalingOnce(bin, c, c.n, "one")
			if err != nil {
				return nil, "", false, err
			}
			at10, err = scalingOnce(bin, c, scalingFactor*c.n, "one")
			if err != nil {
				return nil, "", false, err
			}
		}
		var by *scalingRun
		if c.stream {
			r, err := scalingOnce(bin, c, c.n, "bytes")
			if err != nil {
				return nil, "", false, err
			}
			by = &r
		}
		line, tr, fails := scalingJudge(c, at1, at10, by, twinAt1, twinAt10)
		fmt.Println(line)
		lines = append(lines, line)
		if len(fails) > 0 {
			ok = false
		}
		if tr > worstR {
			worst, worstR = c.name, tr
		}
	}
	for _, f := range scalingGuards(cs, testSrc) {
		line := "- FAIL: " + f
		fmt.Println(line)
		lines = append(lines, line)
		ok = false
	}
	return lines, worst, ok, nil
}

// scaling runs the scaling kind for one module and writes its scaling.md.
func scaling(args []string) error {
	fs := flag.NewFlagSet("scaling", flag.ExitOnError)
	hostLabel := fs.String("host", "", "the host's name in the evidence")
	fs.Parse(args)
	if fs.NArg() != 1 {
		usage()
	}
	module := fs.Arg(0)
	dir := filepath.Join("std", "evidence", module, "scaling")
	if _, err := os.Stat(filepath.Join(dir, "main.xo")); err != nil {
		return fmt.Errorf("%s: no scaling program (main.xo); the module's owner writes it (decision 0769)", dir)
	}
	head, err := evidenceHead(module)
	if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "stdproven-scaling-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	start := time.Now()
	lines, worst, ok, err := scalingCheck(filepath.Join(root, "bin", "xo"), dir, tmp, moduleTestSrc(root, module))
	if err != nil {
		return err
	}
	host := *hostLabel
	if host == "" {
		host = runtime.GOOS + "/" + runtime.GOARCH
	}
	measure := fmt.Sprintf("%d cases at n and 10n on %s, best of %d, worst %s; bars: the n run at least %s, peak memory at 10n at most %.0fx the n run's, time at 10n over %.0fx the n run's for a case without a twin, a case with a Go twin over %.1fx the twin's growth (medians of %d on both sides), 1-byte writes under %.0fx the one write, a guard test for each guard case, %s",
		len(lines), nativeBackend(runtime.GOARCH), scalingRuns, worst, scalingMinWork, scalingMemRatio, scalingTimeRatio, scalingTwinRatio, scalingRuns, scalingStreamRatio, time.Since(start).Round(time.Second))
	body := fmt.Sprintf("Scaling evidence (decision 0769): the program %s, each case's work timed at n and 10n.\n\n%s\n", dir, strings.Join(lines, "\n"))
	if err := writeEvidence(head, "scaling", resultOf(ok), host, fmt.Sprintf("go run ./scripts/stdproven scaling -host %q %s", host, module), measure, body); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("std/%s: scaling failed:\n%s", module, strings.Join(lines, "\n"))
	}
	return nil
}
