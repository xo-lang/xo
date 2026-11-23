// A fuzz harness for std/safetensors' header reader (decision 0616's fuzz
// kind; task #788: load reads untrusted model files). Each case is a whole
// file, written by the test and loaded:
//
//   - a structured file: 0 to 4 tensors of every dtype with small shapes,
//     in any header order, their bytes in sequence (1 in 30 with a gap or
//     data left after, which the reference refuses), metadata, and
//     the header padded with spaces as writers pad it; or that file with
//     one fault from a hostile header: an unknown dtype, a shape entry or
//     offset from hostile.Ints and hostile.Uints, a size off by one, a
//     missing field, a shape entry that is not an integer, a header that
//     is not an object, a name that is not UTF-8. Go's reference
//     (stzEval, the module's documented checks: dtype known, dimensions
//     not negative, 0 <= begin <= end <= data length, element bits times
//     the shape, multiplied with Int's checked steps, whole bytes and equal
//     to end - begin; the ranges in order cover the data with no gap or
//     overlap, as the reference's validate) gives the answer: an error, or every tensor's name, dtype,
//     shape, range and bytes, and the metadata;
//   - a mutated file: a structured file with a byte flipped, inserted or
//     cut, a header length from hostile.Lengths(64), or a number in the
//     header replaced by hostile.Digits. Any answer goes, but load must
//     not fault, and a file it loads keeps its invariants: every tensor's
//     region is its size, get finds it, its bytes read.
//
// The cases from seed 1 are the committed corpus
// testdata/corpus/safetensorsfuzz/safetensorsfuzz_test.xo, which
// TestStdCorpora runs on every corpus backend;
// TestSafetensorsFuzzCorpusCurrent checks it is what this generator
// writes (XO_SAFETENSORSFUZZ_WRITE=1 rewrites it). TestSafetensorsFuzz
// runs a fresh seed (XO_SAFETENSORSFUZZ_SEED, default 2;
// XO_SAFETENSORSFUZZ_N cases, default 2000) on
// XO_SAFETENSORSFUZZ_BACKENDS (default arm64 and llvm).
package stdtest

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/hostile"
)

// stzDtypes are the reference's Dtype with each one's bits.
var stzDtypes = []struct {
	name string
	bits int64
}{
	{"BOOL", 8}, {"F4", 4}, {"F6_E2M3", 6}, {"F6_E3M2", 6}, {"U8", 8}, {"I8", 8},
	{"F8_E5M2", 8}, {"F8_E4M3", 8}, {"F8_E8M0", 8}, {"F8_E4M3FNUZ", 8}, {"F8_E5M2FNUZ", 8},
	{"U16", 16}, {"I16", 16}, {"F16", 16}, {"BF16", 16},
	{"U32", 32}, {"I32", 32}, {"F32", 32}, {"C64", 64}, {"U64", 64}, {"I64", 64}, {"F64", 64},
}

func stzElemBits(dtype string) (int64, bool) {
	for _, d := range stzDtypes {
		if d.name == dtype {
			return d.bits, true
		}
	}
	return 0, false
}

// stzNames are tensor and metadata names: plain, dotted as models name
// them, empty, escaped in JSON, and past ASCII.
var stzNames = []string{"w", "model.layers.0.mlp.up_proj.weight", "", "a\"b", "back\\slash", "tab\there", "\u0001ctl", "ünï", "日本", "😀", "$x", "<&>", "lm_head", "b"}

// stzTensor is one tensor of a header as its JSON writes it: numbers as
// literals (a hostile one may be past Int), a field left out when its
// literal is "".
type stzTensor struct {
	name, dtype string
	shape       []string
	offsets     []string
	noDtype     bool
	noShape     bool
	noOffsets   bool
}

type stzFile struct {
	tensors []stzTensor
	meta    [][2]string
	metaAt  int // the metadata's place among the tensors, -1 for none
	pad     int
	notObj  string // a header that is not an object, when set
	badUTF8 bool   // a 0xff byte inside the first tensor's name
	badMeta string // a metadata value that is not a string, or metadata that is not an object, when set
	data    []byte
}

