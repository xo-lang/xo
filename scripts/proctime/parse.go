// Command proctime runs a command on a linux host and says where its time
// went without strace or perf (task #1868, from ds-1's #1861: host 2 has no
// strace, `perf trace -s` hung under load, the amd64 WSL host has neither).
//
//	go run ./scripts/proctime [-every 20ms] [-top 15] -- CMD ARGS...
//	go run ./scripts/proctime [-every 20ms] -pid PID [-for 30s]
//
// It samples /proc for the process and every descendant at -every: each
// thread's state (R running, S sleeping, D disk wait), its user and system
// CPU ticks, the syscall it is blocked in (/proc/PID/task/TID/syscall) and
// its wchan. At the end it prints the command's rusage (user, system, max
// RSS, voluntary and involuntary context switches, page faults), the share
// of thread samples in each state, the syscalls blocked threads sat in, the
// kernel wait points, and the threads ranked by CPU. A sampled syscall is a
// share of wall time, not a count of calls: a thread asleep in futex for a
// second is 50 samples at 20 ms.
//
// The parsing here is portable (its tests run on the Mac); the sampling is
// linux only (sample_linux.go).
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// statLine is the part of /proc/PID/task/TID/stat proctime reads.
type statLine struct {
	comm  string
	state byte
	ppid  int
	utime uint64 // clock ticks
	stime uint64
}

// parseStat reads a stat line. The command name is between the first "("
// and the last ")", since a name may itself hold ") (" or spaces.
func parseStat(s string) (statLine, error) {
	var st statLine
	i := strings.IndexByte(s, '(')
	j := strings.LastIndexByte(s, ')')
	if i < 0 || j < i {
		return st, fmt.Errorf("stat: no (comm): %q", s)
	}
	st.comm = s[i+1 : j]
	f := strings.Fields(s[j+1:])
	// f[0] is field 3 (state); utime is field 14, stime 15
	if len(f) < 13 {
		return st, fmt.Errorf("stat: %d fields after comm", len(f))
	}
	if len(f[0]) != 1 {
		return st, fmt.Errorf("stat: state %q", f[0])
	}
	st.state = f[0][0]
	var err error
	if st.ppid, err = strconv.Atoi(f[1]); err != nil {
		return st, fmt.Errorf("stat: ppid: %v", err)
	}
	if st.utime, err = strconv.ParseUint(f[11], 10, 64); err != nil {
		return st, fmt.Errorf("stat: utime: %v", err)
	}
	if st.stime, err = strconv.ParseUint(f[12], 10, 64); err != nil {
		return st, fmt.Errorf("stat: stime: %v", err)
	}
	return st, nil
}

// parseSyscall reads /proc/PID/task/TID/syscall: "running" for a thread on
// a CPU, "-1 SP PC" for one blocked outside a syscall (a page fault), or
// "NR ARG1 ... SP PC" in a syscall. ok is false when no syscall is named.
func parseSyscall(s string) (nr int, ok bool) {
	f := strings.Fields(s)
	if len(f) == 0 || f[0] == "running" {
		return 0, false
	}
	n, err := strconv.Atoi(f[0])
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// sysName names a syscall number for this build's architecture, or "sys N".
func sysName(nr int) string {
	if s, ok := sysNames[nr]; ok {
		return s
	}
	return "sys " + strconv.Itoa(nr)
}

// sysNames is filled per architecture (names_linux*.go); syscalls numbered
// 424 and above have one number on every architecture.
var sysNames = map[int]string{
	424: "pidfd_send_signal", 425: "io_uring_setup", 426: "io_uring_enter",
	434: "pidfd_open", 435: "clone3", 441: "epoll_pwait2", 449: "futex_waitv",
}
