package main

import (
	"fmt"
	"testing"
)

// vetCostWithProg: Mutex.with closures over a struct with a Bytes field.
// Lines 15 (may return Err) and 25 (waits on a channel send, a
// cancellation point) keep the value they were given and so copy the
// Bytes on their first write each call; line 32 (neither) writes in
// place, and line 39 only reads its value.
const vetCostWithProg = `struct St {
  data: Bytes
  n: Int
}

fn big() -> Bytes {
  var b = BytesBuilder.with_capacity(64)
  for _ in 0..64 {
    b.write_byte(0)
  }
  b.freeze()
}

fn may_fail(m: Mutex[St], i: Int) -> Int ! Str {
  m.with(fn(var st) -> Int ! Str {
    st.data.put_le(i % 56, i, 8)
    if st.n < 0 {
      return Err("negative")
    }
    st.n
  })
}

fn waits(m: Mutex[St], ch: Chan[Int], i: Int) {
  m.with(fn(var st) {
    st.data.put_le(i % 56, i, 8)
    ch.send(i)
  })
}

fn plain(m: Mutex[St], i: Int) {
  m.with(fn(var st) {
    st.data.put_le(i % 56, i, 8)
    st.n = st.n + 1
  })
}

fn reads(m: Mutex[St]) -> Int {
  m.with(fn(var st) { st.n })
}

fn main(os: Os) {
  let m = Mutex[St].new(St{data: big(), n: 0})
  let ch = Chan[Int].new(8)
  plain(m, 1)
  waits(m, ch, 2)
  let r = may_fail(m, 3).ok() ?? 0
  os.stdio.println("${reads(m)} ${r}")
}
`

// TestVetCostWithKeepsGiven (task #2102, visor 2026-12-12: 64 MiB of
// flash in a Mutex ran at 1,500 writes a second): XO0930 marks a with
// closure that can return Err or be canceled at a wait while its value
// holds a Bytes, List or Map, and stays quiet on one that writes in
// place or only reads.
func TestVetCostWithKeepsGiven(t *testing.T) {
	t.Parallel()
	got := vetCostCodes(t, vetCostWithProg)
	if want := "[15 25]"; fmt.Sprint(got["XO0930"]) != want {
		t.Errorf("XO0930 at lines %v, want %s (all: %v)", got["XO0930"], want, got)
	}
}
