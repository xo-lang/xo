package progen

import (
	"fmt"
	"math/rand"
	"strings"
)

// DiffProgram generates a deterministic, terminating, WASI-safe Xo program
// from seed designed for 3-way cross-backend differential fuzzing across
// native (arm64/amd64), llvm, and wasm (task #2533).
//
// Each generated program exercises a randomized mix of:
//   - contract-guarded forward/reverse loops over Bytes and List[Int]
//     (exercising SSA contract-driven range/bounds/overflow check elimination)
//   - signed/unsigned integer arithmetic, shifts, div/rem, wrapping ops, Int.abs
//   - Float/Float32 math, comparisons, and bit representations
//   - List, Map, BytesBuilder, and Str operations
//   - enums + match with guards, structs + `with`, closures, bounded recursion, and defer
func DiffProgram(seed int64) string {
	r := rand.New(rand.NewSource(seed ^ 0x517cc1b727220a95))
	var b strings.Builder

	fmt.Fprintf(&b, "// diffgen seed %d\n\n", seed)

	// Shared struct and enum types
	b.WriteString("struct Pair {\n  a: Int\n  b: Int\n  tag: Str\n}\n\n")
	b.WriteString("enum Node {\n  Leaf(v: Int)\n  Mix(a: Int, b: Int)\n  Empty\n}\n\n")

	// 1. Contract-guarded forward & reverse loop over Bytes and List[Int]
	writeDiffContractLoops(&b, r)

	// 2. Integer arithmetic, bit ops, shifts, wrapping, div/rem, Int.abs
	writeDiffIntOps(&b, r)

	// 3. Floating-point math & comparisons (deterministic via bits/int conversion)
	writeDiffFloatOps(&b, r)

	// 4. Collections: List, Map, BytesBuilder, Str
	writeDiffCollections(&b, r)

	// 5. Enums, match with guards, structs with `with`, closures, recursion, defer
	writeDiffControlFlow(&b, r)

	// main: run all 5 components and print per-stage + combined checksums
	b.WriteString("fn main(os: Os) {\n")
	n := 8 + r.Intn(40)
	fmt.Fprintf(&b, "  let n = %d\n", n)
	b.WriteString("  var bb = BytesBuilder.with_capacity(n)\n")
	b.WriteString("  var xs: List[Int] = []\n")
	b.WriteString("  var i = 0\n")
	b.WriteString("  while i < n {\n")
	mul1 := 1 + r.Intn(97)
	add1 := r.Intn(251)
	mul2 := 1 + r.Intn(509)
	sub2 := r.Intn(1000)
	fmt.Fprintf(&b, "    bb.write_byte(UInt8((i * %d + %d) & 255))\n", mul1, add1)
	fmt.Fprintf(&b, "    xs.push(i * %d - %d)\n", mul2, sub2)
	b.WriteString("    i = i + 1\n")
	b.WriteString("  }\n")
	b.WriteString("  let bs = bb.freeze()\n")
	b.WriteString("  let c1 = diff_contracts(bs, xs, n)\n")
	fmt.Fprintf(&b, "  let c2 = diff_ints(%d, %d, %d)\n", r.Intn(2000)-1000, r.Intn(2000)-1000, 1+r.Intn(60))
	fmt.Fprintf(&b, "  let c3 = diff_floats(%d, %d)\n", r.Intn(500)-250, 1+r.Intn(50))
	fmt.Fprintf(&b, "  let c4 = diff_colls(n, %d)\n", 1+r.Intn(99))
	fmt.Fprintf(&b, "  let c5 = diff_ctrl(%d, %d)\n", 2+r.Intn(6), r.Intn(100)-50)
	b.WriteString("  let total = c1.wrapping_add(c2).wrapping_add(c3).wrapping_add(c4).wrapping_add(c5)\n")
	b.WriteString("  os.stdio.println(\"c1=${c1} c2=${c2} c3=${c3} c4=${c4} c5=${c5} total=${total}\")\n")
	b.WriteString("}\n")

	return b.String()
}

