package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestLLVMFailedLinkRemovesWorkDir: an LLVM build whose clang fails on the
// program's IR leaves no private work directory (llvm-w-HEX, an 80 MB
// prog.ll for a large program) in the build directory. Before task #1303
// a failed clang or link left it, and an offload host held 991 of them
// (23 GB) in an hour on 2026-12-04.
func TestLLVMFailedLinkRemovesWorkDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the wrapper is a shell script")
	}
	real := os.Getenv("XO_CLANG")
	if real == "" {
		p, err := exec.LookPath("clang")
		if err != nil {
			t.Skip("clang not found")
		}
		real = p
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls.txt")
	wrap := filepath.Join(dir, "clang")
	// the real clang for every step but the one given the program's IR
	script := "#!/bin/sh\nfor a in \"$@\"; do\n  case \"$a\" in\n    *.ll) echo ll >>'" + calls + "'; echo 'clang: error: forced failure (test)' >&2; exit 1;;\n  esac\ndone\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	prog := filepath.Join(dir, "p")
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bdir := filepath.Join(dir, "build")
	setenv(t, "XO_BUILD_DIR", bdir)
	setenv(t, "XO_CLANG", wrap)
	setenv(t, "XO_BIN_CACHE", "off")
	setenv(t, "XO_BACKEND_CACHE", "off")
	setenv(t, "XO_KEEP_ASM", "")
	var out bytes.Buffer
	if code := run(t, []string{"build", "--backend=llvm", "-o", filepath.Join(dir, "out"), prog}, &out, &out); code == 0 {
		t.Fatalf("xo build with a failing clang exited 0:\n%s", out.String())
	}
	if data, _ := os.ReadFile(calls); !bytes.Contains(data, []byte("ll")) {
		t.Fatalf("the build failed before clang was given the IR, so the case is not covered:\n%s", out.String())
	}
	var left []string
	filepath.WalkDir(bdir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && strings.HasPrefix(d.Name(), "llvm") && strings.Contains(d.Name(), "-w-") {
			left = append(left, p)
		}
		return nil
	})
	if len(left) > 0 {
		t.Fatalf("a failed clang left its work directories: %q\n%s", left, out.String())
	}
}
