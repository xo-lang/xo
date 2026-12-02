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

// TestLTOLinkJobs (#1100): the link of a split LLVM build with thin LTO
// runs at most XO_LLVM_JOBS ThinLTO backends. With -flto=thin each
// module's clang writes bitcode and the link does all the code generation,
// one backend a physical core by default: the LLVM build of xo linked at
// 23.8 GB on host 3 (20 cores) and was OOM-killed at about 21 GB on the
// 24 GB host 2 at every revision (#1096), while each compile stayed under
// 0.9 GB. A wrapper clang records each call; the link call (the one with
// -flto=thin that compiles nothing) must carry -plugin-opt=jobs=N on an
// ELF target.
func TestLTOLinkJobs(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "freebsd" {
		t.Skip("ld64 (darwin) and lld-link keep their own LTO job defaults here; the flag is for ELF linkers")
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
	bin := filepath.Join(dir, "out")
	cmd := testtmp.Guard(exec.Command(xoBin(t), "build", "--backend=llvm", "-o", bin, "."))
	cmd.Dir = prog
	// two modules with thin LTO and two jobs; the caches off, or a cached
	// build would link nothing
	cmd.Env = append(os.Environ(), "XO_CLANG="+wrap, "XO_BACKEND_CACHE=off", "XO_BIN_CACHE=off",
		"XO_LLVM_SPLIT=2", "XO_LLVM_LTO=thin", "XO_LLVM_JOBS=2", "XO_LLVM_OPT=O1")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("xo build: %v\n%s", err, out.String())
	}
	data, _ := os.ReadFile(calls)
	links := 0
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		f := " " + l + " "
		if !strings.Contains(f, " -flto=thin ") || strings.Contains(f, " -c ") || strings.Contains(f, " -S ") {
			continue
		}
		links++
		if !strings.Contains(f, " -Wl,-plugin-opt=jobs=2 ") {
			t.Errorf("the thin LTO link has no -Wl,-plugin-opt=jobs=2 (XO_LLVM_JOBS=2): %.400s", l)
		}
	}
	if links == 0 {
		t.Errorf("no thin LTO link call through XO_CLANG (calls: %.600q)", data)
	}
	if b, err := exec.Command(bin).Output(); err != nil || string(b) != "hi\n" {
		t.Errorf("the linked program: %q, %v", b, err)
	}
}