func stzQuote(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func (f stzFile) header() []byte {
	if f.notObj != "" {
		return []byte(f.notObj)
	}
	var parts []string
	meta := func() {
		var kv []string
		for _, p := range f.meta {
			kv = append(kv, stzQuote(p[0])+":"+stzQuote(p[1]))
		}
		switch {
		case strings.HasPrefix(f.badMeta, "{"):
			parts = append(parts, `"__metadata__":`+f.badMeta)
		case f.badMeta != "":
			parts = append(parts, `"__metadata__":{`+strings.Join(append(kv, `"bad":`+f.badMeta), ",")+`}`)
		default:
			parts = append(parts, `"__metadata__":{`+strings.Join(kv, ",")+`}`)
		}
	}
	for i, t := range f.tensors {
		if i == f.metaAt {
			meta()
		}
		var fs []string
		if !t.noDtype {
			fs = append(fs, `"dtype":`+stzQuote(t.dtype))
		}
		if !t.noShape {
			fs = append(fs, `"shape":[`+strings.Join(t.shape, ",")+`]`)
		}
		if !t.noOffsets {
			fs = append(fs, `"data_offsets":[`+strings.Join(t.offsets, ",")+`]`)
		}
		name := stzQuote(t.name)
		if i == 0 && f.badUTF8 {
			name = `"` + t.name + "\xff" + `"`
		}
		parts = append(parts, name+":{"+strings.Join(fs, ",")+"}")
	}
	if f.metaAt >= len(f.tensors) {
		meta()
	}
	return []byte("{" + strings.Join(parts, ",") + "}" + strings.Repeat(" ", f.pad))
}

func (f stzFile) bytes() []byte {
	h := f.header()
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
	return append(append(out, h...), f.data...)
}

// stzMul is Int's checked multiply.
func stzMul(a, b int64) (int64, bool) {
	p := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	if !p.IsInt64() {
		return 0, false
	}
	return p.Int64(), true
}

// stzEval is the reference: "err", or the summary the Xo test prints.
func stzEval(f stzFile) string {
	if f.notObj != "" || f.badUTF8 || f.badMeta != "" {
		return "err"
	}
	limit := int64(len(f.data))
	var sum strings.Builder
	for _, t := range f.tensors {
		if t.noDtype || t.noShape || t.noOffsets {
			return "err"
		}
		es, ok := stzElemBits(t.dtype)
		if !ok {
			return "err"
		}
		var dims []int64
		for _, s := range t.shape {
			d, err := strconv.ParseInt(s, 10, 64)
			if err != nil || d < 0 {
				return "err"
			}
			dims = append(dims, d)
		}
		if len(t.offsets) != 2 {
			return "err"
		}
		a, err1 := strconv.ParseInt(t.offsets[0], 10, 64)
		b, err2 := strconv.ParseInt(t.offsets[1], 10, 64)
		if err1 != nil || err2 != nil || a < 0 || b < a || b > limit {
			return "err"
		}
		n := es
		for _, d := range dims {
			if n, ok = stzMul(n, d); !ok {
				return "err"
			}
		}
		// sized in bits, as the reference: whole bytes only
		if n%8 != 0 || n/8 != b-a {
			return "err"
		}
		fmt.Fprintf(&sum, "%s %s ", hex.EncodeToString([]byte(t.name)), t.dtype)
		for _, d := range dims {
			fmt.Fprintf(&sum, "%d,", d)
		}
		fmt.Fprintf(&sum, " %d %d %s;", a, b-a, hex.EncodeToString(f.data[a:b]))
	}
	// the reference's validate: ordered by range, the tensors cover the
	// data from 0 to its end
	type rng struct{ a, n int64 }
	var rs []rng
	for _, t := range f.tensors {
		a, _ := strconv.ParseInt(t.offsets[0], 10, 64)
		b, _ := strconv.ParseInt(t.offsets[1], 10, 64)
		rs = append(rs, rng{a, b - a})
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].a < rs[j].a || (rs[i].a == rs[j].a && rs[i].n < rs[j].n) })
	end := int64(0)
	for _, x := range rs {
		if x.a != end {
			return "err"
		}
		end = x.a + x.n
	}
	if end != limit {
		return "err"
	}
	keys := map[string]string{}
	for _, p := range f.meta {
		keys[p[0]] = p[1]
	}
	if f.metaAt < 0 {
		keys = nil
	}
	var ks []string
	for k := range keys {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Fprintf(&sum, "%s=%s;", hex.EncodeToString([]byte(k)), hex.EncodeToString([]byte(keys[k])))
	}
	return sum.String()
}

