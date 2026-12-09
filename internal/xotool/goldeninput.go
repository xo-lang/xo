package xotool

// Input keyed golden passes (decisions 0657 and 0737, task #1836): a
// golden subtest whose build inputs hash the same as those of the run
// that passed it is skipped before its build ("cached pass"), where the
// binary key of goldenpass.go skips only the run. The input key covers:
//
//   - the xo binary the test builds with (its SHA-256), so any compiler
//     change, or a change to a std module in xo's own closure, misses;
//   - every file `xo build --backend=B --list-inputs DIR` names (the
//     program, its modules, std, std/native twins and the llrt runtime),
//     by path and content;
//   - every file of the golden's directory (want.txt, env, args, stdin,
//     data, C sources), by path and content;
//   - the host's OS and architecture, the backend and the build options;
//   - the C side: the C compiler xo links with ($XO_CC or cc, and $XO_CLANG
//     or clang for the LLVM backend), each by path and its --version
//     output; CC, CFLAGS, LDFLAGS, SDKROOT and MACOSX_DEPLOYMENT_TARGET;
//   - every XO_* variable of the test process but those that cannot
//     change a binary or what it prints (goldenInputEnvSkip);
//   - the caller's run settings (leak check, free check).
//
// A golden whose sources `use c` a header from outside its directory is
// never input skipped (system headers are not hashed); its binary key
// still applies. XO_GOLDEN_NOCACHE=1 turns input skips off. A cached pass
// names the run and commit that passed it, so a bisect can tell it from a
// real one.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// goldenInputEnvSkip are the XO_* variables an input key leaves out:
// where caches and records live, and the xo path (its binary's hash is
// in the key).
var goldenInputEnvSkip = map[string]bool{
	"XO_GOLDEN_PASS_DIR":   true,
	"XO_GOLDEN_PASS_SKIP":  true,
	"XO_GOLDEN_PASS_RUN":   true,
	"XO_GOLDEN_PASS_SHA":   true,
	"XO_GOLDEN_NOCACHE":    true,
	"XO_CACHE_HOME":        true,
	"XO_BACKEND_CACHE_DIR": true,
	"XO_CLI":               true,
	"XO_CLI_STALE_OK":      true,
	"XO_TEST_PROG_TIMEOUT": true,
	"XO_SEED":              true,
	// where a run's scratch and crash bundles go: internal/arm64's and
	// internal/llvm's TestMain point them at a new temporary directory
	// in each process, which gave every run a new key (task #1836's
	// first proof: 0 cached passes on an unchanged rerun)
	"XO_BUILD_DIR":   true,
	"XO_CRASH_DIR":   true,
	"XO_BIN_CACHE":   true,
	"XO_CBIND_DIR":   true,
	"XO_GOBIND_DIR":  true,
	"XO_DUMP_DIR":    true,
	"XO_FE_KEEP_DIR": true,
}

// goldenInputCEnv are the variables outside XO_* that reach the C side of
// a build.
var goldenInputCEnv = []string{"CC", "CFLAGS", "LDFLAGS", "SDKROOT", "MACOSX_DEPLOYMENT_TARGET"}

var useCForeign = regexp.MustCompile(`(?m)^\s*use\s+c\s+"([^"]+)"`)

// inputMemo holds what every input key of one process shares.
type inputMemo struct {
	once   sync.Once
	err    error
	xoHash string
	tools  string
	env    string
	mu     sync.Mutex
	files  map[string]string // path to content hash
}

var goldenInputs inputMemo

