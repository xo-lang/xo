package main

import (
	"bytes"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// TestUseCLinksWithOwnLinker: a linux program with a `use c` source links
// with Xo's ELF linker (task #1572): its C compiled by cc into an object,
// the link dynamic against glibc ("phase link", no "phase cc"), and the C
// runs. cc's link cost about 94 ms of a test edit on the linux/arm64 host,
// and a program it linked built the whole program, since cc cannot read
// std's store. XO_C_OWN_LD=0 keeps cc's link.
func TestUseCLinksWithOwnLinker(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Xo's ELF linker links `use c` on linux (darwin: task #1572's next stage)")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("no cc")
	}
	if _, err := exec.LookPath("clang"); err != nil && os.Getenv("XO_CLANG") == "" {
		t.Skip("clang not found (it binds the header)")
	}
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"tiny.h":  "int tiny_add(int a, int b);\nint tiny_count(void);\n",
		"tiny.c":  "#include <stdio.h>\n#include <string.h>\n#include \"tiny.h\"\nstatic int calls;\nint tiny_add(int a, int b) { char buf[32]; calls++; snprintf(buf, sizeof buf, \"%d\", a + b); return (int)strlen(buf) * 1000 + a + b; }\nint tiny_count(void) { return calls; }\n",
		"main.xo": "use c \"tiny.h\" link \"tiny.c\" uses none\n\nfn main(os: Os) {\n  let a = tiny.tiny_add(Int32(2), Int32(40))\n  let b = tiny.tiny_add(Int32(500), Int32(1))\n  os.stdio.println(\"${a} ${b} ${tiny.tiny_count()}\")\n}\n",
	})
	setenv(t, "XO_CBIND_DIR", "")
	// every run links (a cached binary has no link phase)
	setenv(t, "XO_BIN_CACHE", "off")
	chdir(t, dir)
	for _, tc := range []struct {
		own  string
		want string
	}{
		{"", "phase link "},
		{"0", "phase cc "},
	} {
		setenv(t, "XO_C_OWN_LD", tc.own)
		var out, errOut bytes.Buffer
		if code := run(t, []string{"run", "--phase-times", "."}, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "2042 3501 2" {
			t.Fatalf("XO_C_OWN_LD=%q xo run: exit %d, stdout %q, want \"2042 3501 2\"\n%s", tc.own, code, out.String(), errOut.String())
		}
		if !strings.Contains(errOut.String(), tc.want) {
			t.Errorf("XO_C_OWN_LD=%q: no %q line in the phases:\n%s", tc.own, tc.want, errOut.String())
		}
		if tc.own == "" && strings.Contains(errOut.String(), "phase cc ") {
			t.Errorf("the default linked with cc:\n%s", errOut.String())
		}
	}
}
