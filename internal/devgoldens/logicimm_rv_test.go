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
		code := rvText(t, xo, root, tmp, fmt.Sprintf("mask%d", uses), maskProg(uses))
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

// rvText builds src for linux/riscv64 with the native backend and
// returns its .text.
func rvText(t *testing.T, xo, root, tmp, name, src string) []byte {
	t.Helper()
	dir := filepath.Join(tmp, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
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
	return code
}

// constProg multiplies by 10007 `uses` times with no loop to hoist it
// out of, each use after an if's join: a block the first use's block
// dominates.
func constProg(uses int) string {
	var b strings.Builder
	b.WriteString("fn mix(x: Int) -> Int {\n  var s = 0\n")
	for k := 0; k < uses; k++ {
		fmt.Fprintf(&b, "  if x > %d {\n    s += 1\n  }\n  s += (x >> %d) * 10007\n", k+3, k)
	}
	b.WriteString("  s\n}\n\nfn main(os: Os) {\n  os.stdio.println(\"${mix(os.env.args().len() + 100)}\")\n}\n")
	return b.String()
}

// TestRiscv64ConstAcrossBlocks: on linux/riscv64 a constant two
// instructions make (10007 is lui 2 and addi) is kept in a register for
// the blocks its block dominates, so a function using it three times,
// each use in its own block, makes it as often as one using it once. Before,
// a block took over only constants outside +-65536 from its dominator
// (arm64's one movz), and riscv64 made 10007 again in each block:
// num.layout's inlined digit splits (10000, 100, 10), part of bench/perf
// text float_fmt's gap to LLVM (task #2218).
func TestRiscv64ConstAcrossBlocks(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	// lui rd, 2 (opcode 0110111) or c.lui rd, 2 (funct3 011, op 01)
	luis := func(uses int) int {
		t.Helper()
		code := rvText(t, xo, root, tmp, fmt.Sprintf("const%d", uses), constProg(uses))
		n := 0
		for i := 0; i+1 < len(code); {
			h := uint32(code[i]) | uint32(code[i+1])<<8
			if h&3 != 3 {
				rd := (h >> 7) & 31
				if h&0xe003 == 0x6001 && rd != 0 && rd != 2 && ((h>>12)&1)<<5|(h>>2)&31 == 2 {
					n++
				}
				i += 2
				continue
			}
			if i+4 <= len(code) {
				w := h | uint32(code[i+2])<<16 | uint32(code[i+3])<<24
				if w&0x7f == 0x37 && w>>12 == 2 {
					n++
				}
			}
			i += 4
		}
		return n
	}
	one, three := luis(1), luis(3)
	if three != one {
		t.Fatalf("riscv64 .text has %d lui of 2 with 10007 used once, %d used three times: the constant was made again in a dominated block", one, three)
	}
}