func (m *inputMemo) init() error {
	m.once.Do(func() {
		m.files = map[string]string{}
		cli, err := Command()
		if err != nil {
			m.err = err
			return
		}
		m.xoHash, m.err = fileHash(cli[0])
		if m.err != nil {
			return
		}
		// XO_CLI's other fields are flags every build gets
		m.xoHash += " " + strings.Join(cli[1:], " ")
		var tools strings.Builder
		if cc, err := CC(); err == nil {
			fmt.Fprintf(&tools, "cc %s %s\x00", cc, toolVersion(cc))
		}
		if cl, err := Clang(); err == nil {
			// the clang cache's wrapper is a new temporary binary in each
			// process: the clang it runs is the one the key holds
			if real := os.Getenv(clangRealEnv); real != "" {
				cl = real
			}
			fmt.Fprintf(&tools, "clang %s %s\x00", cl, toolVersion(cl))
		}
		for _, k := range goldenInputCEnv {
			fmt.Fprintf(&tools, "%s=%s\x00", k, os.Getenv(k))
		}
		m.tools = tools.String()
		m.env = goldenInputEnv(os.Environ())
	})
	return m.err
}

// goldenInputEnv is the part of environ an input key holds: the XO_*
// variables but those of goldenInputEnvSkip and gate.sh's XO_GATE_* knobs
// (which it turns into the settings themselves, paths of a run's scratch
// included), sorted.
func goldenInputEnv(environ []string) string {
	// XO_CLANG is the clang cache's wrapper, a new temporary binary in
	// each process, when XO_CLANG_CACHED names the clang it runs (that
	// one, and XO_CLANG_USER, stay in the key)
	wrapped := false
	for _, kv := range environ {
		if strings.HasPrefix(kv, clangRealEnv+"=") {
			wrapped = true
		}
	}
	var env []string
	for _, kv := range environ {
		k, _, _ := strings.Cut(kv, "=")
		if k == "XO_CLANG" && wrapped {
			continue
		}
		if strings.HasPrefix(k, "XO_") && !strings.HasPrefix(k, "XO_GATE_") && !goldenInputEnvSkip[k] {
			env = append(env, kv)
		}
	}
	sort.Strings(env)
	return strings.Join(env, "\x00")
}

func toolVersion(path string) string {
	out, _ := exec.Command(path, "--version").CombinedOutput()
	return strings.TrimSpace(string(out))
}

func fileHash(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (m *inputMemo) contentHash(p string) (string, error) {
	m.mu.Lock()
	h, ok := m.files[p]
	m.mu.Unlock()
	if ok {
		return h, nil
	}
	h, err := fileHash(p)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	m.files[p] = h
	m.mu.Unlock()
	return h, nil
}

// GoldenInputKey is the input key of the golden in dir, built with
// backend for test, with the build and run settings in extra. ok is false
// (with why) when the golden is never input skipped.
func GoldenInputKey(test, dir, backend string, extra ...string) (key, why string, err error) {
	if err := goldenInputs.init(); err != nil {
		return "", "", err
	}
	cli, err := Command()
	if err != nil {
		return "", "", err
	}
	// the build's inputs, as xo reads them
	args := append(append([]string{}, cli[1:]...), "build", "--backend="+backend, "--list-inputs", dir)
	cmd := exec.Command(cli[0], args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("xo build --list-inputs %s: %v: %s", dir, err, strings.TrimSpace(stderr.String()))
	}
	inputs := strings.Fields(string(out))
	sort.Strings(inputs)
	// xo prints std's files as std/..., under the std tree it reads, and
	// the program's relative to the working directory
	stdParent := filepath.Dir(StdDir(cli[0]))
	h := sha256.New()
	fmt.Fprintf(h, "xo-golden-input 1\x00%s\x00%s/%s\x00%s\x00xo %s\x00%s\x00%s\x00", test, runtime.GOOS, runtime.GOARCH, backend, goldenInputs.xoHash, goldenInputs.tools, goldenInputs.env)
	for _, e := range extra {
		fmt.Fprintf(h, "%s\x00", e)
	}
	for _, name := range inputs {
		p := name
		// FILE.xo#derive (and #fails): what the compiler generates from
		// FILE, which the key holds with the compiler's hash; there is no
		// such file to read
		if i := strings.IndexByte(p, '#'); i > 0 {
			p = p[:i]
		}
		if strings.HasPrefix(p, "std/") {
			p = filepath.Join(stdParent, p)
		}
		if strings.HasSuffix(p, ".xo") {
			if b, err := os.ReadFile(p); err == nil {
				for _, m := range useCForeign.FindAllSubmatch(b, -1) {
					if _, err := os.Stat(filepath.Join(dir, string(m[1]))); err != nil {
						return "", fmt.Sprintf("%s uses C header %q from outside the golden's directory", p, m[1]), nil
					}
				}
			}
		}
		c, err := goldenInputs.contentHash(p)
		if err != nil {
			return "", "", err
		}
		fmt.Fprintf(h, "in %s %s\x00", filepath.ToSlash(name), c)
	}
	var files []string
	err = filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// .xo/ is xo's scratch (cbind output naming the dir's absolute
		// path), written by any build in the dir: its sources are the
		// dir's own files, hashed here, and the compiler, in xoHash
		if fi.IsDir() && p != dir && fi.Name() == ".xo" {
			return filepath.SkipDir
		}
		if fi.Mode().IsRegular() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return "", "", err
	}
	sort.Strings(files)
	for _, p := range files {
		c, err := fileHash(p)
		if err != nil {
			return "", "", err
		}
		rel, _ := filepath.Rel(dir, p)
		fmt.Fprintf(h, "dir %s %s\x00", filepath.ToSlash(rel), c)
	}
	return hex.EncodeToString(h.Sum(nil)), "", nil
}

