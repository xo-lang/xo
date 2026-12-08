// Command cbor is std/cbor's reference program (decision 0764 stage F; was
// internal/stdtest/cborfuzz_test.go with the internal/stdtest/cborref
// oracle, decision 0468), its own module for github.com/fxamacker/cbor/v2
// (MIT): each `ID KIND HEX` line in, the answer out as `ID ANSWER`, the
// answer the hex of its text. KIND is check; the input is what std/cbor
// made of a CBOR item, a line `WF DEC DIAG DUP CANON`, then the item's
// bytes:
//
//   - WF: 1 when cbor.well_formed accepted it, else 0;
//   - DEC: 1 when cbor.decode accepted it, else 0;
//   - DIAG: the hex of the decoded value's diagnostic, "-" when DEC is 0;
//   - DUP: 1 when cbor.decode(reject_dup_keys: true) refused it, 0 when it
//     accepted it, "-" when DEC is 0;
//   - CANON: the hex of cbor.encode(v, deterministic: true), "E" when it
//     failed, "-" when DEC is 0 or DUP is 1.
//
// The parity kinds (scripts/cborgotests, task #1679) take the item's bytes
// as HEX and answer kit's forms: diag (cbor.Diagnose, "ok <notation>" or
// "err:<class>"), wf (cbor.Wellformed, "ok t"/"ok f"), canon (Unmarshal
// into any, then the canonical encoding, "ok <hex>"/"err:<class>") and
// prefix (UnmarshalFirst, "ok <hex> <bytes used>"/"err:<class>"); class is
// one of std/cbor's CborErr names: syntax, invalid, limit, truncated.
//
// fxamacker's answers are not all exact (the diagnostic is not compared
// when an item has an indefinite length, the deterministic encoding not
// when a tag, undefined or NaN changes meaning in its interface decode,
// the repeated key not when its keys hold such values), so the program
// checks std's answers by the removed harness's rules and answers "ok",
// or what differed.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
)

// ref is fxamacker's view of an item, as internal/stdtest/cborref has it.
type ref struct {
	WF    bool
	Diag  string // the diagnostic notation; "ERR" when it fails, "UTF8" when text is not UTF-8, "SKIP" when an indefinite item is present
	Canon string // hex of the deterministic re-encoding, "ERR" or "SKIP"
	Dup   string // a map with a repeated key: "yes", "no", or "?" when the oracle cannot tell
}

const maxInt = math.MaxInt32

var lowTag = regexp.MustCompile(`(^|[^0-9A-Za-z"'])([0-3]|55799)\(`)

// hasIndef reports whether a well formed item holds an indefinite length
// string, array or map.
func hasIndef(data []byte) bool {
	found := false
	var item func(i int) int
	item = func(i int) int {
		ib := data[i]
		major, ai := ib>>5, ib&31
		i++
		var arg uint64
		switch {
		case ai < 24:
			arg = uint64(ai)
		case ai == 24:
			arg = uint64(data[i])
			i++
		case ai == 25:
			arg = uint64(data[i])<<8 | uint64(data[i+1])
			i += 2
		case ai == 26:
			arg = uint64(data[i])<<24 | uint64(data[i+1])<<16 | uint64(data[i+2])<<8 | uint64(data[i+3])
			i += 4
		case ai == 27:
			for k := 0; k < 8; k++ {
				arg = arg<<8 | uint64(data[i+k])
			}
			i += 8
		}
		if ai == 31 {
			switch major {
			case 2, 3, 4, 5:
				found = true
				for data[i] != 0xff {
					i = item(i)
					if major == 5 {
						i = item(i)
					}
				}
				return i + 1
			}
			return i
		}
		switch major {
		case 2, 3:
			return i + int(arg)
		case 4:
			for k := uint64(0); k < arg; k++ {
				i = item(i)
			}
		case 5:
			for k := uint64(0); k < 2*arg; k++ {
				i = item(i)
			}
		case 6:
			return item(i)
		}
		return i
	}
	item(0)
	return found
}

