package devgoldens

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestRiscv64SelectNoSelfXor: a riscv64 select blends d = y ^ ((v ^ y) &
// mask); done in place in d, it is right only when d and y are different
// registers. rv.xo's templates name operands ($d0, $u2) that the allocator
// fills, and it may give d and y one register: the in-place blend then
// ends in `xor d, d, d`, always 0. heapos.cut_for, in every program, had
// two such selects and looped (bench/perf text float_fmt under
// qemu-riscv64, task #2218), so a whole program's .text holding no xor of
// a register with itself (not zero) is the guard. The compiler zeroes a
// register with li or mv, never by xor.
func TestRiscv64SelectNoSelfXor(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "p")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := "fn main(os: Os) {\n  var xs: List[Str] = []\n  for i in 0..os.env.args().len() + 1000 {\n    xs.push(\"${i * 7}\")\n  }\n  os.stdio.println(\"${xs.len()}\")\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "p.bin")
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=riscv64", "--targets=linux/riscv64", "-o", out, "."))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"),
		"XO_BUILD_DIR="+filepath.Join(tmp, "build"), "XO_CACHE_HOME="+filepath.Join(tmp, "cache"),
		"XO_BACKEND_CACHE=off", "XO_BIN_CACHE=off", "XO_BACKEND_CACHE_DIR="+filepath.Join(tmp, "bc"))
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
	// RV64GC: a 32 bit instruction's low two bits are 11, else it is 16
	// bits. xor is R-type: opcode 0110011, funct3 100, funct7 0; c.xor is
	// CA: op 01, bits 6:5 01, funct6 100011, rd'/rs1' bits 9:7, rs2' 4:2.
	var bad []int
	for i := 0; i+1 < len(code); {
		h := uint32(code[i]) | uint32(code[i+1])<<8
		if h&3 != 3 {
			if h&3 == 1 && (h>>10)&0x3f == 0x23 && (h>>5)&3 == 1 && (h>>7)&7 == (h>>2)&7 {
				bad = append(bad, i)
			}
			i += 2
			continue
		}
		if i+4 > len(code) {
			break
		}
		w := h | uint32(code[i+2])<<16 | uint32(code[i+3])<<24
		rd, f3, rs1, rs2, f7 := (w>>7)&31, (w>>12)&7, (w>>15)&31, (w>>20)&31, w>>25
		if w&0x7f == 0x33 && f3 == 4 && f7 == 0 && rd != 0 && rd == rs1 && rd == rs2 {
			bad = append(bad, i)
		}
		i += 4
	}
	if len(bad) > 0 {
		t.Fatalf("riscv64 .text has %d xors of a register with itself (a select blended in place with d and y one register), first at .text+%#x", len(bad), bad[0])
	}
}
