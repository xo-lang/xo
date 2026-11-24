// A fuzz harness for std/region (decision 0616's fuzz kind; task #788).
// A Region reads a mapped file in place, so what is fuzzed is its
// arithmetic: every read through a slice of a slice must give the file's
// bytes at the right place, at any alignment and at the edges (a read
// ending at the last byte, empty slices and reads, a slice at the end).
//
// Each case is a file of random bytes (a length from hostile.Lengths'
// edges of 8 to 12 bit fields and the edges around 8, 64, 256 and 4096), a slice of the
// mapped file, a slice of that, and one read: u8, u16_le, u32_le,
// u64_le, i32_le, f32_le, f64_le (as bits), bytes, view[Float32],
// view[Int] or len, with Go's encoding/binary as the reference. Offsets
// are chosen near both ends of each range. A read outside its region is
// a documented fault and is not a case.
//
// Reads across a mapping's 1 GiB pieces (region.CHUNK) need a file past
// 1 GiB and are not in this corpus; std/evidence/region's stress covers
// them.
//
// The cases from seed 1 are the committed corpus
// testdata/corpus/regionfuzz/regionfuzz_test.xo, which TestStdCorpora
// runs on every corpus backend; TestRegionFuzzCorpusCurrent checks it is
// what this generator writes (XO_REGIONFUZZ_WRITE=1 rewrites it).
// TestRegionFuzz runs a fresh seed (XO_REGIONFUZZ_SEED, default 2;
// XO_REGIONFUZZ_N cases, default 1500) on XO_REGIONFUZZ_BACKENDS
// (default arm64 and llvm).
package stdtest

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/hostile"
)

type rgCase struct {
	file             []byte
	so, sn, so2, sn2 int
	kind, i, n       int
	want             string
}

// rgWidth is the bytes a read of kind takes (n elements for the views
// and bytes).
func rgWidth(kind, n int) int {
	switch kind {
	case 0:
		return 1
	case 1:
		return 2
	case 2, 4, 5:
		return 4
	case 3, 6:
		return 8
	case 7:
		return n
	case 8:
		return 4 * n
	case 9:
		return 8 * n
	}
	return 0
}

// rgAt picks an offset in [0, max], near an end half the time.
func rgAt(r *rand.Rand, max int) int {
	if max <= 0 {
		return 0
	}
	switch r.Intn(4) {
	case 0:
		return 0
	case 1:
		return max
	case 2:
		return max - r.Intn(min(max, 9)+1)
	}
	return r.Intn(max + 1)
}

func rgLen(r *rand.Rand) int {
	if r.Intn(2) == 0 {
		// a narrow field's edges (127 to 4095); its 0 becomes 1
		l := hostile.Pick(r, hostile.Lengths(uint(8+r.Intn(5))))
		return max(int(l), 1)
	}
	return hostile.Pick(r, []int{1, 2, 3, 7, 8, 9, 15, 16, 17, 63, 64, 65, 255, 256, 257, 4095, 4096, 4097})
}

// rgQuiet is a Float32's bits as a load from packed Float32 memory (a
// View[Float32]'s at) gives them: the CPU's widening convert sets a
// signaling NaN's quiet bit, every other value keeps its bits (decision
// #352 of the lead, answer to ask #349; spec/core.md). f32_le reads a
// scalar and keeps a signaling NaN.
func rgQuiet(b uint32) uint32 {
	if b&0x7f800000 == 0x7f800000 && b&0x007fffff != 0 {
		return b | 0x00400000
	}
	return b
}

func rgRead(s []byte, kind, i, n int) string {
	le := binary.LittleEndian
	switch kind {
	case 0:
		return fmt.Sprint(s[i])
	case 1:
		return fmt.Sprint(le.Uint16(s[i:]))
	case 2:
		return fmt.Sprint(le.Uint32(s[i:]))
	case 3:
		return fmt.Sprint(int64(le.Uint64(s[i:])))
	case 4:
		return fmt.Sprint(int32(le.Uint32(s[i:])))
	case 5:
		return fmt.Sprint(le.Uint32(s[i:]))
	case 6:
		return fmt.Sprint(int64(le.Uint64(s[i:])))
	case 7:
		return hex.EncodeToString(s[i : i+n])
	case 8, 9:
		w := 4
		if kind == 9 {
			w = 8
		}
		parts := make([]string, n)
		for k := 0; k < n; k++ {
			if w == 4 {
				parts[k] = fmt.Sprint(rgQuiet(le.Uint32(s[i+4*k:])))
			} else {
				parts[k] = fmt.Sprint(int64(le.Uint64(s[i+8*k:])))
			}
		}
		return strings.Join(parts, ",")
	}
	return fmt.Sprint(len(s))
}

func rgCases(r *rand.Rand, n int) []rgCase {
	cs := make([]rgCase, 0, n)
	for len(cs) < n {
		l := rgLen(r)
		file := make([]byte, l)
		r.Read(file)
		c := rgCase{file: file, kind: r.Intn(11)}
		var s []byte
		w := 0
		// the slices again until the read fits (an empty or short slice
		// is kept for the len read)
		for try := 0; ; try++ {
			c.so = rgAt(r, l)
			c.sn = rgAt(r, l-c.so)
			c.so2 = rgAt(r, c.sn)
			c.sn2 = rgAt(r, c.sn-c.so2)
			s = file[c.so+c.so2 : c.so+c.so2+c.sn2]
			switch c.kind {
			case 7:
				c.n = rgAt(r, min(len(s), 64))
			case 8:
				c.n = rgAt(r, min(len(s)/4, 16))
			case 9:
				c.n = rgAt(r, min(len(s)/8, 16))
			}
			w = rgWidth(c.kind, c.n)
			if c.kind == 10 || w <= len(s) {
				break
			}
			if try == 20 {
				c.kind, c.n, w = 10, 0, 0
				break
			}
		}
		if c.kind != 10 {
			c.i = rgAt(r, len(s)-w)
		}
		c.want = rgRead(s, c.kind, c.i, c.n)
		cs = append(cs, c)
	}
	return cs
}

