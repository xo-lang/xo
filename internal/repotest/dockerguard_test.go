package repotest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The docker guard (task #1488, lead 2026-12-05): hosts 3 and 4 are Docker
// containers on the Mac, so no test may reach the real docker. #1487 found
// hangcheck_spin_test.sh's runs retrying the Mac's live Docker Desktop (a
// failing stand-in, 253 s of a push's fast checks) and three other
// hangcheck tests calling the real docker stats. TestMain puts a docker
// first on every child's PATH that refuses (exit 97) and records the call;
// a test that reached it fails the package, naming the call. A test's own
// stand-in, earlier on its PATH, is never seen by the guard. The guard
// passes on only `docker image inspect` (read only: TestLeadShell's image
// check) and, for a test run with XO_TEST_DOCKER_RUN_OK=1 (a
// leadShellImage entry), `docker run --rm` of its own throwaway container.
const dockerGuardScript = `#!/bin/bash
# repotest's docker guard (task #1488): no test reaches the real docker.
case "${1:-} ${2:-}" in
"image inspect") [ -n "${XO_TEST_DOCKER_REAL:-}" ] && exec "$XO_TEST_DOCKER_REAL" "$@"; exit 1 ;;
esac
if [ "${1:-}" = run ] && [ "${XO_TEST_DOCKER_RUN_OK:-}" = 1 ] && [ -n "${XO_TEST_DOCKER_REAL:-}" ]; then
	case " $* " in *" --rm "*) exec "$XO_TEST_DOCKER_REAL" "$@" ;; esac
fi
# the caller's command line and its parent's name the test (ps reads only)
p1=$(ps -o args= -p "$PPID" 2>/dev/null | cut -c1-200)
p2=$(ps -o args= -p "$(ps -o ppid= -p "$PPID" 2>/dev/null | tr -d ' ')" 2>/dev/null | cut -c1-200)
printf '%s\t%s\tcaller: %s\tits parent: %s\n' "$PWD" "$*" "$p1" "$p2" >>"${XO_TEST_DOCKER_LOG:-/dev/null}"
echo "docker: a test reached the real docker (repotest's guard, task #1488): give the test a docker stand-in on its PATH" >&2
exit 97
`

func TestMain(m *testing.M) { os.Exit(dockerGuardMain(m)) }

func dockerGuardMain(m *testing.M) int {
	dir, err := os.MkdirTemp("", "repotest-docker-guard")
	if err != nil {
		fmt.Fprintln(os.Stderr, "docker guard:", err)
		return 1
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(dockerGuardScript), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "docker guard:", err)
		return 1
	}
	real, _ := exec.LookPath("docker")
	log := filepath.Join(dir, "reached.log")
	os.Setenv("XO_TEST_DOCKER_REAL", real)
	os.Setenv("XO_TEST_DOCKER_LOG", log)
	os.Unsetenv("XO_TEST_DOCKER_RUN_OK")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	code := m.Run()
	if b, _ := os.ReadFile(log); len(b) > 0 {
		fmt.Fprintf(os.Stderr, "FAIL: a test reached the real docker (task #1488: hosts 3 and 4 are containers on the Mac); give it a docker stand-in on its PATH. Calls (dir, args, caller, its parent):\n%s", b)
		if code == 0 {
			code = 1
		}
	}
	return code
}

// TestDockerGuard: the guard refuses and records a docker call that no
// stand-in caught, lets a test's own stand-in answer, passes image inspect
// through, and runs `docker run --rm` only for a test allowed one.
func TestDockerGuard(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	g, err := exec.LookPath("docker")
	if err != nil || !strings.Contains(g, "repotest-docker-guard") {
		t.Fatalf("docker on PATH is %q, not the guard", g)
	}
	d := t.TempDir()
	stand := filepath.Join(d, "bin")
	os.MkdirAll(stand, 0o755)
	os.WriteFile(filepath.Join(stand, "docker"), []byte("#!/bin/bash\necho stand-in \"$*\"\n"), 0o755)
	fake := filepath.Join(d, "realdocker")
	os.WriteFile(fake, []byte("#!/bin/bash\necho real \"$*\"\n"), 0o755)
	for _, c := range []struct {
		name, cmd string
		extra     []string
		rc        int
		out       string
		logged    bool
	}{
		{"a bare docker call is refused and recorded", "docker stats --no-stream", nil, 97, "reached the real docker", true},
		{"a test's own stand-in answers", `PATH="` + stand + `:$PATH" docker ps`, nil, 0, "stand-in ps", false},
		{"image inspect passes through", "docker image inspect img", nil, 0, "real image inspect img", false},
		{"run --rm without leave is refused", "docker run --rm img true", nil, 97, "reached the real docker", true},
		{"run --rm with leave passes", "docker run --rm img true", []string{"XO_TEST_DOCKER_RUN_OK=1"}, 0, "real run --rm img true", false},
		{"run without --rm is refused even with leave", "docker run img true", []string{"XO_TEST_DOCKER_RUN_OK=1"}, 97, "reached the real docker", true},
	} {
		log := filepath.Join(d, strings.ReplaceAll(c.name, " ", "_")+".log")
		cmd := exec.Command("bash", "-c", c.cmd)
		cmd.Env = append(os.Environ(), append([]string{"XO_TEST_DOCKER_LOG=" + log, "XO_TEST_DOCKER_REAL=" + fake}, c.extra...)...)
		out, _ := cmd.CombinedOutput()
		rc := cmd.ProcessState.ExitCode()
		b, _ := os.ReadFile(log)
		if rc != c.rc || !strings.Contains(string(out), c.out) || (len(b) > 0) != c.logged {
			t.Errorf("%s: rc %d, output %q, logged %q; want rc %d, %q, logged %v", c.name, rc, out, b, c.rc, c.out, c.logged)
		}
	}
}
