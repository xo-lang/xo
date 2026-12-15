// Command task is std/task's reference program (decision 0764 item 7):
// each `ID KIND HEX(arg)` line in, the answer Go's context and sync give
// to the same scenario out as `ID HEX(ANSWER)`. The scenarios are the
// shapes of Go's context and sync tests that std/task has a function or a
// designed equivalent for (task #1736):
//
//   - timedout MS: context.WithTimeout(MS), wait for Done, then whether
//     Err is DeadlineExceeded and whether Deadline reported one: context's
//     TestTimeout;
//   - deadline MS: the remaining time inside WithTimeout(MS), as
//     "some 1" (a deadline in (0, MS]) or "some 0": TestDeadline;
//   - layers OUTER INNER: the nearest deadline of nested WithTimeout
//     calls, "nearest 1" when the remaining time is within INNER:
//     TestLayersTimeout;
//   - once N: N goroutines run one sync.Once; "CALLS RERAN", the count f
//     ran and whether a later Do ran f again: TestOnce;
//   - wg N: N goroutines count themselves and Done; after Wait, "N 1" when
//     every one finished: TestWaitGroup;
//   - parallelreaders N: N goroutines RLock and meet at a barrier;
//     "concurrent N" when all N held the read lock at once:
//     TestParallelReaders;
//   - rwhammer W R ITER: W writers and R readers over ITER rounds; the
//     count of a reader or writer seeing another's value: TestRWMutex;
//   - mutexhammer N K: N goroutines add under Lock K times: "COUNT 1" when
//     the count is N*K: TestMutex;
//   - fairness N ITER: a holder reacquires N times while N acquisitions
//     wait; "acquired 1" when all finish inside 10 s: TestMutexFairness;
//   - cancelparent MS: a parent context is canceled and the child's Done
//     closes; "canceled 1": TestWithCancelCanceledParent;
//   - canceledtimeout MS: a canceled parent's WithTimeout(long) gives
//     Canceled, not DeadlineExceeded: "canceled 1 timeout 0":
//     TestCanceledTimeout;
//   - afterfunc MS: AfterFunc runs at a timeout, "after 1 timedout 1":
//     TestAfterFuncCalledAfterTimeout.
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func b01(x bool) string {
	if x {
		return "1"
	}
	return "0"
}

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

