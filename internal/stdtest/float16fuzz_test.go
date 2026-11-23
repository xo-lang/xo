// A fuzz harness for std/float16 (decision 0616's fuzz kind; task #788:
// model files store tensors as half and bfloat16 bits). Go has no 16 bit
// float, so the reference is built another way than the module's bit
// arithmetic:
//
//   - narrowing: every finite non-negative value of a format, widened
//     exactly to a float64 and sorted, with the step past the largest
//     (2^16 for half, 2^128 for bfloat16) standing for the infinity; a
//     Float rounds to the nearest of them, a tie to the one with even
//     bits (IEEE 754's round to nearest, ties to even, once from the
//     Float). A NaN keeps its sign, becomes quiet and keeps its top
//     payload bits, as the module's doc says;
//   - widening: a half's value from math.Ldexp of its fields; a
//     bfloat16's is the float32 of its bits shifted up.
//
// Each case is a Float: one of every format's values, a midpoint between
// two neighbours (an exact tie) or one ulp of a Float either side of it,
// the overflow edges, values far below the smallest subnormal, Float
// subnormals, NaNs with payloads, hostile.Uints and hostile.Ints as bits,
// and random bits; and a 16 bit pattern to widen. half_list, bf16_list,
// half_values and bf16_values give what the scalar functions give.
//
// The cases from seed 1 are the committed corpus
// testdata/corpus/float16fuzz/float16fuzz_test.xo, which TestStdCorpora
// runs on every corpus backend; TestFloat16FuzzCorpusCurrent checks it is
// what this generator writes (XO_FLOAT16FUZZ_WRITE=1 rewrites it).
// TestFloat16Fuzz runs a fresh seed (XO_FLOAT16FUZZ_SEED, default 2;
// XO_FLOAT16FUZZ_N cases, default 4000) on XO_FLOAT16FUZZ_BACKENDS
// (default arm64 and llvm).
package stdtest

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/hostile"
)

// f16Format is one 16 bit format's finite non-negative values in order:
// vals[i] is the value of bits[i], and the last entry is the infinity
// standing at the step past the largest finite value.
type f16Format struct {
	vals    []float64
	bits    []uint16
	mbits   uint
	widenFn func(uint16) float32
}

func f16HalfWiden(b uint16) float32 {
	sign := b >> 15
	exp := int(b>>10) & 31
	frac := int(b & 1023)
	var v float64
	switch {
	case exp == 31 && frac == 0:
		v = math.Inf(1)
	case exp == 31:
		// quiet, payload kept: built from bits, a NaN has no value
		u := uint32(255)<<23 | uint32(frac)<<13 | 1<<22 | uint32(sign)<<31
		return math.Float32frombits(u)
	case exp == 0:
		v = math.Ldexp(float64(frac), -24)
	default:
		v = math.Ldexp(float64(1024+frac), exp-25)
	}
	if sign == 1 {
		v = -v
	}
	return float32(v)
}

func f16Bf16Widen(b uint16) float32 { return math.Float32frombits(uint32(b) << 16) }

func f16Build(widen func(uint16) float32, inf uint16, step float64, mbits uint) *f16Format {
	f := &f16Format{mbits: mbits, widenFn: widen}
	for b := uint16(0); b < inf; b++ {
		f.vals = append(f.vals, float64(widen(b)))
		f.bits = append(f.bits, b)
	}
	f.vals = append(f.vals, step)
	f.bits = append(f.bits, inf)
	if !sort.Float64sAreSorted(f.vals) {
		panic("float16 reference: values out of order")
	}
	return f
}

var (
	f16Half = f16Build(f16HalfWiden, 0x7c00, 65536, 10)
	f16Bf16 = f16Build(f16Bf16Widen, 0x7f80, math.Ldexp(1, 128), 7)
)

// narrow is the reference rounding of x to the format's bits.
func (f *f16Format) narrow(x float64) uint16 {
	b := math.Float64bits(x)
	sign := uint16(b>>63) << 15
	if math.IsNaN(x) {
		top := uint16(0x7c00)
		if f.mbits == 7 {
			top = 0x7f80
		}
		return sign | top | 1<<(f.mbits-1) | uint16((b&(1<<52-1))>>(52-f.mbits))
	}
	a := math.Abs(x)
	n := len(f.vals)
	i := sort.SearchFloat64s(f.vals, a) // first vals[i] >= a
	if i >= n {
		return sign | f.bits[n-1]
	}
	if f.vals[i] == a || i == 0 {
		return sign | f.bits[i]
	}
	lo, hi := f.vals[i-1], f.vals[i]
	// lo < a < hi; the midpoint of two neighbours is exact in a float64
	mid := lo + (hi-lo)/2
	switch {
	case a < mid:
		return sign | f.bits[i-1]
	case a > mid:
		return sign | f.bits[i]
	case f.bits[i-1]&1 == 0:
		return sign | f.bits[i-1]
	}
	return sign | f.bits[i]
}

