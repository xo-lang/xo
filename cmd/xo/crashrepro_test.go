package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
)

// TestClangNoCrashReproducer (#1092): every clang call xo makes to compile
// or link passes -fno-crash-diagnostics. Without it a clang that crashed or
// was stopped by a signal wrote a crash reproducer to /tmp (a copy of xo's
// IR, /tmp/prog-XXXXXX.ll of 60 to 90 MB, and a .sh) that nothing removed:
// 316 of them took 21 GB on offload host 2 from 2026-11-15 to 11-30. A
// wrapper clang records each call's arguments and runs the real clang.
func TestClangNoCrashReproducer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the wrapper clang is a shell script")
	}
	real := os.Getenv("XO_CLANG")
	if real == "" {
		p, err := exec.LookPath("clang")
		if err != nil {
			t.Skip("no clang")
		}
		real = p
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls.txt")
	wrap := filepath.Join(dir, "clang")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >>'" + calls + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	prog := filepath.Join(dir, "p")
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "xo.mod"), []byte("module example.com/p\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, be := range []string{"llvm", "arm64"} {
		if be == "arm64" && runtime.GOARCH != "arm64" {
			continue
		}
		os.Remove(calls)
		cmd := testtmp.Guard(exec.Command(xoBin(t), "build", "--backend="+be, "-o", filepath.Join(dir, "out-"+be), "."))
		cmd.Dir = prog
		// the backend cache off: a cached build would call no clang
		cmd.Env = append(os.Environ(), "XO_CLANG="+wrap, "XO_BACKEND_CACHE=off")
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s: xo build: %v\n%s", be, err, out.String())
		}
		data, _ := os.ReadFile(calls)
		n := 0
		for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if l == "" || strings.HasPrefix(l, "--version") || strings.HasPrefix(l, "-print-") || strings.HasPrefix(l, "-dumpversion") || strings.HasPrefix(l, "-### ") {
				// probes that compile nothing
				continue
			}
			n++
			if !strings.Contains(" "+l+" ", " -fno-crash-diagnostics ") {
				t.Errorf("%s: a clang call without -fno-crash-diagnostics: %.300s", be, l)
			}
		}
		// the arm64 backend calls no clang for a pure Xo program on darwin
		if n == 0 && be == "llvm" {
			t.Errorf("%s: xo build made no clang compile or link call through XO_CLANG (calls: %q)", be, data)
		}
	}
}
