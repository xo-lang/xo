package main

import (
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
)

// The oracle follows the Xo source's own fxamacker oracle
// (internal/stdtest/cborref of the xo tree): the same decode modes and the
// same reasons not to compare a re-encoding.

const maxInt32 = math.MaxInt32

func cborBase() cbor.DecOptions {
	return cbor.DecOptions{MaxNestedLevels: 128, MaxArrayElements: maxInt32, MaxMapPairs: maxInt32, DupMapKey: cbor.DupMapKeyQuiet}
}

func mustDec(o cbor.DecOptions) cbor.DecMode {
	m, err := o.DecMode()
	if err != nil {
		panic(err)
	}
	return m
}

var (
	cborDec = mustDec(func() cbor.DecOptions {
		o := cborBase()
		o.BigIntDec = cbor.BigIntDecodePointer
		return o
	}())
	cborDup = mustDec(func() cbor.DecOptions {
		o := cborBase()
		o.DupMapKey = cbor.DupMapKeyEnforcedAPF
		return o
	}())
	cborTime = mustDec(func() cbor.DecOptions {
		o := cborBase()
		o.TimeTag = cbor.DecTagOptional
		return o
	}())
	cborDiag = func() cbor.DiagMode {
		// decode's nesting limit, 128 (spec std.md 50: diagnose's "errors
		// are decode's"); fxamacker's default for Diagnose is 32
		m, err := cbor.DiagOptions{MaxNestedLevels: 128}.DiagMode()
		if err != nil {
			panic(err)
		}
		return m
	}()
	cborEnc = func() cbor.EncMode {
		m, err := cbor.CoreDetEncOptions().EncMode()
		if err != nil {
			panic(err)
		}
		return m
	}()
	cborOpt = func() []cbor.DecMode {
		var ms []cbor.DecMode
		for k := 0; k < 9; k++ {
			ms = append(ms, mustDec(cborOptSet(k)))
		}
		return ms
	}()
)

// cborOptSet is main.xo's cbor_opts(k) (and the xo tree's cborref optSet,
// with set 8, BignumTagForbidden, added)
func cborOptSet(k int) cbor.DecOptions {
	o := cborBase()
	if k == 0 || k == 7 {
		o.MaxArrayElements = 16
	}
	if k == 1 || k == 7 {
		o.MaxMapPairs = 16
	}
	if k == 2 || k == 7 {
		o.IndefLength = cbor.IndefLengthForbidden
	}
	if k == 3 || k == 7 {
		o.TagsMd = cbor.TagsForbidden
	}
	if k == 4 || k == 7 {
		o.NaN = cbor.NaNDecodeForbidden
	}
	if k == 5 || k == 7 {
		o.Inf = cbor.InfDecodeForbidden
	}
	if k == 6 || k == 7 {
		r, err := cbor.NewSimpleValueRegistryFromDefaults(cbor.WithRejectedSimpleValue(0), cbor.WithRejectedSimpleValue(20), cbor.WithRejectedSimpleValue(255))
		if err != nil {
			panic(err)
		}
		o.SimpleValues = r
	}
	if k == 8 {
		o.BignumTag = cbor.BignumTagForbidden
	}
	return o
}

var lowTag = regexp.MustCompile(`(^|[^0-9A-Za-z"'])([0-3]|55799)\(`)

func optErr(err error) bool {
	var e1 *cbor.MaxArrayElementsError
	var e2 *cbor.MaxMapPairsError
	var e3 *cbor.IndefiniteLengthError
	var e4 *cbor.TagsMdError
	var e5 *cbor.UnacceptableDataItemError
	var e6 cbor.UnacceptableDataItemError
	return errors.As(err, &e1) || errors.As(err, &e2) || errors.As(err, &e3) || errors.As(err, &e4) || errors.As(err, &e5) || errors.As(err, &e6)
}

