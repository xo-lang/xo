package llvm_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestNolibcProbeFailsBeforeCompile (task #801): a Linux build with no C
// library whose clang adds an object calling malloc to each link (as
// scripts/goldsel/trace.sh's wrapper adds cov.o) fails with XO1521,
// naming the object and the symbol, before the compile: the wrapper sees
// no IR compile. Before the probe the build compiled the whole program
// and failed in the linker (task #678 lost an 18 minute build so).
func TestNolibcProbeFailsBeforeCompile(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("a link with no C library is Linux's (decision 0206)")
	}
	clang, err := xotool.Clang()
	if err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	w := t.TempDir()
	if err := os.WriteFile(filepath.Join(w, "extra.c"), []byte("void *malloc(unsigned long);\nvoid *extra_alloc(void) { return malloc(16); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	obj := filepath.Join(w, "extra.o")
	if out, err := exec.Command(clang, "-c", "-O1", "-fPIC", "-o", obj, filepath.Join(w, "extra.c")).CombinedOutput(); err != nil {
		t.Fatalf("clang -c: %v\n%s", err, out)
	}
	logf := filepath.Join(w, "calls.log")
	wrap := filepath.Join(w, "cc.sh")
	script := "#!/bin/bash\nir=0; link=1\nfor a in \"$@\"; do\n  case \"$a\" in *.ll|*.bc) ir=1 ;; -c|-S|-E|-emit-llvm|-M|-MM|--version|-v|-print-*|-###) link=0 ;; esac\ndone\necho \"ir=$ir link=$link\" >> " + logf + "\nextra=()\n[ $link = 1 ] && [ $# -gt 0 ] && extra+=(" + obj + ")\nexec " + clang + " \"$@\" \"${extra[@]}\"\n"
	if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(w, "prog")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t0 := time.Now()
	res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendLLVM, Env: []string{"XO_CLANG=" + wrap, "XO_NOLIBC=1"}})
	took := time.Since(t0)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("failed after %v", took)
	if !res.Failed {
		t.Fatalf("the build passed, want XO1521; output:\n%s", res.Output)
	}
	for _, want := range []string{"XO1521", "malloc", obj} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("the output lacks %q:\n%s", want, res.Output)
		}
	}
	calls, _ := os.ReadFile(logf)
	if strings.Contains(string(calls), "ir=1") {
		t.Errorf("the build compiled the program's IR before failing (clang calls:\n%s)", calls)
	}
}
