package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// thread is one thread's tally over the run.
type thread struct {
	pid, tid     int
	comm         string
	utime, stime uint64 // the last ticks seen
	samples      int
}

// tally holds every sample of a run.
type tally struct {
	samples int            // sampling rounds
	thSamp  int            // thread samples (a round counts each thread)
	states  map[byte]int   // thread samples by state
	blocked map[string]int // S or D thread samples by syscall name
	wchan   map[string]int // S or D thread samples by wait point
	threads map[[2]int]*thread
	procs   map[int]bool
}

func newTally() *tally {
	return &tally{states: map[byte]int{}, blocked: map[string]int{}, wchan: map[string]int{}, threads: map[[2]int]*thread{}, procs: map[int]bool{}}
}

// add records one thread sample: its stat, its syscall file text and its
// wchan text (either may be "" when unreadable).
func (t *tally) add(pid, tid int, st statLine, sc, wchan string) {
	t.thSamp++
	t.procs[pid] = true
	t.states[st.state]++
	k := [2]int{pid, tid}
	th := t.threads[k]
	if th == nil {
		th = &thread{pid: pid, tid: tid}
		t.threads[k] = th
	}
	th.comm, th.utime, th.stime = st.comm, st.utime, st.stime
	th.samples++
	if st.state == 'R' {
		return
	}
	if nr, ok := parseSyscall(sc); ok {
		t.blocked[sysName(nr)]++
	} else if sc != "" {
		t.blocked["(no syscall: a fault or a kernel wait)"]++
	}
	if w := strings.TrimSpace(wchan); w != "" && w != "0" {
		t.wchan[w]++
	}
}

// usage is the command's rusage (from wait4), zero when attached by -pid.
type usage struct {
	user, sys      time.Duration
	maxRSSKB       int64
	nvcsw, nivcsw  int64
	minflt, majflt int64
	attached       bool
}

// report prints the summary. hz is the clock tick rate of stat's times.
func (t *tally) report(w io.Writer, head string, wall time.Duration, every time.Duration, u usage, hz uint64, top int) {
	fmt.Fprintf(w, "proctime: %s\n", head)
	fmt.Fprintf(w, "  wall %.2fs", wall.Seconds())
	if !u.attached {
		fmt.Fprintf(w, "  user %.2fs  sys %.2fs  (cpu/wall %.2f)  max rss %d MB\n", u.user.Seconds(), u.sys.Seconds(), (u.user+u.sys).Seconds()/max(wall.Seconds(), 1e-9), u.maxRSSKB/1024)
		fmt.Fprintf(w, "  context switches: voluntary %d, involuntary %d   page faults: minor %d, major %d\n", u.nvcsw, u.nivcsw, u.minflt, u.majflt)
	} else {
		fmt.Fprintf(w, "  (attached by -pid: no rusage; per-thread ticks below)\n")
	}
	fmt.Fprintf(w, "  samples: %d rounds every %v, %d processes, %d threads, %d thread samples\n", t.samples, every, len(t.procs), len(t.threads), t.thSamp)
	if t.thSamp == 0 {
		fmt.Fprintln(w, "  no thread was sampled (the command ended before the first round; lower -every)")
		return
	}
	fmt.Fprintf(w, "thread states (share of thread samples): %s\n", shares(byteKeys(t.states), t.thSamp))
	nb := 0
	for _, n := range t.blocked {
		nb += n
	}
	if nb > 0 {
		fmt.Fprintf(w, "blocked in (share of S/D thread samples with a readable syscall file):\n")
		for _, kv := range ranked(t.blocked, top) {
			fmt.Fprintf(w, "  %5.1f%%  %s\n", 100*float64(kv.n)/float64(nb), kv.k)
		}
	} else if t.states['S']+t.states['D'] > 0 {
		fmt.Fprintln(w, "blocked in: no syscall file was readable (ptrace access: run the command under proctime rather than -pid)")
	}
	nw := 0
	for _, n := range t.wchan {
		nw += n
	}
	if nw > 0 {
		fmt.Fprintf(w, "kernel wait points (wchan, share of S/D thread samples that named one):\n")
		for _, kv := range ranked(t.wchan, top) {
			fmt.Fprintf(w, "  %5.1f%%  %s\n", 100*float64(kv.n)/float64(nw), kv.k)
		}
	}
	ths := make([]*thread, 0, len(t.threads))
	for _, th := range t.threads {
		ths = append(ths, th)
	}
	sort.Slice(ths, func(i, j int) bool {
		a, b := ths[i].utime+ths[i].stime, ths[j].utime+ths[j].stime
		if a != b {
			return a > b
		}
		return ths[i].tid < ths[j].tid
	})
	if len(ths) > top {
		ths = ths[:top]
	}
	fmt.Fprintf(w, "threads by cpu (the last ticks sampled, so a thread's final %v is missed):\n", every)
	fmt.Fprintf(w, "  %8s %8s  %-16s %9s %9s\n", "pid", "tid", "comm", "user s", "sys s")
	for _, th := range ths {
		fmt.Fprintf(w, "  %8d %8d  %-16s %9.2f %9.2f\n", th.pid, th.tid, th.comm, float64(th.utime)/float64(hz), float64(th.stime)/float64(hz))
	}
}

type kv struct {
	k string
	n int
}

func ranked(m map[string]int, top int) []kv {
	out := make([]kv, 0, len(m))
	for k, n := range m {
		out = append(out, kv{k, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].n != out[j].n {
			return out[i].n > out[j].n
		}
		return out[i].k < out[j].k
	})
	if len(out) > top {
		out = out[:top]
	}
	return out
}

func byteKeys(m map[byte]int) map[string]int {
	out := map[string]int{}
	for k, n := range m {
		out[string(k)] = n
	}
	return out
}

func shares(m map[string]int, total int) string {
	var b []string
	for _, kv := range ranked(m, len(m)) {
		b = append(b, fmt.Sprintf("%s %.1f%%", kv.k, 100*float64(kv.n)/float64(total)))
	}
	return strings.Join(b, ", ")
}
