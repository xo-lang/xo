package main

// The protobuf cases: seeded interop.All and interop.Wkt messages (json.proto) of every field kind and edge value,
// and mutations of their wire bytes, JSON and text. cases.txt has one case a line, `ID KIND MSG OPTS HEX`:
//
//	wire  valid wire bytes (protobuf-go's deterministic Marshal)  -> ID.rt (All only: unmarshal[All] and marshal),
//	                                                                ID.json (protojson.marshal), ID.text (prototext.marshal)
//	json  protobuf-go's JSON of a message (OPTS its options)      -> ID.jin (protojson.unmarshal, the wire bytes)
//	text  protobuf-go's text of a message                         -> ID.tin (prototext.unmarshal)
//	mwire mutated wire bytes                                      -> ID.rt, ID.json, ID.text, ID.walk (protowire)
//	mjson mutated or hand written JSON                            -> ID.jin
//	mtext mutated or hand written text                            -> ID.tin
//
// An answer is `ID.CHECK ok HEX` or `ID.CHECK err HEX(error text)`; only the verdict of an error is compared. JSON
// and text compare with white space outside strings removed (protobuf-go adds random spaces, detrand).

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

var rng *rand.Rand

func pick[T any](xs []T) T { return xs[rng.Intn(len(xs))] }

var (
	i32s = []int64{0, 1, -1, 2, 127, 128, -128, 300, math.MaxInt32, math.MinInt32, math.MaxInt32 - 1, 1 << 20, -(1 << 20)}
	i64s = []int64{0, 1, -1, 127, 128, math.MaxInt64, math.MinInt64, math.MaxInt32 + 1, math.MinInt32 - 1, 1 << 53, 1<<53 + 1, -(1 << 53) - 1, 9007199254740993, 1e18}
	u32s = []uint64{0, 1, 127, 128, 255, 65535, math.MaxUint32, math.MaxUint32 - 1, 1 << 31}
	u64s = []uint64{0, 1, 127, 128, math.MaxUint64, math.MaxUint64 - 1, 1 << 63, 1 << 53, 1<<53 + 1, math.MaxUint32 + 1}
	f64s = []float64{0, math.Copysign(0, -1), 1, -1, 0.1, 1.5, -2.25, 1e21, 1e20, 1e-7, 1e-6, 123456789.125, math.MaxFloat64, math.SmallestNonzeroFloat64,
		2.2250738585072014e-308, math.Inf(1), math.Inf(-1), math.NaN(), 1e100, 3.141592653589793, 100, 1e15, 1e16, 12345678901234567890}
	f32s = []float32{0, float32(math.Copysign(0, -1)), 1, -1, 0.1, 1.5, math.MaxFloat32, math.SmallestNonzeroFloat32, 1e-7, 1e21, 16777217,
		float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), 3.4e38, 1.17549435e-38, 0.3}
	strs = []string{"", "a", "hello world", "caf\u00e9", "\u65e5\u672c\u8a9e", "\U0001F600 emoji", "\x00nul", "\x01\x1f\x7f ctl", "\u0080\u009f c1",
		"\u2028\u2029", "quote\" back\\ slash", "<tag> & 'x'", "tab\there\nnewline\r", "\ufeffbom", "\uffff\U0010ffff", strings.Repeat("long ", 60),
		"\u00e9\u0301 combining", "%s %d", "{\"json\": 1}", "\\x41 \\u0041"}
	byts  = [][]byte{nil, {0}, {0xff}, []byte("text"), {0xde, 0xad, 0xbe, 0xef}, {0xfb, 0xff, 0xbf}, {0x80, 0x81, 0x82}, bytes.Repeat([]byte{0xab}, 100), {0x3e, 0x3f}}
	enums = []int32{0, 1, 2, -3, 7, 1000, -1}
)

func randVal(fd protoreflect.FieldDescriptor, m protoreflect.Message, depth int) protoreflect.Value {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(rng.Intn(2) == 0)
	case protoreflect.EnumKind:
		return protoreflect.ValueOfEnum(protoreflect.EnumNumber(pick(enums)))
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		if rng.Intn(4) == 0 {
			return protoreflect.ValueOfInt32(rng.Int31() - rng.Int31())
		}
		return protoreflect.ValueOfInt32(int32(pick(i32s)))
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		if rng.Intn(4) == 0 {
			return protoreflect.ValueOfInt64(rng.Int63() - rng.Int63())
		}
		return protoreflect.ValueOfInt64(pick(i64s))
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		if rng.Intn(4) == 0 {
			return protoreflect.ValueOfUint32(rng.Uint32())
		}
		return protoreflect.ValueOfUint32(uint32(pick(u32s)))
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		if rng.Intn(4) == 0 {
			return protoreflect.ValueOfUint64(rng.Uint64())
		}
		return protoreflect.ValueOfUint64(pick(u64s))
	case protoreflect.FloatKind:
		if rng.Intn(4) == 0 {
			return protoreflect.ValueOfFloat32(math.Float32frombits(rng.Uint32()))
		}
		return protoreflect.ValueOfFloat32(pick(f32s))
	case protoreflect.DoubleKind:
		if rng.Intn(4) == 0 {
			return protoreflect.ValueOfFloat64(math.Float64frombits(rng.Uint64()))
		}
		return protoreflect.ValueOfFloat64(pick(f64s))
	case protoreflect.StringKind:
		return protoreflect.ValueOfString(pick(strs))
	case protoreflect.BytesKind:
		if rng.Intn(4) == 0 {
			b := make([]byte, rng.Intn(20))
			rng.Read(b)
			return protoreflect.ValueOfBytes(b)
		}
		return protoreflect.ValueOfBytes(pick(byts))
	case protoreflect.MessageKind:
		var sub protoreflect.Message
		if fd.IsMap() {
			sub = m.NewField(fd).Map().NewValue().Message()
		} else if fd.IsList() {
			sub = m.NewField(fd).List().NewElement().Message()
		} else {
			sub = m.NewField(fd).Message()
		}
		fillMsg(sub, depth+1)
		return protoreflect.ValueOfMessage(sub)
	}
	panic("kind " + fd.Kind().String())
}

