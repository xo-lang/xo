package main

import (
	"bufio"
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestStdioTermSize: task #2226. Under a pseudo terminal (script(1))
// whose size stty set, Stdio.size answers its rows and columns; a
// program subscribed to Signal.WindowChange (Proc.notify) gets it when
// the terminal is resized and then reads the new size; through a pipe
// there is no terminal (None).
func TestStdioTermSize(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("script(1) and stty on darwin and linux")
	}
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("no script(1) for a pseudo terminal")
	}
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"size/xo.mod":    "module example.com/size\n",
		"size/main.xo":   "fn main(os: Os) {\n  match os.stdio.size() {\n    Some(s) => os.stdio.println(\"size ${s.rows} ${s.cols}\")\n    None => os.stdio.println(\"size none\")\n  }\n}\n",
		"resize/xo.mod":  "module example.com/resize\n",
		"resize/main.xo": "fn main(os: Os) {\n  let c = os.proc.notify([Signal.WindowChange])\n  os.stdio.println(\"ready\")\n  while {\n    match c.recv() {\n      Some(Signal.WindowChange) => {\n        let s = os.stdio.size() ?? TermSize{rows: 0, cols: 0}\n        os.stdio.println(\"resized ${s.rows} ${s.cols}\")\n        if s.cols == 120 { return }\n      }\n      _ => {\n        os.stdio.println(\"no signal\")\n        return\n      }\n    }\n  }\n}\n",
	})
	size := filepath.Join(dir, "size-bin")
	resize := filepath.Join(dir, "resize-bin")
	chdir(t, filepath.Join(dir, "size"))
	xo(t, "build", "-o", size, ".").want(0)
	chdir(t, filepath.Join(dir, "resize"))
	xo(t, "build", "-o", resize, ".").want(0)
	if out := underPty(t, "stty rows 30 cols 100; "+size); !strings.Contains(out, "size 30 100") {
		t.Errorf("size under a 30 by 100 terminal: %q", out)
	}
	c := exec.Command(size)
	c.Stdin = strings.NewReader("")
	if out, _ := c.Output(); strings.TrimSpace(string(out)) != "size none" {
		t.Errorf("size through pipes: %q", out)
	}
	// the program waits on its channel; the shell resizes the terminal
	// once it is subscribed (it printed ready), which sends SIGWINCH to
	// the terminal's foreground process group, the shell's and the
	// program's. stty sets the rows and the columns with one ioctl each,
	// so there are two signals, and the program may read 40 by 100 after
	// the first (public CI run 51427539636): it reads until the columns
	// are set
	out := underPty(t, "stty rows 30 cols 100; "+resize+" & sleep 2; stty rows 40 cols 120; wait")
	if !strings.Contains(out, "ready") || !strings.Contains(out, "resized 40 120") {
		t.Errorf("a resize under a terminal: %q", out)
	}
}

// TestStdioReadDeadline: task #2226. Standard input is a pipe that stays
// open: a read past Stdio.set_read_deadline fails with IoErr.Timeout
// ("i/o timeout") after about the deadline, again on the next read, and
// once the deadline is cleared a read gets the line written later.
func TestStdioReadDeadline(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS == "windows" {
		t.Skip("a pipe that stays open, on darwin and linux")
	}
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"dl/xo.mod": "module example.com/dl\n",
		"dl/main.xo": `fn main(os: Os) {
  let t0 = os.clock.now()
  os.stdio.set_read_deadline(os.clock, Some(t0 + Duration.from_millis(300)))
  match os.stdio.read_line() {
    Ok(l) => os.stdio.println("line ${l ?? "eof"}")
    Err(e) => os.stdio.println("first ${e.display()} ${(os.clock.now() - t0).millis() >= 250}")
  }
  match os.stdio.read_bytes(10) {
    Ok(_) => os.stdio.println("second read")
    Err(IoErr.Timeout) => os.stdio.println("second timeout")
    Err(e) => os.stdio.println("second ${e.display()}")
  }
  os.stdio.set_read_deadline(os.clock, None)
  os.stdio.println("waiting")
  match os.stdio.read_line() {
    Ok(l) => os.stdio.println("then ${l ?? "eof"}")
    Err(e) => os.stdio.println("then ${e.display()}")
  }
}
`,
	})
	bin := filepath.Join(dir, "dl-bin")
	chdir(t, filepath.Join(dir, "dl"))
	xo(t, "build", "-o", bin, ".").want(0)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, bin)
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	pout, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	var got []string
	sc := bufio.NewScanner(pout)
	for sc.Scan() {
		got = append(got, sc.Text())
		if sc.Text() == "waiting" {
			in.Write([]byte("hello\n"))
			in.Close()
		}
	}
	c.Wait()
	want := []string{"first i/o timeout true", "second timeout", "waiting", "then hello"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

// underPty runs the shell command cmd under a pseudo terminal
// (script(1)) with no input and returns what it wrote, CRs dropped.
func underPty(t *testing.T, cmd string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var c *exec.Cmd
	if runtime.GOOS == "darwin" {
		c = exec.CommandContext(ctx, "script", "-q", "/dev/null", "sh", "-c", cmd)
	} else {
		c = exec.CommandContext(ctx, "script", "-qec", cmd, "/dev/null")
	}
	c.Stdin = strings.NewReader("")
	out, _ := c.CombinedOutput()
	return strings.ReplaceAll(string(out), "\r", "")
}
