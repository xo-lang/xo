//go:build linux

package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// clock ticks a second for stat's utime and stime: USER_HZ, 100 on linux
// arm64 and amd64
const hz = 100

func main() {
	every := flag.Duration("every", 20*time.Millisecond, "sampling interval")
	top := flag.Int("top", 15, "rows in each ranking")
	pid := flag.Int("pid", 0, "sample this running process (and its descendants) instead of running a command")
	dur := flag.Duration("for", 30*time.Second, "with -pid: how long to sample")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: proctime [-every D] [-top N] -- CMD ARGS...\n       proctime [-every D] -pid PID [-for D]")
		flag.PrintDefaults()
	}
	flag.Parse()
	t := newTally()
	start := time.Now()
	if *pid != 0 {
		if flag.NArg() != 0 {
			flag.Usage()
			os.Exit(2)
		}
		end := start.Add(*dur)
		for time.Now().Before(end) {
			if !round(t, *pid) {
				break
			}
			time.Sleep(*every)
		}
		t.report(os.Stdout, fmt.Sprintf("pid %d for %v", *pid, *dur), time.Since(start), *every, usage{attached: true}, hz, *top)
		return
	}
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	cmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "proctime:", err)
		os.Exit(2)
	}
	// a ^C or TERM goes to the command; proctime reports when it ends
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		for s := range sig {
			cmd.Process.Signal(s)
		}
	}()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	// one round at once, so a command shorter than -every is still seen
	round(t, cmd.Process.Pid)
	tick := time.NewTicker(*every)
	var err error
loop:
	for {
		select {
		case err = <-done:
			break loop
		case <-tick.C:
			round(t, cmd.Process.Pid)
		}
	}
	wall := time.Since(start)
	rc := 0
	if err != nil {
		rc = 1
		if ee, ok := err.(*exec.ExitError); ok {
			rc = ee.ExitCode()
		}
	}
	var u usage
	if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
		u = usage{
			user: time.Duration(ru.Utime.Nano()), sys: time.Duration(ru.Stime.Nano()),
			maxRSSKB: int64(ru.Maxrss), nvcsw: int64(ru.Nvcsw), nivcsw: int64(ru.Nivcsw),
			minflt: int64(ru.Minflt), majflt: int64(ru.Majflt),
		}
	}
	// the report goes to stderr so the command's stdout stays its own
	t.report(os.Stderr, fmt.Sprintf("%s (rc %d)", strings.Join(flag.Args(), " "), rc), wall, *every, u, hz, *top)
	os.Exit(rc)
}

// round samples root and its descendants once; false when root is gone.
func round(t *tally, root int) bool {
	pids := tree(root)
	if len(pids) == 0 {
		return false
	}
	t.samples++
	for _, p := range pids {
		dir := "/proc/" + strconv.Itoa(p) + "/task"
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			tid, err := strconv.Atoi(e.Name())
			if err != nil {
				continue
			}
			td := dir + "/" + e.Name()
			b, err := os.ReadFile(td + "/stat")
			if err != nil {
				continue
			}
			st, err := parseStat(string(b))
			if err != nil {
				continue
			}
			sc, _ := os.ReadFile(td + "/syscall")
			wc, _ := os.ReadFile(td + "/wchan")
			t.add(p, tid, st, string(sc), string(wc))
		}
	}
	return true
}

// tree is root and every live descendant, from each process's ppid.
func tree(root int) []int {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	kids := map[int][]int{}
	alive := false
	for _, e := range ents {
		p, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		st, err := parseStat(string(b))
		if err != nil {
			continue
		}
		if p == root {
			// a zombie root has ended: its threads are gone
			alive = st.state != 'Z'
		}
		kids[st.ppid] = append(kids[st.ppid], p)
	}
	if !alive {
		return nil
	}
	out := []int{root}
	for i := 0; i < len(out); i++ {
		out = append(out, kids[out[i]]...)
	}
	return out
}
