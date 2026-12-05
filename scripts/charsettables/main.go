// Command charsetgen writes the DBCS tables std/charset carries (task
// #1457), probed from golang.org/x/text v0.42.0's japanese, korean and
// simplifiedchinese encodings (Copyright The Go Authors, BSD-3-Clause;
// THIRD_PARTY_NOTICES): every one and two byte sequence is decoded
// (and for GB18030 every four byte sequence) and every rune is encoded
// and decoded back, so a pair is the codec's behavior and not a copy of
// its private tables. Output: one Xo `const` per table, appended to
// std/charset.xo by hand.
//
// Pairs are (code, rune) sorted by code, and (rune, bytes) sorted by
// rune; a code is the bytes packed big endian, a byte length 1, 2 or 4
// as the value's top bits (len<<32 | bytes). Each table is one Bytes
// literal (task #1521: 140,000 (Int, Int) tuples took 454 MB to parse):
// an encode or range table six bytes a pair, key then value, three bytes
// each big endian, the length tag at bit 16 (len<<16 | bytes); a decode
// table direct, 128 rows of 256 two byte runes (emitDirect).
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func dec(e encoding.Encoding, b []byte) (rune, bool) {
	out, n, err := transform.Bytes(e.NewDecoder(), b)
	if err != nil || n != len(b) || utf8.RuneCount(out) != 1 {
		return 0, false
	}
	r, size := utf8.DecodeRune(out)
	if size != len(out) || r == utf8.RuneError {
		// the decoders replace an invalid or incomplete sequence with
		// U+FFFD without an error; such a probe is not a mapping
		return 0, false
	}
	return r, true
}

func encOK(e encoding.Encoding, r rune) ([]byte, bool) {
	out, n, err := transform.Bytes(e.NewEncoder(), []byte(string(r)))
	if err != nil || n == 0 || len(out) < 1 || len(out) > 4 || len(out) == 3 {
		return nil, false
	}
	back, ok := dec(e, out)
	if !ok || back != r {
		return nil, false
	}
	return out, true
}

func pack(b []byte) int64 {
	var v int64
	for _, c := range b {
		v = v<<8 | int64(c)
	}
	return int64(len(b))<<32 | v
}

func table(name string, e encoding.Encoding, fourByte bool) {
	var decs [][2]int64
	for b := 0; b < 256; b++ {
		if r, ok := dec(e, []byte{byte(b)}); ok {
			decs = append(decs, [2]int64{pack([]byte{byte(b)}), int64(r)})
		}
	}
	for l := 0; l < 256; l++ {
		for t := 0; t < 256; t++ {
			if r, ok := dec(e, []byte{byte(l), byte(t)}); ok {
				decs = append(decs, [2]int64{pack([]byte{byte(l), byte(t)}), int64(r)})
			}
		}
	}
	if fourByte {
		for a := 0x81; a <= 0xFE; a++ {
			for b := 0x30; b <= 0x39; b++ {
				for c := 0x81; c <= 0xFE; c++ {
					for d := 0x30; d <= 0x39; d++ {
						if r, ok := dec(e, []byte{byte(a), byte(b), byte(c), byte(d)}); ok {
							decs = append(decs, [2]int64{pack([]byte{byte(a), byte(b), byte(c), byte(d)}), int64(r)})
						}
					}
				}
			}
		}
	}
	sort.Slice(decs, func(i, j int) bool { return decs[i][0] < decs[j][0] })
	var encs [][2]int64
	seen := map[int64]bool{}
	for r := rune(0); r <= 0x10FFFF; r++ {
		if b, ok := encOK(e, r); ok {
			v := pack(b)
			if !seen[v] {
				seen[v] = true
				encs = append(encs, [2]int64{int64(r), v})
			}
		}
	}
	sort.Slice(encs, func(i, j int) bool { return encs[i][0] < encs[j][0] })
	emitDirect(name+"_DEC", decs)
	emit(name+"_ENC", encs)
}

// gbTable is GB18030's tables: the one and two byte pairs as the other
// codecs, and the four byte plane as ranges (task #1468). A range start
// (pointer, rune) or (rune, pointer) stands for every later value with
// the same difference, which is x/text's own range table plus arithmetic.
func gbTable(name string, e encoding.Encoding) {
	var decs [][2]int64
	for b := 0; b < 256; b++ {
		if r, ok := dec(e, []byte{byte(b)}); ok {
			decs = append(decs, [2]int64{pack([]byte{byte(b)}), int64(r)})
		}
	}
	for l := 0; l < 256; l++ {
		for t := 0; t < 256; t++ {
			if r, ok := dec(e, []byte{byte(l), byte(t)}); ok {
				decs = append(decs, [2]int64{pack([]byte{byte(l), byte(t)}), int64(r)})
			}
		}
	}
	// std/charset decodes GB18030's one and two byte codes with GBK_DEC
	for l := 0; l < 256; l++ {
		for t := 0; t < 256; t++ {
			b := []byte{byte(l), byte(t)}
			r1, ok1 := dec(e, b)
			r2, ok2 := dec(simplifiedchinese.GBK, b)
			if ok1 != ok2 || r1 != r2 {
				panic(fmt.Sprintf("GB18030 and GBK decode % x differently", b))
			}
		}
	}
	fmt.Printf("// %s_DEC: GBK_DEC (the same one and two byte codes)\n\n", name)

	// pointers below 39420 are the range table; above, p - 189000 + 0x10000
	var dr [][2]int64
	for a := 0x81; a <= 0xFE; a++ {
		for b := 0x30; b <= 0x39; b++ {
			for c := 0x81; c <= 0xFE; c++ {
				for d := 0x30; d <= 0x39; d++ {
					p := int64(((a-0x81)*10+(b-0x30))*126+(c-0x81))*10 + int64(d-0x30)
					if p >= 39420 {
						continue
					}
					if r, ok := dec(e, []byte{byte(a), byte(b), byte(c), byte(d)}); ok {
						dr = append(dr, [2]int64{p, int64(r)})
					}
				}
			}
		}
	}
	sort.Slice(dr, func(i, j int) bool { return dr[i][0] < dr[j][0] })
	emitRanges(name+"_DEC_R4", dr)

	var encs [][2]int64
	seen := map[int64]bool{}
	var er [][2]int64
	for r := rune(0); r <= 0x10FFFF; r++ {
		if b, ok := encOK(e, r); ok {
			if len(b) == 4 {
				if r < 0x10000 {
					p := ((int64(b[0]-0x81)*10+int64(b[1]-0x30))*126+int64(b[2]-0x81))*10 + int64(b[3]-0x30)
					er = append(er, [2]int64{int64(r), p})
				}
				continue
			}
			v := pack(b)
			if !seen[v] {
				seen[v] = true
				encs = append(encs, [2]int64{int64(r), v})
			}
		}
	}
	sort.Slice(encs, func(i, j int) bool { return encs[i][0] < encs[j][0] })
	emit(name+"_ENC", encs)
	sort.Slice(er, func(i, j int) bool { return er[i][0] < er[j][0] })
	emitRanges(name+"_ENC_R4", er)
}

