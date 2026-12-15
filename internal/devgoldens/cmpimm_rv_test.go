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

// cmpProg picks between values by compares of its argument with small
// constants, each compare written `uses` times (distinct constants, so
// none is shared): every one is a 64 bit compare with an immediate a
// select reads.
func cmpProg(uses int) string {
	var b strings.Builder
	b.WriteString("fn pick(x: Int, y: Int) -> Int {\n  var s = 0\n")
	for k := 0; k < uses; k++ {
		fmt.Fprintf(&b, "  s += if x < %d { y } else { x }\n", 100+k)
		fmt.Fprintf(&b, "  s += if x > %d { 3 } else { 4 }\n", 18+k)
		fmt.Fprintf(&b, "  s += if x == %d { y } else { s }\n", 7+k)
	}
	b.WriteString("  s\n}\n\nfn main(os: Os) {\n  let n = os.env.args().len()\n  os.stdio.println(\"${pick(n * 31, n + 5)}\")\n}\n")
	return b.String()
}

// TestRiscv64CmpImmNoT6: on linux/riscv64 a 64 bit compare with an
// immediate of 12 bits sets its condition with slti, sltiu or addi (and
// seqz or snez), so a program with three times the compares has as many
// `li t6, imm` then `slt`/`sltu` of t6 pairs as one with each once. Before,
// rv.xo put every immediate in t6 first (num.layout's `li t6, 100; slt`
// pairs in bench/perf text float_fmt, task #2218).
func TestRiscv64CmpImmNoT6(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	pairs := func(uses int) int {
		t.Helper()
		name := fmt.Sprintf("cmp%d", uses)
		dir := filepath.Join(tmp, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(cmpProg(uses)), 0o644); err != nil {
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
		// RV64GC: a 32 bit instruction's low two bits are 11, else 16
		// bits. li t6, imm is addi x31, x0, imm (opcode 0010011, funct3
		// 0) or c.li x31 (op 01, funct3 010, rd bits 11:7); slt and sltu
		// are opcode 0110011, funct3 010 or 011, funct7 0.
		n := 0
		liT6 := false
		for i := 0; i+1 < len(code); {
			h := uint32(code[i]) | uint32(code[i+1])<<8
			if h&3 != 3 {
				liT6 = h&3 == 1 && h>>13 == 2 && (h>>7)&31 == 31
				i += 2
				continue
			}
			if i+4 > len(code) {
				break
			}
			w := h | uint32(code[i+2])<<16 | uint32(code[i+3])<<24
			rd, f3, rs1, rs2, f7 := (w>>7)&31, (w>>12)&7, (w>>15)&31, (w>>20)&31, w>>25
			if liT6 && w&0x7f == 0x33 && (f3 == 2 || f3 == 3) && f7 == 0 && (rs1 == 31 || rs2 == 31) {
				n++
			}
			liT6 = w&0x7f == 0x13 && f3 == 0 && rd == 31 && rs1 == 0
			i += 4
		}
		return n
	}
	one, three := pairs(1), pairs(3)
	if three != one {
		t.Fatalf("riscv64 .text has %d li t6 / slt pairs with each compare once, %d with three times: a compare with a small immediate went through t6", one, three)
	}
}
