package progen

import (
	"fmt"
	"math/rand"
	"strings"
)

// TypePerturb returns a deterministic Xo program for seed that swaps and
// perturbs element type arguments across prelude and std generic types
// (List, Map, Set, Buf, Chan, Mutex, Atomic, Secret, Range, View, NumBuf,
// Option, Result, Task, CopyErr, and std/simd Vec4/Vec8) and their
// constructors/methods.
//
// Unlike Program, a TypePerturb program is NOT required to pass `xo check`:
// many perturbations intentionally cross type-constraint boundaries (such as
// Atomic[Str], NumBuf[Bool], View[MyS], Range[Str], List[Mutex[Int]].sort(),
// or nested Map[Mutex[Int], Atomic[Float]]). The invariant tested by
// TestTypePerturbProperty is:
//
//	xo check == ok  ==>  xo build (native + llvm) != ICE
//
// and any rejection by `xo check` must be a normal XOxxxx diagnostic rather
// than a backend/std-native leak or crash.
func TypePerturb(seed int64) string {
	r := rand.New(rand.NewSource(seed*7919 + 17))

	type elem struct {
		ty       string
		val      string
		isTParam bool
		bound    string // "", "Packed", "Ord"
		argTy    string
		argVal   string
	}
	pool := []elem{
		{ty: "Int", val: "1"},
		{ty: "Int8", val: "Int8.wrapping_from(1)"},
		{ty: "UInt8", val: "UInt8.wrapping_from(1)"},
		{ty: "UInt64", val: "UInt64.wrapping_from(1)"},
		{ty: "Bool", val: "true"},
		{ty: "Float", val: "1.0"},
		{ty: "Float32", val: "Float32(1.0)"},
		{ty: "Rune", val: "'a'"},
		{ty: "Str", val: `"a"`},
		{ty: "Bytes", val: `b"a"`},
		{ty: "Int?", val: "Some(1)"},
		{ty: "Str?", val: `Some("a")`},
		{ty: "MyS", val: "MyS{x: 1}"},
		{ty: "MyOrdS", val: "MyOrdS{x: 1}"},
		{ty: "MyE", val: "MyE.A(1)"},
		{ty: "fn(Int) -> Int", val: "fn(n: Int) -> Int { n }"},
		{ty: "Mutex[Int]", val: "Mutex[Int].new(1)"},
		{ty: "Chan[Int]", val: "Chan[Int].new(1)"},
		{ty: "(Int, Str)", val: `(1, "a")`},
		{ty: "(Int, Mutex[Int])", val: "(1, Mutex[Int].new(1))"},
		{ty: "T", val: "v", isTParam: true, bound: "", argTy: "Int", argVal: "1"},
		{ty: "T", val: "v", isTParam: true, bound: "", argTy: "Str", argVal: `"a"`},
		{ty: "T", val: "v", isTParam: true, bound: "Packed", argTy: "Float32", argVal: "Float32(1.0)"},
		{ty: "T", val: "v", isTParam: true, bound: "Ord", argTy: "MyOrdS", argVal: "MyOrdS{x: 1}"},
	}

	pick := func() elem { return pool[r.Intn(len(pool))] }

	var sb strings.Builder
	sb.WriteString("struct MyS { x: Int }\n")
	sb.WriteString("struct MyOrdS { x: Int } derive Ord\n")
	sb.WriteString("enum MyE {\n  A(n: Int)\n  B\n}\n\n")

	// Emit 1-3 independent perturbed functions per seed so some seeds pass
	// xo check (exercising native + LLVM compilation of unusual valid
	// combinations) and others hit negative boundary checks.
	nFuncs := 1 + r.Intn(3)
	var calls []string
	for i := 0; i < nFuncs; i++ {
		e := pick()
		e2 := pick()
		// Avoid referencing an unbound T from e2 if e is concrete.
		if e2.isTParam {
			e2 = pool[r.Intn(len(pool)-4)]
		}
		var body string
		switch r.Intn(24) {
		case 0:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.len()", e.ty, e.val)
		case 1:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.contains(%s)", e.ty, e.val, e.val)
		case 2:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.index_of(%s)", e.ty, e.val, e.val)
		case 3:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.dedup()", e.ty, e.val)
		case 4:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.sort()", e.ty, e.val)
		case 5:
			body = fmt.Sprintf("  var xs: List[%s] = [%s]\n  xs.sort_in_place()", e.ty, e.val)
		case 6:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.max()\n  let _ = xs.min()\n  let _ = xs.is_sorted()", e.ty, e.val)
		case 7:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.binary_search(%s)", e.ty, e.val, e.val)
		case 8:
			body = fmt.Sprintf("  var xs: List[%s] = []\n  xs.heap_push(%s)\n  let _ = xs.heap_pop()", e.ty, e.val)
		case 9:
			body = fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.to_set()", e.ty, e.val)
		case 10:
			body = fmt.Sprintf("  var m: Map[%s, %s] = {}\n  m[%s] = %s\n  let _ = m.get(%s)", e.ty, e2.ty, e.val, e2.val, e.val)
		case 11:
			body = fmt.Sprintf("  var s: Set[%s] = #{}\n  s.add(%s)\n  let _ = s.contains(%s)", e.ty, e.val, e.val)
		case 12:
			body = fmt.Sprintf("  var b = Buf[%s].new()\n  b.push(%s)\n  let _ = b.freeze()", e.ty, e.val)
		case 13:
			body = fmt.Sprintf("  let c = Chan[%s].new(1)\n  c.send(%s)\n  let _ = c.recv()", e.ty, e.val)
		case 14:
			body = fmt.Sprintf("  let m = Mutex[%s].new(%s)\n  let _ = m.with(fn(var _x: %s) -> Int { 1 })", e.ty, e.val, e.ty)
		case 15:
			body = fmt.Sprintf("  let a = Atomic[%s].new(%s)\n  let _ = a.get()", e.ty, e.val)
		case 16:
			body = fmt.Sprintf("  let s = Secret[%s].new(%s)\n  let _ = s.reveal()", e.ty, e.val)
		case 17:
			body = fmt.Sprintf("  let f = fn(_r: Range[%s]) {}\n  let _ = f", e.ty)
		case 18:
			body = fmt.Sprintf("  let f = fn(v: View[%s]) -> %s { v.at(0) }\n  let _ = f", e.ty, e.ty)
		case 19:
			body = fmt.Sprintf("  var b = NumBuf[%s].zeroed(2)\n  b.set(0, %s)\n  let _ = b.freeze()", e.ty, e.val)
		case 20:
			body = fmt.Sprintf("  let o: Option[%s] = Some(%s)\n  let _ = o.is_some()", e.ty, e.val)
		case 21:
			body = fmt.Sprintf("  let res: Result[%s, %s] = Ok(%s)\n  let _ = res.is_ok()", e.ty, e2.ty, e.val)
		case 22:
			body = fmt.Sprintf("  scope s {\n    let t = s.spawn(fn() -> %s { %s })\n    let _ = t.await\n  }", e.ty, e.val)
		default:
			body = fmt.Sprintf("  let ce: CopyErr[%s, %s] = CopyErr.Read(%s)\n  let _ = ce", e.ty, e2.ty, e.val)
		}

		if e.isTParam {
			tp := "T"
			if e.bound != "" {
				tp = "T: " + e.bound
			}
			fmt.Fprintf(&sb, "fn p%d[%s](v: T) {\n%s\n}\n", i, tp, body)
			calls = append(calls, fmt.Sprintf("  if false { p%d[%s](%s) }", i, e.argTy, e.argVal))
		} else {
			fmt.Fprintf(&sb, "fn p%d() {\n%s\n}\n", i, body)
			calls = append(calls, fmt.Sprintf("  if false { p%d() }", i))
		}
	}

	sb.WriteString("fn main() {\n")
	for _, c := range calls {
		sb.WriteString(c)
		sb.WriteString("\n")
	}
	sb.WriteString("}\n")
	return sb.String()
}