// hasBig reports whether the value holds a number past 64 bits, which the
// interface decode turns into a big.Int that is not compared.
func hasBig(v any) bool {
	switch x := v.(type) {
	case *big.Int, big.Int:
		return true
	case []any:
		for _, e := range x {
			if hasBig(e) {
				return true
			}
		}
	case map[any]any:
		for k, e := range x {
			if hasBig(k) || hasBig(e) {
				return true
			}
		}
	case cbor.Tag:
		return hasBig(x.Content)
	}
	return false
}

type oracle struct {
	dec, decDup cbor.DecMode
	diag        cbor.DiagMode
	enc         cbor.EncMode
}

func newOracle() *oracle {
	o := &oracle{}
	var err error
	o.dec, err = cbor.DecOptions{
		MaxNestedLevels:  128,
		MaxArrayElements: maxInt,
		MaxMapPairs:      maxInt,
		DupMapKey:        cbor.DupMapKeyQuiet,
		BigIntDec:        cbor.BigIntDecodePointer,
	}.DecMode()
	if err != nil {
		panic(err)
	}
	o.decDup, err = cbor.DecOptions{
		MaxNestedLevels:  128,
		MaxArrayElements: maxInt,
		MaxMapPairs:      maxInt,
		DupMapKey:        cbor.DupMapKeyEnforcedAPF,
	}.DecMode()
	if err != nil {
		panic(err)
	}
	o.diag, err = cbor.DiagOptions{}.DiagMode()
	if err != nil {
		panic(err)
	}
	o.enc, err = cbor.CoreDetEncOptions().EncMode()
	if err != nil {
		panic(err)
	}
	return o
}

// of is internal/stdtest/cborref's answer for data; ok is false when
// fxamacker panicked (the harness left such cases out).
func (o *oracle) of(data []byte) (r ref, ok bool) {
	r = ref{Diag: "ERR", Canon: "ERR", Dup: "no"}
	ok = true
	defer func() {
		if x := recover(); x != nil {
			ok = false
		}
	}()
	r.WF = o.dec.Wellformed(data) == nil
	if !r.WF {
		return r, ok
	}
	indef := hasIndef(data)
	s, err := o.diag.Diagnose(data)
	if err != nil {
		if err.Error() == "cbor: invalid UTF-8 string" {
			r.Diag = "UTF8"
		}
	} else if indef {
		r.Diag = "SKIP"
	} else {
		r.Diag = s
	}
	// tags 0 to 3 and 55799 and undefined change meaning in the interface decode
	skipCanon := err == nil && (lowTag.MatchString(s) || strings.Contains(s, "undefined") || strings.Contains(s, "NaN"))
	var v any
	if err := o.decDup.Unmarshal(data, &v); err != nil {
		if _, isDup := err.(*cbor.DupMapKeyError); isDup {
			r.Dup = "yes"
			// the interface decode drops tag 55799, makes undefined nil
			// and turns tags 0 to 3 into Go values, so keys RFC 8949
			// section 5.6 holds different compare equal there: no answer
			// (fuzz seed 23, 2026-11-16: a2d9d9f7f760f77fff)
			if skipCanon {
				r.Dup = "?"
			}
		} else {
			r.Dup = "?"
		}
	}
	var iv any
	if err := o.dec.Unmarshal(data, &iv); err == nil && r.Dup == "no" && !hasBig(iv) {
		if skipCanon {
			r.Canon = "SKIP"
		} else if b, err := o.enc.Marshal(iv); err == nil {
			r.Canon = hex.EncodeToString(b)
		}
	}
	return r, ok
}

