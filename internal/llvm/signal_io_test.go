package llvm

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/xotool"
)

// The two phase shutdown (core 7.5) with standard input and an HTTP
// server on the native backends: testdata/signal_io, internal/gen's
// TestSignalStopsReadLine, TestCancelStopsReadLine and
// TestSignalHTTPInFlight on the Go backend until it was removed (decision
// 0746 stage 4). Only this test's own child is signaled, by its PID.

// TestNativeSignalStopsReadLine: a stop request ends a read_line blocked
// on standard input with IoErr.Canceled (core 7.5, decision 0088); the
// lines before it are read.
func TestNativeSignalStopsReadLine(t *testing.T) {
	t.Parallel() // testdata/signal_io builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNativeIn(t, bk, "signal_io", "MODE=stdin", "STDIN=pipe")
			c.expect("ready")
			io.WriteString(c.stdin, "a\nb\n")
			time.Sleep(300 * time.Millisecond)
			c.signal()
			c.expect("read_line: canceled after 2 lines")
			if code, rest := c.wait(); code != 0 {
				t.Fatalf("exit %d (output %q)", code, rest)
			}
		})
	}
}

// TestNativeCancelStopsReadLine: cancelling the scope of a task blocked
// in read_line ends it with IoErr.Canceled (core 7.2, decision 0088).
func TestNativeCancelStopsReadLine(t *testing.T) {
	t.Parallel() // testdata/signal_io builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			c := startNativeIn(t, bk, "signal_io", "MODE=stdin_cancel", "STDIN=pipe")
			c.expect("ready")
			c.expect("read_line: canceled after 0 lines")
			if code, rest := c.wait(); code != 0 {
				t.Fatalf("exit %d (output %q)", code, rest)
			}
		})
	}
}

// TestNativeSignalHTTPInFlight: after SIGTERM, `serve` stops accepting,
// finishes the request in flight, and returns Ok.
func TestNativeSignalHTTPInFlight(t *testing.T) {
	xotool.NeedPorts(t)
	t.Parallel() // testdata/signal_io builds once per backend (signalBinary)
	for _, bk := range nativeBackends() {
		t.Run(bk, func(t *testing.T) {
			t.Parallel()
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := l.Addr().(*net.TCPAddr).Port
			l.Close()
			c := startNativeIn(t, bk, "signal_io", "MODE=http", fmt.Sprintf("PORT=%d", port))
			c.expect("ready")
			url := fmt.Sprintf("http://127.0.0.1:%d/slow", port)
			type result struct {
				status int
				body   string
				err    error
			}
			got := make(chan result, 1)
			go func() {
				resp, err := http.Get(url)
				if err != nil {
					got <- result{err: err}
					return
				}
				defer resp.Body.Close()
				b, err := io.ReadAll(resp.Body)
				got <- result{status: resp.StatusCode, body: string(b), err: err}
			}()
			c.expect("handling")
			c.signal()
			r := <-got
			if r.err != nil || r.status != 200 || r.body != "slow done" {
				t.Fatalf("in flight request: %+v", r)
			}
			code, rest := c.wait()
			if code != 0 || rest != "serve returned\n" {
				t.Fatalf("exit %d, output %q", code, rest)
			}
			if _, err := http.Get(url); err == nil {
				t.Errorf("the server still accepts after the stop")
			}
		})
	}
}