// f16Floats are the Floats a case may narrow.
func f16Float(r *rand.Rand) float64 {
	f := f16Half
	if r.Intn(2) == 0 {
		f = f16Bf16
	}
	n := len(f.vals)
	sign := 1.0
	if r.Intn(2) == 0 {
		sign = -1
	}
	switch r.Intn(10) {
	case 0:
		return sign * f.vals[r.Intn(n-1)]
	case 1, 2:
		i := 1 + r.Intn(n-1)
		mid := f.vals[i-1] + (f.vals[i]-f.vals[i-1])/2
		switch r.Intn(3) {
		case 0:
			return sign * mid
		case 1:
			return sign * math.Nextafter(mid, 0)
		}
		return sign * math.Nextafter(mid, math.Inf(1))
	case 3:
		// the overflow edge and the smallest subnormal's half
		e := hostile.Pick(r, []float64{65504, 65519.99, 65520, 65520.01, 65536, math.Ldexp(1, -25), math.Ldexp(1, -24), math.Ldexp(3, -26), math.Ldexp(1, -26), math.MaxFloat32, math.Ldexp(0x1ff, 119), math.Ldexp(1, -133), math.Ldexp(1, -134), math.Ldexp(3, -135), math.MaxFloat64})
		return sign * e
	case 4:
		// a Float subnormal, or a value far below either format
		return sign * math.Float64frombits(r.Uint64()&(1<<52-1)>>uint(r.Intn(52)))
	case 5:
		// a NaN with a payload
		return math.Float64frombits(0x7ff0000000000000 | (r.Uint64() & (1<<52 - 1)) | 1 | uint64(r.Intn(2))<<63)
	case 6:
		if r.Intn(2) == 0 {
			return math.Float64frombits(hostile.Pick(r, hostile.Uints()))
		}
		return math.Float64frombits(uint64(hostile.Pick(r, hostile.Ints())))
	case 7:
		return math.Inf(int(sign))
	}
	// random bits with an exponent near the formats' ranges
	e := 1023 - 30 + r.Intn(170)
	return sign * math.Float64frombits(uint64(e)<<52|r.Uint64()&(1<<52-1))
}

type f16Case struct {
	x          float64
	half, bf16 uint16
	b          uint16  // a pattern to widen
	hw, bw     float32 // its half and bfloat16 values
}

func f16Cases(r *rand.Rand, n int) []f16Case {
	cs := make([]f16Case, 0, n)
	for len(cs) < n {
		x := f16Float(r)
		b := uint16(r.Intn(65536))
		if r.Intn(4) == 0 {
			b = hostile.Pick(r, []uint16{0, 0x8000, 1, 0x3ff, 0x400, 0x7bff, 0x7c00, 0x7c01, 0x7dff, 0x7e00, 0x7fff, 0xfc00, 0xffff, 0x7f7f, 0x7f80, 0x7f81, 0xff80, 0x0080, 0x007f})
		}
		cs = append(cs, f16Case{x, f16Half.narrow(x), f16Bf16.narrow(x), b, f16HalfWiden(b), f16Bf16Widen(b)})
	}
	return cs
}

const f16CheckXo = `use std/float16

test "std/float16 narrows a Float once to the nearest, ties to even" {
  var bad: List[Str] = []
  for (xb, h, b, _, _, _) in CASES {
    let x = Float.from_bits(xb)
    let gh = Int(float16.half_bits(x))
    let gb = Int(float16.bf16_bits(x))
    if gh != h || gb != b {
      bad.push("${x} (bits ${xb}): half ${gh} want ${h}, bf16 ${gb} want ${b}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} narrowings differ, first: ${bad[0]}")
  }
}

test "std/float16 widens every pattern exactly" {
  var bad: List[Str] = []
  for (_, _, _, p, hw, bw) in CASES {
    let gh = Int(float16.half_value(UInt16(p)).to_bits())
    let gb = Int(float16.bf16_value(UInt16(p)).to_bits())
    if gh != hw || gb != bw {
      bad.push("${p}: half ${gh} want ${hw}, bf16 ${gb} want ${bw}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} widenings differ, first: ${bad[0]}")
  }
}

test "std/float16's lists give what its scalars give" {
  var xs: List[Float32] = []
  var ps: List[UInt16] = []
  for (xb, _, _, p, _, _) in CASES {
    xs.push(Float32(Float.from_bits(xb)))
    ps.push(UInt16(p))
  }
  let hl = float16.half_list(xs)
  let bl = float16.bf16_list(xs)
  let hv = float16.half_values(ps)
  let bv = float16.bf16_values(ps)
  for i in 0..xs.len() {
    if hl[i] != float16.half_bits(Float(xs[i])) || bl[i] != float16.bf16_bits(Float(xs[i])) {
      fault("list narrowing ${i} of ${xs[i]} differs")
    }
    if quiet(hv[i]) != quiet(float16.half_value(ps[i])) || quiet(bv[i]) != quiet(float16.bf16_value(ps[i])) {
      fault("list widening ${i} of ${ps[i]} differs")
    }
  }
}

// f's bits with a NaN's quiet bit set: a Float32 stored in a List is
// quieted on the native backends (bug task #795), so until it is fixed
// the lists are compared up to it; float16 is not Proven while it is.
fn quiet(f: Float32) -> Int {
  let b = Int(f.to_bits())
  if (b >> 23) & 255 == 255 && b & 8388607 != 0 { b | 4194304 } else { b }
}
`

