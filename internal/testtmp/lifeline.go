package testtmp

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/cachehome"
)

// Lifeline makes cmd, which the caller starts, a child that cannot
// outlive the test: on Unix it runs behind the lifeline wrapper
// (internal/testtmp/lifeline), which kills it when the lifeline, a pipe
// whose write end only this process holds, reaches end of file: when
// the test closes it, or when the test process is killed or times out
// and runs no deferred cleanup (a network server child blocked in accept
// stayed behind with PPID 1 before). cmd.Process is still the program
// itself, so its signals, exit status, and Kill are unchanged. A
// t.Cleanup closes the lifeline and kills a child still running, and
// the child is killed after d in any case, or at the test's own deadline
// (-timeout, t.Deadline) when that is later: a long run reaches a late
// test well after d. cmd must have no ExtraFiles, except a Guard's
// (the lifeline is file descriptor 3). The result cuts the lifeline, as
// the test process's death would.
func Lifeline(t testing.TB, cmd *exec.Cmd, d time.Duration) (cut func()) {
	t.Helper()
	guarded := len(cmd.ExtraFiles) == 1 && cmd.ExtraFiles[0] == procLife.r && procLife.r != nil
	if len(cmd.ExtraFiles) != 0 && !guarded {
		t.Fatal("testtmp.Lifeline: cmd has ExtraFiles")
	}
	var w *os.File
	if runtime.GOOS != "windows" {
		wrapper, err := lifelineBinary()
		if err != nil {
			t.Fatalf("testtmp.Lifeline: the wrapper: %v", err)
		}
		r, pw, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		w = pw
		if !guarded {
			cmd.Args = append([]string{wrapper, cmd.Path}, cmd.Args[1:]...)
			cmd.Path = wrapper
		}
		// a Guard'ed cmd already runs behind the wrapper: this test's
		// lifeline takes the place of the process's (it ends no later)
		cmd.ExtraFiles = []*os.File{r}
		t.Cleanup(func() { r.Close() })
	}
	var once sync.Once
	cut = func() {
		once.Do(func() {
			if w != nil {
				w.Close()
			}
		})
	}
	if dl, ok := t.(interface{ Deadline() (time.Time, bool) }); ok {
		if end, ok := dl.Deadline(); ok && time.Until(end) > d {
			d = time.Until(end)
		}
	}
	timer := time.AfterFunc(d, func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	})
	t.Cleanup(func() {
		timer.Stop()
		cut()
		if cmd.Process != nil && cmd.ProcessState == nil {
			cmd.Process.Kill()
		}
	})
	return cut
}

var lifeline struct {
	mu   sync.Mutex
	path string
	err  error
}

// lifelineBinary is the wrapper's path, built into the user cache under
// the hash of its source (a rebuild only when it changes, or when it is
// gone: a host's cache prune deleted it under a running tier and every
// later test failed to start, 130 in the llvm step alone, 2026-12-23);
// $XO_LIFELINE names a prebuilt one instead (test binaries run where
// there is no Go toolchain, as a Docker container).
func lifelineBinary() (string, error) {
	if p := os.Getenv("XO_LIFELINE"); p != "" {
		return p, nil
	}
	lifeline.mu.Lock()
	defer lifeline.mu.Unlock()
	if lifeline.err != nil {
		return "", lifeline.err
	}
	if lifeline.path != "" {
		if _, err := os.Stat(lifeline.path); err == nil {
			return lifeline.path, nil
		}
	}
	lifeline.path, lifeline.err = buildLifeline()
	return lifeline.path, lifeline.err
}

func buildLifeline() (string, error) {
	_, self, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(self), "lifeline")
	text, err := os.ReadFile(filepath.Join(src, "main.go"))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append(text, runtime.Version()...))
	cache, err := cachehome.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	dir := filepath.Join(cache, "xo", "lifeline", hex.EncodeToString(sum[:8]))
	bin := filepath.Join(dir, "xo-lifeline")
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "build-")
	if err != nil {
		return "", err
	}
	tmp.Close()
	build := exec.Command("go", "build", "-o", tmp.Name(), ".")
	build.Dir = src
	if out, err := build.CombinedOutput(); err != nil {
		os.Remove(tmp.Name())
		return "", &buildError{err, string(out)}
	}
	// another test process may have built it meanwhile: either is the same
	if err := os.Rename(tmp.Name(), bin); err != nil {
		os.Remove(tmp.Name())
	}
	return bin, nil
}

type buildError struct {
	err error
	out string
}

func (e *buildError) Error() string { return e.err.Error() + "\n" + e.out }
