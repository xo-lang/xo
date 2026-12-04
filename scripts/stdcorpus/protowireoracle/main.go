// Command protowireoracle prints the std/protowire corpus: seeded random
// protobuf wire messages (every wire type, nested groups, edge field numbers,
// varints of every length) and changed ones (cut short, a reserved wire type,
// field number 0, an overlong varint, a length past the end, an end group
// that does not match, groups nested past the limit), each walked with
// protobuf-go v1.36.12's protowire.ConsumeTag and ConsumeFieldValue; and
// varints and tags written with AppendVarint and AppendTag, as an in-module
// test of std/protowire (its Fld fields are std's own). std/protowire's
// walk must give the same fields or the same error, and wv and wtag the same
// bytes. XO_PROTOWIREFUZZ_SEED (default 0, the committed corpus) is added to
// the seed, for the fresh cases of TestProtowireFuzz (task #116). It is its
// own module so the repository's go.mod has no third-party requirement.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"

	"stdcorpus/protowireoracle/hostile"
)

func fuzzSeed() int64 {
	seed, _ := strconv.ParseInt(os.Getenv("XO_PROTOWIREFUZZ_SEED"), 10, 64)
	return seed
}

// errName is the std/protobuf ProtoErr variant for protowire's error code.
func errName(n int) string {
	switch n {
	case -1:
		return "err:Truncated"
	case -2:
		return "err:BadTag"
	case -3:
		return "err:Overflow"
	case -4:
		return "err:BadWire"
	case -5:
		return "err:EndGroup"
	case -6:
		return "err:Recursion"
	}
	return "err:code" + strconv.Itoa(n)
}

// walk lists b's fields as num/wire/value/data hex/raw length, or the error.
func walk(b []byte) string {
	var sb strings.Builder
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return errName(n)
		}
		m := protowire.ConsumeFieldValue(num, typ, b[n:])
		if m < 0 {
			return errName(m)
		}
		var v uint64
		var d []byte
		switch typ {
		case protowire.VarintType:
			v, _ = protowire.ConsumeVarint(b[n:])
		case protowire.Fixed64Type:
			v, _ = protowire.ConsumeFixed64(b[n:])
		case protowire.Fixed32Type:
			x, _ := protowire.ConsumeFixed32(b[n:])
			v = uint64(x)
		case protowire.BytesType:
			d, _ = protowire.ConsumeBytes(b[n:])
		case protowire.StartGroupType:
			d, _ = protowire.ConsumeGroup(num, b[n:])
		}
		fmt.Fprintf(&sb, "%d/%d/%d/%x/%d;", num, typ, int64(v), d, n+m)
		b = b[n+m:]
	}
	return sb.String()
}

func num(r *rand.Rand) protowire.Number {
	switch r.Intn(4) {
	case 0:
		return []protowire.Number{1, 2, 15, 16, 2047, 2048, 18999, 19000, 19999, 20000, protowire.MaxValidNumber}[r.Intn(11)]
	case 1:
		return protowire.Number(1 + r.Intn(int(protowire.MaxValidNumber)))
	}
	return protowire.Number(1 + r.Intn(40))
}

func varint(r *rand.Rand) uint64 {
	switch r.Intn(4) {
	case 0:
		return hostile.Pick(r, append(hostile.Uints(), 127, 128, 16383, 16384)) // task #352
	case 1:
		return r.Uint64() >> uint(r.Intn(64))
	}
	return uint64(r.Intn(300))
}

func msg(r *rand.Rand, depth int) []byte {
	var b []byte
	for k := r.Intn(6); k > 0; k-- {
		n := num(r)
		switch r.Intn(6) {
		case 0, 1:
			b = protowire.AppendTag(b, n, protowire.VarintType)
			b = protowire.AppendVarint(b, varint(r))
		case 2:
			b = protowire.AppendTag(b, n, protowire.Fixed64Type)
			b = protowire.AppendFixed64(b, r.Uint64())
		case 3:
			b = protowire.AppendTag(b, n, protowire.Fixed32Type)
			b = protowire.AppendFixed32(b, r.Uint32())
		case 4:
			var d []byte
			if depth < 3 && r.Intn(2) == 0 {
				d = msg(r, depth+1)
			} else {
				d = make([]byte, r.Intn(20))
				r.Read(d)
				if r.Intn(2) == 0 {
					d = []byte([]string{"", "hello", "é日本", "a\x00b"}[r.Intn(4)])
				}
			}
			b = protowire.AppendTag(b, n, protowire.BytesType)
			b = protowire.AppendBytes(b, d)
		case 5:
			if depth < 3 {
				b = protowire.AppendTag(b, n, protowire.StartGroupType)
				b = append(b, msg(r, depth+1)...)
				b = protowire.AppendTag(b, n, protowire.EndGroupType)
			}
		}
	}
	return b
}