// stzValid makes a file load accepts.
func stzValid(r *rand.Rand) stzFile {
	var f stzFile
	nt := r.Intn(5)
	perm := r.Perm(len(stzNames))
	pos := int64(0)
	for i := 0; i < nt; i++ {
		d := stzDtypes[r.Intn(len(stzDtypes))]
		var shape []string
		n := d.bits
		for k := r.Intn(4); k > 0; k-- {
			x := int64(r.Intn(4))
			n *= x
			shape = append(shape, strconv.FormatInt(x, 10))
		}
		if n%8 != 0 && r.Intn(30) != 0 {
			// F4 and F6 fill whole bytes (1 in 30 do not, which the
			// reference refuses)
			n *= 4
			shape = append(shape, "4")
		}
		n /= 8
		if r.Intn(30) == 0 {
			// a gap, which the reference refuses
			pos += int64(r.Intn(3))
		}
		f.tensors = append(f.tensors, stzTensor{name: stzNames[perm[i]], dtype: d.name, shape: shape,
			offsets: []string{strconv.FormatInt(pos, 10), strconv.FormatInt(pos+n, 10)}})
		pos += n
	}
	// header order need not be byte order
	if r.Intn(2) == 0 {
		r.Shuffle(len(f.tensors), func(i, j int) { f.tensors[i], f.tensors[j] = f.tensors[j], f.tensors[i] })
	}
	f.metaAt = -1
	if r.Intn(2) == 0 {
		f.metaAt = r.Intn(nt + 1)
		mp := r.Perm(len(stzNames))
		for k := r.Intn(4); k > 0; k-- {
			f.meta = append(f.meta, [2]string{stzNames[mp[k]], stzNames[r.Intn(len(stzNames))]})
		}
	}
	if r.Intn(3) == 0 {
		f.pad = r.Intn(8)
	}
	extra := 0
	if r.Intn(30) == 0 {
		extra = r.Intn(4)
	}
	f.data = make([]byte, pos+int64(extra))
	r.Read(f.data)
	return f
}

func stzHostileNum(r *rand.Rand) string {
	if r.Intn(2) == 0 {
		return strconv.FormatInt(hostile.Pick(r, hostile.Ints()), 10)
	}
	return strconv.FormatUint(hostile.Pick(r, hostile.Uints()), 10)
}

// stzFault gives f one fault of a hostile header (f has a tensor).
func stzFault(r *rand.Rand, f stzFile) stzFile {
	ts := append([]stzTensor(nil), f.tensors...)
	i := r.Intn(len(ts))
	t := ts[i]
	t.shape = append([]string(nil), t.shape...)
	t.offsets = append([]string(nil), t.offsets...)
	switch r.Intn(10) {
	case 0:
		t.dtype = hostile.Pick(r, []string{"F8", "f32", "", "I128", "F32 ", "F4 "})
	case 1:
		if len(t.shape) == 0 {
			t.shape = append(t.shape, "1")
		}
		t.shape[r.Intn(len(t.shape))] = stzHostileNum(r)
		// a second dimension makes the product's overflow likelier
		if r.Intn(2) == 0 {
			t.shape = append(t.shape, stzHostileNum(r))
		}
	case 2:
		t.offsets[r.Intn(2)] = stzHostileNum(r)
	case 3:
		b, _ := strconv.ParseInt(t.offsets[1], 10, 64)
		t.offsets[1] = strconv.FormatInt(b+int64(r.Intn(2)*2-1), 10)
	case 4:
		switch r.Intn(3) {
		case 0:
			t.noDtype = true
		case 1:
			t.noShape = true
		default:
			t.noOffsets = true
		}
	case 5:
		t.shape = append(t.shape, hostile.Pick(r, []string{"null", `"2"`, "1.5", "[]", "true"}))
	case 6:
		if r.Intn(2) == 0 {
			t.offsets = t.offsets[:r.Intn(2)]
		} else {
			t.offsets = append(t.offsets, t.offsets[1])
		}
	case 7:
		f.notObj = hostile.Pick(r, []string{"[]", `"x"`, "null", "1", "[{}]"})
	case 8:
		if f.metaAt < 0 {
			f.metaAt = 0
		}
		f.badMeta = hostile.Pick(r, []string{"1", "null", "true", "[]", `{"a":"b"}`, "{}"})
		if f.badMeta == "{}" || f.badMeta == `{"a":"b"}` {
			// an object as a value: not a string
			f.badMeta = `{"x":` + f.badMeta + `}`
		}
	default:
		f.badUTF8 = true
		i = 0
		t = ts[0]
	}
	ts[i] = t
	f.tensors = ts
	return f
}

