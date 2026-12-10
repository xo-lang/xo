package stdtest

// An HTTP/2 server's late RST_STREAM after a response with no body (task
// #1924): testdata/h2latereset, an h2c server and a raw client in one
// program, run with one worker thread. A handle_stream handler answers 401
// without reading the 16 KiB its client is still sending; with one worker
// its respond and end both run before the connection's fiber writes the
// head, the order in which the head went out with END_STREAM and the
// deferred NO_ERROR reset was never sent, so the unread body's connection
// window was never given back and a later request's 48 KiB body could not
// come (grpc-go's over_max then resp_over_max hung on a loaded host).
//
//   XO_H2LATERESET_BACKENDS (arm64)

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

func TestH2LateResetOneThread(t *testing.T) {
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-h2latereset-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	for _, b := range envBackends("XO_H2LATERESET_BACKENDS", []string{"arm64"}) {
		bin := filepath.Join(work, "h2latereset-"+b)
		xb := testtmp.Guard(exec.Command(xo, "build", "--backend="+b, "-o", bin, filepath.Join(root, "internal", "stdtest", "testdata", "h2latereset")))
		xb.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"))
		if out, err := xb.CombinedOutput(); err != nil {
			t.Fatalf("xo build --backend=%s: %v\n%s", b, err, out)
		}
		for _, threads := range []string{"1", ""} {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			cmd := testtmp.Guard(exec.CommandContext(ctx, bin))
			cmd.Env = os.Environ()
			if threads != "" {
				cmd.Env = append(cmd.Env, "XO_THREADS="+threads)
			}
			out, err := cmd.CombinedOutput()
			cancel()
			if err != nil || !strings.Contains(string(out), "pass") {
				t.Fatalf("%s, XO_THREADS=%q: %v\n%s", b, threads, err, myfTail(string(out), 10))
			}
		}
	}
}
