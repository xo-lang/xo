package main

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestUseCStartMatchesLibc: a linux `use c` program linked against glibc
// starts as a glibc program, never with the runtime's no-C-library start
// (nl_main_tp, which points the thread pointer at the runtime's own TLS
// block). Built against std's separate object (task #1572), such a
// program ran that start and then made its threads with glibc's
// pthread_create, which reads its thread data below the runtime's block:
// it faulted where that page was unmapped (linux 7.0, the 0.59.1 cut) and
// worked by luck elsewhere, so the test checks the binary, not a crash.
func TestUseCStartMatchesLibc(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the no-C-library start is linux's")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("no cc")
	}
	if _, err := exec.LookPath("clang"); err != nil && os.Getenv("XO_CLANG") == "" {
		t.Skip("clang not found (it binds the header)")
	}
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"tiny.h":  "int tiny_add(int a, int b);\n",
		"tiny.c":  "#include \"tiny.h\"\nint tiny_add(int a, int b) { return a + b; }\n",
		"main.xo": "use c \"tiny.h\" link \"tiny.c\" uses none\n\nfn main(os: Os) {\n  os.stdio.println(\"${tiny.tiny_add(Int32(2), Int32(40))}\")\n}\n",
	})
	setenv(t, "XO_CBIND_DIR", "")
	setenv(t, "XO_BIN_CACHE", "off")
	// std's variants: separate compilation's default, whatever a gate
	// exports (sepcompDefault)
	sepcompDefault(t)
	setenv(t, "XO_NOLIBC", "")
	setenv(t, "XO_C_OWN_LD", "")
	// std's variants built first, in a private cache (as bind_test's
	// allocator test): the faulty build was one against them
	setenv(t, "XO_CACHE_HOME", t.TempDir())
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	// the default variants and the C library's (task #1634)
	for _, args := range [][]string{{"--conc=0"}, {"--conc=1"}, {"--conc=0", "--libc"}, {"--conc=1", "--libc"}} {
		var out bytes.Buffer
		if code := run(t, append([]string{"dev", "stdcache"}, args...), &out, &out); code != 0 {
			t.Fatalf("xo dev stdcache %v: exit %d\n%s", args, code, out.String())
		}
	}
	chdir(t, dir)
	bin := filepath.Join(t.TempDir(), "prog")
	var out bytes.Buffer
	if code := run(t, []string{"build", "--phase-times", "-o", bin, "."}, &out, &out); code != 0 {
		t.Fatalf("xo build: exit %d\n%s", code, out.String())
	}
	// compiled separately, against the C library's variants (task #1634:
	// a78ca83a25's fix built every such program whole)
	if !strings.Contains(out.String(), "libc=1 reused") {
		t.Errorf("the build did not use std's C library variant (no \"libc=1 reused\" line):\n%s", out.String())
	}
	f, err := elf.Open(bin)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	libs, _ := f.ImportedLibraries()
	glibc := false
	for _, l := range libs {
		if strings.HasPrefix(l, "libc.so") {
			glibc = true
		}
	}
	if !glibc {
		t.Fatalf("the `use c` program does not link glibc (libraries %v)", libs)
	}
	syms, err := f.Symbols()
	if err != nil {
		t.Fatalf("no symbol table: %v", err)
	}
	for _, s := range syms {
		if strings.Contains(s.Name, "nl_main_tp") || strings.Contains(s.Name, "nl_start") {
			t.Fatalf("a glibc program has the no-C-library start (%s): its threads would run glibc's pthread_create under the runtime's thread pointer", s.Name)
		}
	}
	if o, err := exec.Command(bin).CombinedOutput(); err != nil || strings.TrimSpace(string(o)) != "42" {
		t.Fatalf("run: %v, output %q, want 42", err, o)
	}
}
