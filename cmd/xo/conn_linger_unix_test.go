//go:build linux || darwin

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestConnSetLingerNoTimeWait: a dialed connection closed first with
// Conn.set_linger(Some(0s)) leaves no TIME_WAIT on its port, and one
// closed first by default does (task #2144: std/testing_test.xo's tls
// fuzz row ran 1126 cases/s, its dialers closed first, and their ports
// in TIME_WAIT used up the Mac's 16384 with "connect: can't assign
// requested address"). The port is checked by binding it without
// SO_REUSEADDR, which a TIME_WAIT on it refuses with EADDRINUSE.
func TestConnSetLingerNoTimeWait(t *testing.T) {
	xotool.NeedPorts(t)
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "linger")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let l = os.net.listen("127.0.0.1:0")?
  for lg in [true, false] {
    let c = os.net.dial(l.addr())?
    let s = l.accept()?
    let port = c.local_addr().split(":").last() ?? ""
    if lg {
      c.set_linger(Some(0s))?
    }
    c.close()
    let got = match s.read(1) {
      Ok(None) => "eof"
      Ok(Some(_)) => "data"
      Err(_) => "error"
    }
    s.close()
    os.stdio.println("linger0=${lg} port=${port} server_read=${got}")
  }
  l.close()
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", src}, &out, &errOut); code != 0 {
		t.Fatalf("run: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	re := regexp.MustCompile(`linger0=(true|false) port=([0-9]+) server_read=([a-z]+)`)
	ms := re.FindAllStringSubmatch(out.String(), -1)
	if len(ms) != 2 {
		t.Fatalf("output:\n%s", out.String())
	}
	for _, m := range ms {
		port, _ := strconv.Atoi(m[2])
		err := bindNoReuse(port)
		switch m[1] {
		case "true":
			if m[3] != "error" {
				t.Errorf("linger 0: the server read %s, want an error (a reset)", m[3])
			}
			if err != nil {
				t.Errorf("linger 0: port %d is still held after close (bind: %v): TIME_WAIT", port, err)
			}
		case "false":
			if m[3] != "eof" {
				t.Errorf("default close: the server read %s, want the end of the stream", m[3])
			}
			// the control: the check sees a TIME_WAIT
			if !errors.Is(err, syscall.EADDRINUSE) {
				t.Errorf("default close: binding port %d got %v, want EADDRINUSE (its TIME_WAIT)", port, err)
			}
		}
	}
}

// bindNoReuse binds 127.0.0.1:port on a fresh TCP socket without
// SO_REUSEADDR and closes it.
func bindNoReuse(port int) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	return syscall.Bind(fd, &syscall.SockaddrInet4{Port: port, Addr: [4]byte{127, 0, 0, 1}})
}
