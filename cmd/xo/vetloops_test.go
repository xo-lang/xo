package main

import (
	"reflect"
	"strings"
	"testing"
)

// markedLines gives the 1-based lines of src that contain mark.
func markedLines(src, mark string) []int {
	var out []int
	for i, l := range strings.Split(src, "\n") {
		if strings.Contains(l, mark) {
			out = append(out, i+1)
		}
	}
	return out
}

// TestVetStuckWhile covers XO0927 (task #1189): a while loop whose
// condition reads locals its body never changes, with no way out. The
// loops that must not report change the variable in each way the check
// knows (an assignment, a match arm's assignment, a `var` method, a `var`
// argument, a defer), leave (break, return, `?`, a call that never
// returns), call something in the condition, have a `bound`, or read no
// local.
func TestVetStuckWhile(t *testing.T) {
	src := `fn bump(var n: Int) { n += 1 }

fn never_changes(n: Int) -> Int {
  var i = 0
  var total = 0
  while i < n { // hit
    total += 1
  }
  total
}

fn field_unchanged(xs: List[Int]) -> Int {
  var s = 0
  let p = (0, xs.len())
  while p.0 < p.1 { // hit
    s += 1
  }
  s
}

fn assigned(n: Int) -> Int {
  var i = 0
  while i < n {
    i += 1
  }
  i
}

fn arm_assigned(xs: List[Int]) -> Int {
  var more = true
  var k = 0
  while more {
    match xs.get(k) {
      Some(_) => k += 1
      _ => more = false
    }
  }
  k
}

fn var_method(n: Int) -> Int {
  var xs: List[Int] = []
  while xs.len() < n {
    xs.push(1)
  }
  xs.len()
}

fn var_arg(n: Int) -> Int {
  var i = 0
  while i < n {
    bump(i)
  }
  i
}

fn breaks(n: Int) -> Int {
  var i = 0
  var t = 0
  while i < n {
    t += 1
    if t > 5 {
      break
    }
  }
  t
}

fn returns(n: Int) -> Int {
  let i = 0
  while i < n {
    return 1
  }
  0
}

fn tries(n: Int, r: Result[Int, Str]) -> Int ! Str {
  let i = 0
  var t = 0
  while i < n {
    t += r?
  }
  Ok(t)
}

fn never_returns(n: Int) {
  let i = 0
  while i < n {
    fault("stop")
  }
}

fn bounded(n: Int) -> Int {
  let i = 0
  var t = 0
  while i < n bound 3 {
    t += 1
  }
  t
}

fn no_local() -> Int {
  var t = 0
  while false {
    t += 1
  }
  t
}

fn main(os: Os) {
  os.stdio.println("${assigned(3)} ${arm_assigned([1, 2])} ${var_method(2)} ${breaks(1)} ${returns(1)} ${no_local()} ${bounded(0)}")
  os.stdio.println("${never_changes(0)} ${field_unchanged([])} ${var_arg(0)} ${tries(0, Ok(1)).ok() ?? 0}")
  never_returns(0)
}
`
	got := vetCodes(t, src)
	want := markedLines(src, "// hit")
	if !reflect.DeepEqual(got["XO0927"], want) {
		t.Errorf("XO0927 at %v, want %v: %v", got["XO0927"], want, got)
	}
}

// TestVetSelfRecursion covers XO0928 (task #1189): a function that calls
// itself on every path. The ones that must not report have a base case
// (an if without the call, a match arm, a `?` or a `??` before the call,
// a short-circuit operand), call themselves only in a closure or a loop
// body, or call a different method of the same name.
func TestVetSelfRecursion(t *testing.T) {
	src := `struct Box {
  inner: List[Int]
}

fn (b: Box) len() -> Int { b.inner.len() }

fn forever(n: Int) -> Int { // hit
  forever(n - 1) + 1
}

fn both_branches(n: Int) -> Int { // hit
  if n > 0 {
    both_branches(n - 1)
  } else {
    both_branches(n + 1)
  }
}

fn after_stmt(n: Int) -> Int { // hit
  let m = n * 2
  let r = after_stmt(m)
  r
}

fn in_arg(n: Int) -> Int { // hit
  let xs = [1, in_arg(n)]
  xs.len()
}

fn every_arm(n: Int) -> Int { // hit
  match n {
    0 => every_arm(1)
    _ => every_arm(n - 1)
  }
}

fn base_case(n: Int) -> Int {
  if n <= 0 {
    return 0
  }
  base_case(n - 1) + 1
}

fn if_no_else(n: Int) -> Int {
  if n > 0 {
    return if_no_else(n - 1)
  }
  0
}

fn arm_base(n: Int) -> Int {
  match n {
    0 => 0
    _ => arm_base(n - 1)
  }
}

fn short_circuit(n: Int) -> Bool {
  n == 0 || short_circuit(n - 1)
}

fn tried(n: Int, r: Result[Int, Str]) -> Int ! Str {
  let v = r?
  tried(n + v, r)
}

fn coalesced(n: Int, x: Int?) -> Int {
  let v = x ?? return n
  coalesced(n + v, x)
}

fn closure(n: Int) -> Int {
  let _g = fn(k: Int) -> Int { closure(k) }
  n
}

fn in_loop(n: Int) -> Int {
  for i in 0..n {
    let _ = in_loop(i)
  }
  n
}

fn wrapper(b: Box) -> Int {
  b.len()
}

fn main(os: Os) {
  os.stdio.println("${base_case(2)} ${if_no_else(2)} ${arm_base(2)} ${short_circuit(2)} ${tried(1, Err("e")).ok() ?? 0} ${coalesced(1, None)} ${closure(1)} ${in_loop(0)} ${wrapper(Box{inner: []})}")
}
`
	got := vetCodes(t, src)
	want := markedLines(src, "// hit")
	if !reflect.DeepEqual(got["XO0928"], want) {
		t.Errorf("XO0928 at %v, want %v: %v", got["XO0928"], want, got)
	}
}