const rgCheckXo = `use std/region

// The read of kind at i (n elements or bytes) as text.
fn read(s: region.Region, kind: Int, i: Int, n: Int) -> Str {
  match kind {
    0 => "${Int(s.u8(i))}"
    1 => "${s.u16_le(i)}"
    2 => "${s.u32_le(i)}"
    3 => "${s.u64_le(i)}"
    4 => "${s.i32_le(i)}"
    5 => "${Int(s.f32_le(i).to_bits())}"
    6 => "${s.f64_le(i).to_bits()}"
    7 => s.bytes(i, n).to_hex()
    8 => {
      let v = s.view[Float32](i, n)
      var parts: List[Str] = []
      for k in 0..v.len() {
        parts.push("${Int(v.at(k).to_bits())}")
      }
      parts.join(",")
    }
    9 => {
      let v = s.view[Int](i, n)
      var parts: List[Str] = []
      for k in 0..v.len() {
        parts.push("${v.at(k)}")
      }
      parts.join(",")
    }
    _ => "${s.len()}"
  }
}

test "std/region reads a file's bytes through slices of slices" {
  var bad: List[Str] = []
  var at = 0
  for (h, so, sn, so2, sn2, kind, i, n, want) in CASES {
    let path = "regionfuzz_${at}.bin"
    at = at + 1
    os.fs.write(path, Bytes.from_hex(h).or_fault("hex")) ?? e => fault("${e}")
    let r = region.map(os.fs, path) ?? e => fault("${e}")
    expect(r.len()) == h.len() / 2
    let s = r.slice(so, sn).slice(so2, sn2)
    let got = read(s, kind, i, n)
    if got != want {
      bad.push("case ${at - 1} (slice ${so}+${sn}, ${so2}+${sn2}, kind ${kind} at ${i} n ${n}): ${got} want ${want}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} reads differ, first: ${bad[0]}")
  }
}
`

func rgXoFile(seed int64, cases []rgCase) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Generated by internal/stdtest/regionfuzz_test.go (seed %d, %d cases); do not\n", seed, len(cases))
	b.WriteString("// edit: XO_REGIONFUZZ_WRITE=1 go test ./internal/stdtest -run TestRegionFuzzCorpusCurrent\n")
	b.WriteString("// rewrites it.\n")
	b.WriteString(rgCheckXo)
	b.WriteString("\n/// (file hex, slice offset, length, inner offset, length, read kind, at, n, the read as text)\nconst CASES: List[(Str, Int, Int, Int, Int, Int, Int, Int, Str)] = [\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "  (%q, %d, %d, %d, %d, %d, %d, %d, %q),\n", hex.EncodeToString(c.file), c.so, c.sn, c.so2, c.sn2, c.kind, c.i, c.n, c.want)
	}
	b.WriteString("]\n")
	return b.String()
}

// rgCoverage fails when the cases stop reaching every kind, reads that end
// at a region's last byte, empty regions and unaligned wide reads.
func rgCoverage(t *testing.T, cases []rgCase) {
	t.Helper()
	kinds := map[int]int{}
	var atEnd, empty, unaligned int
	for _, c := range cases {
		kinds[c.kind]++
		w := rgWidth(c.kind, c.n)
		if c.kind != 10 && w > 0 && c.i+w == c.sn2 {
			atEnd++
		}
		if c.sn2 == 0 {
			empty++
		}
		if w >= 4 && (c.so+c.so2+c.i)%4 != 0 {
			unaligned++
		}
	}
	n := len(cases)
	for k := 0; k <= 10; k++ {
		if kinds[k] < n/40 {
			t.Fatalf("coverage fell: kind %d has %d of %d cases", k, kinds[k], n)
		}
	}
	if atEnd < n/10 || empty < n/50 || unaligned < n/10 {
		t.Fatalf("coverage fell: %d reads at the end, %d empty regions, %d unaligned wide reads of %d", atEnd, empty, unaligned, n)
	}
}

const rgCorpus = "testdata/corpus/regionfuzz/regionfuzz_test.xo"

// TestRegionFuzzCorpusCurrent: the committed corpus is what seed 1
// writes.
func TestRegionFuzzCorpusCurrent(t *testing.T) {
	cases := rgCases(rand.New(rand.NewSource(1)), 300)
	rgCoverage(t, cases)
	bxCorpusCurrent(t, rgCorpus, "XO_REGIONFUZZ_WRITE", rgXoFile(1, cases))
}

// TestRegionFuzz runs a fresh seed's cases.
func TestRegionFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("the region fuzz is a heavy test; its seed 1 corpus runs in TestStdCorpora")
	}
	seed := int64(envInt(t, "XO_REGIONFUZZ_SEED", 2))
	n := envInt(t, "XO_REGIONFUZZ_N", 1500)
	cases := rgCases(rand.New(rand.NewSource(seed)), n)
	runFuzzDir(t, "regionfuzz_test.xo", rgXoFile(seed, cases), envBackends("XO_REGIONFUZZ_BACKENDS", []string{"arm64", "llvm"}), len(cases))
}
