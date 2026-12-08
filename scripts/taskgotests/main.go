// Command taskgotests writes the corpus that runs Go's context and sync
// test shapes through std/task (task #1736): each case's scenario, and
// Go's answer through internal/goref/task. The corpus is
// internal/stdtest/testdata/corpus/taskgotests, which TestStdCorpora runs
// on every backend.
//
//	go run ./scripts/taskgotests          # print the corpus
//	go run ./scripts/taskgotests -write   # write it
//
// The Go tests ported here, as the scenarios std/task can answer or has a
// designed equivalent for:
//
//	TestTimeout                        a timeout fires, and Deadline is set
//	TestDeadline                       a deadline is visible inside
//	TestLayersTimeout                  nested timeouts: the nearest wins
//	TestOnce                           sync.Once runs f once
//	TestWaitGroup                      a group's await joins every spawn
//	TestParallelReaders                readers hold the read side at once
//	                                   (Mutex.with_read for RWMutex)
//	TestRWMutex                        a reader never sees a writer's state
//	TestMutex                          increments under contention add up
//	TestMutexFairness                  contended acquisitions complete
//	TestWithCancelCanceledParent       a canceled scope ends its tasks
//	TestCanceledTimeout                cancellation wins over a timeout
//	TestAfterFuncCalledAfterTimeout    a defer runs when a timeout fires
//
// A case's operands are numbers the two sides read the same way
// ("50" milliseconds, "10" goroutines), and the answer is text.
//
// Skipped, with reasons (the generated header repeats them), each naming
// the Xo equivalent that replaces it:
//
//	TestMutexMisuse  a misuse fault is a value, not Go's panic; no TryLock
//	TestRLocker, TestCond*  no Locker or Cond: a Chan is the equivalent
//	the sync.Map tests  Mutex[Map] guards a map; no Map API
//	the sync.Pool tests  no Pool (reference counted values instead)
//	the Once panic, Goexit and GC tests  faults are values, not panics
//	TestWaitGroupAlign, TestWaitGroupGo, TestWaitGroupMisuse,
//	  TestWaitGroupRace  runtime details; a Group's await is the join
//	TestBackground, TestTODO  no Context value: scopes are ambient
//	TestWithValueChecksKey  no context values: pass data to spawned tasks
//	TestCause, TestContextErrDoneRace  no cause: is_canceled and stopping
//	TestCustomContext*  no Context interface: Group and with_timeout
//	AfterFunc's unregister and custom-context rows  a defer in the
//	  timeout body is the equivalent (the timeout row is ported)
//	TestDeadlineExceededIsNetError, TestDeadlineExceededSupportsTimeout
//	  TimedOut is a value, not a net.Error with Timeout()
//	TestLayersTimeout's random String, Value and WithCancel layers
//	  no Context value, String rendering or CancelFunc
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
	cite, kind, arg, want string
}

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	rows := []row{
		// context's TestTimeout: the timeout fires and the deadline is set
		{cite: "TestTimeout", kind: "timedout", arg: "50"},
		// context's TestDeadline: a deadline is visible inside the call
		{cite: "TestDeadline", kind: "deadline", arg: "1000"},
		// context's TestLayersTimeout: the nearest of nested deadlines
		{cite: "TestLayersTimeout", kind: "layers", arg: "1000 50"},
		// sync's TestOnce: one run for many callers, and never again
		{cite: "TestOnce", kind: "once", arg: "10"},
		// sync's TestWaitGroup: every spawn is joined before await returns
		{cite: "TestWaitGroup", kind: "wg", arg: "16"},
		// sync's TestParallelReaders: the read side admits many at once
		{cite: "TestParallelReaders", kind: "parallelreaders", arg: "4"},
		// sync's TestRWMutex: a reader never sees a writer's state
		{cite: "TestRWMutex", kind: "rwhammer", arg: "2 4 50"},
		// sync's TestMutex: increments under contention add up
		{cite: "TestMutex", kind: "mutexhammer", arg: "10 1000"},
		// sync's TestMutexFairness: a waiter gets the lock in bounded time
		{cite: "TestMutexFairness", kind: "fairness", arg: "10 50"},
		// context's TestWithCancelCanceledParent: a canceled scope ends
		// the tasks in it
		{cite: "TestWithCancelCanceledParent", kind: "cancelparent", arg: "5"},
		// context's TestCanceledTimeout: cancellation wins over a timeout
		{cite: "TestCanceledTimeout", kind: "canceledtimeout", arg: "5"},
		// context's TestAfterFuncCalledAfterTimeout: the deferred work runs
		// when the timeout fires
		{cite: "TestAfterFuncCalledAfterTimeout", kind: "afterfunc", arg: "5"},
	}
	ref, err := buildRef(root)
	check(err)
	args := make([]string, len(rows))
	for i, r := range rows {
		args[i] = r.kind + "\n" + r.arg
	}
	answers, err := ask(ref, args)
	check(err)
	for i := range rows {
		rows[i].want = answers[i]
	}
	out := corpus(rows)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "taskgotests", "taskgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "taskgotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// corpus renders the generated Xo test file.