// stzMutate changes a file's bytes; the answer is open.
func stzMutate(r *rand.Rand, f stzFile) []byte {
	b := f.bytes()
	hl := len(f.header())
	switch r.Intn(5) {
	case 0:
		if len(b) > 0 {
			b[r.Intn(len(b))] ^= byte(1 + r.Intn(255))
		}
	case 1:
		i := r.Intn(len(b) + 1)
		b = append(b[:i:i], append([]byte{byte(r.Intn(256))}, b[i:]...)...)
	case 2:
		b = b[:r.Intn(len(b)+1)]
	case 3:
		binary.LittleEndian.PutUint64(b, hostile.Pick(r, hostile.Lengths(64)))
	default:
		// a number of the header replaced by a hostile run of digits
		h := string(b[8 : 8+hl])
		var at []int
		for i := 0; i < len(h); i++ {
			if h[i] >= '0' && h[i] <= '9' && (i == 0 || h[i-1] < '0' || h[i-1] > '9') {
				at = append(at, i)
			}
		}
		if len(at) == 0 {
			break
		}
		s := at[r.Intn(len(at))]
		e := s
		for e < len(h) && h[e] >= '0' && h[e] <= '9' {
			e++
		}
		h = h[:s] + hostile.Pick(r, hostile.Digits()) + h[e:]
		nb := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
		b = append(append(nb, h...), b[8+hl:]...)
	}
	return b
}

type stzCase struct {
	file []byte
	want string // "err", "any", or the summary
}

func stzCases(r *rand.Rand, n int) []stzCase {
	cs := make([]stzCase, 0, n)
	for len(cs) < n {
		f := stzValid(r)
		switch k := r.Intn(10); {
		case k < 3:
			cs = append(cs, stzCase{f.bytes(), stzEval(f)})
		case k < 7 && len(f.tensors) > 0:
			g := stzFault(r, f)
			cs = append(cs, stzCase{g.bytes(), stzEval(g)})
		default:
			cs = append(cs, stzCase{stzMutate(r, f), "any"})
		}
	}
	return cs
}

