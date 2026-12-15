package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
)

// TestReplayOldStopRefused: a trace of xo 0.61 or earlier numbered the
// stop request 7; 0.62.0 and 0.62.1 numbered Signal.Continue 7 and the
// stop 15 and still wrote trace format version 1, so a version 1 trace
// whose only signal is 7 replayed its stop as Continue, silently (the
// replay said "identical run" and then never stopped). It is refused now
// with the reason (task #2285). testdata/replay061/stop061.xotrace was
// recorded by the 0.61.0 seed from testdata/replay061/main.xo, stopped by
// SIGTERM.
func TestReplayOldStopRefused(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native replay is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "stop.bin")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "--backend=native", "--seed=1", "-o", bin, filepath.Join("testdata", "replay061")}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d\n%s", code, errOut.String())
	}
	trace, err := filepath.Abs(filepath.Join("testdata", "replay061", "stop061.xotrace"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	r := testtmp.Guard(exec.CommandContext(ctx, bin))
	r.Env = append(os.Environ(), "XO_REPLAY="+trace)
	var repOut, repErr bytes.Buffer
	r.Stdout, r.Stderr = &repOut, &repErr
	rerr := r.Run()
	if ctx.Err() != nil {
		t.Fatalf("the replay did not end within 60 s (the old stop taken for Continue)\n%s%s", repOut.String(), repErr.String())
	}
	code := -1
	if ee, ok := rerr.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	if code != 3 || !strings.Contains(repErr.String(), "effect 1 hands over signal 7") || !strings.Contains(repErr.String(), "replay it with the xo that recorded it") || repOut.Len() != 0 {
		t.Fatalf("replay: exit %d (want 3, refused before running)\nstdout:\n%sstderr:\n%s", code, repOut.String(), repErr.String())
	}
}