func writeDiffContractLoops(b *strings.Builder, r *rand.Rand) {
	// Forward bytes loop under requires(n >= 0 && n <= xs.len())
	b.WriteString("fn loop_bytes_fwd(xs: Bytes, n: Int) -> Int\n")
	b.WriteString("  requires(n >= 0 && n <= xs.len())\n")
	b.WriteString("{\n")
	b.WriteString("  var acc = 0\n")
	b.WriteString("  var i = 0\n")
	b.WriteString("  while i < n {\n")
	switch r.Intn(3) {
	case 0:
		b.WriteString("    acc = acc ^ Int(xs[i])\n")
	case 1:
		b.WriteString("    acc = acc.wrapping_add(Int(xs[i]) * (i + 1))\n")
	default:
		b.WriteString("    acc = acc.wrapping_mul(31).wrapping_add(Int(xs[i]))\n")
	}
	b.WriteString("    i = i + 1\n")
	b.WriteString("  }\n")
	b.WriteString("  acc\n")
	b.WriteString("}\n\n")

	// Reverse bytes loop under requires(n >= 0 && n <= xs.len())
	b.WriteString("fn loop_bytes_rev(xs: Bytes, n: Int) -> Int\n")
	b.WriteString("  requires(n >= 0 && n <= xs.len())\n")
	b.WriteString("{\n")
	b.WriteString("  var acc = 0\n")
	b.WriteString("  var i = n\n")
	b.WriteString("  while i > 0 {\n")
	b.WriteString("    i = i - 1\n")
	switch r.Intn(2) {
	case 0:
		b.WriteString("    acc = acc.wrapping_mul(17) ^ Int(xs[i])\n")
	default:
		b.WriteString("    acc = acc.wrapping_add(Int(xs[i]) ^ i)\n")
	}
	b.WriteString("  }\n")
	b.WriteString("  acc\n")
	b.WriteString("}\n\n")

	// Forward & reverse List[Int] loop under requires(n >= 0 && n <= xs.len())
	b.WriteString("fn loop_list_both(xs: List[Int], n: Int) -> Int\n")
	b.WriteString("  requires(n >= 0 && n <= xs.len())\n")
	b.WriteString("{\n")
	b.WriteString("  var acc = 0\n")
	b.WriteString("  var i = 0\n")
	b.WriteString("  while i < n {\n")
	b.WriteString("    let v = xs[i]\n")
	b.WriteString("    let av = if v > -1000000 { v.abs() } else { 0 }\n")
	b.WriteString("    acc = acc.wrapping_add(av ^ i)\n")
	b.WriteString("    i = i + 1\n")
	b.WriteString("  }\n")
	b.WriteString("  var j = n\n")
	b.WriteString("  while j > 0 {\n")
	b.WriteString("    j = j - 1\n")
	b.WriteString("    acc = acc ^ xs[j]\n")
	b.WriteString("  }\n")
	b.WriteString("  acc\n")
	b.WriteString("}\n\n")

	b.WriteString("fn diff_contracts(bs: Bytes, xs: List[Int], n: Int) -> Int {\n")
	b.WriteString("  let a = loop_bytes_fwd(bs, n)\n")
	b.WriteString("  let b = loop_bytes_rev(bs, n)\n")
	b.WriteString("  let c = loop_list_both(xs, n)\n")
	b.WriteString("  let half = n / 2\n")
	b.WriteString("  let d = loop_bytes_fwd(bs, half)\n")
	b.WriteString("  a.wrapping_add(b).wrapping_add(c).wrapping_add(d)\n")
	b.WriteString("}\n\n")
}

