package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestFeCacheStdEditDuringBuild (task #1810): a std file edited while a
// build runs, after its check read std and before the front end cache's
// keys hashed std's interfaces (a rebase or checkout under a running
// build), must not leave entries of bodies lowered against the old std
// under the new std's key. std/binary.get_u64_be gains a defaulted
// parameter between the check and the keys of one build
// (XO_FE_STD_SWAP); std/cbor's calls of it were lowered with 2
// arguments. The next build, of the edited std, replayed them under the
// new key and failed XO1510 ("call of binary.get_u64_be with 2 arguments
// for 3 parameters"), as golden grpc_connect's build did with std/log's
// `uses caller` on 2026-12-08.
func TestFeCacheStdEditDuringBuild(t *testing.T) {
	skipWholeTier(t)
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds a program four times")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-festdedit-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	std := filepath.Join(work, "std")
	if out, err := exec.Command("cp", "-R", filepath.Join(root, "std"), std).CombinedOutput(); err != nil {
		t.Fatalf("copy std: %v\n%s", err, out)
	}
	bin := filepath.Join(std, "binary.xo")
	orig, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	const from = "pub fn get_u64_be(b: Bytes, at: Int) -> Int { swap64(get_u64_le(b, at)) }"
	if strings.Count(string(orig), from) != 1 {
		t.Fatalf("binary.xo: want one %q", from)
	}
	edited := filepath.Join(work, "binary-edited.xo")
	if err := os.WriteFile(edited, []byte(strings.Replace(string(orig), from, "pub fn get_u64_be(b: Bytes, at: Int, add: Int = 0) -> Int { swap64(get_u64_le(b, at)) + add }", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `use std/cbor

fn main(os: Os) ! {
  match cbor.decode(b"\x1b\x00\x00\x01\x00\x00\x00\x00\x00") {
    Ok(v) => match cbor.encode(v) {
      Ok(e) => os.stdio.println("cbor ${e.to_hex()}")
      Err(e) => os.stdio.println("cbor enc err ${e.display()}")
    }
    Err(e) => os.stdio.println("cbor dec err ${e.display()}")
  }
}
`
	if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	// the whole program (no std variant), so std's bodies go through the
	// front end cache
	env := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_CACHE_HOME="+filepath.Join(work, "home"), "XO_BIN_CACHE=off", "XO_SEPCOMP_BG=0")
	build := func(name string, extra ...string) (string, error) {
		t.Helper()
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "--phase-times", "-o", filepath.Join(work, name), "."))
		cmd.Dir = prog
		cmd.Env = append(append([]string{}, env...), extra...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if log, err := build("p1"); err != nil {
		t.Fatalf("the first build: %v\n%s", err, log)
	}
	// the edit lands after this build's check read binary.xo
	if log, err := build("p2", "XO_FE_STD_SWAP="+edited+"="+bin); err != nil {
		t.Fatalf("the build the edit lands in: %v\n%s", err, log)
	}
	if b, _ := os.ReadFile(bin); !strings.Contains(string(b), "add: Int = 0") {
		t.Fatalf("XO_FE_STD_SWAP did not write the edited binary.xo")
	}
	log, err := build("p3")
	if err != nil || strings.Contains(log, "XO1510") {
		t.Fatalf("the build of the edited std: %v (want no XO1510: a body lowered against the old std replayed under the new std's key)\n%s", err, log)
	}
	out, err := exec.Command(filepath.Join(work, "p3")).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "cbor 1b0000010000000000" {
		t.Fatalf("run: %v, got %q, want \"cbor 1b0000010000000000\"", err, out)
	}
}
