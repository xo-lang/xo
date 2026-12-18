package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestGoFilesGofmt: every tracked Go file is gofmt'd (CLAUDE.md
// conventions; task #2322). unformatted cmd/xo/lsp_test.go went through
// pushq's checks (task #2321) because nothing ran gofmt; this runs in
// pushq's fast repo checks, which run on every push.
//
// Skipped: testdata/ (test inputs, some deliberately unformatted),
// vendor/ and govendor/ (third-party Go, copied as written), files whose
// header says `// Code generated ... DO NOT EDIT.`, and
// bench/perf/testing/suite/go/t_test.go (written by run.sh), and
// bench/go/ (the recorded benchmark solutions, scored as written).
func TestGoFilesGofmt(t *testing.T) {
	t.Parallel()
	gofmt, err := exec.LookPath("gofmt")
	if err != nil {
		t.Skip("no gofmt")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	c := exec.Command(git, "ls-files", "-z", "*.go")
	c.Dir = root
	out, err := c.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	gen := regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)
	var files []string
	for _, f := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if f == "" || skipGofmtFile(f) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		generated := false
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "package ") {
				break
			}
			if gen.MatchString(strings.TrimRight(l, "\r")) {
				generated = true
				break
			}
		}
		if generated {
			continue
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		t.Fatal("no tracked Go files found")
	}
	c = exec.Command(gofmt, append([]string{"-l"}, files...)...)
	c.Dir = root
	out, err = c.CombinedOutput()
	if err != nil {
		t.Fatalf("gofmt -l: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Errorf("unformatted Go files (run gofmt -w on them):\n%s", strings.TrimSuffix(string(out), "\n"))
	}
}

// skipGofmtFile: paths TestGoFilesGofmt leaves out (see its comment).
func skipGofmtFile(path string) bool {
	for _, c := range strings.Split(path, "/") {
		switch c {
		case "testdata", "vendor", "govendor":
			return true
		}
	}
	// bench/go/: the recorded Go solutions; bench/harness scores their
	// line counts against the published table (score.PUBLISHED), so a
	// format pass changes a published result (de7fc1f0f1 dropped a line of
	// 10-log-pipeline, task #2454)
	return strings.HasPrefix(path, "bench/go/") || path == "bench/perf/testing/suite/go/t_test.go"
}