func randKey(fd protoreflect.FieldDescriptor) protoreflect.MapKey {
	switch fd.Kind() {
	case protoreflect.StringKind:
		return protoreflect.ValueOfString(pick(strs)).MapKey()
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(rng.Intn(2) == 0).MapKey()
	case protoreflect.Int64Kind:
		return protoreflect.ValueOfInt64(pick(i64s)).MapKey()
	}
	panic("key kind " + fd.Kind().String())
}

// wkt fills the well-known types with valid values mostly, invalid ones sometimes (JSON refuses those).
func wkt(m protoreflect.Message, depth int) bool {
	md := m.Descriptor()
	f := func(n string) protoreflect.FieldDescriptor { return md.Fields().ByName(protoreflect.Name(n)) }
	switch md.FullName() {
	case "google.protobuf.Timestamp":
		secs := []int64{0, 1, -1, 1700000000, -62135596800, 253402300799, 253402300800, -62135596801, 951782400, 4102444800}
		nanos := []int32{0, 1, 999999999, 500000000, 123000000, 123456000, 1000000000, -1}
		s, n := pick(secs), pick(nanos)
		if rng.Intn(5) != 0 && (n < 0 || n > 999999999) {
			n = 0
		}
		m.Set(f("seconds"), protoreflect.ValueOfInt64(s))
		m.Set(f("nanos"), protoreflect.ValueOfInt32(n))
		return true
	case "google.protobuf.Duration":
		secs := []int64{0, 1, -1, 315576000000, -315576000000, 315576000001, 86400, 3600}
		nanos := []int32{0, 1, -1, 999999999, -999999999, 500000000, 1000000000}
		s, n := pick(secs), pick(nanos)
		if rng.Intn(4) != 0 && ((s > 0 && n < 0) || (s < 0 && n > 0)) {
			n = -n
		}
		m.Set(f("seconds"), protoreflect.ValueOfInt64(s))
		m.Set(f("nanos"), protoreflect.ValueOfInt32(n))
		return true
	case "google.protobuf.Any":
		switch rng.Intn(5) {
		case 0, 1:
			in := dynamicpb.NewMessage(innerMD)
			fillMsg(in, depth+1)
			m.Set(f("type_url"), protoreflect.ValueOfString("type.googleapis.com/interop.Inner"))
			m.Set(f("value"), protoreflect.ValueOfBytes(det(in)))
		case 2:
			m.Set(f("type_url"), protoreflect.ValueOfString("type.googleapis.com/google.protobuf.Duration"))
			m.Set(f("value"), protoreflect.ValueOfBytes([]byte{0x08, 0x05, 0x10, 0x07}))
		case 3:
			m.Set(f("type_url"), protoreflect.ValueOfString("type.googleapis.com/interop.Req"))
			m.Set(f("value"), protoreflect.ValueOfBytes([]byte{0x0a, 0x01, 'x', 0x18, 0x03}))
		case 4:
			m.Set(f("type_url"), protoreflect.ValueOfString("type.googleapis.com/google.protobuf.Value"))
			m.Set(f("value"), protoreflect.ValueOfBytes([]byte{0x11, 0, 0, 0, 0, 0, 0, 0xf0, 0x3f}))
		}
		return true
	case "google.protobuf.Struct":
		mp := m.Mutable(f("fields")).Map()
		for i := rng.Intn(4); i > 0; i-- {
			v := mp.NewValue()
			fillValue(v.Message(), depth+1)
			mp.Set(protoreflect.ValueOfString(pick(strs)).MapKey(), v)
		}
		return true
	case "google.protobuf.Value":
		fillValue(m, depth+1)
		return true
	case "google.protobuf.ListValue":
		l := m.Mutable(f("values")).List()
		for i := rng.Intn(4); i > 0; i-- {
			v := l.NewElement()
			fillValue(v.Message(), depth+1)
			l.Append(v)
		}
		return true
	case "google.protobuf.FieldMask":
		l := m.Mutable(f("paths")).List()
		paths := []string{"f_int32", "f_inner.a", "r_string", "a.b.c", "x", "foo_bar_baz"}
		for i := rng.Intn(3); i > 0; i-- {
			l.Append(protoreflect.ValueOfString(pick(paths)))
		}
		return true
	}
	return false
}