// check is the removed harness's check: "ok" when std's answers agree
// with r, else what differed.
func check(r ref, wf, dec bool, diag, dup, canon string) string {
	if wf != r.WF {
		return fmt.Sprintf("well_formed %v want %v", wf, r.WF)
	}
	if !dec {
		if r.WF && r.Diag != "ERR" && r.Diag != "UTF8" {
			return "decode refused"
		}
		return "ok"
	}
	if !r.WF || r.Diag == "UTF8" {
		return "decode accepted"
	}
	if r.Diag != "SKIP" && r.Diag != "ERR" && diag != r.Diag {
		return "diagnostic " + diag + " want " + r.Diag
	}
	if dup == "1" {
		if r.Dup == "no" {
			return "dup refused"
		}
		return "ok"
	}
	if r.Dup == "yes" {
		return "dup accepted"
	}
	if r.Canon != "ERR" && r.Canon != "SKIP" {
		if canon == "E" {
			return "encode failed"
		}
		if canon != r.Canon {
			return "encode " + canon + " want " + r.Canon
		}
	}
	return "ok"
}

// canonBytes is fxamacker's deterministic (RFC 8949 4.2.1, bytewise) encoding
// of v, the form std/cbor's encode(v, deterministic: true) writes.
func canonBytes(v any) ([]byte, error) {
	em, err := cbor.CoreDetEncOptions().EncMode()
	if err != nil {
		return nil, err
	}
	return em.Marshal(v)
}

// dupKeyMode refuses a map with a repeated key, so an item whose two keys
// decode to one Go key value (which the interface decode would collapse) is
// recognized as outside the comparison.
var dupKeyMode = func() cbor.DecMode {
	opts := cbor.DecOptions{DupMapKey: cbor.DupMapKeyEnforcedAPF}
	m, err := opts.DecMode()
	if err != nil {
		panic(err)
	}
	return m
}()

// hasTagOrUndef reports whether a well formed item holds a tag (major type 6)
// or undefined (0xf7): the interface decode turns a tag into a Go value
// (time.Time, big.Int) or drops it, and undefined into nil, so the item's
// canonical encoding is not std/cbor's of the same bytes.
func hasTagOrUndef(data []byte) bool {
	i := 0
	found := false
	var item func()
	item = func() {
		if found || i >= len(data) {
			return
		}
		ib := data[i]
		major, ai := ib>>5, ib&31
		if major == 6 || (major == 7 && ai == 23) {
			found = true
			return
		}
		i++
		var arg uint64
		switch {
		case ai < 24:
			arg = uint64(ai)
		case ai == 24:
			if i < len(data) {
				arg = uint64(data[i])
			}
			i++
		case ai == 25:
			i += 2
		case ai == 26:
			i += 4
		case ai == 27:
			i += 8
		case ai == 31:
			switch major {
			case 2, 3:
				for i < len(data) && data[i] != 0xff {
					item()
				}
			case 4:
				for i < len(data) && data[i] != 0xff {
					item()
				}
			case 5:
				for i < len(data) && data[i] != 0xff {
					item()
					item()
				}
			}
			if i < len(data) {
				i++
			}
			return
		}
		switch major {
		case 2, 3:
			i += int(arg)
		case 4:
			for k := uint64(0); k < arg; k++ {
				item()
			}
		case 5:
			for k := uint64(0); k < 2*arg; k++ {
				item()
			}
		}
	}
	item()
	return found
}

// lossless reports whether fxamacker's interface decode of in keeps the item
// as std/cbor's Value does: well formed, definite, no tag or undefined, no
// repeated key (dupKeyMode), and two decodings of canon agree. Only then is
// canon a canonicalization of the same item.
func lossless(in, canon []byte) bool {
	if cbor.Wellformed(in) != nil || hasIndef(in) || hasTagOrUndef(in) {
		return false
	}
	var a, b any
	if dupKeyMode.Unmarshal(in, &a) != nil {
		return false
	}
	if cbor.Unmarshal(canon, &b) != nil {
		return false
	}
	x, err := cbor.Diagnose(in)
	if err != nil {
		return false
	}
	y, err := cbor.Diagnose(canon)
	if err != nil {
		return false
	}
	return x == y
}

