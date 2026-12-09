package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseStat(t *testing.T) {
	for _, c := range []struct {
		in    string
		comm  string
		state byte
		ppid  int
		u, s  uint64
		bad   bool
	}{
		{in: "1234 (xo) S 1 1234 1234 0 -1 4194560 100 0 0 0 250 31 0 0 20 0 9 0 5 0 0", comm: "xo", state: 'S', ppid: 1, u: 250, s: 31},
		// a name with ") (" and spaces: the last ")" ends it
		{in: "77 (a) (b c) R 9 77 77 0 -1 0 0 0 0 0 7 3 0 0 20 0 1 0 5 0 0", comm: "a) (b c", state: 'R', ppid: 9, u: 7, s: 3},
		{in: "77 xo S 1", bad: true},
		{in: "77 (xo) S 1 2 3", bad: true},
		{in: "77 (xo) SS 1 1 1 0 -1 0 0 0 0 0 7 3 0", bad: true},
	} {
		st, err := parseStat(c.in)
		if c.bad {
			if err == nil {
				t.Errorf("%q: no error", c.in)
			}
			continue
		}
		if err != nil || st.comm != c.comm || st.state != c.state || st.ppid != c.ppid || st.utime != c.u || st.stime != c.s {
			t.Errorf("%q: got %+v %v", c.in, st, err)
		}
	}
}

func TestParseSyscall(t *testing.T) {
	for _, c := range []struct {
		in string
		nr int
		ok bool
	}{
		{"running\n", 0, false},
		{"-1 0xffff0000 0x400000\n", 0, false},
		{"98 0x4000123 0x80 0x0 0x0 0x0 0x0 0xffffd0 0x45f0a0\n", 98, true},
		{"", 0, false},
	} {
		nr, ok := parseSyscall(c.in)
		if nr != c.nr || ok != c.ok {
			t.Errorf("%q: got %d %v", c.in, nr, ok)
		}
	}
	if got := sysName(426); got != "io_uring_enter" {
		t.Errorf("sysName(426) = %q", got)
	}
	if got := sysName(9999); got != "sys 9999" {
		t.Errorf("sysName(9999) = %q", got)
	}
}

func TestReport(t *testing.T) {
	tl := newTally()
	tl.samples = 2
	run := statLine{comm: "worker", state: 'R', utime: 150, stime: 20}
	sl := statLine{comm: "waiter", state: 'S', utime: 1, stime: 2}
	tl.add(10, 10, run, "running", "0")
	tl.add(10, 11, sl, "426 0x1 0x2", "io_uring_cqring_wait")
	tl.add(10, 10, run, "running", "0")
	tl.add(10, 11, sl, "-1 0x1 0x2", "")
	var b bytes.Buffer
	tl.report(&b, "x", 2*time.Second, 20*time.Millisecond, usage{user: time.Second, sys: time.Second / 2, nvcsw: 3}, 100, 5)
	out := b.String()
	for _, want := range []string{
		"cpu/wall 0.75",
		"2 rounds every 20ms, 1 processes, 2 threads, 4 thread samples",
		"thread states (share of thread samples): R 50.0%, S 50.0%",
		" 50.0%  io_uring_enter",
		" 50.0%  (no syscall: a fault or a kernel wait)",
		"100.0%  io_uring_cqring_wait",
		"       10       10  worker                1.50      0.20",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	// the busiest thread is first
	if strings.Index(out, "worker") > strings.Index(out, "waiter") {
		t.Errorf("worker after waiter:\n%s", out)
	}
}

// TestLive runs proctime over a shell that spins, then sleeps (linux only):
// the report names user time, a running share and the sleep's syscall.
func TestLive(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux only")
	}
	bin := filepath.Join(t.TempDir(), "proctime")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "-every", "10ms", "--", "sh", "-c", "i=0; while [ $i -lt 300000 ]; do i=$((i+1)); done; sleep 1; exit 3")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := stderr.String()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 3 {
		t.Errorf("exit: %v, want 3 (the command's own)\n%s", err, out)
	}
	for _, want := range []string{"(rc 3)", "thread states", "R ", "blocked in", "nanosleep", "threads by cpu", " sh "} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "user 0.00s") {
		t.Errorf("no user time for a spinning shell:\n%s", out)
	}
}