func writeDiffIntOps(b *strings.Builder, r *rand.Rand) {
	b.WriteString("fn diff_ints(a0: Int, b0: Int, steps: Int) -> Int {\n")
	b.WriteString("  var x = a0\n")
	b.WriteString("  var y = b0\n")
	b.WriteString("  var acc = 0\n")
	b.WriteString("  var i = 0\n")
	b.WriteString("  while i < steps {\n")
	// Generate 4-6 random safe integer operations
	nOps := 4 + r.Intn(3)
	for k := 0; k < nOps; k++ {
		switch r.Intn(10) {
		case 0:
			c := r.Intn(1000) - 500
			fmt.Fprintf(b, "    x = x.wrapping_add(y.wrapping_mul(%d))\n", c)
		case 1:
			sh := 1 + r.Intn(15)
			fmt.Fprintf(b, "    y = (y >> %d) ^ (x & 65535)\n", sh)
		case 2:
			sh := 1 + r.Intn(12)
			fmt.Fprintf(b, "    let t%d = (x & 4095) << %d\n", k, sh)
			fmt.Fprintf(b, "    acc = acc.wrapping_add(t%d)\n", k)
		case 3:
			d := 1 + r.Intn(31)
			fmt.Fprintf(b, "    acc = acc ^ ((x / %d) + (y %% %d))\n", d, d)
		case 4:
			fmt.Fprintf(b, "    let d_dyn%d = (y & 15) + 1\n", k)
			fmt.Fprintf(b, "    acc = acc.wrapping_sub((x / d_dyn%d).wrapping_add(x %% d_dyn%d))\n", k, k)
		case 5:
			fmt.Fprintf(b, "    let bounded%d = (x & 65535) - 32768\n", k)
			fmt.Fprintf(b, "    acc = acc.wrapping_add(bounded%d.abs())\n", k)
		case 6:
			fmt.Fprintf(b, "    let mn%d = x.min(y)\n", k)
			fmt.Fprintf(b, "    let mx%d = x.max(y)\n", k)
			fmt.Fprintf(b, "    acc = acc ^ (mx%d.wrapping_sub(mn%d))\n", k, k)
		case 7:
			fmt.Fprintf(b, "    let u%d = UInt32(x & 65535) + UInt32(y & 65535)\n", k)
			fmt.Fprintf(b, "    acc = acc.wrapping_add(Int(u%d))\n", k)
		case 8:
			fmt.Fprintf(b, "    let s32_%d = Int32((x & 32767) - 16384) * Int32((y & 127) - 64)\n", k)
			fmt.Fprintf(b, "    acc = acc ^ Int(s32_%d)\n", k)
		case 9:
			b.WriteString("    if (x ^ y) < 0 {\n")
			b.WriteString("      x = x.wrapping_sub(i)\n")
			b.WriteString("    } else {\n")
			b.WriteString("      y = y.wrapping_add(i)\n")
			b.WriteString("    }\n")
		}
	}
	b.WriteString("    i = i + 1\n")
	b.WriteString("  }\n")
	b.WriteString("  acc ^ x ^ y\n")
	b.WriteString("}\n\n")
}

func writeDiffFloatOps(b *strings.Builder, r *rand.Rand) {
	b.WriteString("fn diff_floats(a0: Int, b0: Int) -> Int {\n")
	b.WriteString("  var f = Float(a0) * 0.25 + 1.5\n")
	b.WriteString("  var g = Float(b0) * 0.5 + 2.0\n")
	b.WriteString("  var acc = 0\n")
	iters := 4 + r.Intn(8)
	fmt.Fprintf(b, "  for i in 0..%d {\n", iters)
	switch r.Intn(3) {
	case 0:
		b.WriteString("    f = (f + g * 0.125).abs()\n")
		b.WriteString("    g = g + 0.5\n")
	case 1:
		b.WriteString("    let s = (f.abs() + 1.0).sqrt()\n")
		b.WriteString("    f = s.floor() + (g * 0.25).ceil()\n")
	default:
		b.WriteString("    let lo = f.min(g)\n")
		b.WriteString("    let hi = f.max(g)\n")
		b.WriteString("    f = (hi - lo) * 0.5 + Float(i)\n")
	}
	b.WriteString("    if f < g {\n")
	b.WriteString("      acc = acc + 1\n")
	b.WriteString("    } else if f > g {\n")
	b.WriteString("      acc = acc + 3\n")
	b.WriteString("    } else {\n")
	b.WriteString("      acc = acc + 7\n")
	b.WriteString("    }\n")
	b.WriteString("    acc = acc.wrapping_add(Int(f.trunc()) ^ i)\n")
	b.WriteString("  }\n")
	// Float32 round-trip
	b.WriteString("  let f32 = Float32(a0) * Float32(0.5) + Float32(1.25)\n")
	b.WriteString("  acc = acc.wrapping_add(Int(Float(f32).trunc()))\n")
	b.WriteString("  acc\n")
	b.WriteString("}\n\n")
}