// kit answers the parity kinds (task #1679): the input is the item's bytes.
//
//   - diag: cbor.Diagnose, "ok " and the diagnostic notation, or "err" when
//     it refuses the item (the class names of SyntaxError, SemanticError and
//     the limits do not map one-to-one onto std/cbor's, so an error is
//     compared as an error);
//   - wf: cbor.Wellformed, "ok t" or "ok f";
//   - canon: Unmarshal into any, then the RFC 8949 4.2.1 encoding, "ok <hex>";
//   - prefix: UnmarshalFirst, its encoding and the bytes it took,
//     "ok <hex> <n>";
//   - time: Unmarshal into time.Time (tags 0 and 1), "ok <unix nanos>";
//   - big: Unmarshal into any, the integer when it is a big.Int,
//     "ok <decimal>";
//   - depth: Unmarshal at MaxNestedLevels 4, 10 and 32, "limit <k>" for the
//     first that refuses the item, else "ok";
//   - nobig: Unmarshal with BignumTagForbidden, "ok" or "err";
//   - bigenc: Marshal of the big.Int a decimal text names, "ok <hex>";
//   - timeenc: Marshal of a time from "<mode> <nanos> <tag>", "ok <hex>".
//
// canon and prefix answer "skip" for an item the Go interface decode cannot
// hold as the bytes are (a tag, undefined, an indefinite length, a repeated
// or unhashable map key, malformed data): the corpus leaves such an item to
// diag and wf.
func kit(kind string, in []byte) (string, bool) {
	switch kind {
	case "diag":
		s, err := cbor.Diagnose(in)
		if err != nil {
			return "err", true
		}
		return "ok " + s, true
	case "wf":
		if cbor.Wellformed(in) != nil {
			return "ok f", true
		}
		return "ok t", true
	case "canon", "prefix":
		var (
			v    any
			used = len(in)
			err  error
		)
		if kind == "canon" {
			err = cbor.Unmarshal(in, &v)
		} else {
			var rest []byte
			rest, err = cbor.UnmarshalFirst(in, &v)
			used -= len(rest)
		}
		if err != nil {
			return "skip", true
		}
		b, err := canonBytes(v)
		if err != nil {
			return "skip", true
		}
		if !lossless(in[:used], b) {
			return "skip", true
		}
		a := "ok " + hex.EncodeToString(b)
		if kind == "prefix" {
			a += " " + strconv.Itoa(used)
		}
		return a, true
	case "depth":
		// Unmarshal at fxamacker's smallest bounds: the first that refuses
		// the item, or "ok" when all read it (TestDepthError's rows).
		for _, k := range []uint{4, 10, 32} {
			dm, err := cbor.DecOptions{MaxNestedLevels: int(k)}.DecMode()
			if err != nil {
				return "", false
			}
			var v any
			if err := dm.Unmarshal(in, &v); err != nil {
				if _, ok := err.(*cbor.MaxNestedLevelError); ok {
					return "limit " + strconv.Itoa(int(k)), true
				}
				return "err", true
			}
		}
		return "ok", true
	case "nobig":
		// Unmarshal with BignumTagForbidden (TestBignumTagMode): "ok" when the
		// item is accepted, "err" otherwise.
		dm, err := cbor.DecOptions{BignumTag: cbor.BignumTagForbidden}.DecMode()
		if err != nil {
			return "", false
		}
		var v any
		if err := dm.Unmarshal(in, &v); err != nil {
			return "err", true
		}
		return "ok", true
	case "bigenc":
		// in is the decimal text of an integer; answer EncOptions{}'s
		// Marshal of the big.Int (TestMarshalPosBigInt, TestMarshalNegBigInt).
		n, ok := new(big.Int).SetString(string(in), 10)
		if !ok {
			return "", false
		}
		b, err := cbor.Marshal(n)
		if err != nil {
			return "", false
		}
		return "ok " + hex.EncodeToString(b), true
	case "timeenc":
		// in is "<mode> <unix nanos> <tag>": mode 0 to 4 are EncOptions'
		// TimeUnix, TimeUnixMicro, TimeUnixDynamic, TimeRFC3339 and
		// TimeRFC3339Nano; mode 9 is Go's zero Time (encoded as null).
		// tag 1 sets TimeTag: EncTagRequired (TestEncodeTimeWithTag).
		f := strings.Fields(string(in))
		if len(f) != 3 {
			return "", false
		}
		mode, err := strconv.Atoi(f[0])
		if err != nil {
			return "", false
		}
		nanos, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			return "", false
		}
		opts := cbor.EncOptions{}
		if mode == 9 {
			opts.Time = cbor.TimeUnix
			t := time.Time{}
			if f[2] == "1" {
				opts.TimeTag = cbor.EncTagRequired
			}
			em, err := opts.EncMode()
			if err != nil {
				return "", false
			}
			b, err := em.Marshal(t)
			if err != nil {
				return "", false
			}
			return "ok " + hex.EncodeToString(b), true
		}
		switch mode {
		case 0:
			opts.Time = cbor.TimeUnix
		case 1:
			opts.Time = cbor.TimeUnixMicro
		case 2:
			opts.Time = cbor.TimeUnixDynamic
		case 3:
			opts.Time = cbor.TimeRFC3339
		case 4:
			opts.Time = cbor.TimeRFC3339Nano
		default:
			return "", false
		}
		if f[2] == "1" {
			opts.TimeTag = cbor.EncTagRequired
		}
		em, err := opts.EncMode()
		if err != nil {
			return "", false
		}
		b, err := em.Marshal(time.Unix(0, nanos).UTC())
		if err != nil {
			return "", false
		}
		return "ok " + hex.EncodeToString(b), true
	case "large":
		// "kind n": a large value's encoding head (the first 9 bytes, the
		// most a 64-bit head takes), the boundary fxamacker's large-value
		// tests exercise without storing megabytes of encoded bytes
		f := strings.Fields(string(in))
		if len(f) != 2 {
			return "err", true
		}
		n, err := strconv.Atoi(f[1])
		if err != nil || n < 0 {
			return "err", true
		}
		var v any
		switch f[0] {
		case "largebytes":
			b := make([]byte, n)
			for i := range b {
				b[i] = 100
			}
			v = b
		case "largetext":
			v = strings.Repeat("d", n)
		case "largearray":
			a := make([]string, n)
			for i := range a {
				a[i] = "水"
			}
			v = a
		case "largemap", "largemapcanon":
			m := make(map[int]int, n)
			for i := 0; i < n; i++ {
				m[i] = i
			}
			v = m
		default:
			return "err", true
		}
		var (
			b   []byte
			mer error
		)
		if f[0] == "largemapcanon" {
			em, err := cbor.CoreDetEncOptions().EncMode()
			if err != nil {
				return "err", true
			}
			b, mer = em.Marshal(v)
		} else {
			b, mer = cbor.Marshal(v)
		}
		if mer != nil {
			return "err", true
		}
		if len(b) == 0 {
			return "err", true
		}
		// the head only: its width follows the additional information, and
		// a map's pairs come after it, so the answer does not depend on Go's
		// map iteration order
		h := 1
		switch b[0] & 0x1f {
		case 24:
			h = 2
		case 25:
			h = 3
		case 26:
			h = 5
		case 27:
			h = 9
		}
		if len(b) < h {
			return "err", true
		}
		return "ok " + hex.EncodeToString(b[:h]), true
	case "decode":
		// whether Unmarshal into any accepts the item (the Go test's point:
		// a map with an invalid UTF-8 or reserved simple value is refused)
		var v any
		if err := cbor.Unmarshal(in, &v); err != nil {
			return "err", true
		}
		return "ok", true
	case "derive":
		// the derived-struct marshal cases: Go's value, written with the
		// RFC 8949 4.2.1 deterministic order std's marshal uses
		type inner struct{ X, Y, z int64 }
		type outer struct {
			IntField          int
			FloatField        float32
			BoolField         bool
			StringField       string
			ByteStringField   []byte
			ArrayField        []string
			MapField          map[string]bool
			NestedStructField *inner
			unexportedField   int64
		}
		type one struct {
			F int `cbor:",omitempty"`
		}
		type twentyfour struct {
			A, B, C, D, E, F, G, H, I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W int
			X                                                                    int `cbor:",omitempty"`
		}
		var v any
		switch string(in) {
		case "outer":
			v = outer{
				IntField:        123,
				FloatField:      100000.0,
				BoolField:       true,
				StringField:     "test",
				ByteStringField: []byte{1, 3, 5},
				ArrayField:      []string{"hello", "world"},
				MapField:        map[string]bool{"afternoon": false, "morning": true},
				NestedStructField: &inner{
					X: 1000, Y: 1000000, z: 10000000,
				},
				unexportedField: 6,
			}
		case "omitempty0":
			v = one{}
		case "omitempty1":
			v = one{F: 1}
		case "vl23":
			v = twentyfour{}
		case "vl24":
			v = twentyfour{X: 1}
		default:
			return "err", true
		}
		em, err := cbor.CoreDetEncOptions().EncMode()
		if err != nil {
			return "err", true
		}
		b, err := em.Marshal(v)
		if err != nil {
			return "err", true
		}
		return "ok " + hex.EncodeToString(b), true
	case "time":
		// Unmarshal into time.Time as Go's tests decode tags 0 and 1, and
		// answer the time's Unix nanoseconds; "skip" when Go refuses (the
		// error classes are not std/cbor's).
		var t time.Time
		if err := cbor.Unmarshal(in, &t); err != nil {
			return "skip", true
		}
		if t.IsZero() {
			// Go's zero time is an unmodified target (null inside a tag);
			// std's to_time reads null as the epoch, a different item
			return "skip", true
		}
		if sec := t.Unix(); sec > 9223372035 || sec < -9223372035 {
			// UnixNano wraps outside 1677..2262; not a time std's Int
			// nanoseconds can hold either
			return "skip", true
		}
		return "ok " + strconv.FormatInt(t.UnixNano(), 10), true
	case "big":
		// Unmarshal into any as Go's bignum tests decode, and answer the
		// integer when it is a big.Int; "skip" for anything else.
		var v any
		if err := cbor.Unmarshal(in, &v); err != nil {
			return "skip", true
		}
		switch x := v.(type) {
		case big.Int:
			return "ok " + x.String(), true
		case *big.Int:
			return "ok " + x.String(), true
		}
		return "skip", true
	}
	return "", false
}

