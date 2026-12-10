//go:build !windows

package arm64

import (
	"os"
	"runtime"
	"syscall"
)

// maxRSSBytes is a finished process's peak resident set in bytes (Linux
// reports kilobytes, darwin bytes), and whether the system reported it.
func maxRSSBytes(ps *os.ProcessState) (int64, bool) {
	ru, ok := ps.SysUsage().(*syscall.Rusage)
	if !ok {
		return 0, false
	}
	peak := int64(ru.Maxrss)
	if runtime.GOOS != "darwin" {
		peak <<= 10
	}
	return peak, true
}
