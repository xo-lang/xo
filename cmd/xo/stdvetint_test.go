package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// stdDecodedInt is TestStdChecks' XO0923 step (task #803, decision 0761):
// xo vet over std, std/native and std/native/llrt reports no Int
// arithmetic on a decoded value without a bound. A site whose bound vet
// cannot see carries `// xo:allow XO0923 REASON`.
func stdDecodedInt(t *testing.T, root string) {
	t.Helper()
	for _, d := range []string{"std", "std/native", "std/native/llrt"} {
		var out, errOut bytes.Buffer
		if code := run(t, []string{"vet", "--json", filepath.Join(root, filepath.FromSlash(d))}, &out, &errOut); code != 0 {
			t.Errorf("xo vet %s: exit %d: %s", d, code, errOut.String())
			continue
		}
		var res struct {
			Diagnostics []struct {
				Code    string `json:"code"`
				Message string `json:"message"`
				Span    struct {
					File string `json:"file"`
					Line int    `json:"line"`
				} `json:"span"`
			} `json:"diagnostics"`
		}
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Errorf("xo vet %s: bad JSON: %v", d, err)
			continue
		}
		for _, x := range res.Diagnostics {
			if x.Code == "XO0923" {
				t.Errorf("%s:%d: XO0923 %s (bound it, use checked_*, or `// xo:allow XO0923 REASON`; decision 0761)", x.Span.File, x.Span.Line, x.Message)
			}
		}
	}
}

// TestVetDecodedInt covers XO0923 (task #803, decision 0761): Int
// arithmetic on a value decoded from input with no bound in the function
// is reported; a bound, checked_*, wrapping_*, a mask, a division by a
// literal, a constant table's element and an allow comment are not.
func TestVetDecodedInt(t *testing.T) {
	src := `use std/binary

const TABLE: List[Int] = [1, 2, 3]

fn hostile(b: Bytes) -> Int {
  let n = binary.get_u64_le(b, 0)
  let m = binary.get_u64_le(b, 8)
  var acc = n + m
  acc += binary.get_u32_le(b, 16) * binary.get_u64_le(b, 20)
  acc
}

fn shifted(b: Bytes) -> Int {
  let hi = binary.get_u32_le(b, 4)
  hi << 32
}

fn bounded(b: Bytes) -> Int ! Str {
  let n = binary.get_u64_le(b, 0)
  if n > b.len() {
    return Err("too long")
  }
  Ok(n + 8)
}

fn safe(b: Bytes) -> List[Int] {
  let n = binary.get_u64_le(b, 0)
  let a = n.wrapping_add(1)
  let c = (n & 65535) + 1
  let d = n / 1000000 + 1
  let e = Int(b[0]) + Int(b[1]) * 256
  let f = TABLE[Int(b[2]) % 3] + 1
  // xo:allow XO0923 the test's own reason
  let g = n * 2
  [a, c, d, e, f, g]
}

fn main(os: Os) {
  let b = b"0123456789abcdefghijklmnopqrstuvwxyz"
  os.stdio.println("${hostile(b)} ${shifted(b)} ${bounded(b).ok() ?? 0} ${safe(b).len()}")
}
`
	got := vetCodes(t, src)
	g := got["XO0923"]
	if len(g) != 3 || g[0] != 8 || g[1] != 9 || g[2] != 15 {
		t.Errorf("XO0923 at %v, want [8 9 15]: %v", g, got)
	}
}