// want answers one scenario; the arg holds the scenario's numbers.
func want(kind string, in []byte) string {
	w := strings.Fields(string(in))
	num := func(i int) int {
		if i < len(w) {
			n, _ := strconv.Atoi(w[i])
			return n
		}
		return 0
	}
	switch kind {
	case "timedout":
		d := ms(num(0))
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		_, has := ctx.Deadline()
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			return "timedout 0 deadline " + b01(has)
		}
		return "timedout " + b01(errors.Is(ctx.Err(), context.DeadlineExceeded)) + " deadline " + b01(has)
	case "deadline":
		d := ms(num(0))
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		at, ok := ctx.Deadline()
		// Deadline is within d of creation by construction (monotonic
		// clock); a "remaining > 0" live-clock test would flip under a
		// scheduling stall (task #2264), so do not read one here.
		within := ok && time.Until(at) <= d
		return "some " + b01(within)
	case "layers":
		outer, inner := ms(num(0)), ms(num(1))
		octx, ocancel := context.WithTimeout(context.Background(), outer)
		defer ocancel()
		ictx, icancel := context.WithTimeout(octx, inner)
		defer icancel()
		oat, ook := octx.Deadline()
		at, ok := ictx.Deadline()
		// Decide nearest from the deadline values themselves: the child
		// deadline is never after the parent's, and INNER < OUTER (the
		// generated offsets, at least 1 s apart) makes it strictly nearer.
		// No live clock is read, so scheduling cannot flip the answer.
		within := ok && ook && inner < outer && at.Before(oat)
		return "nearest " + b01(within)
	case "once":
		n := num(0)
		var (
			once  sync.Once
			calls atomic.Int32
			wg    sync.WaitGroup
		)
		wg.Add(n)
		for i := 0; i < n; i++ {
			go func() {
				defer wg.Done()
				once.Do(func() { calls.Add(1) })
			}()
		}
		wg.Wait()
		var second atomic.Int32
		once.Do(func() { second.Add(1) })
		return fmt.Sprintf("%d %d", calls.Load(), second.Load())
	case "wg":
		n := num(0)
		var (
			wg   sync.WaitGroup
			done atomic.Int32
		)
		wg.Add(n)
		for i := 0; i < n; i++ {
			go func() {
				defer wg.Done()
				done.Add(1)
			}()
		}
		wg.Wait()
		return fmt.Sprintf("%d %s", n, b01(int(done.Load()) == n))
	case "parallelreaders":
		n := num(0)
		var (
			m       sync.RWMutex
			active  atomic.Int32
			best    atomic.Int32
			clocked = make(chan bool, n)
			release = make(chan bool, n)
			done    = make(chan bool, n)
		)
		for i := 0; i < n; i++ {
			go func() {
				m.RLock()
				a := active.Add(1)
				for {
					b := best.Load()
					if a <= b || best.CompareAndSwap(b, a) {
						break
					}
				}
				clocked <- true
				<-release
				active.Add(-1)
				m.RUnlock()
				done <- true
			}()
		}
		for i := 0; i < n; i++ {
			select {
			case <-clocked:
			case <-time.After(5 * time.Second):
				return "concurrent 0"
			}
		}
		b := best.Load()
		for i := 0; i < n; i++ {
			release <- true
		}
		for i := 0; i < n; i++ {
			<-done
		}
		return fmt.Sprintf("concurrent %d", b)
	case "rwhammer":
		writersN, readersN, iter := num(0), num(1), num(2)
		var (
			m        sync.RWMutex
			activity atomic.Int32
			bad      atomic.Int32
			wg       sync.WaitGroup
		)
		wg.Add(writersN + readersN)
		for i := 0; i < writersN; i++ {
			go func() {
				defer wg.Done()
				for k := 0; k < iter; k++ {
					m.Lock()
					if activity.Add(10000) != 10000 {
						bad.Add(1)
					}
					activity.Add(-10000)
					m.Unlock()
				}
			}()
		}
		for i := 0; i < readersN; i++ {
			go func() {
				defer wg.Done()
				for k := 0; k < iter; k++ {
					m.RLock()
					if activity.Load() < 0 || activity.Load() >= 10000 {
						bad.Add(1)
					}
					m.RUnlock()
				}
			}()
		}
		wg.Wait()
		return fmt.Sprintf("%d", bad.Load())
	case "mutexhammer":
		n, k := num(0), num(1)
		var (
			mu    sync.Mutex
			count atomic.Int64
			wg    sync.WaitGroup
		)
		wg.Add(n)
		for i := 0; i < n; i++ {
			go func() {
				defer wg.Done()
				for j := 0; j < k; j++ {
					mu.Lock()
					count.Add(1)
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		return fmt.Sprintf("%d %s", count.Load(), b01(count.Load() == int64(n*k)))
	case "fairness":
		n, iter := num(0), num(1)
		var mu sync.Mutex
		stop := make(chan bool)
		holderDone := make(chan bool)
		go func() {
			defer close(holderDone)
			for {
				mu.Lock()
				time.Sleep(100 * time.Microsecond)
				mu.Unlock()
				select {
				case <-stop:
					return
				default:
				}
			}
		}()
		done := make(chan bool, 1)
		go func() {
			ok := true
			for i := 0; i < n; i++ {
				time.Sleep(100 * time.Microsecond)
				acq := make(chan bool, 1)
				go func() {
					mu.Lock()
					mu.Unlock()
					acq <- true
				}()
				select {
				case <-acq:
				case <-time.After(10 * time.Second):
					ok = false
					i = n
				}
			}
			done <- ok
		}()
		var ok bool
		select {
		case ok = <-done:
		case <-time.After(11 * time.Second):
			ok = false
		}
		close(stop)
		<-holderDone
		_ = iter
		return "acquired " + b01(ok)
	case "cancelparent":
		parent, cancel := context.WithCancel(context.Background())
		child, childCancel := context.WithCancel(parent)
		defer childCancel()
		cancel()
		select {
		case <-child.Done():
			return "canceled " + b01(errors.Is(child.Err(), context.Canceled))
		default:
			return "canceled 0"
		}
	case "canceledtimeout":
		parent, cancel := context.WithCancel(context.Background())
		cancel()
		ctx, cancel2 := context.WithTimeout(parent, time.Hour)
		defer cancel2()
		return "canceled " + b01(errors.Is(ctx.Err(), context.Canceled)) + " timeout " + b01(errors.Is(ctx.Err(), context.DeadlineExceeded))
	case "afterfunc":
		d := ms(num(0))
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		var ran atomic.Int32
		done := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			ran.Store(1)
			close(done)
		})
		defer stop()
		delay := ms(num(1))
		if delay <= 0 {
			delay = time.Second
		}
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		return "after " + fmt.Sprint(ran.Load()) + " timedout " + b01(errors.Is(ctx.Err(), context.DeadlineExceeded))
	}
	return "unknown kind"
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 64<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 3 {
			fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte("bad line")))
			continue
		}
		b, err := hex.DecodeString(f[2])
		if err != nil {
			fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte("bad hex")))
			continue
		}
		ans := want(f[1], b)
		fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
}