func fillValue(m protoreflect.Message, depth int) {
	md := m.Descriptor()
	f := func(n string) protoreflect.FieldDescriptor { return md.Fields().ByName(protoreflect.Name(n)) }
	k := rng.Intn(6)
	if depth > 4 && k >= 4 {
		k = 2
	}
	switch k {
	case 0:
		m.Set(f("null_value"), protoreflect.ValueOfEnum(0))
	case 1:
		m.Set(f("number_value"), protoreflect.ValueOfFloat64(pick(f64s)))
	case 2:
		m.Set(f("string_value"), protoreflect.ValueOfString(pick(strs)))
	case 3:
		m.Set(f("bool_value"), protoreflect.ValueOfBool(rng.Intn(2) == 0))
	case 4:
		s := m.NewField(f("struct_value")).Message()
		wkt(s, depth+1)
		m.Set(f("struct_value"), protoreflect.ValueOfMessage(s))
	case 5:
		s := m.NewField(f("list_value")).Message()
		wkt(s, depth+1)
		m.Set(f("list_value"), protoreflect.ValueOfMessage(s))
	}
}

func fillMsg(m protoreflect.Message, depth int) {
	if wkt(m, depth) {
		return
	}
	md := m.Descriptor()
	p := 0.5
	if depth > 0 {
		p = 0.3
	}
	if depth > 3 {
		return
	}
	for i := 0; i < md.Fields().Len(); i++ {
		fd := md.Fields().Get(i)
		if fd.ContainingOneof() != nil && !fd.ContainingOneof().IsSynthetic() {
			continue
		}
		if rng.Float64() > p {
			continue
		}
		switch {
		case fd.IsMap():
			mp := m.Mutable(fd).Map()
			for j := rng.Intn(4); j > 0; j-- {
				if fd.MapValue().Kind() == protoreflect.MessageKind {
					v := mp.NewValue()
					fillMsg(v.Message(), depth+1)
					mp.Set(randKey(fd.MapKey()), v)
				} else {
					mp.Set(randKey(fd.MapKey()), randVal(fd.MapValue(), m, depth))
				}
			}
		case fd.IsList():
			l := m.Mutable(fd).List()
			for j := rng.Intn(5); j > 0; j-- {
				l.Append(randVal(fd, m, depth))
			}
		default:
			m.Set(fd, randVal(fd, m, depth))
		}
	}
	for i := 0; i < md.Oneofs().Len(); i++ {
		od := md.Oneofs().Get(i)
		if od.IsSynthetic() || rng.Intn(3) == 0 {
			continue
		}
		fd := od.Fields().Get(rng.Intn(od.Fields().Len()))
		m.Set(fd, randVal(fd, m, depth))
	}
}

// ---- mutations

func mutateBytes(b []byte) []byte {
	b = append([]byte(nil), b...)
	for n := 1 + rng.Intn(3); n > 0; n-- {
		if len(b) == 0 {
			b = append(b, byte(rng.Intn(256)))
			continue
		}
		i := rng.Intn(len(b))
		switch rng.Intn(8) {
		case 0:
			b[i] ^= 1 << rng.Intn(8)
		case 1:
			b[i] = byte(rng.Intn(256))
		case 2:
			b = b[:i]
		case 3:
			j := i + 1 + rng.Intn(4)
			if j > len(b) {
				j = len(b)
			}
			b = append(b[:i], b[j:]...)
		case 4:
			ins := make([]byte, 1+rng.Intn(4))
			rng.Read(ins)
			b = append(b[:i], append(ins, b[i:]...)...)
		case 5:
			b[i] = pick([]byte{0xff, 0x80, 0x00, 0x7f, 0x0f, 0x0b, 0x0c, 0x0e, 0x0d})
		case 6:
			j := i + rng.Intn(len(b)-i)
			b = append(b[:j], append(append([]byte(nil), b[i:j]...), b[j:]...)...)
		case 7:
			// a tag for a random field and wire type
			t := protowire.AppendTag(nil, protowire.Number(pick([]int{1, 3, 14, 15, 16, 17, 21, 23, 33, 40, 50, 52, 60, 62, 19000, 536870911, 0})), protowire.Type(rng.Intn(8)))
			b = append(b[:i], append(t, b[i:]...)...)
		}
	}
	return b
}

var jsonBits = []string{"{", "}", "[", "]", "\"", ",", ":", "0", "1", "-", ".", "e", "null", "true", "\"x\"", "1e2", "1.0", "-0", "0x10",
	"\"NaN\"", "\"Infinity\"", "\\u00e9", "\\ud800", "\"\\u0000\"", " ", "\"RED\"", "7", "1e400", "18446744073709551616", "\"AQ\"", "\"_-8\""}

func mutateText(s string, bits []string) string {
	b := []byte(s)
	for n := 1 + rng.Intn(2); n > 0; n-- {
		if len(b) == 0 {
			b = []byte(pick(bits))
			continue
		}
		i := rng.Intn(len(b))
		switch rng.Intn(5) {
		case 0:
			b = append(b[:i], b[i+1:]...)
		case 1:
			b = append(b[:i], append([]byte(pick(bits)), b[i:]...)...)
		case 2:
			b = b[:i]
		case 3:
			b[i] = pick([]byte("{}[]\",:01-.eE \\/xtn#;<>'"))
		case 4:
			j := i + rng.Intn(len(b)-i)
			b = append(b[:j], append(append([]byte(nil), b[i:j]...), b[j:]...)...)
		}
	}
	return string(b)
}