func writeDiffCollections(b *strings.Builder, r *rand.Rand) {
	b.WriteString("fn diff_colls(n: Int, k: Int) -> Int {\n")
	b.WriteString("  var xs: List[Int] = []\n")
	b.WriteString("  var mp: Map[Str, Int] = {}\n")
	b.WriteString("  var bb = BytesBuilder.new()\n")
	b.WriteString("  var i = 0\n")
	b.WriteString("  while i < n {\n")
	b.WriteString("    let v = (i * k + 7) & 1023\n")
	b.WriteString("    xs.push(v)\n")
	b.WriteString("    mp[\"k${i % 7}\"] = v\n")
	b.WriteString("    bb.write_le(v, 2)\n")
	b.WriteString("    i = i + 1\n")
	b.WriteString("  }\n")
	b.WriteString("  let bs = bb.freeze()\n")
	b.WriteString("  var acc = xs.len() * 13 + mp.len() * 29 + bs.len()\n")
	b.WriteString("  for j in 0..7 {\n")
	b.WriteString("    if let Some(v) = mp.get(\"k${j}\") {\n")
	b.WriteString("      acc = acc.wrapping_add(v * (j + 1))\n")
	b.WriteString("    }\n")
	b.WriteString("  }\n")
	if r.Intn(2) == 0 {
		b.WriteString("  if xs.len() > 2 {\n")
		b.WriteString("    xs[1] = xs[0] ^ xs[xs.len() - 1]\n")
		b.WriteString("    let _ = xs.pop()\n")
		b.WriteString("  }\n")
	}
	b.WriteString("  for v in xs {\n")
	b.WriteString("    acc = acc ^ v\n")
	b.WriteString("  }\n")
	b.WriteString("  acc\n")
	b.WriteString("}\n\n")
}

func writeDiffControlFlow(b *strings.Builder, r *rand.Rand) {
	// Bounded recursion
	b.WriteString("fn rec_mix(depth: Int, v: Int) -> Int {\n")
	b.WriteString("  if depth <= 0 {\n")
	b.WriteString("    return v\n")
	b.WriteString("  }\n")
	b.WriteString("  let a = rec_mix(depth - 1, v.wrapping_add(depth))\n")
	b.WriteString("  let b = rec_mix(depth - 1, v ^ (depth * 3))\n")
	b.WriteString("  a.wrapping_add(b)\n")
	b.WriteString("}\n\n")

	// Enum match with guard + struct `with` + closure + defer
	b.WriteString("fn eval_node(nd: Node, bias: Int) -> Int {\n")
	b.WriteString("  match nd {\n")
	b.WriteString("    Leaf(x) if x > 0 => x + bias\n")
	b.WriteString("    Leaf(x) => bias - x\n")
	b.WriteString("    Mix(a, b) => a.wrapping_mul(3).wrapping_add(b)\n")
	b.WriteString("    Empty => bias\n")
	b.WriteString("  }\n")
	b.WriteString("}\n\n")

	b.WriteString("fn diff_ctrl(depth: Int, bias: Int) -> Int {\n")
	b.WriteString("  var acc = rec_mix(depth, bias)\n")
	b.WriteString("  var p = Pair{a: bias, b: depth, tag: \"init\"}\n")
	b.WriteString("  p = p with {a: p.a + 5, tag: \"next\"}\n")
	b.WriteString("  let nodes = [Node.Leaf(bias), Node.Leaf(-bias), Node.Mix(a: p.a, b: p.b), Node.Empty]\n")
	b.WriteString("  let scale = fn(x: Int) -> Int { x.wrapping_mul(p.b + 1).wrapping_add(p.a) }\n")
	b.WriteString("  for nd in nodes {\n")
	b.WriteString("    acc = acc ^ scale(eval_node(nd, bias))\n")
	b.WriteString("  }\n")
	// Test defer execution order
	b.WriteString("  var d = 0\n")
	b.WriteString("  {\n")
	b.WriteString("    defer { d = d * 10 + 1 }\n")
	b.WriteString("    defer { d = d * 10 + 2 }\n")
	fmt.Fprintf(b, "    d = %d\n", 1+r.Intn(9))
	b.WriteString("  }\n")
	b.WriteString("  acc.wrapping_add(d).wrapping_add(p.tag.len())\n")
	b.WriteString("}\n\n")
}
