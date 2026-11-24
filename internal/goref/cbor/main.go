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
	"strings"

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
		a, ok := "", err == nil && f[1] == "check"
		if ok {
			a, ok = answer(o, in)
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "cbor: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