var jsonHand = []string{
	`{}`, `{"fInt32": "1e2"}`, `{"fInt32": 1.0}`, `{"fInt32": 1.5}`, `{"fInt32": 2147483648}`, `{"fInt32": "-2147483648"}`,
	`{"fInt64": "9223372036854775807"}`, `{"fInt64": 9223372036854775807}`, `{"fInt64": "9223372036854775808"}`, `{"fUint64": "-1"}`,
	`{"fUint64": "18446744073709551615"}`, `{"fUint32": 4294967296}`, `{"fDouble": "NaN"}`, `{"fDouble": "-Infinity"}`, `{"fDouble": "1e400"}`,
	`{"fFloat": 3.5e38}`, `{"fFloat": "3.4028235e38"}`, `{"fDouble": 1e-400}`, `{"fBool": "true"}`, `{"fBool": 1}`, `{"fString": 1}`,
	`{"fBytes": "AQ"}`, `{"fBytes": "AQ=="}`, `{"fBytes": "-_8"}`, `{"fBytes": "+/8="}`, `{"fBytes": "A"}`, `{"fBytes": "AQ=\n="}`,
	`{"fEnum": "RED"}`, `{"fEnum": "BLUE"}`, `{"fEnum": 7}`, `{"fEnum": "PURPLE"}`, `{"fEnum": -3}`, `{"fEnum": null}`, `{"fEnum": 2147483648}`,
	`{"fInt32": null}`, `{"fInner": null}`, `{"fInner": {}}`, `{"f_int32": 1}`, `{"f_int32": 1, "fInt32": 2}`, `{"fInt32": 1, "fInt32": 2}`,
	`{"cInt": 1, "cStr": "x"}`, `{"cInt": null, "cStr": "x"}`, `{"cInner": {"a": 1}}`, `{"oInt32": 0}`, `{"oString": ""}`,
	`{"rInt32": [1, "2", 3.0]}`, `{"rInt32": null}`, `{"rInt32": [null]}`, `{"rInt32": 1}`, `{"rEnum": ["RED", 2, "BLUE"]}`,
	`{"mStrInt": {"a": 1, "b": "2"}}`, `{"mIntStr": {"1": "x", "-5": "y"}}`, `{"mIntStr": {"x": "y"}}`, `{"mIntStr": {"01": "y"}}`,
	`{"mBoolBytes": {"true": "AQ", "false": ""}}`, `{"mBoolBytes": {"True": ""}}`, `{"mStrInt": {"a": null}}`, `{"mStrInner": {"k": {"kids": [{}]}}}`,
	`{"wTs": "1970-01-01T00:00:00Z"}`, `{"wTs": "1970-01-01T00:00:00.123456789Z"}`, `{"wTs": "1970-01-01T01:00:00+01:00"}`,
	`{"wTs": "0001-01-01T00:00:00Z"}`, `{"wTs": "9999-12-31T23:59:59.999999999Z"}`, `{"wTs": "10000-01-01T00:00:00Z"}`, `{"wTs": "1970-01-01t00:00:00z"}`,
	`{"wTs": "1970-01-01T00:00:00.1234567891Z"}`, `{"wTs": "1970-01-01T00:00:00"}`, `{"wTs": "1970-01-01 00:00:00Z"}`, `{"wTs": 0}`,
	`{"wTs": "2024-02-30T00:00:00Z"}`, `{"wTs": "1970-01-01T00:00:60Z"}`, `{"wTs": "1970-01-01T00:00:00-24:00"}`,
	`{"wDur": "1s"}`, `{"wDur": "1.5s"}`, `{"wDur": "-0.5s"}`, `{"wDur": "0.000000001s"}`, `{"wDur": "315576000000s"}`, `{"wDur": "315576000001s"}`,
	`{"wDur": "1"}`, `{"wDur": "1.0000000001s"}`, `{"wDur": "1h"}`, `{"wDur": "+1s"}`, `{"wDur": " 1s"}`, `{"wDur": "-0s"}`, `{"wDur": ".5s"}`, `{"wDur": "5.s"}`,
	`{"wAny": {"@type": "type.googleapis.com/interop.Inner", "a": 5}}`, `{"wAny": {"a": 5, "@type": "type.googleapis.com/interop.Inner"}}`,
	`{"wAny": {"@type": "type.googleapis.com/google.protobuf.Duration", "value": "2s"}}`, `{"wAny": {"@type": "type.googleapis.com/no.Such"}}`,
	`{"wAny": {"@type": "type.googleapis.com/interop.Inner", "nope": 1}}`, `{"wAny": {}}`, `{"wAny": {"@type": ""}}`,
	`{"wAny": {"@type": "type.googleapis.com/google.protobuf.Value", "value": [1, {"a": null}]}}`,
	`{"wAny": {"@type": "type.googleapis.com/google.protobuf.Empty", "value": {}}}`, `{"wAny": {"@type": "type.googleapis.com/google.protobuf.Empty"}}`,
	`{"wTss": ["1970-01-01T00:00:00Z", null]}`, `{"wDurs": {"a": "1s", "b": null}}`, `{"nope": 1}`, `{"fInt32": 1,}`, `[]`, `null`, `1`, `{"fInt32": 01}`,
	`{"fString": "\ud800"}`, `{"fString": "\ud83d\ude00"}`, `{"fString": "\u0000"}`, `{"fString": "a\u00e9b"}`, "{\"fString\": \"\xff\"}",
	`{"fInner": {"kids": [{"kids": [{"kids": [{"a": 1}]}]}]}}`, `{"fFloat": "-0"}`, `{"fDouble": -0}`, `{"fDouble": "  1"}`, `{"fInt32": " 1"}`,
}

