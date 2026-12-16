package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestRecordReplayNativeExitCode: a recorded run's trace ends with the
// status the process exits with when main returns it (decision 0826): an
// ExitCode(5), and 1 for a main that fails through -> ExitCode !. Since
// #2318 main returns its status through the runtime entry instead of
// exiting, and the entry wrote the recording's end with a hard-coded 0
// (task #2327: the v0.63.1 darwin verify's TestRecordReplayNative). The
// replay exits with the same status and calls the run identical. On the
// arm64 (native) and llvm backends, which share the runtime entry.
func TestRecordReplayNativeExitCode(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds four programs")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	xo := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := run(t, args, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	for _, c := range []struct {
		name, src, end string
		code           int
	}{
		{"five", `fn main(os: Os) -> ExitCode {
  os.stdio.println("rand ${os.rand.int(0, 1000)}")
  ExitCode(5)
}
`, `{"end":{"code":5}}`, 5},
		{"failing", `fn main(os: Os) -> ExitCode ! {
  os.stdio.println("rand ${os.rand.int(0, 1000)}")
  let _t = os.fs.read_text("missing-2327.txt")?
  ExitCode(5)
}
`, `{"end":{"code":1,"error":"missing-2327.txt: no such file or directory`, 1},
	} {
		for _, be := range []string{"native", "llvm"} {
			t.Run(be+"/"+c.name, func(t *testing.T) {
				d := filepath.Join(dir, be, c.name)
				if err := os.MkdirAll(d, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(d, "main.xo"), []byte(c.src), 0o644); err != nil {
					t.Fatal(err)
				}
				trace := filepath.Join(dir, be+"-"+c.name+".xotrace")
				code, recOut, recErr := xo("run", "--backend="+be, "--record="+trace, d)
				if code != c.code || !strings.HasPrefix(recOut, "rand ") || !strings.Contains(recErr, "xo run: recorded "+trace) {
					t.Fatalf("run --record: exit %d, want %d\n%s\n%s", code, c.code, recOut, recErr)
				}
				data, err := os.ReadFile(trace)
				if err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.TrimSpace(string(data)), "\n")
				if last := lines[len(lines)-1]; !strings.HasPrefix(last, c.end) {
					t.Fatalf("the trace's end is %s, want the exit status: %s...", last, c.end)
				}
				code, out, errOut := xo("replay", trace)
				if code != c.code || out != recOut || !strings.Contains(errOut, "xo replay: identical run") {
					t.Fatalf("replay: exit %d, want %d\n%s\nrecorded:\n%s\nstderr:\n%s", code, c.code, out, recOut, errOut)
				}
			})
		}
	}
}
