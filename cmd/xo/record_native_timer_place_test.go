package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestRecordReplayNativeTimerBetweenTasks: a timer the recording's root
// fired between a task's yield and the pick that follows is an effect
// before that pick in the trace, and a replay still yields the task at
// its recorded scheduling point (task #768). A replay takes timer
// effects only once the running task has stopped, so at the yield its
// effect count was one short of the pick's place, it did not yield, and
// the task ran on: `the recording picked task N, which is not ready`
// (golden grpc_calls, 1 replay in 300 on a loaded host: the timer came
// due in the few instructions between the yield's check and the root's).
// The window is too narrow to hit from a program, so the test makes the
// trace of one: a sleeper beside a worker that has a scheduling point
// in every turn records the timer at the worker's point, followed by
// the worker's yield at that same point; saying instead that the timer
// fired between the two tasks (-1) is the same run seen a moment later.
func TestRecordReplayNativeTimerBetweenTasks(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "between")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) {
  let ch = Chan[Int].new(cap: 1)
  let n = Atomic[Int].new(0)
  scope s {
    s.spawn(fn() {
      for _i in 0..6 {
        os.clock.sleep(5ms)
        os.stdio.println("sleeper woke after ${n.get()} turns of the worker")
      }
    })
    s.spawn(fn() {
      let t0 = os.clock.now()
      while os.clock.since(t0) < 60ms {
        ch.send(1)
        let _v = ch.recv()
        let _c = n.add(1)
      }
      os.stdio.println("worker done after ${n.get()} turns")
    })
  }
  os.stdio.println("done")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "between.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	data, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	// a timer fired at the running task's point P, then that task's yield
	// at P: the timer's place becomes "between two tasks"
	timerRE := regexp.MustCompile(`^(\{"n":[0-9]+,"t":[0-9]+,"op":"clock\.timer","a":\[[0-9]+,)([0-9]+)(,0,[0-9]+\]\})$`)
	pickRE := regexp.MustCompile(`^\{"s":"[0-9]+","p":([0-9]+)\}$`)
	lines := strings.Split(string(data), "\n")
	moved := 0
	for i := 0; i+1 < len(lines); i++ {
		m := timerRE.FindStringSubmatch(lines[i])
		p := pickRE.FindStringSubmatch(lines[i+1])
		if m != nil && p != nil && m[2] == p[1] {
			lines[i] = m[1] + "-1" + m[3]
			moved++
		}
	}
	if moved == 0 {
		t.Skipf("no timer of this recording fired at a point where the worker then yielded, so it shows nothing:\n%s", rec)
	}
	if err := os.WriteFile(trace, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d of the trace with %d timers moved between tasks: exit %d\n%srecorded:\n%s%s", i+1, moved, code, out.String(), rec, errOut.String())
		}
	}
}
