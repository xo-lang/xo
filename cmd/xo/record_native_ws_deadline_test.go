package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestRecordReplayNativeWebsocketDeadlinePassed: a WebSocket server's
// read or write whose deadline has passed before the call is made is
// answered Timeout with no call, and that answer is recorded (`hc.past`)
// and replayed (task #774). It was the real clock's: a replay's own
// deadline is another one and a replay waits out no sleep, so by its
// clock the deadline had not passed and it made the read or the write,
// which the trace has no effect for (`the program calls hc.write, but
// the trace's next effect is ...`, or a pick that never comes ready:
// golden websocket_deadline, 13 recordings of 300 on linux/arm64). The
// server sets a deadline 30 ms ahead, sleeps 80 ms and then reads, and
// the same for a write: passed in every recording, not passed in any
// replay.
func TestRecordReplayNativeWebsocketDeadlinePassed(t *testing.T) {
	xotool.NeedPorts(t)
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "wsdl")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/http
use std/websocket

fn main(os: Os) {
  let clock = os.clock
  let release: Chan[()] = Chan[()].new(cap: 1)
  let saw: Chan[Str] = Chan[Str].new(cap: 4)
  var r = http.router()
  r.handle("GET /late", fn(req) {
    websocket.upgrade(req, fn(c) {
      c.set_read_deadline(clock, Some(clock.now() + 30ms))
      clock.sleep(80ms)
      match c.read() {
        Ok(_) => saw.send("server read: a message")
        Err(e) => saw.send("server read: ${e}")
      }
      c.set_read_deadline(clock, None)
      c.set_write_deadline(clock, Some(clock.now() + 30ms))
      clock.sleep(80ms)
      match c.write_text("late") {
        Ok(_) => saw.send("server write: ok")
        Err(e) => saw.send("server write: ${e}")
      }
      let _ = release.recv()
    })
  })
  match os.net.listen("127.0.0.1:0") {
    Ok(l) => {
      let srv = http.server(l, r)
      let addr = srv.addr()
      scope s {
        s.spawn_background(fn() {
          match srv.serve() {
            Ok(_) => ()
            Err(e) => os.stdio.println("serve failed: ${e}")
          }
        })
        match websocket.dial(os.net, "ws://${addr}/late") {
          Ok(c) => {
            os.stdio.println(saw.recv() ?? "?")
            os.stdio.println(saw.recv() ?? "?")
            release.send(())
            c.close().ignore_err("test")
          }
          Err(e) => os.stdio.println("dial failed: ${e}")
        }
      }
    }
    Err(e) => os.stdio.println("listen failed: ${e}")
  }
  os.stdio.println("done")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "wsdl.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if n := strings.Count(rec, "imeout"); n != 2 || !strings.HasSuffix(rec, "done\n") {
		t.Fatalf("the recording's read and write did not both time out:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	if n := bytes.Count(data, []byte(`"op":"hc.past"`)); n != 2 {
		t.Errorf("the trace has %d hc.past effects, want 2 (the read's and the write's)", n)
	}
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
}