func answer(o *oracle, in []byte) (string, bool) {
	nl := bytes.IndexByte(in, '\n')
	if nl < 0 {
		return "", false
	}
	f := strings.Fields(string(in[:nl]))
	data := in[nl+1:]
	if len(f) != 5 || len(data) == 0 {
		return "", false
	}
	diag := ""
	if f[2] != "-" {
		d, err := hex.DecodeString(f[2])
		if err != nil {
			return "", false
		}
		diag = string(d)
	}
	r, ok := o.of(data)
	if !ok {
		return "ok", true // fxamacker panicked: no answer
	}
	return check(r, f[0] == "1", f[1] == "1", diag, f[3], f[4]), true
}

func main() {
	o := newOracle()
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		in, err := hex.DecodeString(h)
		a, ok := "", err == nil && (f[1] == "check" || f[1] == "diag" || f[1] == "wf" ||
			f[1] == "canon" || f[1] == "prefix" || f[1] == "time" || f[1] == "big" ||
			f[1] == "depth" || f[1] == "nobig" || f[1] == "bigenc" || f[1] == "timeenc" ||
			f[1] == "large" || f[1] == "decode" || f[1] == "derive")
		if ok {
			if f[1] == "check" {
				a, ok = answer(o, in)
			} else {
				a, ok = kit(f[1], in)
			}
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "cbor: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
