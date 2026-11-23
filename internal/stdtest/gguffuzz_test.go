// A fuzz harness for std/gguf's header reader (decision 0616's fuzz kind;
// task #788: load reads untrusted model files). Each case is a whole
// file, written by the test and loaded:
//
//   - a structured file: version 2 or 3, metadata of every value type
//     (arrays nested up to 12 deep, Int's edges in every integer width,
//     float bits, keys repeated), general.alignment sometimes set, 0 to
//     4 tensors of known and unknown types with small shapes; or that
//     file with one fault from a hostile file: a magic, version, count,
//     string length, array count, alignment, dimension count, dimension
//     or offset from hostile.Lengths(64), hostile.Uints and hostile.Ints,
//     an unknown value type, or the file cut inside its header. Go's
//     reference (ggParse, the module's checks on the same bytes) gives
//     the answer: an error, or the version, alignment, every tensor's
//     name, type, shape, offset, size and bytes, and the metadata;
//   - a mutated file: a structured file with a byte flipped, inserted or
//     cut, or an 8 byte word of its header replaced by a hostile length.
//     Any answer goes, but load must not fault, and a file it loads
//     keeps its invariants: every tensor's region is its size and its
//     bytes read, its count is defined, get finds its name.
//
// The cases from seed 1 are the committed corpus
// testdata/corpus/gguffuzz/gguffuzz_test.xo, which TestStdCorpora runs on
// every corpus backend; TestGgufFuzzCorpusCurrent checks it is what this
// generator writes (XO_GGUFFUZZ_WRITE=1 rewrites it). TestGgufFuzz runs a
// fresh seed (XO_GGUFFUZZ_SEED, default 2; XO_GGUFFUZZ_N cases, default
// 2000) on XO_GGUFFUZZ_BACKENDS (default arm64 and llvm).
package stdtest

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/hostile"
)

// ggKinds is gguf.xo's kind_info: type number to (block, bytes).
var ggKinds = map[int64][2]int64{
	0: {1, 4}, 1: {1, 2}, 2: {32, 18}, 3: {32, 20}, 6: {32, 22}, 7: {32, 24}, 8: {32, 34}, 9: {32, 40},
	10: {256, 84}, 11: {256, 110}, 12: {256, 144}, 13: {256, 176}, 14: {256, 210}, 15: {256, 292},
	16: {256, 66}, 17: {256, 74}, 18: {256, 98}, 19: {256, 50}, 20: {32, 18}, 21: {256, 110},
	22: {256, 82}, 23: {256, 136}, 24: {1, 1}, 25: {1, 2}, 26: {1, 4}, 27: {1, 8}, 28: {1, 8},
	29: {256, 56}, 30: {1, 2}, 34: {256, 54}, 35: {256, 66}, 39: {32, 17}, 40: {64, 36}, 41: {128, 18},
}