// change makes b invalid, or valid in an unusual way.
func change(r *rand.Rand, b []byte) []byte {
	at := 0
	if len(b) > 0 {
		at = r.Intn(len(b) + 1)
	}
	head, tail := append([]byte{}, b[:at]...), b[at:]
	switch r.Intn(9) {
	case 0:
		return b[:at]
	case 1:
		if len(b) > 0 {
			c := append([]byte{}, b...)
			c[r.Intn(len(c))] = byte(r.Intn(256))
			return c
		}
	case 2:
		head = protowire.AppendVarint(head, uint64(num(r))<<3|uint64(6+r.Intn(2)))
	case 3:
		head = protowire.AppendVarint(head, uint64(r.Intn(8)))
	case 4:
		// an overlong varint: ten bytes with a last byte past 1, or eleven
		head = append(head, 8)
		for i := 0; i < 9; i++ {
			head = append(head, 0x80|byte(r.Intn(128)))
		}
		head = append(head, []byte{0x02, 0x01, 0x80, 0x00}[r.Intn(4)])
	case 5:
		head = protowire.AppendTag(head, num(r), protowire.BytesType)
		// a bytes length from the hostile dictionary (task #352)
		head = protowire.AppendVarint(head, hostile.Pick(r, append(hostile.Lengths(64), 1000, 1<<40)))
	case 6:
		head = protowire.AppendTag(head, num(r), protowire.EndGroupType)
	case 7:
		n := num(r)
		head = protowire.AppendTag(head, n, protowire.StartGroupType)
		head = protowire.AppendTag(head, n%protowire.MaxValidNumber+1, protowire.EndGroupType)
	case 8:
		// a tag past MaxValidNumber, or one past int32
		head = protowire.AppendVarint(head, uint64([]int64{int64(protowire.MaxValidNumber) + 1, math.MaxInt32, math.MaxInt32 + 1, 1 << 40}[r.Intn(4)])<<3)
		head = append(head, 0)
	}
	return append(head, tail...)
}