var wktHand = []string{
	`{}`, `{"wStruct": {"a": 1, "b": [true, null, "x", {"c": {}}]}}`, `{"wStruct": null}`, `{"wStruct": []}`, `{"wValue": null}`,
	`{"wValue": 1e400}`, `{"wValue": "NaN"}`, `{"wValue": [[[]]]}`, `{"wList": [1, "a", null]}`, `{"wList": {}}`, `{"wVals": {"a": null, "b": [], "c": {}}}`,
	`{"wAnys": [{"@type": "type.googleapis.com/google.protobuf.Struct", "value": {"k": 1}}]}`, `{"wI64": "5"}`, `{"wI64": null}`, `{"wI64": 5.5}`,
	`{"wU32": 4294967295}`, `{"wU32": -1}`, `{"wBytes": "AQ"}`, `{"wStr": ""}`, `{"wDbl": "Infinity"}`, `{"wBool": false}`, `{"wMask": "a.b,cD,eF.gH"}`,
	`{"wMask": "a_b"}`, `{"wMask": ""}`, `{"wMask": "A"}`, `{"wEmpty": {}}`, `{"wEmpty": {"x": 1}}`, `{"wNull": null}`, `{"wNull": "NULL_VALUE"}`,
	`{"wNull": 0}`, `{"wNull": 1}`, `{"all": {"fInt32": 5}}`, `{"all": {"wTs": "1970-01-01T00:00:00Z"}}`,
	`{"wStruct": {"a": 1, "a": 2}}`, `{"wValue": {"@type": "x"}}`,
}

var textHand = []string{
	``, `f_int32: 0x10`, `f_int32: 010`, `f_int32: -0x80000000`, `f_int32: 2147483648`, `f_uint32: -1`, `f_int64: 9223372036854775807`,
	`f_uint64: 18446744073709551615`, `f_float: 1.5f`, `f_float: 1.5F`, `f_float: inf`, `f_double: -Infinity`, `f_double: nan`, `f_double: 1e400`,
	`f_double: .5`, `f_double: 5.`, `f_double: 0x10`, `f_bool: t`, `f_bool: True`, `f_bool: 1`, `f_bool: 2`, `f_bool: yes`, `f_string: "a" "b"`,
	`f_string: 'single'`, `f_string: "\x41\101\u00e9\U0001F600"`, `f_string: "\xff"`, `f_bytes: "\xff\x00"`, `f_string: "\ud800"`,
	`f_string: "\ud83d\ude00"`, `f_enum: RED`, `f_enum: 7`, `f_enum: PURPLE`, `f_enum: -3`, `f_enum: BLUE`, `r_int32: [1, 2, 0x3]`, `r_int32: []`,
	`r_int32: 1 r_int32: 2`, `f_inner <a: 1>`, `f_inner {a: 1}`, `f_inner: {a: 1; s: "x",}`, `f_inner {kids {a: 1} kids {a: 2}}`,
	"f_int32: 1 # comment\nf_int64: 2", `f_int32: 1; f_int64: 2,`, `nope: 1`, `[interop.ext]: 1`, `f_int32: 1 f_int32: 2`,
	`c_int: 1 c_str: "x"`, `o_int32: 0`, `m_str_int {key: "a" value: 1}`, `m_str_int {key: "a"} m_str_int {value: 2}`, `m_str_int [{key: "a" value: 1}, {key: "b"}]`,
	`m_int_str {key: -5 value: "x"}`, `m_bool_bytes {key: true value: "\x01"}`, `w_ts {seconds: 1 nanos: 2}`, `w_any {[type.googleapis.com/interop.Inner] {a: 5}}`,
	`w_any {type_url: "type.googleapis.com/interop.Inner" value: "\x08\x05"}`, `w_any {[type.googleapis.com/no.Such] {}}`,
	`w_any {[type.googleapis.com/interop.Inner] {a: 5} [type.googleapis.com/interop.Inner] {a: 6}}`, `w_any {[ type.googleapis.com / interop.Inner ] {a: 5}}`,
	`f_int32:`, `f_int32 1`, `f_inner: <a: 1}`, `f_inner {`, `"f_int32": 1`, `f_int32: 1e2`, `f_int32: 1.0`, `f_uint64: 0x10000000000000000`,
	`F_INT32: 1`, `fInt32: 1`, `f_float: 3.5e38`, `f_float: -0`, `f_double: -0.0`, `f_float: 0x1p3`, `r_enum: [RED, 2, BLUE]`, `r_string: ["a", 'b']`,
	`f_inner: [{a: 1}]`, `r_inner: [{a: 1}, <a: 2>]`, `w_durs {key: "a" value {seconds: -1 nanos: 5}}`,
}

func jsonOpts(o int) (protojson.MarshalOptions, string) {
	return protojson.MarshalOptions{UseProtoNames: o&1 != 0, EmitDefaultValues: o&2 != 0, UseEnumNumbers: o&4 != 0}, fmt.Sprint(o)
}

