package arm64

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestConsoleCodePageRestored: a native program sets the console it
// shares with its parent to UTF-8 output and puts the code page it found
// back when it exits (task #1915, GitHub xo-lang/xo#5: a shell's code page
// 437 stayed 65001 after an empty program ran). The test takes a console
// of its own when it has none (an ssh or CI session), sets 437, runs
// testdata/emptymain, and reads the code page again.
func TestConsoleCodePageRestored(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("the amd64 backend's host")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	k32 := syscall.NewLazyDLL("kernel32.dll")
	getCP := k32.NewProc("GetConsoleOutputCP")
	setCP := k32.NewProc("SetConsoleOutputCP")
	alloc := k32.NewProc("AllocConsole")
	if cp, _, _ := getCP.Call(); cp == 0 {
		if r, _, err := alloc.Call(); r == 0 {
			t.Skipf("no console and AllocConsole failed: %v", err)
		}
	}
	orig, _, _ := getCP.Call()
	defer setCP.Call(orig)
	if r, _, err := setCP.Call(437); r == 0 {
		t.Skipf("SetConsoleOutputCP(437): %v", err)
	}
	res, err := xotool.Build([]string{filepath.Join("testdata", "emptymain")}, xotool.Options{Backend: "amd64"})
	if err != nil || res.Failed {
		t.Fatalf("build: %v %v", err, res)
	}
	out, err := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()])).CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if cp, _, _ := getCP.Call(); cp != 437 {
		t.Fatalf("the console's output code page after the program: %d, want 437 (it was before)", cp)
	}
}
