package devgoldens

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestXoTestRiscv64RunsBinary runs `xo test --backend=riscv64` on a std
// module with XO_TEST_EXEC naming a fake runner that records the binary
// it is given: the runner must be called with a linked linux/riscv64 ELF
// file. The riscv64 build wrote its program only to -o's path, and xo
// test passes none, so every module stopped at "linked N bytes; -o names
// the file" before a test ran (task #2180: 181 of 181 std modules failed
// under qemu).
func TestXoTestRiscv64RunsBinary(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	rec := filepath.Join(tmp, "ran.txt")
	runner := filepath.Join(tmp, "runner.sh")
	// the binary is the last word; one line per call, then no test output
	script := "#!/bin/sh\nfor a; do last=$a; done\necho \"$last\" >> " + rec + "\nexit 1\n"
	if err := os.WriteFile(runner, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=riscv64", "--targets=linux/riscv64", "--std-module=adler32"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root,
		"XO_TEST_EXEC="+runner,
		"XO_BUILD_DIR="+filepath.Join(tmp, "build"), "XO_CACHE_HOME="+filepath.Join(tmp, "cache"),
		"XO_BACKEND_CACHE=off", "XO_BACKEND_CACHE_DIR="+filepath.Join(tmp, "bc"))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	// the fake runner fails each test: only that it ran is checked
	_ = cmd.Run()
	b, err := os.ReadFile(rec)
	if err != nil {
		t.Fatalf("XO_TEST_EXEC never ran: %v\n%s", err, out.String())
	}
	bin := strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)[0]
	exe, err := os.ReadFile(bin)
	if err != nil {
		t.Fatalf("the runner's binary %q: %v\n%s", bin, err, out.String())
	}
	// ELF, e_machine 243 (EM_RISCV)
	if len(exe) < 20 || string(exe[:4]) != "\x7fELF" || binary.LittleEndian.Uint16(exe[18:20]) != 243 {
		t.Fatalf("%s is not a riscv64 ELF file (%d bytes)", bin, len(exe))
	}
}
