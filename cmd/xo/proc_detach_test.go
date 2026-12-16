package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const detachProg = `fn main(os: Os) ! {
  match os.proc.detach() {
    Ok(_) => os.stdio.println("detach ok")
    Err(e) => os.stdio.println("detach err ${e}")
  }
  let pid = os.proc.pid()
  if target.os == TargetOs.Windows {
    os.stdio.println("windows")
    return
  }
  let out = os.proc.cmd("ps", ["-o", "pgid=", "-p", "${pid}"]).output()?
  os.stdio.println("pgid ${(out.stdout.to_str() ?? "").trim()}")
  os.stdio.println("pid ${pid}")
}
`

// buildDetachProg builds detachProg and returns the binary path.
func buildDetachProg(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(detachProg), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "detach")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "-o", bin, src}, &out, &errOut); code != 0 {
		t.Fatalf("xo build: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	return bin
}

// TestProcDetach (task #2340, decision 0829): Proc.detach starts a new
// session from inside the program, so its session id is its pid; a
// process already a process group leader (EPERM from setsid) also gets
// Ok (TestProcDetachLeader); Windows is a no-op.
func TestProcDetach(t *testing.T) {
	t.Parallel()
	bin := buildDetachProg(t)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	s := string(out)
	if !strings.Contains(s, "detach ok\n") {
		t.Fatalf("detach: %s", s)
	}
	if runtime.GOOS == "windows" {
		if !strings.Contains(s, "windows\n") {
			t.Fatalf("windows no-op: %s", s)
		}
		return
	}
	fields := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		if k, v, ok := strings.Cut(l, " "); ok {
			fields[k] = v
		}
	}
	if fields["pgid"] == "" || fields["pgid"] != fields["pid"] {
		t.Errorf("process group id %q, pid %q, want equal after setsid\n%s", fields["pgid"], fields["pid"], s)
	}
}
