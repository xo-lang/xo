package repotest

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestHTTPBenchServerLog: bench/perf/http/run.sh names the port it tried
// and prints the server's own stderr when loadgen cannot reach the
// server, so a host-side failure says why. Three serverperf runs on two
// offload hosts stopped at "loadgen: server did not come up" with nothing
// about the server (task #1989). scripts/httpbench_test.sh holds the case.
func TestHTTPBenchServerLog(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go")
	}
	r, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("bash", filepath.Join(r, "scripts", "httpbench_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("httpbench_test.sh: %v\n%s", err, out)
	}
}