var (
	passSHAOnce sync.Once
	passSHA     string
)

// goldenPassSHA is the commit a run records: $XO_GOLDEN_PASS_SHA, else the
// checkout's HEAD, with "+dirty" when the tree differs from it.
func goldenPassSHA() string {
	if s := os.Getenv("XO_GOLDEN_PASS_SHA"); s != "" {
		return s
	}
	passSHAOnce.Do(func() {
		out, err := exec.Command("git", "rev-parse", "--short=12", "HEAD").Output()
		if err != nil {
			passSHA = "unknown"
			return
		}
		passSHA = strings.TrimSpace(string(out))
		if exec.Command("git", "diff", "--quiet", "HEAD").Run() != nil {
			passSHA += "+dirty"
		}
	})
	return passSHA
}

var (
	passRunOnce sync.Once
	passRun     string
)

// goldenPassRun names this run: $XO_GOLDEN_PASS_RUN (gate.sh sets the
// gate's or tier's name), else the host, process and start time.
func goldenPassRun() string {
	if r := os.Getenv("XO_GOLDEN_PASS_RUN"); r != "" {
		return r
	}
	passRunOnce.Do(func() {
		h, _ := os.Hostname()
		passRun = fmt.Sprintf("%s-%d-%s", h, os.Getpid(), time.Now().UTC().Format("20060102T150405Z"))
	})
	return passRun
}

// CheckInputs is called by a golden subtest before its build. It returns
// a message for t.Skip when the inputs are those of the run that passed
// the subtest last (a cached pass), else "" with the input key, which the
// subtest hands to Check after its build so the result records both keys.
// A nil GoldenPass, XO_GOLDEN_NOCACHE=1, or a key that cannot be made
// builds the golden.
func (p *GoldenPass) CheckInputs(t testing.TB, dir, backend string, extra ...string) (skip, input string) {
	if p == nil || os.Getenv("XO_GOLDEN_NOCACHE") == "1" {
		return "", ""
	}
	key, why, err := GoldenInputKey(t.Name(), dir, backend, extra...)
	if err != nil {
		t.Logf("golden pass: no input key (%v): it builds", err)
		return "", ""
	}
	if why != "" {
		t.Logf("golden pass: not input keyed: %s", why)
		return "", ""
	}
	if e, ok := p.prev[t.Name()]; ok && p.skip && e.Input == key {
		p.record(PassRecord{Test: t.Name(), Key: e.Key, Input: key, Result: "cached", RunMS: e.RunMS, Run: e.Run, SHA: e.SHA})
		return fmt.Sprintf("cached pass: inputs identical to run %s at %s, which passed it (XO_GOLDEN_NOCACHE=1 builds and runs it)", e.Run, e.SHA), key
	}
	return "", key
}
