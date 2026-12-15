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
		code := rvCmpText(t, xo, root, tmp, uses)
		return countLiT6Slt(code)
	}
	one, three := pairs(1), pairs(3)
	if three != one {
		t.Fatalf("riscv64 .text has %d li t6 / slt pairs with each compare once, %d with three times: a compare with a small immediate went through t6", one, three)
	}
}

// TestRiscv64SelectNoMoveT6: a csel blends v ^ y in t6 and writes its
// destination last, so no `mv t6, y` then `xor d, v, t6` pair is left
// in a program of selects (task #2218: the blend was 5 instructions with
// the move, 4 without).
func TestRiscv64SelectNoMoveT6(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	code := rvCmpText(t, xo, root, t.TempDir(), 3)
	// mv t6, rs: c.mv (op 10, funct4 1000, rd 31, rs2 not 0) or addi
	// t6, rs, 0; then xor rd, rs1, t6 (opcode 0110011, funct3 100,
	// funct7 0, rs2 31)
	n := 0
	mvT6 := false
	for i := 0; i+1 < len(code); {
		h := uint32(code[i]) | uint32(code[i+1])<<8
		if h&3 != 3 {
			mvT6 = h&3 == 2 && h>>12 == 8 && (h>>7)&31 == 31 && (h>>2)&31 != 0
			i += 2
			continue
		}
		if i+4 > len(code) {
			break
		}
		w := h | uint32(code[i+2])<<16 | uint32(code[i+3])<<24
		if mvT6 && w&0x7f == 0x33 && (w>>12)&7 == 4 && w>>25 == 0 && (w>>20)&31 == 31 {
			n++
		}
		mvT6 = w&0x7f == 0x13 && (w>>12)&7 == 0 && (w>>7)&31 == 31 && w>>20 == 0
		i += 4
	}
	if n != 0 {
		t.Fatalf("riscv64 .text has %d mv t6 / xor of t6 pairs: a select moved y into t6 before its blend", n)
	}
}

// rvCmpText builds cmpProg(uses) for linux/riscv64 and returns its .text.
func rvCmpText(t *testing.T, xo, root, tmp string, uses int) []byte {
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
	return code
}

// countLiT6Slt counts `li t6, imm` then slt or sltu of t6 in code.
func countLiT6Slt(code []byte) int {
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

// TestRiscv64NoJumpOverDeadJump: the riscv64 emitter writes only the
// blocks reached past the ones that only jump (G.reached_order, as
// arm64's), so a branch's fall-through is not `j L` over a dead `j X`
// left by a forwarding block (1000 of them in a small program's std code
// before, 3 after; task #2218).
func TestRiscv64NoJumpOverDeadJump(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	code := rvCmpText(t, xo, root, t.TempDir(), 1)
	// decode the length and jump target of each instruction: c.j (op 01,
	// funct3 101) or jal x0
	type ins struct {
		at, size int
		jump     bool
		target   int
	}
	var all []ins
	for i := 0; i+1 < len(code); {
		h := uint32(code[i]) | uint32(code[i+1])<<8
		if h&3 != 3 {
			in := ins{at: i, size: 2}
			if h&3 == 1 && h>>13 == 5 {
				// c.j offset[11|4|9:8|10|6|7|3:1|5]
				b := func(n uint32) uint32 { return (h >> n) & 1 }
				off := b(12)<<11 | b(11)<<4 | b(10)<<9 | b(9)<<8 | b(8)<<10 | b(7)<<6 | b(6)<<7 | b(5)<<3 | b(4)<<2 | b(3)<<1 | b(2)<<5
				o := int(off)
				if off&0x800 != 0 {
					o -= 0x1000
				}
				in.jump, in.target = true, i+o
			}
			all = append(all, in)
			i += 2
			continue
		}
		if i+4 > len(code) {
			break
		}
		w := h | uint32(code[i+2])<<16 | uint32(code[i+3])<<24
		in := ins{at: i, size: 4}
		if w&0x7f == 0x6f && (w>>7)&31 == 0 {
			// jal x0, imm[20|10:1|11|19:12]
			off := (w>>31)<<20 | ((w>>21)&0x3ff)<<1 | ((w>>20)&1)<<11 | ((w>>12)&0xff)<<12
			o := int(off)
			if off&0x100000 != 0 {
				o -= 0x200000
			}
			in.jump, in.target = true, i+o
		}
		all = append(all, in)
		i += 4
	}
	n := 0
	for k := 0; k+2 < len(all); k++ {
		if all[k].jump && all[k+1].jump && all[k].target == all[k+2].at {
			n++
		}
	}
	if n > 20 {
		t.Fatalf("riscv64 .text has %d jumps over a single dead jump: a forwarding block was emitted between a branch and its fall-through", n)
	}
}