// emitRanges writes the starts of the runs where both values rise by one.
func emitRanges(name string, pairs [][2]int64) {
	var starts [][2]int64
	for i, p := range pairs {
		if i == 0 || p[0] != pairs[i-1][0]+1 || p[1] != pairs[i-1][1]+1 {
			starts = append(starts, p)
		}
	}
	fmt.Printf("const %s: Bytes = b\"%s\"\n", name, packed(starts))
	fmt.Printf("// %s: %d ranges\n\n", name, len(starts))
}

func emit(name string, pairs [][2]int64) {
	fmt.Printf("const %s: Bytes = b\"%s\"\n", name, packed(pairs))
	fmt.Printf("// %s: %d decode codes\n\n", name, len(pairs))
}

func main() {
	which := flag.String("codec", "sjis", "sjis, euckr, gbk or gb18030")
	flag.Parse()
	switch *which {
	case "sjis":
		table("SJIS", japanese.ShiftJIS, false)
	case "euckr":
		table("EUCKR", korean.EUCKR, false)
	case "gbk":
		table("GBK", simplifiedchinese.GBK, false)
	case "gb18030":
		gbTable("GB18030", simplifiedchinese.GB18030)
	default:
		fmt.Fprintln(os.Stderr, "unknown codec")
		os.Exit(2)
	}
}

// retag moves a code's length tag from bit 32 to bit 16 (len<<16 | bytes).
func retag(n int64) int64 {
	if n >= 1<<32 {
		tag, low := n>>32, n&0xFFFFFFFF
		if low >= 1<<16 {
			panic(fmt.Sprintf("code %#x has more than two bytes", n))
		}
		return tag<<16 | low
	}
	return n
}

// packed is pairs as the body of a Bytes literal: six bytes a pair, the
// key then the value, three bytes each big endian; printable ASCII as it
// is (but `"` and `\`), other bytes as \xHH.
func packed(pairs [][2]int64) string {
	var sb strings.Builder
	put := func(c byte) {
		if c >= 0x20 && c < 0x7F && c != '"' && c != '\\' {
			sb.WriteByte(c)
		} else {
			fmt.Fprintf(&sb, "\\x%02X", c)
		}
	}
	for _, p := range pairs {
		for _, n := range [2]int64{retag(p[0]), retag(p[1])} {
			if n < 0 || n >= 1<<24 {
				panic(fmt.Sprintf("value %#x does not fit three bytes", n))
			}
			put(byte(n >> 16))
			put(byte(n >> 8))
			put(byte(n))
		}
	}
	return sb.String()
}

// emitDirect writes a decode table as std/charset's dir_get reads it: 128
// rows of 256 two byte big endian runes, a one byte code b (0x80 and up)
// at b, a two byte code (lead, trail) at (lead - 0x80) * 256 + trail, 0
// for none; one byte codes below 0x80 (themselves) are left out.
func emitDirect(name string, pairs [][2]int64) {
	t := make([]byte, 128*256*2)
	n := 0
	for _, p := range pairs {
		code, r := p[0], p[1]
		var i int64
		switch code >> 32 {
		case 1:
			b := code & 0xFF
			if b < 0x80 {
				if r != b {
					panic(fmt.Sprintf("%s: byte %#x decodes to %#x", name, b, r))
				}
				continue
			}
			i = b
		case 2:
			lead, trail := (code>>8)&0xFF, code&0xFF
			if lead < 0x81 || lead > 0xFE {
				panic(fmt.Sprintf("%s: lead %#x", name, lead))
			}
			i = (lead-0x80)*256 + trail
		default:
			panic(fmt.Sprintf("%s: code %#x", name, code))
		}
		if r <= 0 || r >= 0x10000 || t[2*i] != 0 || t[2*i+1] != 0 {
			panic(fmt.Sprintf("%s: code %#x rune %#x", name, code, r))
		}
		t[2*i], t[2*i+1] = byte(r>>8), byte(r)
		n++
	}
	var sb strings.Builder
	for _, c := range t {
		if c >= 0x20 && c < 0x7F && c != '"' && c != '\\' {
			sb.WriteByte(c)
		} else {
			fmt.Fprintf(&sb, "\\x%02X", c)
		}
	}
	fmt.Printf("const %s: Bytes = b\"%s\"\n", name, sb.String())
	fmt.Printf("// %s: direct, 128 rows of 256 two byte runes\n\n", name)
}