func f16XoFile(seed int64, cases []f16Case) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Generated by internal/stdtest/float16fuzz_test.go (seed %d, %d cases); do not\n", seed, len(cases))
	b.WriteString("// edit: XO_FLOAT16FUZZ_WRITE=1 go test ./internal/stdtest -run TestFloat16FuzzCorpusCurrent\n")
	b.WriteString("// rewrites it.\n")
	b.WriteString(f16CheckXo)
	b.WriteString("\n/// (Float bits, half bits, bf16 bits, a pattern, its half value's bits, its bf16 value's bits)\nconst CASES: List[(Int, Int, Int, Int, Int, Int)] = [\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "  (%d, %d, %d, %d, %d, %d),\n", int64(math.Float64bits(c.x)), c.half, c.bf16, c.b, math.Float32bits(c.hw), math.Float32bits(c.bw))
	}
	b.WriteString("]\n")
	return b.String()
}

// f16Coverage fails when the cases stop reaching ties, infinities from
// overflow, subnormal results, zeros from underflow and NaNs.
func f16Coverage(t *testing.T, cases []f16Case) {
	t.Helper()
	var tie, inf, sub, zero, nan int
	for _, c := range cases {
		a := math.Abs(c.x)
		h := c.half & 0x7fff
		switch {
		case math.IsNaN(c.x):
			nan++
		case h == 0x7c00 && !math.IsInf(c.x, 0):
			inf++
		case h != 0 && h < 0x400:
			sub++
		case h == 0 && a != 0:
			zero++
		}
		if !math.IsNaN(c.x) && float64(f16HalfWiden(c.half)) != a && float64(f16HalfWiden(c.half)) != -a {
			// inexact: a tie when the distance to both neighbours is equal
			tie++
		}
	}
	n := len(cases)
	if tie < n/4 || inf < n/200 || sub < n/100 || zero < n/100 || nan < n/50 {
		t.Fatalf("coverage fell: %d inexact, %d overflow to infinity, %d subnormal, %d underflow to zero, %d NaN of %d", tie, inf, sub, zero, nan, n)
	}
}

// TestFloat16Reference: the reference against values Go can state:
// float32 conversion is IEEE's round to nearest even, so a bfloat16 of
// a float32-exact value is its float32 bits rounded at bit 16, and a
// half's widening round trips.
func TestFloat16Reference(t *testing.T) {
	for b := 0; b < 0x7c00; b++ {
		if got := f16Half.narrow(float64(f16HalfWiden(uint16(b)))); got != uint16(b) {
			t.Fatalf("half %#x round trips to %#x", b, got)
		}
	}
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 100000; i++ {
		u := r.Uint32()
		x := math.Float32frombits(u)
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			continue
		}
		want := u >> 16
		rem := u & 0xffff
		if rem > 0x8000 || (rem == 0x8000 && want&1 == 1) {
			want++
		}
		if got := f16Bf16.narrow(float64(x)); uint32(got) != want {
			t.Fatalf("bf16 of %v (%#x): %#x, want %#x", x, u, got, want)
		}
	}
	if f16Half.narrow(65520) != 0x7c00 || f16Half.narrow(math.Nextafter(65520, 0)) != 0x7bff || f16Half.narrow(math.Ldexp(1, -25)) != 0 || f16Half.narrow(math.Nextafter(math.Ldexp(1, -25), 1)) != 1 {
		t.Fatal("half's edges")
	}
}

const f16Corpus = "testdata/corpus/float16fuzz/float16fuzz_test.xo"

// TestFloat16FuzzCorpusCurrent: the committed corpus is what seed 1
// writes.
func TestFloat16FuzzCorpusCurrent(t *testing.T) {
	cases := f16Cases(rand.New(rand.NewSource(1)), 600)
	f16Coverage(t, cases)
	bxCorpusCurrent(t, f16Corpus, "XO_FLOAT16FUZZ_WRITE", f16XoFile(1, cases))
}

// TestFloat16Fuzz runs a fresh seed's cases.
func TestFloat16Fuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("the float16 fuzz is a heavy test; its seed 1 corpus runs in TestStdCorpora")
	}
	seed := int64(envInt(t, "XO_FLOAT16FUZZ_SEED", 2))
	n := envInt(t, "XO_FLOAT16FUZZ_N", 4000)
	cases := f16Cases(rand.New(rand.NewSource(seed)), n)
	runFuzzDir(t, "float16fuzz_test.xo", f16XoFile(seed, cases), envBackends("XO_FLOAT16FUZZ_BACKENDS", []string{"arm64", "llvm"}), len(cases))
}
