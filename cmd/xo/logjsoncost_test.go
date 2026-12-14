package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// logJSONProg is a program that writes n JSON records through std/log, each
// with the same message and three fields (bench/perf/log's json shape). The
// message is the only string that differs between the two runs of
// TestLogJSONEscapeCost: one needs no escape, so json_str takes the runtime
// codec, and one carries a backspace, so json_str takes its per-rune slog
// escaper.
func logJSONProg(msg string) string {
	return fmt.Sprintf(`use std/log

fn main(os: Os) uses stdio, log {
  log.configure(os.stdio, level: log.Level.Info, format: log.Format.Json)
  var sum = 0
  for i in 0..400000 {
    log.info("%s", {"path": "/orders", "status": 200 + i %% 3, "ms": i %% 50})
    sum += 3
  }
  os.stdio.println("${sum}")
}
`, msg)
}

// logJSONCost runs prog three times after one warm-up and returns the least
// user CPU time of a run: the xo driver and the compiled program's, with the
// compile cached by the warm-up, so host speed cancels in a ratio.
func logJSONCost(t *testing.T, xo, root, name, msg string) time.Duration {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module logjsoncost\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(logJSONProg(msg)), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func() time.Duration {
		cmd := exec.Command(xo, "run", "main.xo")
		cmd.Dir = dir
		cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
		if err := cmd.Run(); err != nil {
			t.Fatalf("xo run %s: %v", name, err)
		}
		return cmd.ProcessState.UserTime()
	}
	run() // compile and cache the program
	best := time.Duration(1<<63 - 1)
	for range 3 {
		if d := run(); d < best {
			best = d
		}
	}
	return best
}

// TestLogJSONEscapeCost guards task #2206: std/log's json_str routed every
// string through its per-rune slog escaper, which made the log json perf row
// 1.115 times Go's time where it had been 0.962 (task #2205). A string with
// neither a backspace nor a form feed is the same under slog's escaper and
// rtjson.json_enc, so json_str now delegates it to the codec; the per-rune
// loop stays for the two bytes that differ. The cost is the ratio of a plain
// message against a backspace message, so host speed cancels; before the fix
// both took the loop (1.00 on darwin/arm64, 2026-12-14, 200,000 records:
// 0.13 s against 0.13 s). After it, 400,000 records: 0.23 s against 0.28 s,
// a ratio of 0.81.
func TestLogJSONEscapeCost(t *testing.T) {
	if testing.Short() {
		t.Skip("runs two 400,000-record JSON log programs")
	}
	if runtime.GOOS == "windows" {
		t.Skip("user CPU time comes in 15.6 ms clock ticks, too coarse for the ratio")
	}
	t.Parallel()
	xo := xoBin(t)
	root := t.TempDir()
	plain := logJSONCost(t, xo, root, "plain", "request done")
	bs := logJSONCost(t, xo, root, "bs", `req\u{8}uest done`)
	const ceiling = 0.93
	if bs <= 0 {
		t.Skipf("no user CPU time from xo run: plain %v, bs %v", plain, bs)
	}
	ratio := float64(plain) / float64(bs)
	t.Logf("plain message %v, backspace message %v: ratio %.2f", plain, bs, ratio)
	if ratio > ceiling {
		t.Errorf("a plain JSON log message costs %.2f times a backspace one (ceiling %g): json_str is not delegating strings without \\b and \\f to rtjson.json_enc (task #2206)", ratio, ceiling)
	}
}
