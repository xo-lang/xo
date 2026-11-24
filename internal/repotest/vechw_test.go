package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestVecHwBits: compiler/arm64 vecloop.xo reads cpu.hw's word in the
// vector loops it makes for instructions past x86-64's baseline (decision
// 0758 stage 5), with its own copy of the word's number and bits. They
// are std/native/llrt/cpu.xo's: a renumbered word or bit would make a
// loop run SSE4.2 or AVX2 code on a CPU without it, or never run it.
func TestVecHwBits(t *testing.T) {
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cpu := read("std/native/llrt/cpu.xo")
	vec := read("compiler/arm64/vecloop.xo")
	for _, c := range []struct{ std, vec string }{
		{`(?m)^const W_HW = (\d+)$`, `(?m)^const VEC_W_HW = (\d+)$`},
		{`(?m)^const HW_KNOWN = (\d+)$`, `(?m)^const VEC_HW_KNOWN = (\d+)$`},
		{`(?m)^pub const HW_CRC32C: Int = (\d+)$`, `(?m)^const VEC_HW_SSE42 = (\d+)$`},
		{`(?m)^pub const HW_AVX2: Int = (\d+)$`, `(?m)^const VEC_HW_AVX2 = (\d+)$`},
	} {
		a := regexp.MustCompile(c.std).FindStringSubmatch(cpu)
		b := regexp.MustCompile(c.vec).FindStringSubmatch(vec)
		if a == nil || b == nil {
			t.Errorf("not found: %s in cpu.xo (%v) or %s in vecloop.xo (%v)", c.std, a != nil, c.vec, b != nil)
			continue
		}
		if a[1] != b[1] {
			t.Errorf("cpu.xo has %s for %s, vecloop.xo has %s for %s", a[1], c.std, b[1], c.vec)
		}
	}
}
