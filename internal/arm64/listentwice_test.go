package arm64

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestListenTwiceFails: a second Net.listen on an address a listener
// holds fails (task #1914, GitHub xo-lang/xo#4: on Windows the runtime
// set SO_REUSEADDR, which there lets a second socket bind a port in use,
// so both listens succeeded; Go sets nothing on Windows). It runs on the
// native backends' hosts, Windows amd64 among them.
func TestListenTwiceFails(t *testing.T) {
	t.Parallel()
	be := ""
	switch {
	case native():
		be = "arm64"
	case runtime.GOARCH == "amd64" && (runtime.GOOS == "linux" || runtime.GOOS == "windows"):
		be = "amd64"
	default:
		t.Skip("the host is neither arm64 nor amd64 on linux or windows")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	res, err := xotool.Build([]string{filepath.Join("testdata", "listentwice")}, xotool.Options{Backend: be})
	if err != nil || res.Failed {
		t.Fatalf("build: %v %v", err, res)
	}
	var out, errb strings.Builder
	cmd := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()]))
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v\nstdout: %s\nstderr: %s", err, out.String(), errb.String())
	}
	if !strings.HasPrefix(out.String(), "second listen returned Err: ") {
		t.Fatalf("stdout %q, stderr %q", out.String(), errb.String())
	}
}