func cborHasBig(v any) bool {
	switch x := v.(type) {
	case *big.Int, big.Int:
		return true
	case []any:
		for _, e := range x {
			if cborHasBig(e) {
				return true
			}
		}
	case map[any]any:
		for k, e := range x {
			if cborHasBig(k) || cborHasBig(e) {
				return true
			}
		}
	case cbor.Tag:
		return cborHasBig(x.Content)
	}
	return false
}

func cborCase(o *out, in []byte) {
	wf := cborDec.Wellformed(in) == nil
	if o.on("CW") {
		if wf {
			o.ok("CW", "1")
		} else {
			o.ok("CW", "0")
		}
	}
	diag, derr := cborDiag.Diagnose(in)
	if o.on("CG") {
		// std/cbor's errors are its own texts (spec std.md 50: Truncated,
		// Syntax, Invalid, Limit): the verdict is compared
		if derr != nil {
			o.bad("CG", "? "+derr.Error())
		} else {
			o.ok("CG", diag)
		}
	}
	var iv any
	ierr := cborDec.Unmarshal(in, &iv)
	if o.on("CV") {
		// the item's verdict (the diagnostic of a definite item is
		// Diagnose's; with indefinite items Xo writes the definite value,
		// so only the verdict is compared there)
		switch {
		case ierr == nil && derr == nil && !strings.Contains(diag, "_"):
			o.ok("CV", diag)
		case ierr == nil:
			o.skip("CV", "indefinite or not diagnosable")
		default:
			o.bad("CV", "? "+ierr.Error())
		}
	}
	dupErr := cborDup.Unmarshal(in, new(any))
	var de *cbor.DupMapKeyError
	isDup := errors.As(dupErr, &de)
	skipCanon := derr == nil && (lowTag.MatchString(diag) || strings.Contains(diag, "undefined") || strings.Contains(diag, "NaN"))
	if o.on("CE") && ierr == nil {
		switch {
		case isDup || skipCanon || cborHasBig(iv):
			// the interface decode keeps one of two equal keys, changes
			// what tags 0 to 3, 55799 and undefined mean, and holds a
			// number past 64 bits as a big.Int (the xo tree's cborref)
			o.skip("CE", "interface decode")
		default:
			if b, err := cborEnc.Marshal(iv); err == nil {
				o.ok("CE", hex.EncodeToString(b))
			} else {
				o.skip("CE", "Go cannot encode it")
			}
		}
	}
	if o.on("CK") {
		switch {
		case dupErr == nil:
			o.ok("CK", "")
		case isDup && skipCanon:
			// keys the interface decode makes equal (cborref)
			o.skip("CK", "interface decode keys")
		case isDup:
			o.bad("CK", "dup")
		default:
			o.bad("CK", "? "+dupErr.Error())
		}
	}
	for k := 0; k < 9; k++ {
		tag := "CO." + strconv.Itoa(k)
		if !o.on(tag) {
			continue
		}
		err := cborOpt[k].Unmarshal(in, new(any))
		switch {
		case err == nil:
			o.ok(tag, "")
		case optErr(err):
			o.bad(tag, err.Error())
		default:
			o.bad(tag, "? "+err.Error())
		}
	}
	if o.on("CB") && ierr == nil {
		// decoding into a big.Int, for the items that are integers (Go
		// decodes a map into the struct big.Int is, as a zero)
		switch v := iv.(type) {
		case uint64, int64, *big.Int:
			var b big.Int
			if err := cborDec.Unmarshal(in, &b); err == nil {
				o.ok("CB", b.String())
			} else {
				o.ok("CB", "? "+err.Error())
			}
		default:
			_ = v
			o.ok("CB", "none")
		}
	}
	if o.on("CT") && ierr == nil {
		var t time.Time
		if err := cborTime.Unmarshal(in, &t); err == nil {
			if t.Year() < 1678 || t.Year() > 2261 {
				o.skip("CT", "outside Time")
			} else {
				o.ok("CT", strconv.FormatInt(t.UnixNano(), 10))
			}
		} else {
			o.bad("CT", err.Error())
		}
	}
}