var ggKnown = func() []int64 {
	var ks []int64
	for k := range ggKinds {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
	return ks
}()

// ggUnknown are type numbers the module does not know.
var ggUnknown = []int64{4, 5, 31, 33, 42, 99, 1 << 20}

// --- the reference parser: gguf.xo's load on the same bytes ---

type ggCur struct {
	b  []byte
	at int64
}

type ggErr struct{}

func (c *ggCur) int(n int64) int64 {
	if c.at+n > int64(len(c.b)) {
		panic(ggErr{})
	}
	p := c.b[c.at:]
	var v int64
	switch n {
	case 1:
		v = int64(p[0])
	case 2:
		v = int64(binary.LittleEndian.Uint16(p))
	case 4:
		v = int64(binary.LittleEndian.Uint32(p))
	default:
		v = int64(binary.LittleEndian.Uint64(p))
	}
	c.at += n
	return v
}

func (c *ggCur) text() string {
	n := c.int(8)
	if n < 0 || n > int64(len(c.b))-c.at {
		panic(ggErr{})
	}
	s := string(c.b[c.at : c.at+n])
	c.at += n
	return s
}

// ggShow prints a value as the Xo test's show does.
func (c *ggCur) value(kind int64) string {
	switch kind {
	case 0, 2, 4:
		return fmt.Sprintf("i%d", c.int(map[int64]int64{0: 1, 2: 2, 4: 4}[kind]))
	case 1:
		return fmt.Sprintf("i%d", int8(c.int(1)))
	case 3:
		return fmt.Sprintf("i%d", int16(c.int(2)))
	case 5:
		return fmt.Sprintf("i%d", int32(c.int(4)))
	case 6:
		return fmt.Sprintf("n%d", int64(math.Float64bits(float64(math.Float32frombits(uint32(c.int(4)))))))
	case 7:
		if c.int(1) != 0 {
			return "b1"
		}
		return "b0"
	case 8:
		return "s" + hex.EncodeToString([]byte(c.text()))
	case 9:
		ek := c.int(4)
		// gguf.cpp refuses an array of arrays
		if ek == 9 {
			panic(ggErr{})
		}
		n := c.int(8)
		if n < 0 || n > int64(len(c.b))-c.at {
			panic(ggErr{})
		}
		var sb strings.Builder
		sb.WriteString("[")
		for i := int64(0); i < n; i++ {
			sb.WriteString(c.value(ek) + ",")
		}
		return sb.String() + "]"
	case 10, 11:
		return fmt.Sprintf("i%d", c.int(8))
	case 12:
		return fmt.Sprintf("n%d", c.int(8))
	}
	panic(ggErr{})
}

func ggMul(a, b int64) (int64, bool) {
	p := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	return p.Int64(), p.IsInt64()
}

type ggTen struct {
	name         string
	dims         []int64
	kind, offset int64
}

// ggParse is "err" or the summary the Xo test prints.
func ggParse(b []byte) (out string) {
	defer func() {
		if e := recover(); e != nil {
			if _, ok := e.(ggErr); !ok {
				panic(e)
			}
			out = "err"
		}
	}()
	c := &ggCur{b: b}
	n := int64(len(b))
	if c.int(4) != 1179993927 {
		return "err"
	}
	version := c.int(4)
	if version != 2 && version != 3 {
		return "err"
	}
	nt, nkv := c.int(8), c.int(8)
	if nt < 0 || nkv < 0 || nt > n || nkv > n {
		return "err"
	}
	meta := map[string]string{}
	align := int64(32)
	alignSet := false
	for i := int64(0); i < nkv; i++ {
		key := c.text()
		kind := c.int(4)
		if _, dup := meta[key]; key == "" || dup || (key == "general.alignment" && kind != 4) {
			return "err"
		}
		v := c.value(kind)
		meta[key] = v
		if key == "general.alignment" {
			fmt.Sscanf(v[1:], "%d", &align)
			alignSet = true
		}
	}
	if !alignSet {
		align = 32
	}
	if align <= 0 || align&(align-1) != 0 {
		return "err"
	}
	var ts []ggTen
	names := map[string]bool{}
	for i := int64(0); i < nt; i++ {
		name := c.text()
		if len(name) >= 64 || names[name] {
			return "err"
		}
		names[name] = true
		nd := c.int(4)
		if nd > 4 {
			return "err"
		}
		var dims []int64
		for k := int64(0); k < nd; k++ {
			d := c.int(8)
			if d < 0 {
				return "err"
			}
			dims = append(dims, d)
		}
		ne := int64(1)
		for _, d := range dims {
			var ok bool
			if ne, ok = ggMul(ne, d); !ok {
				return "err"
			}
		}
		kind := c.int(4)
		off := c.int(8)
		ts = append(ts, ggTen{name, dims, kind, off})
	}
	start := n
	if nt > 0 {
		start = (c.at + align - 1) / align * align
	}
	if start > n {
		return "err"
	}
	data := b[start:]
	dl := int64(len(data))
	var sb strings.Builder
	fmt.Fprintf(&sb, "v%d a%d ", version, align)
	want, loose := int64(0), false
	for i, t := range ts {
		if t.offset < 0 || t.offset > dl {
			return "err"
		}
		if (loose && (t.offset < want || t.offset%align != 0)) || (!loose && t.offset != want) {
			return "err"
		}
		var size int64
		k, known := ggKinds[t.kind]
		if known {
			row := int64(1)
			if len(t.dims) > 0 {
				row = t.dims[0]
			}
			if row%k[0] != 0 {
				return "err"
			}
			m, ok := k[1], true
			for _, d := range t.dims {
				if m, ok = ggMul(m, d); !ok {
					return "err"
				}
			}
			size = m / k[0]
		} else {
			next := dl
			if i+1 < len(ts) {
				next = ts[i+1].offset
			}
			size = -1
			if next >= t.offset && next <= dl {
				size = next - t.offset
			}
		}
		if size < 0 || size > dl-t.offset {
			return "err"
		}
		loose = !known
		if loose {
			want = t.offset + size
		} else {
			want = (t.offset + size + align - 1) / align * align
		}
		fmt.Fprintf(&sb, "%s %d ", hex.EncodeToString([]byte(t.name)), t.kind)
		for _, d := range t.dims {
			fmt.Fprintf(&sb, "%d,", d)
		}
		fmt.Fprintf(&sb, " %d %d %s;", t.offset, size, hex.EncodeToString(data[t.offset:t.offset+size]))
	}
	var ks []string
	for k := range meta {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Fprintf(&sb, "%s=%s;", hex.EncodeToString([]byte(k)), meta[k])
	}
	return sb.String()
}

// --- the generator ---

type ggW struct{ b []byte }

func (w *ggW) u32(v uint32) { w.b = binary.LittleEndian.AppendUint32(w.b, v) }
func (w *ggW) u64(v uint64) { w.b = binary.LittleEndian.AppendUint64(w.b, v) }
func (w *ggW) str(s string) { w.u64(uint64(len(s))); w.b = append(w.b, s...) }

// ggFaults names the one hostile fault a structured file gets ("" none).
var ggFaults = []string{"magic", "version", "ntensors", "nkv", "strlen", "vkind", "arrcount", "nest", "align", "nd", "dim", "offset", "cut"}

func ggHostileU64(r *rand.Rand) uint64 {
	switch r.Intn(3) {
	case 0:
		return hostile.Pick(r, hostile.Lengths(64))
	case 1:
		return hostile.Pick(r, hostile.Uints())
	}
	return uint64(hostile.Pick(r, hostile.Ints()))
}

// ggValue writes one value of kind (an array nests up to depth more).
func ggValue(r *rand.Rand, w *ggW, kind uint32, depth int, fault string, done *bool) {
	switch kind {
	case 0, 1:
		w.b = append(w.b, byte(hostile.Pick(r, hostile.Ints())))
	case 2, 3:
		w.b = binary.LittleEndian.AppendUint16(w.b, uint16(hostile.Pick(r, hostile.Ints())))
	case 4, 5:
		w.u32(uint32(hostile.Pick(r, hostile.Ints())))
	case 6:
		// a finite or infinite float32: a NaN's payload may change as it widens
		x := r.Uint32()
		if x&0x7f800000 == 0x7f800000 && x&0x7fffff != 0 {
			x &^= 0x7fffff
		}
		w.u32(x)
	case 7:
		w.b = append(w.b, []byte{0, 1, 1, 2, 255}[r.Intn(5)])
	case 8:
		if fault == "strlen" && !*done && r.Intn(2) == 0 {
			*done = true
			w.u64(hostile.Pick(r, hostile.Lengths(64)[:5]))
			return
		}
		w.str(stzNames[r.Intn(len(stzNames))])
	case 9:
		ek := uint32(r.Intn(13))
		if depth <= 0 && ek == 9 {
			ek = 8
		}
		n := r.Intn(4)
		w.u32(ek)
		if fault == "arrcount" && !*done {
			*done = true
			w.u64(hostile.Pick(r, hostile.Lengths(64)[:5]))
			return
		}
		w.u64(uint64(n))
		for i := 0; i < n; i++ {
			ggValue(r, w, ek, depth-1, fault, done)
		}
	case 10, 11:
		w.u64(ggHostileU64(r))
	case 12:
		w.u64(r.Uint64())
	}
}

// ggFile writes a structured file with fault ("" none).
func ggFile(r *rand.Rand, fault string) []byte {
	w := &ggW{}
	done := false
	if fault == "magic" {
		w.u32(hostile.Pick(r, []uint32{0, 0x46554747, 0x47475546, 1179993926}))
	} else {
		w.b = append(w.b, "GGUF"...)
	}
	switch fault {
	case "version":
		w.u32(uint32(hostile.Pick(r, hostile.Uints())))
	default:
		w.u32(uint32(2 + r.Intn(2)))
	}
	nt := r.Intn(5)
	type kv struct {
		key  string
		kind uint32
	}
	// unique, non-empty keys but now and then a repeat or an empty one
	// (ggml refuses both)
	var kvs []kv
	kperm := r.Perm(len(stzNames))
	for k := r.Intn(5); k > 0; k-- {
		key := stzNames[kperm[k]]
		if r.Intn(30) == 0 {
			key = stzNames[r.Intn(len(stzNames))]
		} else if key == "" {
			key = "k"
		}
		kvs = append(kvs, kv{key, uint32(r.Intn(13))})
	}
	alignV := uint64(32)
	if r.Intn(3) == 0 || fault == "align" {
		kvs = append(kvs, kv{"general.alignment", 4})
		alignV = []uint64{1, 8, 16, 32, 64}[r.Intn(5)]
	}
	if fault == "vkind" {
		kvs = append(kvs, kv{"x", hostile.Pick(r, []uint32{13, 99, 1 << 31, math.MaxUint32})})
	}
	if fault == "nest" {
		kvs = append(kvs, kv{"nest", 9})
	}
	if (fault == "strlen" || fault == "arrcount") && len(kvs) == 0 {
		kvs = append(kvs, kv{"y", 8 + uint32(r.Intn(2))})
	}
	if fault == "ntensors" {
		w.u64(hostile.Pick(r, hostile.Lengths(64)[:5]))
	} else {
		w.u64(uint64(nt))
	}
	if fault == "nkv" {
		w.u64(hostile.Pick(r, hostile.Lengths(64)[:5]))
	} else {
		w.u64(uint64(len(kvs)))
	}
	for _, p := range kvs {
		w.str(p.key)
		switch {
		case p.key == "general.alignment" && fault == "align":
			kind := hostile.Pick(r, []uint32{4, 5, 10, 11})
			w.u32(kind)
			v := ggHostileU64(r)
			if kind == 4 || kind == 5 {
				w.u32(uint32(v))
			} else {
				w.u64(v)
			}
		case p.key == "general.alignment":
			w.u32(4)
			w.u32(uint32(alignV))
		case p.key == "nest":
			// arrays nested 9 to 12 deep: from 10 the reader refuses
			lv := 9 + r.Intn(4)
			for i := 0; i < lv; i++ {
				w.u32(9)
				w.u64(1)
			}
			w.u32(4)
			w.u64(0)
		default:
			w.u32(p.kind)
			ggValue(r, w, p.kind, 2+r.Intn(2), fault, &done)
		}
	}
	// the tensors in ggml's layout: each at the end of the one before
	// rounded up to the alignment, after an unknown type at any multiple
	// past it; now and then a few bytes off
	pos := uint64(0)
	loose := false
	perm := r.Perm(len(stzNames))
	tfault := -1
	if nt > 0 {
		tfault = r.Intn(nt)
	}
	for i := 0; i < nt; i++ {
		w.str(stzNames[perm[i]])
		var kind int64
		if r.Intn(5) == 0 {
			kind = hostile.Pick(r, ggUnknown)
		} else {
			kind = hostile.Pick(r, ggKnown)
		}
		var dims []uint64
		for k := r.Intn(4); k > 0; k-- {
			dims = append(dims, uint64(r.Intn(4)))
		}
		if k, ok := ggKinds[kind]; ok && k[0] > 1 && r.Intn(30) != 0 {
			if len(dims) == 0 {
				dims = append(dims, 0)
			}
			// a row of whole blocks (ggml refuses a part block)
			dims[0] = uint64(k[0]) * uint64(r.Intn(3))
		}
		if i == tfault && fault == "dim" {
			if len(dims) == 0 {
				dims = append(dims, 1)
			}
			dims[r.Intn(len(dims))] = ggHostileU64(r)
			if r.Intn(2) == 0 {
				dims = append(dims, ggHostileU64(r))
			}
		}
		if i == tfault && fault == "nd" {
			w.u32(hostile.Pick(r, []uint32{5, 9, 255, 1 << 31, math.MaxUint32}))
		} else {
			w.u32(uint32(len(dims)))
		}
		for _, d := range dims {
			w.u64(d)
		}
		w.u32(uint32(kind))
		if loose {
			pos = (pos + uint64(r.Intn(9)) + alignV - 1) / alignV * alignV
		}
		if r.Intn(30) == 0 {
			pos += uint64(r.Intn(5))
		}
		if i == tfault && fault == "offset" {
			w.u64(ggHostileU64(r))
		} else {
			w.u64(pos)
		}
		if k, ok := ggKinds[kind]; ok && fault != "dim" {
			m := uint64(k[1])
			for _, d := range dims {
				m *= d
			}
			pos = (pos + m/uint64(k[0]) + alignV - 1) / alignV * alignV
			loose = false
		} else {
			loose = true
		}
	}
	hl := len(w.b)
	for uint64(len(w.b))%alignV != 0 {
		w.b = append(w.b, 0)
	}
	d := make([]byte, pos+uint64(r.Intn(4)))
	r.Read(d)
	w.b = append(w.b, d...)
	if fault == "cut" {
		w.b = w.b[:r.Intn(hl)]
	}
	return w.b
}

// ggMutate changes a file's bytes; the answer is open.
func ggMutate(r *rand.Rand, b []byte) []byte {
	b = append([]byte(nil), b...)
	switch r.Intn(4) {
	case 0:
		b[r.Intn(len(b))] ^= byte(1 + r.Intn(255))
	case 1:
		i := r.Intn(len(b) + 1)
		b = append(b[:i:i], append([]byte{byte(r.Intn(256))}, b[i:]...)...)
	case 2:
		b = b[:r.Intn(len(b)+1)]
	default:
		if len(b) >= 16 {
			i := 8 + r.Intn(len(b)-15)
			binary.LittleEndian.PutUint64(b[i:], hostile.Pick(r, hostile.Lengths(64)))
		}
	}
	return b
}

type ggCase struct {
	file []byte
	want string // "err", "any", or the summary
}

func ggCases(r *rand.Rand, n int) []ggCase {
	cs := make([]ggCase, 0, n)
	for len(cs) < n {
		switch k := r.Intn(10); {
		case k < 3:
			f := ggFile(r, "")
			cs = append(cs, ggCase{f, ggParse(f)})
		case k < 7:
			f := ggFile(r, hostile.Pick(r, ggFaults))
			cs = append(cs, ggCase{f, ggParse(f)})
		default:
			cs = append(cs, ggCase{ggMutate(r, ggFile(r, "")), "any"})
		}
	}
	return cs
}

const ggCheckXo = `use std/gguf

fn show(v: gguf.Value) -> Str {
  match v {
    gguf.Value.Int(n) => "i${n}"
    gguf.Value.Num(x) => "n${x.to_bits()}"
    gguf.Value.Bool(b) => if b { "b1" } else { "b0" }
    gguf.Value.Str(s) => "s${s.bytes().to_hex()}"
    gguf.Value.List(items) => {
      var s = "["
      for it in items {
        s = s + show(it) + ","
      }
      s + "]"
    }
  }
}

// The version and alignment, every tensor in the file's order (name,
// type, shape, offset, size, bytes), then the metadata by key; get finds
// each tensor and count is its shape's product.
fn summary(f: gguf.File) -> Str {
  var s = "v${f.version} a${f.alignment} "
  for t in f.tensors {
    let g = f.get(t.name) ?? fault("get ${t.name} found nothing")
    if g.offset != t.offset || g.size != t.size {
      fault("get ${t.name} gave another tensor")
    }
    var dims = ""
    var n = 1
    for d in t.shape {
      dims = dims + "${d},"
      n = n * d
    }
    if t.count() != n {
      fault("${t.name}: count ${t.count()} for ${n}")
    }
    s = s + "${t.name.bytes().to_hex()} ${t.kind} ${dims} ${t.offset} ${t.size} ${f.region(t).bytes(0, t.size).to_hex()};"
  }
  for k in f.metadata.keys().sort() {
    let v = f.metadata.get(k) ?? fault("metadata ${k}")
    s = s + "${k.bytes().to_hex()}=${show(v)};"
  }
  s
}

// A loaded file's invariants, whatever its bytes.
fn check(f: gguf.File) -> Str {
  for t in f.tensors {
    if t.offset < 0 || t.size < 0 || f.region(t).len() != t.size {
      fault("${t.name}: region of ${f.region(t).len()} for ${t.size} bytes at ${t.offset}")
    }
    if f.region(t).bytes(0, t.size).len() != t.size {
      fault("${t.name}: bytes of its region")
    }
    let _n = t.count()
    match f.get(t.name) {
      None => fault("get ${t.name} found nothing")
      Some(_) => {}
    }
  }
  for k in f.metadata.keys() {
    let _s = show(f.metadata.get(k) ?? fault("metadata ${k}"))
  }
  "any"
}

test "std/gguf loads hostile files as the format's rules say" {
  var bad: List[Str] = []
  var i = 0
  for (h, want) in CASES {
    let path = "gg${i}.gguf"
    i += 1
    os.fs.write(path, Bytes.from_hex(h).or_fault("hex")) ?? e => fault("${e}")
    let got = match gguf.load(os.fs, path) {
      Ok(f) => if want == "any" { check(f) } else { summary(f) }
      Err(_) => if want == "any" { "any" } else { "err" }
    }
    if got != want {
      bad.push("case ${i - 1}: got ${got}, want ${want}, file ${h}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} files load differently, first: ${bad[0]}")
  }
}
`

func ggXoFile(seed int64, cases []ggCase) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Generated by internal/stdtest/gguffuzz_test.go (seed %d, %d cases); do not\n", seed, len(cases))
	b.WriteString("// edit: XO_GGUFFUZZ_WRITE=1 go test ./internal/stdtest -run TestGgufFuzzCorpusCurrent\n")
	b.WriteString("// rewrites it.\n")
	b.WriteString(ggCheckXo)
	b.WriteString("\n/// (file hex, \"err\", \"any\" or the summary)\nconst CASES: List[(Str, Str)] = [\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "  (%q, %q),\n", hex.EncodeToString(c.file), c.want)
	}
	b.WriteString("]\n")
	return b.String()
}

