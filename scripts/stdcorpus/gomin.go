package main

import (
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"runtime"
)

// minGo is the oldest Go whose answers a module's corpus records, for a
// corpus whose std module follows a newer Go than the repo's (go.mod,
// the hosts): std/x509 names read attribute values as Go 1.27.4's
// readASN1Any (task #871), which Go 1.26 does not (task #1065). Under an
// older Go, stdcorpus generates or checks these modules by running itself
// with GOTOOLCHAIN set to the release named here, so -check still compares
// against the Go the corpus follows instead of reporting it stale.
var minGo = map[string]string{
	"x509":       "go1.27.4",
	"x509create": "go1.27.4",
	// mime/multipart Part.FormName and FileName parse Content-Disposition
	// through internal/mediatype in Go 1.26.12 (CVE-2026-97048, task #2483)
	"multipart": "go1.26.12",
}

// needsNewerGo is the Go release module m's corpus needs when the running
// Go (have, runtime.Version()) is older, else "". A development Go
// (have not a release) runs every corpus itself.
func needsNewerGo(m, have string) string {
	need := minGo[m]
	if need == "" || !version.IsValid(have) || version.Compare(have, need) >= 0 {
		return ""
	}
	return need
}

// childEnv marks a stdcorpus run that another started for minGo: it
// leaves the fault corpora to its parent.
const childEnv = "XO_STDCORPUS_GOMIN_CHILD"

// runWithGo runs stdcorpus [-check] m with GOTOOLCHAIN=need (the go
// command fetches or reuses that toolchain) and reports whether it
// failed. A toolchain that cannot be had is a failure, not a skip.
func runWithGo(need, m string, check bool) bool {
	args := []string{"run", "./scripts/stdcorpus"}
	if check {
		args = append(args, "-check")
	}
	args = append(args, m)
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN="+need, childEnv+"=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "stdcorpus: %s follows %s (this is %s): GOTOOLCHAIN=%s go run ./scripts/stdcorpus %s: %v\n", m, need, runtime.Version(), need, m, err)
		return true
	}
	return false
}
