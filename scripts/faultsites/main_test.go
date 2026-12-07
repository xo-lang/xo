package main

import (
	"strings"
	"testing"
)

// A function with a landing pad raises through invoke: ADR 0793's first
// breakdown counted only call and read dwline.parse's 29 checks as 0.
func TestCountIRCountsInvoke(t *testing.T) {
	ir := `define internal i64 @"x.a.f"(i64 %v0) #1 {
entry:
  call void @xo_x_fault_raise_overflow(i64 %v0, i64 43, i64 1, ptr @s, i64 3, i64 5)
  ret i64 0
}
define internal { {}, i64 } @"x.a.g"(i64 %v0) #2 personality ptr @xo_x_personality {
entry:
  invoke void @xo_x_fault_raise_overflow(i64 %v0, i64 43, i64 1, ptr @s, i64 9, i64 5)
          to label %b1 unwind label %lp
b1:
  invoke void @xo_x_fault_raise_overflow(i64 %v0, i64 42, i64 1, ptr @s, i64 9, i64 7)
          to label %b2 unwind label %lp
b2:
  call void @xo_x_fault_raise_shl(i64 %v0, i64 64, ptr @s, i64 10, i64 3)
  ret { {}, i64 } zeroinitializer
}
declare void @xo_x_fault_raise_overflow(i64, i64, i64, ptr, i64, i64)
`
	c, err := CountIR(strings.NewReader(ir), "overflow")
	if err != nil {
		t.Fatal(err)
	}
	if c.Total != 3 || c.By["x.a.f"] != 1 || c.By["x.a.g"] != 2 {
		t.Errorf("CountIR overflow = %d %v, want 3 (x.a.f 1, x.a.g 2: the two invokes)", c.Total, c.By)
	}
	s, _ := CountIR(strings.NewReader(ir), "shl")
	if s.Total != 1 || s.By["x.a.g"] != 1 {
		t.Errorf("CountIR shl = %d %v, want 1 in x.a.g", s.Total, s.By)
	}
}

func TestCountAsm(t *testing.T) {
	asm := `0000000000401000 <xo_f_a_2ef>:
  401000:	bl	402000 <xo_x_fault_raise_overflow>
  401004:	bl	402000 <xo_x_fault_raise_overflow>
  401008:	bl	402100 <xo_x_fault_raise_shl>
  40100c:	b	402000 <xo_x_fault_raise_overflow>

0000000000401100 <_xo_f_b>:
  401100:	call	402000 <xo_x_fault_raise_overflow>
  401104:	bl	402000 <xo_x_fault_raise_overflow+0x8>
`
	c, err := CountAsm(strings.NewReader(asm), "overflow")
	if err != nil {
		t.Fatal(err)
	}
	// a plain branch is no call site, and a callee with an offset is not the fault's entry
	if c.Total != 3 || c.By["xo_f_a_2ef"] != 2 || c.By["xo_f_b"] != 1 {
		t.Errorf("CountAsm overflow = %d %v, want 3 (2 in a.f, 1 in b)", c.Total, c.By)
	}
}