// ggCoverage fails when the cases stop reaching loads with tensors and
// metadata, errors, and mutated files.
func ggCoverage(t *testing.T, cases []ggCase) {
	t.Helper()
	ok, rich, bad, any := 0, 0, 0, 0
	for _, c := range cases {
		switch c.want {
		case "err":
			bad++
		case "any":
			any++
		default:
			ok++
			if strings.Count(c.want, ";") >= 3 && strings.Contains(c.want, "=") {
				rich++
			}
		}
	}
	n := len(cases)
	if ok < n/5 || rich < n/20 || bad < n/5 || any < n/5 {
		t.Fatalf("coverage fell: %d load (%d with 3 or more entries and metadata), %d errors, %d mutated of %d", ok, rich, bad, any, n)
	}
}

const ggCorpus = "testdata/corpus/gguffuzz/gguffuzz_test.xo"

// TestGgufFuzzCorpusCurrent: the committed corpus is what seed 1 writes.
func TestGgufFuzzCorpusCurrent(t *testing.T) {
	cases := ggCases(rand.New(rand.NewSource(1)), 300)
	ggCoverage(t, cases)
	bxCorpusCurrent(t, ggCorpus, "XO_GGUFFUZZ_WRITE", ggXoFile(1, cases))
}

// TestGgufFuzz runs a fresh seed's cases.
func TestGgufFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("the gguf fuzz is a heavy test; its seed 1 corpus runs in TestStdCorpora")
	}
	seed := int64(envInt(t, "XO_GGUFFUZZ_SEED", 2))
	n := envInt(t, "XO_GGUFFUZZ_N", 2000)
	cases := ggCases(rand.New(rand.NewSource(seed)), n)
	runFuzzDir(t, "gguffuzz_test.xo", ggXoFile(seed, cases), envBackends("XO_GGUFFUZZ_BACKENDS", []string{"arm64", "llvm"}), len(cases))
}
