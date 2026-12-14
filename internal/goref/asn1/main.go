// Command asn1 is std/asn1's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's encoding/asn1 answer out as `ID ANSWER`,
// the answer the hex of its text. KIND is
//
//   - der: the input is DER; the answer is Go's tree of it as
//     std/asn1_test.xo's tree_text writes it and, on a second line, the
//     DER std/asn1's der writes (Go's Marshal of the tree, `-` when it
//     refuses), or `err TEXT` with Go's error (`err time` for a time Go
//     refuses: its time.Parse texts are not ported);
//   - bits: `HEX<TAB>N`, BitString.At(i) for i from -1 to N (where Go
//     reads no byte past the end) as digits, then RightAlign as hex;
//   - oid: a dotted OID, Go's Marshal of its ObjectIdentifier as hex or `-`;
//   - explicit: a context specific constructed value; the answer is Go's
//     tree of its content (the der answer's first line);
//   - printable: a string's UTF-8 bytes; the answer is Go's Marshal of it
//     with the printable option (MarshalWithParams, makePrintableString)
//     and by default (Marshal), each a line: the DER hex or `err TEXT`.
//
// It is the removed scripts/stdcorpus/asn1.go's asn1Tree in this form.
package main

import (
	"bufio"
	"bytes"
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// asn1Tree is the std/asn1 tree Go's encoding/asn1 reads from der, in the
// corpus's text form (asn1_test.xo's tree_text): `seq(A,B)`, `int:N`, ...,
// or `err TEXT` with Go's error (`err time` for a time Go refuses: its
// time.Parse texts are not ported).
func asn1Tree(der []byte) (string, []byte) {
	var rv asn1.RawValue
	rest, err := asn1.Unmarshal(der, &rv)
	if err != nil {
		return "err " + asn1ErrText(err), nil
	}
	s, enc, err := asn1Node(rv, 1)
	if err != nil {
		return "err " + asn1ErrText(err), nil
	}
	if len(rest) > 0 {
		return "err asn1: syntax error: trailing data", nil
	}
	return s, enc
}

func asn1ErrText(err error) string {
	t := err.Error()
	if strings.HasPrefix(t, "parsing time") || strings.HasPrefix(t, "asn1: time did not") {
		return "time"
	}
	return t
}

// asn1Node is rv's tree text and its DER as std/asn1's der writes it (nil
// with an error text in the string when Marshal refuses). depth is rv's,
// 1 at the top: Unmarshal into a RawValue does not descend, so the walk
// applies encoding/asn1's maxDecodeDepth (10000) itself, before reading a
// child, as parseField does.
func asn1Node(rv asn1.RawValue, depth int) (string, []byte, error) {
	raw := func() (string, []byte, error) {
		b, _ := asn1.Marshal(asn1.RawValue{Class: rv.Class, Tag: rv.Tag, IsCompound: rv.IsCompound, Bytes: rv.Bytes})
		return fmt.Sprintf("raw:%d:%d:%v:%x", rv.Class, rv.Tag, rv.IsCompound, rv.Bytes), b, nil
	}
	if rv.Class != 0 {
		return raw()
	}
	if rv.IsCompound {
		if rv.Tag != 16 && rv.Tag != 17 {
			return raw()
		}
		var parts []string
		var encs [][]byte
		rest := rv.Bytes
		for len(rest) > 0 {
			if depth+1 > 10000 {
				return "", nil, asn1.StructuralError{Msg: "nesting depth exceeded"}
			}
			var c asn1.RawValue
			var err error
			rest, err = asn1.Unmarshal(rest, &c)
			if err != nil {
				return "", nil, err
			}
			s, e, err := asn1Node(c, depth+1)
			if err != nil {
				return "", nil, err
			}
			parts = append(parts, s)
			encs = append(encs, e)
		}
		name := "seq"
		if rv.Tag == 17 {
			name = "set"
			sort.Slice(encs, func(i, j int) bool { return bytes.Compare(encs[i], encs[j]) < 0 })
		}
		var enc []byte
		for _, e := range encs {
			if e == nil {
				enc = nil
				break
			}
			enc = append(enc, e...)
		}
		if enc == nil && len(encs) > 0 {
			return name + "(" + strings.Join(parts, ",") + ")", nil, nil
		}
		b, _ := asn1.Marshal(asn1.RawValue{Tag: rv.Tag, IsCompound: true, Bytes: enc})
		return name + "(" + strings.Join(parts, ",") + ")", b, nil
	}
	full := rv.FullBytes
	m := func(v any, params string) []byte {
		b, err := asn1.MarshalWithParams(v, params)
		if err != nil {
			return nil
		}
		return b
	}
	switch rv.Tag {
	case 1:
		var v bool
		if _, err := asn1.Unmarshal(full, &v); err != nil {
			return "", nil, err
		}
		return fmt.Sprintf("bool:%v", v), m(v, ""), nil
	case 2:
		var v *big.Int
		if _, err := asn1.Unmarshal(full, &v); err != nil {
			return "", nil, err
		}
		return "int:" + v.String(), m(v, ""), nil
	case 3:
		var v asn1.BitString
		if _, err := asn1.Unmarshal(full, &v); err != nil {
			return "", nil, err
		}
		return fmt.Sprintf("bits:%x:%d", v.Bytes, v.BitLength), m(v, ""), nil
	case 4:
		return fmt.Sprintf("octets:%x", rv.Bytes), m(rv.Bytes, ""), nil
	case 5:
		if len(rv.Bytes) == 0 {
			return "null", asn1.NullBytes, nil
		}
		return raw()
	case 6:
		var v asn1.ObjectIdentifier
		if _, err := asn1.Unmarshal(full, &v); err != nil {
			return "", nil, err
		}
		return "oid:" + v.String(), m(v, ""), nil
	case 10:
		// read as an INTEGER of up to 64 bits (std/asn1's Enumerated is an Int)
		re := append([]byte{2}, full[1:]...)
		var v int64
		if _, err := asn1.Unmarshal(re, &v); err != nil {
			return "", nil, err
		}
		return fmt.Sprintf("enum:%d", v), m(asn1.Enumerated(v), ""), nil
	case 12, 18, 19, 20, 22, 30, 23, 24:
		var v any
		if _, err := asn1.Unmarshal(full, &v); err != nil {
			return "", nil, err
		}
		names := map[int]string{12: "utf8", 18: "numeric", 19: "printable", 20: "t61", 22: "ia5", 30: "bmp"}
		params := map[int]string{12: "utf8", 18: "numeric", 19: "printable", 22: "ia5"}
		switch x := v.(type) {
		case string:
			var enc []byte
			switch rv.Tag {
			case 20:
				enc, _ = asn1.Marshal(asn1.RawValue{Tag: 20, Bytes: []byte(x)})
			case 30:
				var b []byte
				for _, u := range utf16.Encode([]rune(x)) {
					b = append(b, byte(u>>8), byte(u))
				}
				enc, _ = asn1.Marshal(asn1.RawValue{Tag: 30, Bytes: b})
			default:
				enc = m(x, params[rv.Tag])
			}
			return fmt.Sprintf("%s:%x", names[rv.Tag], x), enc, nil
		case time.Time:
			// std/asn1 holds a Time (1677 to 2262): a written year outside
			// 1678 to 2261 is WideTime, its wall clock and offset (decision 0614)
			u := x.UTC()
			if x.Year() < 1678 || x.Year() > 2261 {
				_, off := x.Zone()
				kind, p := "wgen", "generalized"
				if rv.Tag == 23 {
					kind, p = "wutc", "utc"
				}
				return fmt.Sprintf("%s:%d.%09d:%d", kind, u.Unix(), u.Nanosecond(), off), m(u, p), nil
			}
			if rv.Tag == 23 {
				return fmt.Sprintf("utc:%d.%09d", u.Unix(), u.Nanosecond()), m(u, "utc"), nil
			}
			return fmt.Sprintf("gen:%d.%09d", u.Unix(), u.Nanosecond()), m(u, "generalized"), nil
		}
		return raw()
	}
	return raw()
}

func answer(kind, in string) string {
	switch kind {
	case "der":
		t, enc := asn1Tree([]byte(in))
		if strings.HasPrefix(t, "err ") {
			return t
		}
		e := "-"
		if enc != nil {
			e = hex.EncodeToString(enc)
		}
		return t + "\n" + e
	case "bits":
		f := strings.SplitN(in, "\t", 2)
		b, _ := hex.DecodeString(f[0])
		n, _ := strconv.Atoi(f[1])
		bs := asn1.BitString{Bytes: b, BitLength: n}
		var at strings.Builder
		for k := -1; k <= n; k++ {
			if k/8 < len(b) || k < 0 || k >= n {
				fmt.Fprintf(&at, "%d", bs.At(k))
			}
		}
		return at.String() + "\n" + hex.EncodeToString(bs.RightAlign())
	case "oid":
		var arcs []int
		if in != "" {
			for _, p := range strings.Split(in, ".") {
				a, _ := strconv.Atoi(p)
				arcs = append(arcs, a)
			}
		}
		if b, err := asn1.Marshal(asn1.ObjectIdentifier(arcs)); err == nil {
			return hex.EncodeToString(b)
		}
		return "-"
	case "explicit":
		var rv asn1.RawValue
		if _, err := asn1.Unmarshal([]byte(in), &rv); err != nil {
			return "bad outer"
		}
		t, _ := asn1Tree(rv.Bytes)
		return t
	case "printable":
		// the string's UTF-8 bytes in (main already decoded them); Go's
		// Marshal of it with the printable option (MarshalWithParams,
		// which calls makePrintableString) and by default (Marshal,
		// which picks PrintableString or UTF8String), each the DER hex
		// or `err TEXT` (task #2229)
		s := in
		one := func(f func() ([]byte, error)) string {
			der, err := f()
			if err != nil {
				return "err " + err.Error()
			}
			return hex.EncodeToString(der)
		}
		p := one(func() ([]byte, error) { return asn1.MarshalWithParams(s, "printable") })
		d := one(func() ([]byte, error) { return asn1.Marshal(s) })
		return p + "\n" + d
	}
	fmt.Fprintf(os.Stderr, "asn1: unknown kind %q\n", kind)
	os.Exit(2)
	return ""
}

func main() {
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
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "asn1: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], string(b)))))
	}
}