func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/taskgotests from the shapes of Go's context and\n")
	b.WriteString("// sync tests (go1.26.11; Go's tests are Copyright 2009 The Go Authors,\n")
	b.WriteString("// BSD-style license; task #1736): each case's scenario, and Go's answer\n")
	b.WriteString("// through internal/goref/task, against std/task. Each case carries its Go\n")
	b.WriteString("// test: the // go: citation scripts/gotestparity counts. The Xo side uses\n")
	b.WriteString("// the designed equivalent: Mutex.with_read for RWMutex, a scope's cancel\n")
	b.WriteString("// for WithCancel, and a defer in a with_timeout body for AfterFunc.\n")
	b.WriteString("// Skipped, with the Xo equivalent that replaces each:\n")
	b.WriteString("//   TestMutexMisuse, TestRWMutexMisuse: a misuse fault is a value, not\n")
	b.WriteString("//   Go's panic; there is no TryLock or TryRLock\n")
	b.WriteString("//   TestRLocker: no Locker; with_read is the read side\n")
	b.WriteString("//   TestCondSignal, TestCondSignalGenerations, TestCondBroadcast,\n")
	b.WriteString("//   TestCondSignalStealing, TestCondCopy: no Cond; a Chan is the\n")
	b.WriteString("//   equivalent (a buffered Chan is the signal count)\n")
	b.WriteString("//   TestMapMatchesRWMutex, TestMapMatchesDeepCopy,\n")
	b.WriteString("//   TestMapMatchesHashTrieMap, TestConcurrentRange,\n")
	b.WriteString("//   TestMapRangeNestedCall, TestCompareAndSwap_NonExistingKey,\n")
	b.WriteString("//   TestMapRangeNoAllocations, TestConcurrentClear,\n")
	b.WriteString("//   TestMapClearOneAllocation: no Map; Mutex[Map] guards a map\n")
	b.WriteString("//   TestPool, TestPoolNew, TestPoolGC, TestPoolRelease, TestPoolStress,\n")
	b.WriteString("//   TestPoolDequeue, TestPoolChain, TestNilPool: no Pool; Xo values are\n")
	b.WriteString("//   reference counted, so there is nothing to reuse\n")
	b.WriteString("//   TestOncePanic, TestOnceFunc, TestOnceValue, TestOnceValues,\n")
	b.WriteString("//   TestOnceFuncPanic, TestOnceValuePanic, TestOnceValuesPanic,\n")
	b.WriteString("//   TestOnceFuncPanicNil, TestOnceFuncGoexit,\n")
	b.WriteString("//   TestOnceFuncPanicTraceback, TestOnceXGC: OnceFunc and OnceValue are\n")
	b.WriteString("//   Go functions std does not have; a panic is a fault value, and\n")
	b.WriteString("//   Goexit and the GC are runtime details\n")
	b.WriteString("//   TestWaitGroupAlign, TestWaitGroupGo, TestWaitGroupMisuse,\n")
	b.WriteString("//   TestWaitGroupRace: runtime details; a Group's await is the join\n")
	b.WriteString("//   TestBackground, TestTODO: no Context value; scopes are ambient\n")
	b.WriteString("//   TestWithValueChecksKey: no context values; pass data to spawned tasks\n")
	b.WriteString("//   TestCause, TestCauseRace, TestContextErrDoneRace: no cause value;\n")
	b.WriteString("//   is_canceled and stopping carry the signal\n")
	b.WriteString("//   TestCustomContextAfterFuncCancel,\n")
	b.WriteString("//   TestCustomContextAfterFuncTimeout,\n")
	b.WriteString("//   TestCustomContextAfterFuncAfterFunc,\n")
	b.WriteString("//   TestCustomContextAfterFuncUnregisterCancel,\n")
	b.WriteString("//   TestCustomContextAfterFuncUnregisterTimeout,\n")
	b.WriteString("//   TestCustomContextAfterFuncUnregisterAfterFunc,\n")
	b.WriteString("//   TestCustomContextGoroutines, TestCustomContextPropagation,\n")
	b.WriteString("//   TestCustomContextCause: no Context interface; AfterFunc's\n")
	b.WriteString("//   registration is a defer or a spawned task, and propagation is the\n")
	b.WriteString("//   scope tree\n")
	b.WriteString("//   TestWithCancelSimultaneouslyCanceledParent: no Context parent chain;\n")
	b.WriteString("//   a scope's cancel reaches its tasks once, synchronously\n")
	b.WriteString("//   TestDeadlineExceededIsNetError, TestDeadlineExceededSupportsTimeout:\n")
	b.WriteString("//   TimedOut is a value, not a net.Error with Timeout()\n")
	b.WriteString("//   TestLayersTimeout's random String, Value and WithCancel layers: no\n")
	b.WriteString("//   Context value, String rendering or CancelFunc in std/task\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/taskgotests -write\n")
	b.WriteString("\nuse std/task\n\n")
	b.WriteString("/// (the Go test, the kind, the operands, Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: run the scenario with std/task (or its
// designed equivalent) and answer in the same words as
// internal/goref/task.
const machinery = `fn tgt_b01(b: Bool) -> Str { if b { "1" } else { "0" } }

/// The nearest deadline's remaining time is in (0, d].
fn tgt_within(c: Clock, d: Duration) -> Bool uses clock {
  match task.deadline(c) {
    Some(t) => {
      let left = t - c.now()
      left > 0s && left <= d
    }
    None => false
  }
}

fn tgt_num(arg: Str, i: Int) -> Int {
  Int.parse(arg.split(" ")[i]) ?? fault("number ${i} of ${arg}")
}

test "std/task answers Go's context and sync test shapes as Go does (task #1736)" {
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in CASES {
    let got = match kind {
      "timedout" => {
        // the timeout fires: with_timeout gives TimedOut, and f saw a
        // deadline before the cancellation reached it
        let d = 1ms * tgt_num(arg, 0)
        let seen = Atomic[Int].new(0)
        let r = task.with_timeout(os.clock, d, fn() -> Int ! Never {
          if task.deadline(os.clock) != None {
            seen.set(1)
          }
          os.clock.sleep(1s)
          1
        })
        let timedout = match r {
          Err(task.Timed.TimedOut) => true
          _ => false
        }
        "timedout ${tgt_b01(timedout)} deadline ${seen.get()}"
      }
      "deadline" => {
        let d = 1ms * tgt_num(arg, 0)
        let r = task.with_timeout(os.clock, d, fn() -> Bool ! Never { tgt_within(os.clock, d) })
        match r {
          Ok(b) => "some ${tgt_b01(b)}"
          Err(_) => "some 0"
        }
      }
      "layers" => {
        let outer = 1ms * tgt_num(arg, 0)
        let inner = 1ms * tgt_num(arg, 1)
        let r = task.with_timeout(os.clock, outer, fn() -> Bool ! Never {
          match task.with_timeout(os.clock, inner, fn() -> Bool ! Never { tgt_within(os.clock, inner) }) {
            Ok(b) => b
            Err(_) => false
          }
        })
        match r {
          Ok(b) => "nearest ${tgt_b01(b)}"
          Err(_) => "nearest 0"
        }
      }
      "once" => {
        let k = tgt_num(arg, 0)
        let o: task.Once[Str, Never] = task.once()
        let calls = Atomic[Int].new(0)
        let vals = Mutex[List[Str]].new([])
        scope s {
          var ts = []
          for _ in 0..k {
            ts.push(s.spawn(fn() -> Str ! Never {
              o.get(fn() -> Str ! Never {
                calls.add(1)
                "bar"
              })
            }))
          }
          for t in ts {
            let v = t.await
            vals.with(fn(var l) { l.push(v) })
          }
        }
        // a done Once never runs f again
        let later = o.get(fn() -> Str ! Never {
          calls.add(1)
          "again"
        })
        let allbar = vals.with(fn(l) { l.all(fn(v: Str) -> Bool { v == "bar" }) })
        let reran = calls.get() != 1 || later != "bar" || !allbar
        "${calls.get()} ${tgt_b01(reran)}"
      }
      "wg" => {
        // a group's await joins every spawn
        let k = tgt_num(arg, 0)
        let count = Atomic[Int].new(0)
        var joined = 0
        scope s {
          var ts = []
          for _ in 0..k {
            ts.push(s.spawn(fn() -> Bool ! Never {
              count.add(1)
              true
            }))
          }
          for t in ts {
            if t.await {
              joined += 1
            }
          }
        }
        "${k} ${tgt_b01(joined == k && count.get() == k)}"
      }
      "parallelreaders" => {
        // RWMutex's read side: Mutex.with_read admits every reader
        let k = tgt_num(arg, 0)
        let m = Mutex[Int].new(7)
        let active = Atomic[Int].new(0)
        let best = Atomic[Int].new(0)
        let clocked: Chan[()] = Chan[()].new(0)
        let release: Chan[()] = Chan[()].new(0)
        let r = task.with_timeout(os.clock, 2s, fn() -> Int ! Never {
          scope s {
            var ts = []
            for _ in 0..k {
              ts.push(s.spawn(fn() -> Int ! Never {
                m.with_read(fn(v) -> Int {
                  let a = active.add(1)
                  if a > best.get() {
                    best.set(a)
                  }
                  clocked.send(())
                  let _ = release.recv()
                  active.add(-1)
                  v
                })
              }))
            }
            for _ in 0..k {
              let _ = clocked.recv()
            }
            let b = best.get()
            for _ in 0..k {
              release.send(())
            }
            for t in ts {
              let _ = t.await
            }
            b
          }
        })
        match r {
          Ok(b) => "concurrent ${b}"
          Err(_) => "concurrent 0"
        }
      }
      "rwhammer" => {
        // writers hold Mutex.with, readers Mutex.with_read: a reader never
        // sees a writer's intermediate value
        let wn = tgt_num(arg, 0)
        let rn = tgt_num(arg, 1)
        let it = tgt_num(arg, 2)
        let m = Mutex[Int].new(0)
        let badn = Atomic[Int].new(0)
        let r = task.with_timeout(os.clock, 10s, fn() -> Bool ! Never {
          scope s {
            var ts = []
            for _ in 0..wn {
              ts.push(s.spawn(fn() -> Bool ! Never {
                for _ in 0..it {
                  m.with(fn(var v) {
                    v += 10000
                    if v != 10000 {
                      badn.add(1)
                    }
                    v -= 10000
                  })
                }
                true
              }))
            }
            for _ in 0..rn {
              ts.push(s.spawn(fn() -> Bool ! Never {
                for _ in 0..it {
                  m.with_read(fn(v) {
                    if v < 0 || v >= 10000 {
                      badn.add(1)
                    }
                  })
                }
                true
              }))
            }
            for t in ts {
              let _ = t.await
            }
            true
          }
        })
        match r {
          Ok(_) => "${badn.get()}"
          Err(_) => "timeout"
        }
      }
      "mutexhammer" => {
        let k = tgt_num(arg, 0)
        let it = tgt_num(arg, 1)
        let m = Mutex[Int].new(0)
        scope s {
          var ts = []
          for _ in 0..k {
            ts.push(s.spawn(fn() -> Bool ! Never {
              for _ in 0..it {
                m.with(fn(var v) { v += 1 })
              }
              true
            }))
          }
          for t in ts {
            let _ = t.await
          }
        }
        let n = m.with_read(fn(v) { v })
        "${n} ${tgt_b01(n == k * it)}"
      }
      "fairness" => {
        // a holder reacquires while waiters ask: every acquisition ends
        let n = tgt_num(arg, 0)
        let it = tgt_num(arg, 1)
        let m = Mutex[Int].new(0)
        var fails = 0
        scope s {
          s.spawn(fn() -> Bool ! Never {
            for _ in 0..it {
              m.with(fn(var v) { os.clock.sleep(100us) })
            }
            true
          })
          for _ in 0..n {
            os.clock.sleep(100us)
            match task.with_timeout(os.clock, 2s, fn() -> Bool ! Never { m.with(fn(var v) { true }) }) {
              Ok(_) => {}
              Err(_) => fails += 1
            }
          }
        }
        "acquired ${tgt_b01(fails == 0)}"
      }
      "cancelparent" => {
        // WithCancel: a scope's cancel ends the tasks in it at their next
        // cancellation point (marker 2 means one completed anyway)
        let d = 1ms * tgt_num(arg, 0)
        let mark = Atomic[Int].new(0)
        scope s {
          s.spawn(fn() -> Int ! Never {
            mark.set(1)
            os.clock.sleep(1s)
            mark.set(2)
            0
          })
          os.clock.sleep(d)
          s.cancel()
        }
        "canceled ${tgt_b01(mark.get() != 2)}"
      }
      "canceledtimeout" => {
        // a canceled scope wins over the timeout: the task unwinds (marker
        // 2 would mean with_timeout reported TimedOut, 3 that it finished)
        let d = 1ms * tgt_num(arg, 0)
        let mark = Atomic[Int].new(0)
        scope s {
          s.spawn(fn() -> Int ! Never {
            mark.set(1)
            match task.with_timeout(os.clock, 1h, fn() -> Int ! Never {
              os.clock.sleep(1s)
              5
            }) {
              Ok(_) => mark.set(3)
              Err(task.Timed.TimedOut) => mark.set(2)
              Err(_) => mark.set(4)
            }
            0
          })
          os.clock.sleep(d)
          s.cancel()
        }
        let m = mark.get()
        "canceled ${tgt_b01(m != 2 && m != 3)} timeout ${tgt_b01(m == 2)}"
      }
      _ => {
        // afterfunc: the work a timeout's defer runs
        let d = 1ms * tgt_num(arg, 0)
        let after = Atomic[Int].new(0)
        let r = task.with_timeout(os.clock, d, fn() -> Int ! Never {
          defer after.set(1)
          os.clock.sleep(1s)
          5
        })
        let timedout = match r {
          Err(task.Timed.TimedOut) => true
          _ => false
        }
        "after ${after.get()} timedout ${tgt_b01(timedout)}"
      }
    }
    if got != want {
      bad.push("go: ${gtest}: ${kind} ${arg}: got ${got} want ${want}")
    }
    // the negative control: a want with a byte appended must not match
    if want + "!" == got {
      bad.push("go: ${gtest}: ${kind} ${arg}: a corrupted answer passed")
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
		fmt.Fprintln(os.Stderr, "taskgotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/task and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "taskgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-task")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "task")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/task: %v\n%s", err, out)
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
		return nil, fmt.Errorf("goref/task: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/task: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/task: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/task: bad hex %q", f[1])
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
