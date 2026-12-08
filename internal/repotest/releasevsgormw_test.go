package repotest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// TestReleaseVsGoRmw checks scripts/release-vs-go.sh's rmw (task #645): a
// directory a background std build still writes in for a few seconds
// after the timed build (a detached `xo dev stdcache`) is removed once the
// writer stops, and rmw returns 0. A plain rm -rf there ended the compile
// section's part 3 with 1 (host 1, 2026-11-21: "Directory not empty").
func TestReleaseVsGoRmw(t *testing.T) {
	t.Parallel() // its script works in directories of its own (task #735: the package ran its slow tests one after another, 152 s)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	src, err := os.ReadFile(filepath.Join(root, "scripts", "release-vs-go.sh"))
	if err != nil {
		t.Fatal(err)
	}
	fn := regexp.MustCompile(`(?ms)^rmw\(\) \{\n.*?^\}\n`).Find(src)
	if fn == nil {
		t.Fatal("release-vs-go.sh has no rmw function")
	}
	dir := filepath.Join(t.TempDir(), "cache")
	cases := map[string]string{
		// writes for about 3 s, as the background build's objects, then
		// exits; rmw starts while it runs
		"busy": `( end=$((SECONDS + 3)); i=0; while [ $SECONDS -lt $end ]; do mkdir -p "$d/a/b/$i" 2>/dev/null && : > "$d/a/b/$i/o" 2>/dev/null; i=$((i + 1)); done ) &
sleep 0.2`,
		// quiet when rmw starts, so its first rm -rf succeeds; the writer
		// makes the directory again 0.8 s later (task #662: rmw returned
		// with the path back; this case failed every time on that rmw)
		"recreate": `( sleep 0.8; mkdir -p "$d/a/late" && : > "$d/a/late/o" ) &`,
		// task #1563: a background std build (xo dev stdcache) holding
		// std/.bg.lock that stalls 2.5 s between writes, past rmw's 2 s
		// check, as a loaded runner's writer did (GitHub's arm runner, 3
		// of 3 runs): rmw waits for the lock. Without that wait it returned
		// with the writer alive, and the path came back (5 of 5 runs)
		"stall": `mkdir -p "$d/std" && : > "$d/std/.bg.lock"
perl -e 'use Fcntl ":flock"; open(my $f, ">>", $ARGV[0]) or die; flock($f, LOCK_EX) or die; system("sh", "-c", $ARGV[1], "sh", $ARGV[2])' "$d/std/.bg.lock" ': > "$1/a/b/o1"; sleep 2.5; mkdir -p "$1/a/b2" && : > "$1/a/b2/o2"' "$d" &
sleep 0.2`,
	}
	for name, writer := range cases {
		if err := rmwCase(t, string(fn), writer, dir+"-"+name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// rmwAttempts: a case fails only when every attempt fails (task #1818,
// public gate run 48182871879: the GitHub arm64 runner, loaded by the
// package's parallel tests, starved a writer past rmw's 2 s quiet check,
// so the path came back after rmw had rightly returned 0; a writer quiet
// over 2 s defeats rmw by design). An rmw that returns early (task #662's)
// fails every attempt: TestReleaseVsGoRmwEarlyReturnFails.
const rmwAttempts = 3

// rmwCase runs rmw (the function's source fn) on dir with writer running,
// up to rmwAttempts times, and returns the last failure if none passed.
func rmwCase(t *testing.T, fn, writer, dir string) error {
	t.Helper()
	script := fn + `
d=$1
rm -rf "$d"
mkdir -p "$d/a/b"
` + writer + `
rmw "$d"; rc=$?
wait
[ -e "$d" ] && { echo "still there"; exit 3; }
exit $rc
`
	var last error
	for i := 1; i <= rmwAttempts; i++ {
		out, err := exec.Command("bash", "-c", script, "bash", dir).CombinedOutput()
		if err == nil {
			return nil
		}
		last = fmt.Errorf("rmw: %v (attempt %d of %d)\n%s", err, i, rmwAttempts, out)
		t.Logf("%v", last)
	}
	return last
}

// TestReleaseVsGoRmwEarlyReturnFails (task #1818): the retries of
// rmwCase hide a load flake, not a real fault. Task #662's rmw, which
// returned on the first rm -rf that succeeded, still fails the recreate
// case on every attempt.
func TestReleaseVsGoRmwEarlyReturnFails(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	early := "rmw() {\n\tlocal i\n\tfor i in $(seq 40); do rm -rf \"$1\" 2>/dev/null && return 0; sleep 1; done\n\treturn 1\n}\n"
	err := rmwCase(t, early, `( sleep 0.8; mkdir -p "$d/a/late" && : > "$d/a/late/o" ) &`, filepath.Join(t.TempDir(), "cache"))
	if err == nil {
		t.Fatal("an rmw that returns on its first successful rm -rf passed the recreate case: rmwCase's retries hide a real fault")
	}
}

// TestReleaseVsGoRmwStarvedOnce (task #1818): public run 48182871879's
// flake, made certain: the recreate writer is starved past rmw's 2 s check
// on the first attempt only (its 0.8 s sleep becomes 2.6 s), as a loaded
// runner did once. One attempt failed the test ("still there"); rmwCase's
// retries pass it.
func TestReleaseVsGoRmwStarvedOnce(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	src, err := os.ReadFile(filepath.Join(root, "scripts", "release-vs-go.sh"))
	if err != nil {
		t.Fatal(err)
	}
	fn := regexp.MustCompile(`(?ms)^rmw\(\) \{\n.*?^\}\n`).Find(src)
	if fn == nil {
		t.Fatal("release-vs-go.sh has no rmw function")
	}
	dir := filepath.Join(t.TempDir(), "cache")
	writer := `( if [ -e "$d.starved" ]; then sleep 0.8; else : > "$d.starved"; sleep 2.6; fi; mkdir -p "$d/a/late" && : > "$d/a/late/o" ) &`
	if err := rmwCase(t, string(fn), writer, dir); err != nil {
		t.Errorf("recreate, starved once: %v", err)
	}
}