func newMsg(name string) *dynamicpb.Message {
	if name == "Wkt" {
		return dynamicpb.NewMessage(wktMD)
	}
	return dynamicpb.NewMessage(allMD)
}

func hx(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return hex.EncodeToString(b)
}

func gen(dir, nstr, seedstr string) {
	var n int
	var seed int64
	fmt.Sscan(nstr, &n)
	fmt.Sscan(seedstr, &seed)
	rng = rand.New(rand.NewSource(seed))
	cf, _ := os.Create(filepath.Join(dir, "cases.txt"))
	ef, _ := os.Create(filepath.Join(dir, "expect.txt"))
	af, _ := os.Create(filepath.Join(dir, "alt.txt"))
	cw, ew, aw := bufio.NewWriter(cf), bufio.NewWriter(ef), bufio.NewWriter(af)
	defer func() {
		cw.Flush()
		ew.Flush()
		aw.Flush()
		cf.Close()
		ef.Close()
		af.Close()
	}()
	id := 0
	ans := func(check string, b []byte, err error) {
		if err != nil {
			fmt.Fprintf(ew, "%d.%s err %s\n", id, check, hx([]byte(strings.ReplaceAll(err.Error(), "\u00a0", " "))))
		} else {
			fmt.Fprintf(ew, "%d.%s ok %s\n", id, check, hx(b))
		}
	}
	jsonOut := func(m proto.Message, o int) ([]byte, error) {
		mo, _ := jsonOpts(o)
		return mo.Marshal(m)
	}
	// answers for a message's wire bytes
	wireChecks := func(name string, wire []byte, o int) {
		m := newMsg(name)
		err := unm(proto.UnmarshalOptions{}, wire, m)
		if name == "All" {
			d := newMsg(name)
			if err2 := unm(proto.UnmarshalOptions{DiscardUnknown: true}, wire, d); err2 != nil {
				ans("rt", nil, err2)
			} else {
				ans("rt", det(d), nil)
				// see bugs/b72-proto-gen-message-presence: the generated struct holds a singular message
				// field as a plain struct, always written; this is the wire with every unset one empty
				for i := 0; i < allMD.Fields().Len(); i++ {
					fd := allMD.Fields().Get(i)
					if fd.Message() != nil && !fd.IsList() && !fd.IsMap() && fd.ContainingOneof() == nil && !d.Has(fd) {
						d.Set(fd, protoreflect.ValueOfMessage(d.NewField(fd).Message()))
					}
				}
				fmt.Fprintf(aw, "%d.rt %s\n", id, hx(det(d)))
				if enumWide(wire) {
					fmt.Fprintf(aw, "%d.enumwide 1\n", id)
				}
			}
		}
		if err != nil {
			ans("json", nil, err)
			ans("text", nil, err)
			return
		}
		js, err := jsonOut(m, o)
		ans("json", js, err)
		tx, err := prototext.Marshal(m)
		ans("text", tx, err)
	}
	var msgs []*dynamicpb.Message
	var names []string
	for i := 0; i < n; i++ {
		name := "All"
		if i%4 == 3 {
			name = "Wkt"
		}
		m := newMsg(name)
		fillMsg(m, 0)
		wire, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			continue // invalid UTF-8 cannot be marshaled: the mutations cover it
		}
		msgs = append(msgs, m)
		names = append(names, name)
		o := rng.Intn(8)
		id++
		fmt.Fprintf(cw, "%d wire %s %d %s\n", id, name, o, hx(wire))
		wireChecks(name, wire, o)
		if js, err := jsonOut(m, o); err == nil {
			id++
			fmt.Fprintf(cw, "%d json %s %d %s\n", id, name, o, hx(js))
			back := newMsg(name)
			if err := protojson.Unmarshal(js, back); err != nil {
				ans("jin", nil, err)
			} else {
				ans("jin", det(back), nil)
			}
		}
		if tx, err := prototext.Marshal(m); err == nil {
			id++
			fmt.Fprintf(cw, "%d text %s 0 %s\n", id, name, hx(tx))
			back := newMsg(name)
			if err := prototext.Unmarshal(tx, back); err != nil {
				ans("tin", nil, err)
			} else {
				ans("tin", det(back), nil)
			}
		}
	}
	jin := func(name string, js []byte) {
		id++
		fmt.Fprintf(cw, "%d mjson %s 0 %s\n", id, name, hx(js))
		back := newMsg(name)
		if err := protojson.Unmarshal(js, back); err != nil {
			ans("jin", nil, err)
		} else {
			ans("jin", det(back), nil)
		}
	}
	tin := func(name string, tx []byte) {
		id++
		fmt.Fprintf(cw, "%d mtext %s 0 %s\n", id, name, hx(tx))
		back := newMsg(name)
		if err := prototext.Unmarshal(tx, back); err != nil {
			ans("tin", nil, err)
		} else {
			ans("tin", det(back), nil)
		}
	}
	for _, s := range jsonHand {
		jin("All", []byte(s))
	}
	for _, s := range wktHand {
		jin("Wkt", []byte(s))
	}
	for _, s := range textHand {
		tin("All", []byte(s))
	}
	// deep nesting: past the recursion limit (100000 levels: ~400 KB of wire)
	for _, d := range []int{100, 10001, 100000} {
		if d <= 10001 {
			jin("All", []byte(strings.Repeat(`{"fInner":`, 1)+strings.Repeat(`{"kids":[`, d)+strings.Repeat(`]}`, d)+"}"))
			tin("All", []byte("f_inner "+strings.Repeat("{kids ", d)+strings.Repeat("}", d)))
		}
		sizes := make([]int, d+1) // sizes[k]: the bytes of the k innermost levels
		for k := 1; k <= d; k++ {
			sizes[k] = 1 + protowire.SizeVarint(uint64(sizes[k-1])) + sizes[k-1]
		}
		w := make([]byte, 0, sizes[d])
		for k := d - 1; k >= 0; k-- {
			w = protowire.AppendTag(w, 3, protowire.BytesType)
			w = protowire.AppendVarint(w, uint64(sizes[k]))
		}
		id++
		wire := protowire.AppendBytes(protowire.AppendTag(nil, 17, protowire.BytesType), w)
		fmt.Fprintf(cw, "%d mwire All 0 %s\n", id, hx(wire))
		wireChecks("All", wire, 0)
		ans("walk", []byte(walk(wire)), nil)
	}
	for i := 0; i < len(msgs)*2; i++ {
		k := rng.Intn(len(msgs))
		wire := mutateBytes(det(msgs[k]))
		id++
		fmt.Fprintf(cw, "%d mwire %s 0 %s\n", id, names[k], hx(wire))
		wireChecks(names[k], wire, 0)
		ans("walk", []byte(walk(wire)), nil)
	}
	for i := 0; i < len(msgs); i++ {
		k := rng.Intn(len(msgs))
		if js, err := protojson.Marshal(msgs[k]); err == nil {
			jin(names[k], []byte(mutateText(string(js), jsonBits)))
		}
		if tx, err := prototext.Marshal(msgs[k]); err == nil {
			tin(names[k], []byte(mutateText(string(tx), []string{"{", "}", ":", "\"", "<", ">", "[", "]", ",", ";", "#", "\n", "0x", "-", "inf", "f_int32", "RED", "\\", "'"})))
		}
	}
}

