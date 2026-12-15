package devgoldens

import (
	"bytes"
	"debug/elf"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// maskProg ands, ors and xors with three 64 bit masks in a loop, each
// used `uses` times: none fits riscv64's 12 bit andi, ori or xori, and
// each takes more instructions to build than rv_expand builds in place,
// so each is a constant pool load (auipc, ld).
func maskProg(uses int) string {
	var b strings.Builder
	b.WriteString("fn spread(xs: List[Int]) -> Int {\n  var s = 0\n  for x in xs {\n")
	for k := 0; k < uses; k++ {
		fmt.Fprintf(&b, "    s += ((x >> %d) & 0x00FF00FF00FF00FF) ^ ((x >> %d) | 0x3030303030303030) ^ ((x >> %d) & 0x0F0F0F0F0F0F0F0F)\n", k+1, k+2, k+3)
	}
	b.WriteString("  }\n  s\n}\n\nfn main(os: Os) {\n  var xs: List[Int] = []\n  for i in 0..os.env.args().len() + 100 {\n    xs.push(i * 12345)\n  }\n  os.stdio.println(\"${spread(xs)}\")\n}\n")
	return b.String()
}

// TestRiscv64LogicImmInRegister: on linux/riscv64 a logical operation
// with a constant RISC-V cannot encode (andi, ori and xori take 12 bits
// signed) takes it from a register the allocator keeps, so a program
// using each of three masks three times has as many constant pool loads
// (auipc, ld) as one using each once. Before, isel chose arm64's logical immediate
// form, which rv.xo rebuilt in t6 at each use: six more auipc.
// num.layout's digit masks were a part of bench/perf text float_fmt's
// 1.18 times LLVM's instructions (task #2218).
func TestRiscv64LogicImmInRegister(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	auipcs := func(uses int) int {
		t.Helper()
		name := fmt.Sprintf("mask%d", uses)
		dir := filepath.Join(tmp, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(maskProg(uses)), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(tmp, name+".bin")
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=riscv64", "--targets=linux/riscv64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"),
			"XO_BUILD_DIR="+filepath.Join(tmp, "build-"+name), "XO_CACHE_HOME="+filepath.Join(tmp, "cache-"+name),
			"XO_BACKEND_CACHE=off", "XO_BIN_CACHE=off", "XO_BACKEND_CACHE_DIR="+filepath.Join(tmp, "bc-"+name))
		var log bytes.Buffer
		cmd.Stdout = &log
		cmd.Stderr = &log
		if err := cmd.Run(); err != nil {
			t.Fatalf("xo build: %v\n%s", err, log.String())
		}
		f, err := elf.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		s := f.Section(".text")
		if s == nil {
			t.Fatalf("%s has no .text", out)
		}
		code, err := s.Data()
		if err != nil {
			t.Fatal(err)
		}
		// A pool load is an auipc (major opcode 0010111) followed by an
		// ld (opcode 0000011, funct3 011); an auipc and an addi is an
		// address (a fault site's message, one per checked add). RV64GC:
		// a 32 bit instruction's low two bits are 11, else it is 16
		// bits. Data in .text can misalign the walk, but the same runtime
		// is in both builds.
		word := func(i int) uint32 {
			return uint32(code[i]) | uint32(code[i+1])<<8 | uint32(code[i+2])<<16 | uint32(code[i+3])<<24
		}
		n := 0
		for i := 0; i+1 < len(code); {
			if code[i]&3 != 3 {
				i += 2
				continue
			}
			if i+8 <= len(code) && word(i)&0x7f == 0x17 {
				if next := word(i + 4); next&0x7f == 0x03 && (next>>12)&7 == 3 {
					n++
				}
			}
			i += 4
		}
		return n
	}
	one, three := auipcs(1), auipcs(3)
	if three != one {
		t.Fatalf("riscv64 .text has %d pool loads with each mask used once, %d used three times: a mask was loaded again at a use", one, three)
	}
}
