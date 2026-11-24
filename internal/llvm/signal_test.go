package llvm

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// The two phase shutdown (core 7.5) on the native backends (decision
// 0069): testdata/signal is built with each native backend and sent
// SIGTERM (on Windows a Ctrl-Break to its own process group,
// signal_windows_test.go), as internal/gen's TestSignal* did with the Go
// backend. Only this test's own child is ever signaled, by the PID exec
// gave it.

func nativeBackends() []string {
	bs := []string{xotool.BackendLLVM}
	if runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux") {
		bs = append(bs, xotool.BackendArm64)
	}
	return bs
}

// checkedBackends are the native backends a diff test holds to the LLVM
// backend's run, its reference since the Go backend was removed
// (decision 0746 stage 4): arm64 on an arm64 host, none elsewhere.
func checkedBackends() []string { return nativeBackends()[1:] }

var signalBins sync.Map // backend and testdata directory -> func() (string, error)

func signalBinary(t *testing.T, backend, dir string) string {
	t.Helper()
	f, _ := signalBins.LoadOrStore(backend+" "+dir, sync.OnceValues(func() (string, error) {
		res, err := xotool.Build([]string{filepath.Join("testdata", dir)}, xotool.Options{Backend: backend})
		if err != nil {
			return "", err
		}
		if res.Failed {
			return "", errors.New("check failed")
		}
		return res.Binaries[xotool.Host()], nil
	}))
	bin, err := f.(func() (string, error))()
	if err != nil {
		t.Fatalf("%s: build: %v", backend, err)
	}
	return bin
}

type nativeChild struct {
	t     *testing.T
	cmd   *exec.Cmd
	lines chan string
	out   strings.Builder
	done  chan struct{}
	// stdin is the child's standard input when env holds STDIN=pipe
	stdin io.WriteCloser
}

func startNative(t *testing.T, backend string, env ...string) *nativeChild {
	t.Helper()
	return startNativeIn(t, backend, "signal", env...)
}

// startNativeIn starts testdata/DIR built with backend.
func startNativeIn(t *testing.T, backend, dir string, env ...string) *nativeChild {
	t.Helper()
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found")
	}
	bin := signalBinary(t, backend, dir)
	cmd := testtmp.Guard(exec.Command(bin))
	cmd.Env = append(os.Environ(), env...)
	stopAttr(cmd)
	var stdinW io.WriteCloser
	for _, e := range env {
		if e == "STDIN=pipe" {
			w, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			stdinW = w
		}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &nativeChild{t: t, cmd: cmd, lines: make(chan string, 100), done: make(chan struct{}), stdin: stdinW}
	go func() {
		defer close(c.lines)
		r := bufio.NewReader(stdout)
		for {
			line, err := r.ReadString('\n')
			if line != "" {
				c.lines <- line
			}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		select {
		case <-c.done:
		default:
			cmd.Process.Kill() // our own child, by its PID
			cmd.Wait()
		}
	})
	return c
}

func (c *nativeChild) expect(want string) {
	c.t.Helper()
	select {
	case line, ok := <-c.lines:
		if !ok {
			c.t.Fatalf("output ended, want %q (so far %q)", want, c.out.String())
		}
		c.out.WriteString(line)
		if line != want+"\n" {
			c.t.Fatalf("line %q, want %q (so far %q)", line, want, c.out.String())
		}
	case <-time.After(20 * time.Second):
		c.t.Fatalf("no line %q within 20s (so far %q)", want, c.out.String())
	}
}

func (c *nativeChild) signal() {
	c.t.Helper()
	if err := sendStop(c.cmd.Process); err != nil {
		c.t.Fatal(err)
	}
}

func (c *nativeChild) wait() (int, string) {
	c.t.Helper()
	var rest strings.Builder
	timeout := time.After(20 * time.Second)
	for {
		select {
		case line, ok := <-c.lines:
			if ok {
				rest.WriteString(line)
				continue
			}
			err := c.cmd.Wait()
			close(c.done)
			code := 0
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				code = ee.ExitCode()
			} else if err != nil {
				c.t.Fatal(err)
			}
			return code, rest.String()
		case <-timeout:
			c.t.Fatalf("the program did not exit within 20s (output %q)", c.out.String()+rest.String())
		}
	}
}

// TestNativeSignalTwoPhase: the first signal only requests a stop, the
// second cancels main's root context (deferred code runs, main returns
// normally).
func TestNativeSignalTwoPhase(t *testing.T) {
	t.Parallel() // testdata/signal builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNative(t, bk)
			c.expect("ready")
			c.signal()
			c.expect("stop requested true")
			time.Sleep(300 * time.Millisecond)
			select {
			case line := <-c.lines:
				t.Fatalf("output after the first signal: %q", line)
			default:
			}
			c.signal()
			code, rest := c.wait()
			if code != 0 {
				t.Fatalf("exit %d (output %q)", code, rest)
			}
			if rest != "background stopped\ncleanup ran\n" {
				t.Errorf("output after the second signal %q", rest)
			}
		})
	}
}

// TestNativeSignalDrain: a program that finishes its work after the stop
// request exits 0 without being canceled.
func TestNativeSignalDrain(t *testing.T) {
	t.Parallel() // testdata/signal builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNative(t, bk, "MODE=drain")
			c.expect("ready")
			c.signal()
			c.expect("stop requested true")
			c.expect("drained")
			code, rest := c.wait()
			if code != 0 || rest != "background stopped\ncleanup ran\n" {
				t.Fatalf("exit %d, output %q", code, rest)
			}
		})
	}
}

// TestNativeSignalGrace: `os.proc.set_grace(300ms)` cancels a program
// that ignores the stop 300ms after the first signal.
func TestNativeSignalGrace(t *testing.T) {
	t.Parallel() // testdata/signal builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNative(t, bk, "MODE=grace")
			c.expect("ready")
			start := time.Now()
			c.signal()
			c.expect("stop requested true")
			code, rest := c.wait()
			el := time.Since(start)
			if code != 0 || !strings.Contains(rest, "cleanup ran") {
				t.Fatalf("exit %d, output %q", code, rest)
			}
			if el < 250*time.Millisecond || el > 10*time.Second {
				t.Errorf("canceled after %s, want about 300ms", el)
			}
		})
	}
}

// TestNativeSignalBusyExits: a program in a CPU loop, which never sees
// its context's cancellation, exits with status 130 EXIT_AFTER (1 s)
// after the grace period's end (decision 0723, task #416; it ran on
// before).
func TestNativeSignalBusyExits(t *testing.T) {
	t.Parallel() // testdata/signal builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNative(t, bk, "MODE=busy")
			c.expect("ready")
			start := time.Now()
			c.signal()
			code, rest := c.wait()
			el := time.Since(start)
			if code != 130 || rest != "" {
				t.Fatalf("exit %d, output %q", code, rest)
			}
			if el < time.Second || el > 10*time.Second {
				t.Errorf("exited after %s, want about 1.3s", el)
			}
		})
	}
}

// TestNativeSignalThirdExits: a program stuck in shielded cleanup exits
// with status 130 at the third signal.
func TestNativeSignalThirdExits(t *testing.T) {
	t.Parallel() // testdata/signal builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNative(t, bk, "MODE=hung")
			c.expect("ready")
			c.signal()
			c.expect("stop requested true")
			c.signal()
			time.Sleep(300 * time.Millisecond)
			c.signal()
			code, rest := c.wait()
			if code != 130 {
				t.Fatalf("exit %d, want 130 (output %q)", code, rest)
			}
		})
	}
}
