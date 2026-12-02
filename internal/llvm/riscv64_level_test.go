package llvm

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestRiscv64Level checks decision 0779's XO_RISCV64 on a host with the
// riscv64 test toolchain (scripts/riscv64-toolchain.sh; XO_RISCV64_TOOLS,
// default /work/riscv64): rva22u64 code carries +zba,+zbb, the binaries
// of the two levels differ (no cache entry is shared), and the rva22u64
// binary's start check exits 2 on a CPU without Zba and Zbb under qemu
// while it runs on qemu's rva22u64 CPU. Skipped elsewhere.
func TestRiscv64Level(t *testing.T) {
	tools := os.Getenv("XO_RISCV64_TOOLS")
	if tools == "" {
		tools = "/work/riscv64"
	}
	qemu := filepath.Join(tools, "qemu/usr/bin/qemu-riscv64")
	sysroot := filepath.Join(tools, "sysroot")
	if _, err := os.Stat(qemu); err != nil {
		t.Skipf("no riscv64 toolchain at %s (scripts/riscv64-toolchain.sh)", tools)
	}
	dir := filepath.Join("testdata", "riscv64_level")
	for _, nolibc := range []string{"1", "0"} {
		t.Run("nolibc="+nolibc, func(t *testing.T) {
			riscv64Level(t, dir, qemu, sysroot, nolibc)
		})
	}
}

// riscv64Level is TestRiscv64Level for one XO_NOLIBC: Xo's own _start
// (1, Linux's default) or the C library's, with the check in
// .preinit_array (0).
func riscv64Level(t *testing.T, dir, qemu, sysroot, nolibc string) {
	env := func(level string) []string {
		return []string{"XO_LINUXSYSROOT=" + sysroot, "XO_RISCV64=" + level, "XO_NOLIBC=" + nolibc}
	}
	for _, c := range []struct {
		level string
		zbb   bool
	}{{"rva20u64", false}, {"rva22u64", true}} {
		ir, err := xotool.AsmEnv(dir, xotool.BackendLLVM, "linux/riscv64", env(c.level))
		if err != nil {
			t.Fatalf("%s: xo asm: %v\n%s", c.level, err, ir)
		}
		if got := bytes.Contains(ir, []byte("+zbb")); got != c.zbb {
			t.Errorf("%s: +zbb in the target features = %v, want %v", c.level, got, c.zbb)
		}
		if got := bytes.Contains(ir, []byte("li a7, 258")); got != c.zbb {
			t.Errorf("%s: the start check (riscv_hwprobe) in the entry = %v, want %v", c.level, got, c.zbb)
		}
	}

	bins := map[string]string{}
	for _, level := range []string{"rva20u64", "rva22u64"} {
		res, err := xotool.Build([]string{dir}, xotool.Options{
			Backend: xotool.BackendLLVM,
			Targets: "linux/riscv64",
			Out:     filepath.Join(t.TempDir(), "prog"),
			Env:     env(level),
		})
		if err != nil || res.Failed {
			t.Fatalf("%s: build: %v\n%s", level, err, res.Output)
		}
		for _, b := range res.Binaries {
			bins[level] = b
		}
	}
	b20, err := os.ReadFile(bins["rva20u64"])
	if err != nil {
		t.Fatal(err)
	}
	b22, err := os.ReadFile(bins["rva22u64"])
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(b20, b22) {
		t.Fatalf("the rva20u64 and rva22u64 binaries are the same bytes: a cache key lacks the level")
	}

	run := func(cpu, bin string) (int, string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, qemu, "-cpu", cpu, "-L", sysroot, bin)
		out, err := cmd.CombinedOutput()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("qemu -cpu %s %s: %v", cpu, bin, err)
		}
		return code, string(out)
	}
	const bare = "rv64,zba=false,zbb=false"
	for _, c := range []struct {
		cpu, level string
		code       int
		out        string
	}{
		{bare, "rva20u64", 0, "ok\n"},
		{bare, "rva22u64", 2, "this program was built for XO_RISCV64=rva22u64; this CPU lacks Zba or Zbb\n"},
		{"rva22u64", "rva22u64", 0, "ok\n"},
		{"rva22u64", "rva20u64", 0, "ok\n"},
	} {
		code, out := run(c.cpu, bins[c.level])
		if code != c.code || !strings.Contains(out, c.out) {
			t.Errorf("-cpu %s, %s binary: exit %d, output %q; want exit %d, %q", c.cpu, c.level, code, out, c.code, c.out)
		}
	}
}
