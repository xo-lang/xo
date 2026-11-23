package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestRecordReplayNativeInheritedOutput: what a child writes to the
// standard output and standard error it inherits (Cmd.run) is in a
// native recording and a replay writes it again (task #769). The child
// wrote past the recorder, so its lines were in the recording's output
// and missing from a replay's (the cmd_inherit and proc_cmd goldens of
// the sweep). A recording whose streams are not a terminal collects the
// child's output and passes it on when the child has ended.
func TestRecordReplayNativeInheritedOutput(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "inherit")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  os.stdio.println("before")
  let code = os.proc.cmd("/bin/sh", ["-c", "echo from the child $$; echo child error 1>&2; exit 4"]).run()?
  os.stdio.println("code ${code}")
  let quiet = os.proc.cmd("/bin/sh", ["-c", "exit 0"]).run()?
  os.stdio.println("after ${quiet}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "inherit.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, recErr := out.String(), errOut.String()
	lines := strings.Split(rec, "\n")
	if len(lines) != 5 || lines[0] != "before" || !strings.HasPrefix(lines[1], "from the child ") || lines[2] != "code 4" || lines[3] != "after 0" {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	if !strings.Contains(recErr, "child error\n") {
		t.Fatalf("the recording's standard error has no line of the child:\n%s", recErr)
	}
	out.Reset()
	errOut.Reset()
	// the child's process number in its line says the replay's is the trace's
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "child error\n") || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%srecorded:\n%s%s", code, out.String(), rec, errOut.String())
	}
}