// walk is protowire's view of the bytes: num:type:len per field, then the error code's name.
// enumWide: an enum of All (f_enum 16, r_enum 36, m_str_enum 44's values) holds a varint past int32 on the wire.
func enumWide(b []byte) bool {
	wide := func(v uint64) bool { return int64(int32(v)) != int64(v) }
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return false
		}
		b = b[n:]
		if typ == protowire.VarintType && (num == 16 || num == 36) {
			v, m := protowire.ConsumeVarint(b)
			if m > 0 && wide(v) {
				return true
			}
		}
		if typ == protowire.BytesType && (num == 36 || num == 44) {
			v, m := protowire.ConsumeBytes(b)
			if m > 0 {
				for len(v) > 0 {
					if num == 36 {
						x, k := protowire.ConsumeVarint(v)
						if k < 0 {
							break
						}
						if wide(x) {
							return true
						}
						v = v[k:]
						continue
					}
					en, et, k := protowire.ConsumeTag(v)
					if k < 0 {
						break
					}
					v = v[k:]
					if en == 2 && et == protowire.VarintType {
						x, k2 := protowire.ConsumeVarint(v)
						if k2 > 0 && wide(x) {
							return true
						}
					}
					k = protowire.ConsumeFieldValue(en, et, v)
					if k < 0 {
						break
					}
					v = v[k:]
				}
			}
		}
		m := protowire.ConsumeFieldValue(num, typ, b)
		if m < 0 {
			return false
		}
		b = b[m:]
	}
	return false
}

// unm is proto.Unmarshal with a panic of protobuf-go's turned into an error ("go panic: ..."), logged to stderr.
func unm(o proto.UnmarshalOptions, b []byte, m proto.Message) (err error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "protobuf-go panic on %x: %v\n", b, r)
			err = fmt.Errorf("go panic: %v", r)
		}
	}()
	return o.Unmarshal(b, m)
}

func walk(b []byte) string {
	var out []string
	at := 0
	for at < len(b) {
		num, typ, n := protowire.ConsumeTag(b[at:])
		if n < 0 {
			return strings.Join(append(out, "err "+codeName(n)), " ")
		}
		m := protowire.ConsumeFieldValue(num, typ, b[at+n:])
		if m < 0 {
			return strings.Join(append(out, "err "+codeName(m)), " ")
		}
		out = append(out, fmt.Sprintf("%d:%d:%d", num, typ, n+m))
		at += n + m
	}
	return strings.Join(out, " ")
}

// codeName names protowire's error codes as std/protobuf's ProtoErr variants.
func codeName(n int) string {
	switch n {
	case -1:
		return "Truncated"
	case -2:
		return "BadTag"
	case -3:
		return "Overflow"
	case -4:
		return "BadWire"
	case -5:
		return "EndGroup"
	case -6:
		return "Recursion"
	}
	return fmt.Sprint(n)
}

// ---- compare

