package progen_test

import (
	"os"

	"github.com/xo-lang/xo/internal/gotool"
)

// The property and differential tests of the backends on progen's
// programs (internal/gen's until the Go backend was removed, decision
// 0746 stage 4): they build through the xo binary (internal/xotool), with
// the LLVM backend as the reference.

// goVetEnv is the environment of a go command (the reducer test's fake
// xo): -trimpath and the capped Xo Go cache
// (gotchas/go-vet-recompiles-rt-per-build-dir.md).
func goVetEnv() []string {
	return append(os.Environ(), "GOWORK=off", "GOFLAGS=-trimpath", gotool.CacheEnv())
}
