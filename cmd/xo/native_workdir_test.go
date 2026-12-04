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

// TestNativeFailedLinkRemovesWorkDir: a native backend build whose C
// compiler fails the link leaves no private work directory (w-HEX, the
// program's assembly and objects) in the build directory. Before task
// #1305 a failed link left it in the user cache, as build_llvm's
// llvm-w-HEX did before #1303.
func TestNativeFailedLinkRemovesWorkDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the wrapper is a shell script")
	}
	backend := map[string]string{"arm64": "arm64", "amd64": "amd64"}[runtime.GOARCH]
	if backend == "" {
		t.Skipf("no native backend for %s", runtime.GOARCH)
	}
	real := os.Getenv("XO_CC")
	if real == "" {
		for _, n := range []string{"cc", "clang", "gcc"} {
			if p, err := exec.LookPath(n); err == nil {
				real = p
				break
			}
		}
	}
	if real == "" {
		t.Skip("no C compiler")
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls.txt")
	wrap := filepath.Join(dir, "cc")
	// the real compiler for every step but the link: a -o whose output is
	// not an object file
	script := "#!/bin/sh\nprev=\nfor a in \"$@\"; do\n  if [ \"$prev\" = -o ]; then\n    case \"$a\" in\n      *.o|*.obj) ;;\n      *) echo link >>'" + calls + "'; echo 'cc: error: forced link failure (test)' >&2; exit 1;;\n    esac\n  fi\n  prev=$a\ndone\nexec '" + real + "' \"$@\"\n"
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
	setenv(t, "XO_CC", wrap)
	setenv(t, "XO_BIN_CACHE", "off")
	setenv(t, "XO_BACKEND_CACHE", "off")
	setenv(t, "XO_KEEP_ASM", "")
	var out bytes.Buffer
	if code := run(t, []string{"build", "--backend=" + backend, "--ld=cc", "-o", filepath.Join(dir, "out"), prog}, &out, &out); code == 0 {
		t.Fatalf("xo build with a failing link exited 0:\n%s", out.String())
	}
	if data, _ := os.ReadFile(calls); !bytes.Contains(data, []byte("link")) {
		t.Fatalf("the build failed before the link, so the case is not covered:\n%s", out.String())
	}
	var left []string
	filepath.WalkDir(bdir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && strings.HasPrefix(d.Name(), "w-") {
			left = append(left, p)
		}
		return nil
	})
	if len(left) > 0 {
		t.Fatalf("a failed link left its work directories: %q\n%s", left, out.String())
	}
}

// TestNativeFailedWriteRemovesWorkDir: a native backend build that cannot
// write a file it was asked for (--asm=PATH under a regular file, so
// write_or_fail exits) leaves no private work directory either. Before
// task #1308 write_or_fail, stage and win_rsrc_object exited without the
// cleanup #1305 gave build_native's own failures.
func TestNativeFailedWriteRemovesWorkDir(t *testing.T) {
	backend := map[string]string{"arm64": "arm64", "amd64": "amd64"}[runtime.GOARCH]
	if backend == "" {
		t.Skipf("no native backend for %s", runtime.GOARCH)
	}
	dir := t.TempDir()
	prog := filepath.Join(dir, "p")
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// a regular file where the assembly's directory should be
	block := filepath.Join(dir, "block")
	if err := os.WriteFile(block, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	bdir := filepath.Join(dir, "build")
	setenv(t, "XO_BUILD_DIR", bdir)
	setenv(t, "XO_BIN_CACHE", "off")
	setenv(t, "XO_BACKEND_CACHE", "off")
	setenv(t, "XO_KEEP_ASM", "")
	var out bytes.Buffer
	if code := run(t, []string{"build", "--backend=" + backend, "--asm=" + filepath.Join(block, "sub", "x.s"), "-o", filepath.Join(dir, "out"), prog}, &out, &out); code == 0 {
		t.Fatalf("xo build with an unwritable --asm path exited 0:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "x.s") {
		t.Fatalf("the build failed before the assembly write, so the case is not covered:\n%s", out.String())
	}
	var left []string
	filepath.WalkDir(bdir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && strings.HasPrefix(d.Name(), "w-") {
			left = append(left, p)
		}
		return nil
	})
	if len(left) > 0 {
		t.Fatalf("a failed write left its work directories: %q\n%s", left, out.String())
	}
}
