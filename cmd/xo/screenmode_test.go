package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestStdioScreenMode: decision 0822 stage 2 (task #2231). Under a pseudo
// terminal, Stdio.screen_mode(true, false) enters the alternate screen and
// hides the cursor, and every way out puts them back (main returning,
// Proc.exit, a fault, a fault inside a task, a SIGTERM): the cursor shown
// and the main screen written after the program's own sequences. A pipe is
// no terminal: false, and no sequences.
func TestStdioScreenMode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("script(1) on darwin and linux")
	}
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("no script(1) for a pseudo terminal")
	}
	t.Parallel()
	enter := "  let set = os.stdio.screen_mode(true, false)\n  os.stdio.println(\"set=${set}\")\n"
	dir := writeFiles(t, map[string]string{
		"ret/xo.mod":        "module example.com/ret\n",
		"ret/main.xo":       "fn main(os: Os) {\n" + enter + "}\n",
		"exit/xo.mod":       "module example.com/exit\n",
		"exit/main.xo":      "fn main(os: Os) {\n" + enter + "  os.proc.exit(3)\n}\n",
		"fault/xo.mod":      "module example.com/fault\n",
		"fault/main.xo":     "fn main(os: Os) {\n" + enter + "  let xs: List[Int] = []\n  os.stdio.println(\"${xs[3]}\")\n}\n",
		"taskfault/xo.mod":  "module example.com/taskfault\n",
		"taskfault/main.xo": "fn main(os: Os) {\n" + enter + "  scope s {\n    s.spawn(fn() -> Int {\n      let xs: List[Int] = []\n      xs[3]\n    })\n  }\n}\n",
		"term/xo.mod":       "module example.com/term\n",
		"term/main.xo":      "fn main(os: Os) {\n" + enter + "  os.proc.kill(os.proc.pid(), \"TERM\") ?? _ => ()\n  os.clock.sleep(Duration.from_secs_int(2))\n}\n",
		"back/xo.mod":       "module example.com/back\n",
		"back/main.xo":      "fn main(os: Os) {\n" + enter + "  let off = os.stdio.screen_mode(false, true)\n  os.stdio.println(\"off=${off}\")\n}\n",
	})
	const in, out = "\x1b[?1049h\x1b[?25l", "\x1b[?25h\x1b[?1049l"
	for _, way := range []string{"ret", "exit", "fault", "taskfault", "term", "back"} {
		bin := filepath.Join(dir, way+"-bin")
		chdir(t, filepath.Join(dir, way))
		xo(t, "build", "-o", bin, ".").want(0)
		got := underPty(t, bin+" 2>/dev/null")
		i := strings.Index(got, in+"set=true")
		if i < 0 {
			t.Errorf("%s: no alternate screen and hidden cursor before set=true: %q", way, got)
			continue
		}
		rest := got[i+len(in):]
		if way == "back" {
			// screen_mode(false, true) wrote the way back itself, once
			if !strings.Contains(rest, "\x1b[?1049l\x1b[?25hoff=true") || strings.Count(rest, "\x1b[?1049l") != 1 {
				t.Errorf("back: screen_mode(false, true) did not write the way back once: %q", got)
			}
			continue
		}
		if !strings.Contains(rest, out) {
			t.Errorf("%s: the way out did not show the cursor and leave the alternate screen: %q", way, got)
		}
	}
	// a pipe: no terminal, nothing written
	c := exec.Command(filepath.Join(dir, "ret-bin"))
	b, _ := c.Output()
	if string(b) != "set=false\n" {
		t.Errorf("a pipe: %q", b)
	}
}