func main() {
	r := rand.New(rand.NewSource(616 + fuzzSeed()))
	var o strings.Builder
	fmt.Fprintf(&o, "// Generated by scripts/stdcorpus/protowireoracle (seed %d) from protobuf-go v1.36.12's\n// protowire (Copyright 2018 The Go Authors, BSD-style license). Do not edit:\n// XO_PROTOWIREFUZZ_WRITE=1 go test ./internal/stdtest -run TestProtowireFuzzCorpusCurrent\n// rewrites it.\n", fuzzSeed())
	o.WriteString(`
use std/protobuf

fn walked(b: Bytes) -> Str {
  match walk(b) {
    Ok(fs) => fs.map(fn(f: Fld) -> Str { "${f.num}/${f.wire}/${f.v}/${f.data.to_hex()}/${f.raw.len()};" }).join("")
    Err(e) => "err:" + match e {
      protobuf.ProtoErr.Truncated => "Truncated"
      protobuf.ProtoErr.Overflow => "Overflow"
      protobuf.ProtoErr.BadTag => "BadTag"
      protobuf.ProtoErr.BadWire(_) => "BadWire"
      protobuf.ProtoErr.EndGroup => "EndGroup"
      protobuf.ProtoErr.Recursion => "Recursion"
      protobuf.ProtoErr.BadLength => "BadLength"
      protobuf.ProtoErr.Utf8 => "Utf8"
      _ => "other"
    }
  }
}

test "walk reads protowire's fields, or fails where ConsumeTag and ConsumeFieldValue do" {
  var bad: List[(Int, Str, Str)] = []
  for (i, (b, want)) in WALK.indexed() {
    var got = ""
    if b.starts_with("deep:") {
      let n = Int.parse(b[5..]).or_fault("deep")
      var o = BytesBuilder.new()
      for _ in 0..n {
        o.write_byte(0x0b)
      }
      for _ in 0..n {
        o.write_byte(0x0c)
      }
      got = walked(o.freeze())
      if !got.starts_with("err:") {
        got = "ok"
      }
    } else {
      got = walked(Bytes.from_hex(b).or_fault("hex"))
    }
    if got != want {
      bad.push((i, got, want))
    }
  }
  expect(bad[0..(if bad.len() < 10 { bad.len() } else { 10 })]) == []
}

test "wv and wtag write protowire's AppendVarint and AppendTag" {
  var bad: List[(Int, Str, Str)] = []
  for (i, (n, v, want)) in WRITE.indexed() {
    var o = BytesBuilder.new()
    wv(o, v)
    if n > 0 {
      wtag(o, n, i % 6)
    }
    let got = o.freeze().to_hex()
    if got != want {
      bad.push((i, got, want))
    }
  }
  expect(bad[0..(if bad.len() < 10 { bad.len() } else { 10 })]) == []
}

test "wire_test.go: walk reads the boundary fields of protowire's own tests" {
  var bad: List[(Int, Str, Str)] = []
  for (i, (b, want)) in WIRE.indexed() {
    let got = walked(Bytes.from_hex(b).or_fault("hex"))
    if got != want {
      bad.push((i, got, want))
    }
  }
  expect(bad[0..(if bad.len() < 10 { bad.len() } else { 10 })]) == []
}

test "wire_test.go: wv and wtag write the boundaries of protowire's own tests" {
  var bad: List[(Int, Str, Str)] = []
  for (i, (n, w, v, want)) in WIREWRITE.indexed() {
    var o = BytesBuilder.new()
    wv(o, v)
    if w >= 0 {
      wtag(o, n, w)
    }
    let got = o.freeze().to_hex()
    if got != want {
      bad.push((i, got, want))
    }
  }
  expect(bad[0..(if bad.len() < 10 { bad.len() } else { 10 })]) == []
}

/// (the message in hex, protowire's walk: num/wire/value/data/raw length per field, or err:Kind)
const WALK: List[(Str, Str)] = [
`)
	// groups nested n deep (field 1), around protowire's limit: the row's
	// input is deep:n, which walked expands
	for _, n := range []int{1, 2, 100, 9998, 9999, 10000, 10001, 10002, 9990 + r.Intn(20)} {
		var b []byte
		for i := 0; i < n; i++ {
			b = protowire.AppendTag(b, 1, protowire.StartGroupType)
		}
		for i := 0; i < n; i++ {
			b = protowire.AppendTag(b, 1, protowire.EndGroupType)
		}
		w := walk(b)
		if !strings.HasPrefix(w, "err:") {
			w = "ok"
		}
		fmt.Fprintf(&o, "  (\"deep:%d\", %q),\n", n, w)
	}
	for i := 0; i < 1500; i++ {
		b := msg(r, 0)
		if r.Intn(2) == 0 {
			b = change(r, b)
		}
		fmt.Fprintf(&o, "  (%q, %q),\n", hex.EncodeToString(b), walk(b))
	}
	o.WriteString("]\n\n/// (field number or 0, a varint as Int, protowire's AppendVarint then AppendTag(num, row index % 6) in hex)\nconst WRITE: List[(Int, Int, Str)] = [\n")
	for i := 0; i < 600; i++ {
		v := varint(r)
		n := protowire.Number(0)
		if r.Intn(4) != 0 {
			n = num(r)
		}
		b := protowire.AppendVarint(nil, v)
		if n > 0 {
			b = protowire.AppendTag(b, n, protowire.Type(i%6))
		}
		fmt.Fprintf(&o, "  (%d, %d, %q),\n", n, int64(v), hex.EncodeToString(b))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (hex, walk: num/wire/value/data/raw length per field, or err:Kind) the\n/// cases of protobuf-go v1.36.12's encoding/protowire/wire_test.go (TestTag,\n/// TestVarint, TestFixed32, TestFixed64, TestBytes, TestGroup, TestField),\n/// each a whole message: the case's value behind the tag its Consume reads.\nconst WIRE: List[(Str, Str)] = [\n")
	for _, b := range wireCases() {
		fmt.Fprintf(&o, "  (%q, %q),\n", hex.EncodeToString(b), walk(b))
	}
	o.WriteString("]\n")

	o.WriteString("\n/// (field number, wire type or -1 for none, a varint as Int, AppendVarint then AppendTag in hex)\n/// the boundaries of wire_test.go's TestVarint and TestTag\nconst WIREWRITE: List[(Int, Int, Int, Str)] = [\n")
	for _, c := range wireWriteCases() {
		b := protowire.AppendVarint(nil, c.v)
		if c.wire >= 0 {
			b = protowire.AppendTag(b, c.num, c.wire)
		}
		fmt.Fprintf(&o, "  (%d, %d, %d, %q),\n", c.num, int(c.wire), int64(c.v), hex.EncodeToString(b))
	}
	o.WriteString("]\n")
	o.WriteString(propTest)
	fmt.Print(o.String())
}

// wireCases are the byte sequences of protobuf-go v1.36.12's
// encoding/protowire/wire_test.go (Copyright 2018 The Go Authors, BSD-style
// license): TestTag, TestVarint, TestFixed32, TestFixed64, TestBytes,
// TestGroup and TestField, each as a whole message.
func wireCases() [][]byte {
	var out [][]byte
	add := func(b []byte) { out = append(out, b) }
	tag := func(n protowire.Number, t protowire.Type) []byte {
		return protowire.AppendTag(nil, n, t)
	}
	// TestVarint: truncation at every length, ten continuation bytes, the
	// boundaries where the encoding's length changes, and the denormalized
	// forms (a value that could be shorter, but is not).
	for n := 1; n <= 9; n++ {
		add(append(tag(1, protowire.VarintType), bytes.Repeat([]byte{0x80}, n)...))
	}
	add(append(tag(1, protowire.VarintType), bytes.Repeat([]byte{0x80}, 10)...))
	add(append(tag(1, protowire.VarintType), 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02))
	for _, v := range []uint64{0, 1, 0x7f, 0x80, 0x3fff, 0x4000, 0x1fffff, 0x200000, 0xfffffff, 0x10000000, 0x7ffffffff, 0x800000000, 0x3ffffffffff, 0x40000000000, 0x1ffffffffffff, 0x2000000000000, 0xffffffffffffff, 0x100000000000000, 0x7fffffffffffffff, 0x8000000000000000, math.MaxUint64} {
		add(protowire.AppendVarint(tag(1, protowire.VarintType), v))
	}
	for _, extra := range [][]byte{
		{0x81, 0x00},
		{0x81, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
		{0x81, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
	} {
		add(append(tag(1, protowire.VarintType), extra...))
	}
	// TestFixed32 and TestFixed64: short input, and the extreme values.
	add(tag(1, protowire.Fixed32Type))
	add(append(tag(1, protowire.Fixed32Type), 0, 0, 0))
	for _, v := range []uint32{0, math.MaxUint32, 0xf0e1d2c3} {
		add(protowire.AppendFixed32(tag(1, protowire.Fixed32Type), v))
	}
	add(tag(1, protowire.Fixed64Type))
	add(append(tag(1, protowire.Fixed64Type), 0, 0, 0, 0, 0, 0, 0))
	for _, v := range []uint64{0, math.MaxUint64, 0xf0e1d2c3b4a59687} {
		add(protowire.AppendFixed64(tag(1, protowire.Fixed64Type), v))
	}
	// TestBytes: short input, an empty value, 5 and 250 bytes, a denormalized
	// length of 5, and one that is five bytes short.
	add(tag(1, protowire.BytesType))
	add(append(tag(1, protowire.BytesType), 0x01))
	add(protowire.AppendBytes(tag(1, protowire.BytesType), nil))
	add(protowire.AppendBytes(tag(1, protowire.BytesType), []byte("hello")))
	add(protowire.AppendBytes(tag(1, protowire.BytesType), []byte(strings.Repeat("hello", 50))))
	add(append(tag(1, protowire.BytesType), 0x85, 0x80, 0x00, 'h', 'e', 'l', 'l', 'o'))
	add(append(tag(1, protowire.BytesType), 0x85, 0x80, 0x00, 'h', 'e', 'l', 'l'))
	// TestGroup: a start tag alone, field 0, an end tag before a start, a
	// matching end tag, and groups whose END_GROUP tag is not minimally
	// encoded (ac 80 00, and an empty group's 8c 80 00): data is the body
	// before the end tag's actual start (task #1261).
	add(tag(5, protowire.StartGroupType))
	add(tag(0, protowire.StartGroupType))
	add(tag(2, protowire.EndGroupType))
	add(tag(1, protowire.EndGroupType))
	add(append(append(tag(5, protowire.StartGroupType), 0x2d, 0xc3, 0xd2, 0xe1, 0xf0), tag(5, protowire.EndGroupType)...))
	add(append(append(tag(5, protowire.StartGroupType), 0x2d, 0xc3, 0xd2, 0xe1, 0xf0), 0xac, 0x80, 0x00))
	add(append(tag(1, protowire.StartGroupType), 0x8c, 0x80, 0x00))
	// TestField: every wire type inside a group, groups nested four deep, a
	// nested one without its end tag, one without the outer end tag, field 0
	// inside, and the reserved wire type 6 inside.
	add(mustHex("c3b80208959aef3a6515cd5b07d90715cd5b0700000000924d0568656c6c6fcb830658959aef3ae54b15cd5b07998f3c15cd5b070000000092ff892f07676f6f64627965cc8306c4b802"))
	add(mustHex("0bb301eb14e39502e49502ec14b4010c"))
	var nested []byte
	for _, n := range []protowire.Number{1, 22, 333, 4444} {
		nested = protowire.AppendTag(nested, n, protowire.StartGroupType)
	}
	for _, n := range []protowire.Number{333, 22, 1} {
		nested = protowire.AppendTag(nested, n, protowire.EndGroupType)
	}
	add(nested)
	var noEnd []byte
	for _, n := range []protowire.Number{1, 22, 333, 4444} {
		noEnd = protowire.AppendTag(noEnd, n, protowire.StartGroupType)
	}
	for _, n := range []protowire.Number{4444, 333, 22} {
		noEnd = protowire.AppendTag(noEnd, n, protowire.EndGroupType)
	}
	add(noEnd)
	var zeroField []byte
	for _, n := range []protowire.Number{1, 22, 333, 4444, 0} {
		zeroField = protowire.AppendTag(zeroField, n, protowire.VarintType)
	}
	add(zeroField)
	var wireSix []byte
	for _, n := range []protowire.Number{1, 22, 333} {
		wireSix = protowire.AppendTag(wireSix, n, protowire.StartGroupType)
	}
	wireSix = append(wireSix, 0x0e)
	for _, n := range []protowire.Number{333, 22, 1} {
		wireSix = protowire.AppendTag(wireSix, n, protowire.EndGroupType)
	}
	add(wireSix)
	// TestTag: field 0, the first and last reserved numbers, the maximum
	// number, and a tag varint past 32 bits.
	add(append(tag(0, protowire.Fixed32Type), 0, 0, 0, 0))
	add(protowire.AppendBytes(tag(protowire.FirstReservedNumber, protowire.BytesType), []byte("x")))
	add(append(tag(protowire.LastReservedNumber, protowire.StartGroupType), tag(protowire.LastReservedNumber, protowire.EndGroupType)...))
	add(protowire.AppendVarint(tag(protowire.MaxValidNumber, protowire.VarintType), 0))
	add(protowire.AppendVarint(nil, (math.MaxInt32+1)<<3|uint64(protowire.VarintType)))
	return out
}

// wireWriteCases are wire_test.go's AppendVarint boundaries (TestVarint) and
// its AppendTag rows (TestTag).
func wireWriteCases() []struct {
	num  protowire.Number
	wire protowire.Type
	v    uint64
} {
	var out []struct {
		num  protowire.Number
		wire protowire.Type
		v    uint64
	}
	for _, v := range []uint64{0, 1, 0x7f, 0x80, 0x3fff, 0x4000, 0x1fffff, 0x200000, 0xfffffff, 0x10000000, 0x7ffffffff, 0x800000000, 0x3ffffffffff, 0x40000000000, 0x1ffffffffffff, 0x2000000000000, 0xffffffffffffff, 0x100000000000000, 0x7fffffffffffffff, 0x8000000000000000, math.MaxUint64} {
		out = append(out, struct {
			num  protowire.Number
			wire protowire.Type
			v    uint64
		}{wire: -1, v: v})
	}
	for _, t := range []struct {
		num  protowire.Number
		wire protowire.Type
	}{
		{0, protowire.Fixed32Type},
		{1, protowire.Fixed32Type},
		{protowire.FirstReservedNumber, protowire.BytesType},
		{protowire.LastReservedNumber, protowire.StartGroupType},
		{protowire.MaxValidNumber, protowire.VarintType},
	} {
		out = append(out, struct {
			num  protowire.Number
			wire protowire.Type
			v    uint64
		}{num: t.num, wire: t.wire})
	}
	return out
}

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// propTest is std/protowire's Go reference property (task #1365), part of
// the generated file because a std module has one test file: its cases go
// to internal/goref/protowire under `xo test --fuzz --ref`.
const propTest = `
// ---- the Go reference property (task #1365) ------------------------------
// protobuf-go v1.36.12 encoding/protowire answers through
// internal/goref/protowire (` + "`xo test --fuzz --ref`" + `): the consume
// readers of std/protobuf, walk, and the append writers, on generated bytes.

fn pw_kind(e: protobuf.ProtoErr) -> Str {
  match e {
    protobuf.ProtoErr.Truncated => "truncated"
    protobuf.ProtoErr.BadTag => "badtag"
    protobuf.ProtoErr.Overflow => "overflow"
    protobuf.ProtoErr.BadWire(_) => "badwire"
    protobuf.ProtoErr.EndGroup => "endgroup"
    protobuf.ProtoErr.Recursion => "recursion"
    _ => "other"
  }
}

fn pw_data(v: Bytes) -> Str {
  if v.is_empty() {
    "-"
  } else {
    v.to_hex()
  }
}

fn pw_word(b: Bytes) -> Int {
  var w = 0
  for i in 0..b.len() {
    w = w.wrapping_shl(8) | Int(b[i])
  }
  w
}

fn pw_u32(n: Int) -> Bytes {
  var o = BytesBuilder.new()
  var shift = 24
  while shift >= 0 {
    o.write_byte(UInt8((n >> shift) & 255))
    shift -= 8
  }
  o.freeze()
}

/// A varint's bytes: a canonical value at an edge, a run of continuation
/// bytes, or random bytes.
fn pw_varint(g: testing.Gen) -> Bytes {
  var o = BytesBuilder.new()
  let k = g.int_in(0, 2)
  if k == 0 {
    let v = g.pick([0, 1, 127, 128, 16383, 16384, 1048576, 2147483647, Int.max, -1, 300])
    wv(o, v)
  } else if k == 1 {
    for _ in 0..g.int_in(0, 11) {
      o.write_byte(UInt8(128 | g.int_in(0, 127)))
    }
    if !g.chance(3) {
      o.write_byte(UInt8(g.int_in(0, 3)))
    }
  } else {
    o.write(g.bytes(g.int_in(0, 12)))
  }
  o.freeze()
}

/// A message of 0 to 3 fields from the wire's kinds.
fn pw_message(g: testing.Gen) -> Bytes {
  var o = BytesBuilder.new()
  for _ in 0..g.int_in(0, 3) {
    let num = g.pick([1, 2, 3, 15, 16, 19000, 536870911])
    let wt = g.pick([0, 1, 2, 5, 3, 4, 6, 7])
    wtag(o, num, wt)
    if wt == 0 {
      o.write(pw_varint(g))
    } else if wt == 1 {
      let w = g.bytes(8) + Bytes.zeroed(8)
      o.write(w[0..8])
    } else if wt == 5 {
      let w = g.bytes(4) + Bytes.zeroed(4)
      o.write(w[0..4])
    } else if wt == 2 {
      let d = g.bytes(g.int_in(0, 6))
      wv(o, d.len())
      o.write(d)
    }
  }
  o.freeze()
}

fn pw_cut(g: testing.Gen, b: Bytes) -> Bytes {
  if b.is_empty() || !g.chance(3) {
    return b
  }
  b[0..g.int_in(0, b.len())]
}

test "the consume readers and the writers answer as Go's encoding/protowire (task #1365)" for g: testing.Gen {
  testing.reference("protowire")
  let k = g.int_in(0, 9)
  if k == 0 {
    let b = pw_cut(g, pw_varint(g))
    let got = match protobuf.read_varint(b, 0) {
      Ok((v, n)) => "ok ${v.to_bits()} ${n}"
      Err(e) => "err " + pw_kind(e)
    }
    g.expect("varint", b, got.bytes().to_hex())
    return
  }
  if k == 1 {
    let b = pw_cut(g, pw_varint(g))
    let got = match protobuf.read_tag(b, 0) {
      Ok((num, wire, n)) => "ok ${num} ${wire} ${n}"
      Err(e) => "err " + pw_kind(e)
    }
    g.expect("tag", b, got.bytes().to_hex())
    return
  }
  if k == 2 || k == 3 {
    let b = pw_cut(g, g.bytes(g.int_in(0, 10)))
    if k == 2 {
      let got = match protobuf.read_fixed32(b, 0) {
        Ok((v, n)) => "ok ${Int(v)} ${n}"
        Err(e) => "err " + pw_kind(e)
      }
      g.expect("fixed32", b, got.bytes().to_hex())
    } else {
      let got = match protobuf.read_fixed64(b, 0) {
        Ok((v, n)) => "ok ${v.to_bits()} ${n}"
        Err(e) => "err " + pw_kind(e)
      }
      g.expect("fixed64", b, got.bytes().to_hex())
    }
    return
  }
  if k == 4 {
    var o = BytesBuilder.new()
    let p = pw_varint(g)
    o.write(p)
    o.write(g.bytes(g.int_in(0, 8)))
    let b = pw_cut(g, o.freeze())
    let got = match protobuf.read_bytes(b, 0) {
      Ok((v, n)) => "ok ${pw_data(v)} ${n}"
      Err(e) => "err " + pw_kind(e)
    }
    g.expect("bytes", b, got.bytes().to_hex())
    return
  }
  if k == 5 {
    let num = g.pick([1, 2, 15, 536870911])
    var o = BytesBuilder.new()
    o.write(pw_message(g))
    wtag(o, num, 4)
    let b = pw_cut(g, o.freeze())
    let got = match protobuf.read_group(b, 0, num) {
      Ok((v, n)) => "ok ${pw_data(v)} ${n}"
      Err(e) => "err " + pw_kind(e)
    }
    g.expect("group${num}", b, got.bytes().to_hex())
    return
  }
  if k == 6 {
    let b = pw_cut(g, pw_message(g))
    let got = match walk(b) {
      Ok(fs) => "ok " + fs.map(fn(f: Fld) -> Str { "${f.num}/${f.wire}/${f.raw.to_hex()}" }).join(";")
      Err(e) => "err " + pw_kind(e)
    }
    g.expect("fields", b, got.bytes().to_hex())
    return
  }
  if k == 7 {
    let w = g.bytes(8) + Bytes.zeroed(8)
    let b = w[0..8]
    var o = BytesBuilder.new()
    wv(o, pw_word(b))
    g.expect("appvarint", b, ("ok " + o.freeze().to_hex()).bytes().to_hex())
    return
  }
  if k == 8 {
    let num = g.pick([0, 1, 15, 16, 19000, 19999, 536870911, 2147483647])
    let wire = g.int_in(0, 7)
    var o = BytesBuilder.new()
    wtag(o, num, wire)
    let b = pw_u32(num) + Bytes.from_list([UInt8(wire)])
    g.expect("apptag", b, ("ok " + o.freeze().to_hex()).bytes().to_hex())
    return
  }
  let b = g.bytes(g.int_in(0, 10))
  var o = BytesBuilder.new()
  wv(o, b.len())
  o.write(b)
  g.expect("appbytes", b, ("ok " + o.freeze().to_hex()).bytes().to_hex())
}
`