const stzCheckXo = `use std/safetensors

// Every tensor in header order (name, dtype, shape, begin, size, bytes),
// then the metadata by key; get finds each tensor, floats reads each
// float tensor's count.
fn summary(f: safetensors.File) -> Str {
  var s = ""
  for t in f.tensors {
    let g = f.get(t.name) ?? fault("get ${t.name} found nothing")
    if g.offset != t.offset || g.size != t.size {
      fault("get ${t.name} gave another tensor")
    }
    if t.dtype == "F32" || t.dtype == "F16" || t.dtype == "BF16" {
      let fl = f.floats(t) ?? e => fault("floats ${t.name}: ${e}")
      if fl.len() != t.count() {
        fault("floats ${t.name}: ${fl.len()} values for ${t.count()}")
      }
    }
    var dims = ""
    for d in t.shape {
      dims = dims + "${d},"
    }
    s = s + "${t.name.bytes().to_hex()} ${t.dtype} ${dims} ${t.offset} ${t.size} ${f.region(t).bytes(0, t.size).to_hex()};"
  }
  for k in f.metadata.keys().sort() {
    let v = f.metadata.get(k) ?? ""
    s = s + "${k.bytes().to_hex()}=${v.bytes().to_hex()};"
  }
  s
}

// A loaded file's invariants, whatever its bytes.
fn check(f: safetensors.File) -> Str {
  for t in f.tensors {
    if t.offset < 0 || t.size < 0 || f.region(t).len() != t.size {
      fault("${t.name}: region of ${f.region(t).len()} for ${t.size} bytes at ${t.offset}")
    }
    if f.region(t).bytes(0, t.size).len() != t.size {
      fault("${t.name}: bytes of its region")
    }
    match f.get(t.name) {
      None => fault("get ${t.name} found nothing")
      Some(_) => {}
    }
  }
  "any"
}

test "std/safetensors loads hostile files as the format's rules say" {
  var bad: List[Str] = []
  var i = 0
  for (h, want) in CASES {
    let path = "stz${i}.safetensors"
    i += 1
    os.fs.write(path, Bytes.from_hex(h).or_fault("hex")) ?? e => fault("${e}")
    let got = match safetensors.load(os.fs, path) {
      Ok(f) => {
        if want == "any" {
          check(f)
        } else {
          if !f.tensors.is_empty() {
            let t = f.tensors[0]
            let m = f.mapped(os.fs, t) ?? e => fault("mapped ${t.name}: ${e}")
            if m.to_hex() != f.region(t).bytes(0, t.size).to_hex() {
              fault("mapped ${t.name} differs from its region")
            }
          }
          summary(f)
        }
      }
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

func stzXoFile(seed int64, cases []stzCase) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Generated by internal/stdtest/safetensorsfuzz_test.go (seed %d, %d cases);\n", seed, len(cases))
	b.WriteString("// do not edit: XO_SAFETENSORSFUZZ_WRITE=1 go test ./internal/stdtest -run\n")
	b.WriteString("// TestSafetensorsFuzzCorpusCurrent rewrites it.\n")
	b.WriteString(stzCheckXo)
	b.WriteString("\n/// (file hex, \"err\", \"any\" or the summary)\nconst CASES: List[(Str, Str)] = [\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "  (%q, %q),\n", hex.EncodeToString(c.file), c.want)
	}
	b.WriteString("]\n")
	return b.String()
}

// stzCoverage fails when the cases stop reaching loads, each kind of
// error and mutated files.
func stzCoverage(t *testing.T, cases []stzCase) {
	t.Helper()
	ok, bad, any, empty := 0, 0, 0, 0
	for _, c := range cases {
		switch c.want {
		case "err":
			bad++
		case "any":
			any++
		case "":
			empty++
		default:
			ok++
		}
	}
	n := len(cases)
	if ok < n/5 || bad < n/5 || any < n/5 || empty < n/100 {
		t.Fatalf("coverage fell: %d load, %d errors, %d mutated, %d empty files of %d", ok, bad, any, empty, n)
	}
}

const stzCorpus = "testdata/corpus/safetensorsfuzz/safetensorsfuzz_test.xo"

// TestSafetensorsFuzzCorpusCurrent: the committed corpus is what seed 1
// writes.
func TestSafetensorsFuzzCorpusCurrent(t *testing.T) {
	cases := stzCases(rand.New(rand.NewSource(1)), 300)
	stzCoverage(t, cases)
	bxCorpusCurrent(t, stzCorpus, "XO_SAFETENSORSFUZZ_WRITE", stzXoFile(1, cases))
}

// TestSafetensorsFuzz runs a fresh seed's cases.
func TestSafetensorsFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("the safetensors fuzz is a heavy test; its seed 1 corpus runs in TestStdCorpora")
	}
	seed := int64(envInt(t, "XO_SAFETENSORSFUZZ_SEED", 2))
	n := envInt(t, "XO_SAFETENSORSFUZZ_N", 2000)
	cases := stzCases(rand.New(rand.NewSource(seed)), n)
	runFuzzDir(t, "safetensorsfuzz_test.xo", stzXoFile(seed, cases), envBackends("XO_SAFETENSORSFUZZ_BACKENDS", []string{"arm64", "llvm"}), len(cases))
}
