package arm64

import "os"

// maxRSSBytes: Windows' syscall.Rusage has no peak resident set, so none
// is reported (the package's tests build on Windows for the ones that run
// there: TestStdioWriteError, task #1916).
func maxRSSBytes(ps *os.ProcessState) (int64, bool) { return 0, false }
