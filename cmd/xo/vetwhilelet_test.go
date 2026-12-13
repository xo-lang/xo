package main

import (
	"reflect"
	"testing"
)

// TestVetWhileLet covers XO0931 (task #2115): a while true, while { } or
// `for _ in RANGE` loop whose body is only a match with one arm that
// breaks (None, Err or _) and one Some or Ok arm with the work. The loops
// that must not report have another statement, a break arm that does
// more than break, a guard, a bound, a named for variable, a for over a
// list, an ordinary while condition, a labeled break, an allow comment,
// or are already a while let.
func TestVetWhileLet(t *testing.T) {
	src := `fn step(n: Int) -> Result[Int, Str] {
  if n > 3 {
    return Err("done")
  }
  Ok(n)
}

fn drain(var q: List[Int]) -> Int {
  var total = 0
  while true { // hit
    match q.pop() {
      Some(x) => total += x
      None => break
    }
  }
  total
}

fn drain_forever(var q: List[Int]) -> Int {
  var total = 0
  while { // hit
    match q.pop() {
      None => { break }
      Some(x) => {
        total += x
      }
    }
  }
  total
}

fn capped(var q: List[Int]) -> Int {
  var n = 0
  for _ in 0..1024 { // hit
    match q.pop() {
      Some(_) => {}
      None => break
    }
  }
  n
}

fn results() -> Int {
  var i = 0
  while true { // hit
    match step(i) {
      Ok(v) => i = v + 1
      Err(_) => break
    }
  }
  i
}

fn wildcard_break(var q: List[Int]) -> Int {
  var total = 0
  while true { // hit
    match q.pop() {
      Some(x) => total += x
      _ => break
    }
  }
  total
}

fn other_stmt(var q: List[Int]) -> Int {
  var total = 0
  while true {
    total += 1
    match q.pop() {
      Some(x) => total += x
      None => break
    }
  }
  total
}

fn break_does_more(var q: List[Int]) -> Int {
  var total = 0
  while true {
    match q.pop() {
      Some(x) => total += x
      None => {
        total -= 1
        break
      }
    }
  }
  total
}

fn guarded(var q: List[Int]) -> Int {
  var total = 0
  while true {
    match q.pop() {
      Some(x) if x > 0 => total += x
      _ => break
    }
  }
  total
}

fn bounded(var q: List[Int]) -> Int {
  var total = 0
  while true bound 64 {
    match q.pop() {
      Some(x) => total += x
      None => break
    }
  }
  total
}

fn named_for(var q: List[Int]) -> Int {
  var total = 0
  for i in 0..10 {
    match q.pop() {
      Some(x) => total += x + i
      None => break
    }
  }
  total
}

fn over_list(xs: List[Int?]) -> Int {
  var total = 0
  for _ in xs {
    match xs[0] {
      Some(x) => total += x
      None => break
    }
  }
  total
}

fn real_cond(var q: List[Int], n: Int) -> Int {
  var total = 0
  while total < n {
    match q.pop() {
      Some(x) => total += x
      None => break
    }
  }
  total
}

fn labeled(var q: List[Int]) -> Int {
  var total = 0
  outer: while true {
    while true {
      match q.pop() {
        Some(x) => total += x
        None => break outer
      }
    }
  }
  total
}

fn allowed_cap(var q: List[Int]) -> Int {
  var n = 0
  // xo:allow XO0931 at most 16 per tick
  for _ in 0..16 {
    match q.pop() {
      Some(_) => n += 1
      None => break
    }
  }
  n
}

fn already(var q: List[Int]) -> Int {
  var total = 0
  while let Some(x) = q.pop() {
    total += x
  }
  total
}
`
	got := vetCodes(t, src)
	want := markedLines(src, "// hit")
	if !reflect.DeepEqual(got["XO0931"], want) {
		t.Errorf("XO0931 at %v, want %v: %v", got["XO0931"], want, got)
	}
}