// strip drops white space outside double quoted strings (JSON and text; text's single quoted strings never come
// from either marshaler).
func strip(s string) string {
	var b strings.Builder
	in := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if in {
			b.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				b.WriteByte(s[i])
			} else if c == '"' {
				in = false
			}
			continue
		}
		if c == '"' {
			in = true
		}
		if c == ' ' || c == '\n' || c == '\t' {
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func readAnswers(path string) (map[string][2]string, []string) {
	f, err := os.Open(path)
	if err != nil {
		die("%v", err)
	}
	defer f.Close()
	m := map[string][2]string{}
	var order []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		p := strings.SplitN(sc.Text(), " ", 3)
		if len(p) != 3 {
			continue
		}
		if _, ok := m[p[0]]; !ok {
			order = append(order, p[0])
		}
		m[p[0]] = [2]string{p[1], p[2]}
	}
	return m, order
}

func unhex(s string) string {
	if s == "-" {
		return ""
	}
	b, _ := hex.DecodeString(s)
	return string(b)
}

// cmpMain prints one line per difference, `KIND CHECK ID name: go=... xo=...`, with the known ones (by pattern)
// as `KNOWN name ID`, and a summary line per check.
func cmpMain(casesPath, expPath, gotPath string) {
	exp, order := readAnswers(expPath)
	alt = map[string]string{}
	if f, err := os.ReadFile(filepath.Join(filepath.Dir(expPath), "alt.txt")); err == nil {
		for _, l := range strings.Split(string(f), "\n") {
			if k, v, ok := strings.Cut(l, " "); ok {
				alt[k] = v
			}
		}
	}
	got, _ := readAnswers(gotPath)
	cases := map[string][]string{}
	cf, _ := os.Open(casesPath)
	sc := bufio.NewScanner(cf)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		cases[p[0]] = p
	}
	total := map[string]int{}
	bad := map[string]int{}
	for _, k := range order {
		id, check, _ := strings.Cut(k, ".")
		total[check]++
		e := exp[k]
		g, ok := got[k]
		c := cases[id]
		desc := strings.Join(c[1:4], " ")
		if !ok {
			continue // crashed or hung: run.sh reports those
		}
		same := e[0] == g[0]
		if same && e[0] == "ok" {
			a, b := unhex(e[1]), unhex(g[1])
			switch check {
			case "json", "text":
				same = strip(a) == strip(b)
			default:
				same = a == b
			}
		}
		if same {
			continue
		}
		if kn := knownProto(k, check, c, e, g); kn != "" {
			fmt.Printf("KNOWN %s %s\n", kn, k)
			continue
		}
		bad[check]++
		input := c[4]
		if c[1] == "mjson" || c[1] == "json" || c[1] == "mtext" || c[1] == "text" {
			input = fmt.Sprintf("%q", unhex(c[4]))
		}
		fmt.Printf("DIFF %s %s [%s] in=%.300s go=%s %.400q xo=%s %.400q\n", k, check, desc, input, e[0], unhex(e[1]), g[0], unhex(g[1]))
	}
	var checks []string
	for c := range total {
		checks = append(checks, c)
	}
	sort.Strings(checks)
	for _, c := range checks {
		fmt.Printf("SUMMARY %s %d %d\n", c, total[c], bad[c])
	}
}

var alt map[string]string

// quietOnly: a and b differ only in bytes whose difference is 0x40 (a float32 NaN's quiet bit, little endian).
func quietOnly(a, b string) bool {
	if len(a) != len(b) || a == b {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] && a[i]^b[i] != 0x40 {
			return false
		}
	}
	return true
}

// knownProto names a difference that matches a known bug or a documented difference; "" otherwise.
func knownProto(key, check string, c []string, e, g [2]string) string {
	ge, xo := unhex(e[1]), unhex(g[1])
	switch {
	// protobuf-go itself panics on this input (gen logs it): nothing to compare
	case e[0] == "err" && strings.HasPrefix(ge, "go panic: "):
		return "go-protobuf-panic"
	// see bugs/b72-proto-gen-message-presence
	case check == "rt" && e[0] == "ok" && g[0] == "ok" && alt[key] == g[1]:
		return "proto-gen-message-presence"
	// see bugs/b76-proto-enum-not-int32
	case check == "rt" && e[0] == "ok" && g[0] == "ok" && alt[strings.TrimSuffix(key, ".rt")+".enumwide"] == "1":
		return "proto-enum-not-int32"
	// the reference stores a float32 in a float64 (dynamicpb), which sets a
	// signaling NaN's quiet bit; protoc-gen-go's float32 keeps the bits, as
	// the Go backend does (native sets it too)
	case check == "rt" && e[0] == "ok" && g[0] == "ok" && (quietOnly(ge, xo) || quietOnly(unhex(alt[key]), xo)):
		return "ref:dynamicpb-quiets-float32-nan"
	// see bugs/b74-protojson-invalid-utf8-accepted (a map key in JSON, an Any's type_url in both)
	case (check == "json" || check == "text") && e[0] == "err" && g[0] == "ok" && strings.Contains(ge, "invalid UTF-8") && (strings.Contains(xo, "\ufffd") || strings.Contains(ge, "Any.type_url")):
		return "protojson-invalid-utf8-accepted"
	// see bugs/b69-protojson-marshal-no-recursion-limit
	case check == "json" && e[0] == "err" && g[0] == "ok" && strings.Contains(ge, "exceeded maximum recursion depth"):
		return "protojson-marshal-no-recursion-limit"
	}
	return ""
}
