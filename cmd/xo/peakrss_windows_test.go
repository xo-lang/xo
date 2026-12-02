package main

import (
	"os"
	"os/exec"
	"testing"
)

// procPeakRSS: Windows reports no peak resident set through os.ProcessState
// (the memory tests skip there).
func procPeakRSS(ps *os.ProcessState) int64 { return 0 }

const hasProcPeakRSS = false

// peakRSSCommand: no peak resident set on Windows (hasProcPeakRSS).
func peakRSSCommand(t testing.TB, cmd *exec.Cmd) func() int64 {
	return func() int64 { return 0 }
}

func runPeakRSSWrapper() {}
