package arm64

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// stdBuildPeak is one std build's peak memory with headroom: `xo dev
// stdcache --conc=0` runs two `xo build`s of std at once (its
// stdbuild/.../prog/x and prog/xf). It was 3 GiB from 1.39 GB measured on
// 2026-11-06; by 2026-12-05 each of the two peaked at 2.7 to 2.9 GB and
// the run at 5.4 GB on linux/arm64 host 4 (3.3 GB each at f581e85f8d),
// and the 0.59.0 ctier's nine slots on that 54 GB host had the kernel
// kill std's object build (exit 137, task #1532). On the Mac one compile
// peaked at 3.2 to 3.3 GB. TestStdRecordJsonDefaults checks one compile's
// peak against half of this (stdPeakCheck): 4 GiB.
const stdBuildPeak = 8 << 30

var stdSlots struct {
	once sync.Once
	ch   chan struct{}
}

// stdRun runs a std build (run is an exec.Cmd's Output or CombinedOutput)
// in one of a few slots. The package's parallel tests start about twenty
// std builds; at once they passed a 22 GB container's memory limit, and
// the kernel killed std's object build (`xo dev stdobj exit 137`,
// 2026-11-06, gotchas/parallel-std-builds-oom.md).
func stdRun(run func() ([]byte, error)) ([]byte, error) {
	stdSlots.once.Do(func() { stdSlots.ch = make(chan struct{}, stdBuildSlots()) })
	stdSlots.ch <- struct{}{}
	defer func() { <-stdSlots.ch }()
	out, err := run()
	return out, withStderr(err)
}

// withStderr adds the stderr an exec.Cmd's Output kept in its ExitError
// to err's text, last 2 KB: TestStdRecordJsonDefaults failed a gate on
// host 2 with only "exit status 1" (2026-11-21, task #660).
func withStderr(err error) error {
	var ee *exec.ExitError
	if !errors.As(err, &ee) || len(ee.Stderr) == 0 {
		return err
	}
	msg := ee.Stderr
	if len(msg) > 2048 {
		msg = msg[len(msg)-2048:]
	}
	return fmt.Errorf("%w\n%s", err, msg)
}

// stdBuildSlots is XO_TEST_STD_BUILDS, else as many std builds as half
// the memory limit holds (the other half for the package's other tests),
// at least one.
func stdBuildSlots() int {
	if n, err := strconv.Atoi(os.Getenv("XO_TEST_STD_BUILDS")); err == nil && n > 0 {
		return n
	}
	n := int(memLimit() / 2 / stdBuildPeak)
	if n < 1 {
		n = 1
	}
	return n
}

// memLimit is the memory the tests may use: HEAVY_MAX_GB when set (the
// Mac's heavy.sh stops a job's process group past it; the Mac has no
// cgroup), else the cgroup's memory.max on Linux, else MemTotal; 16 GiB
// (heavy.sh's default cap) where none is read.
func memLimit() int64 {
	if gb, err := strconv.Atoi(os.Getenv("HEAVY_MAX_GB")); err == nil && gb > 0 {
		return int64(gb) << 30
	}
	if runtime.GOOS == "linux" {
		if b, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
			if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && n > 0 {
				return n
			}
		}
		if b, err := os.ReadFile("/proc/meminfo"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemTotal:" {
					if kb, err := strconv.ParseInt(f[1], 10, 64); err == nil {
						return kb << 10
					}
				}
			}
		}
	}
	return 16 << 30
}

// stdPeakCheck fails t when the largest process of a finished std build
// (cmd, an `xo dev stdcache`; wait4's rusage holds the most any of its
// reaped descendants used) passed half of stdBuildPeak, the room each of
// a build's two concurrent compiles has in stdBuildSlots' count (task
// #1532: the slots assumed 1.5 GiB a compile while they used 3.3 GB, and
// a ctier was killed for memory). Raise stdBuildPeak with the new figure.
func stdPeakCheck(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if cmd.ProcessState == nil {
		return
	}
	ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok {
		return
	}
	peak := int64(ru.Maxrss)
	if runtime.GOOS != "darwin" {
		peak <<= 10 // Linux reports kilobytes, darwin bytes
	}
	if peak > stdBuildPeak/2 {
		t.Errorf("a std build's compile peaked at %d MB, over half of stdBuildPeak (%d MB): stdBuildSlots would start more std builds than the memory holds (task #1532); raise stdBuildPeak", peak>>20, (stdBuildPeak/2)>>20)
	} else {
		t.Logf("a std build's compile peaked at %d MB (budget %d MB)", peak>>20, (stdBuildPeak/2)>>20)
	}
}
