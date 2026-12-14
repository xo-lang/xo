package repotest

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestEvidenceStdModulesResolve: every --std-module=NAME an evidence
// runner passes must resolve to one module. A bare name that both std/NAME
// and native/NAME claim (std/testing, std/protobuf) used to reach a runner
// only when its row was rerun: std/evidence/big/interop/run.sh failed with
// "xo test: --std-module=testing is ambiguous: native/testing or
// std/testing" (task #2074). This asks xo, the same resolution the runner
// gets, not the filesystem (cli, crypto, csv and others have a same-named
// native module but one owner).
func TestEvidenceStdModulesResolve(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	r, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		if xo, err = xotool.Ensure(r, io.Discard); err != nil {
			t.Skipf("no xo: %v", err)
		}
	}
	runs, err := filepath.Glob(filepath.Join(r, "std", "evidence", "*", "*", "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	nameRE := regexp.MustCompile(`--std-module=([A-Za-z0-9_/]+)`)
	seen := map[string]bool{}
	for _, f := range runs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range nameRE.FindAllStringSubmatch(string(b), -1) {
			seen[m[1]] = true
		}
	}
	if len(seen) == 0 {
		t.Fatal("no --std-module names found under std/evidence")
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	var bad []string
	// --since=HEAD: xo resolves --std-module while it reads its options
	// (compiler/xo opts.xo resolve_std_module), before any build, and on
	// a tree with no change since HEAD it then runs no test. With
	// --count=1 each name ran its module's whole suite: 152 s of a gate's
	// repo step at the p50 (task #2199). A change in the tree runs the
	// tests it reaches, which still reports an ambiguous name first.
	// the canary: a name both std/testing and native/testing claim must
	// still read as ambiguous through this call, or the check sees nothing
	if out, _ := exec.Command(xo, "test", "--std-module=testing", "--since=HEAD").CombinedOutput(); !strings.Contains(string(out), "is ambiguous") {
		t.Fatalf("xo test --std-module=testing --since=HEAD no longer reports the ambiguous name, so this check cannot see one:\n%s", out)
	}
	for _, n := range names {
		out, _ := exec.Command(xo, "test", "--std-module="+n, "--since=HEAD").CombinedOutput()
		if strings.Contains(string(out), "is ambiguous") {
			bad = append(bad, n)
		}
	}
	if len(bad) > 0 {
		t.Fatalf("--std-module names xo resolves as ambiguous (qualify them std/NAME or native/NAME in the run.sh): %s", strings.Join(bad, ", "))
	}
}
