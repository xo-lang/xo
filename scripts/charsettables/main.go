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
// as the value's top bits (len<<32 | bytes).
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
	emit(name+"_DEC", decs)
	emit(name+"_ENC", encs)
}

func emit(name string, pairs [][2]int64) {
	fmt.Printf("const %s: List[(Int, Int)] = [\n", name)
	var sb strings.Builder
	for i, p := range pairs {
		if i%6 == 0 {
			sb.WriteString("  ")
		}
		fmt.Fprintf(&sb, "(0x%X, 0x%X), ", p[0], p[1])
		if i%6 == 5 {
			sb.WriteString("\n")
		}
	}
	fmt.Print(sb.String())
	if len(pairs)%6 != 0 {
		fmt.Println()
	}
	fmt.Println("]")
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
		table("GB18030", simplifiedchinese.GB18030, true)
	default:
		fmt.Fprintln(os.Stderr, "unknown codec")
		os.Exit(2)
	}
}
