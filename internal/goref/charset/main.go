// Command charset is std/charset's reference program (decision 0764
// item 7, task #1421): each `ID KIND HEX` line in,
// golang.org/x/text v0.43.0's answer out as `ID ANSWER`, the answer the
// hex of its text. The rules are scripts/stdcorpus/charsetoracle's, the
// ones the committed corpus is measured against: the Encoding Standard's
// UTF-8 decoder, Go's utf16.Decode for UTF-16 (x/text merges a lone low
// surrogate with the following surrogate into one U+FFFD, where Go gives
// one each), and the Encoding Standard's windows-1252 index, which maps
// the five bytes Microsoft left unassigned (0x81, 0x8D, 0x8F, 0x90,
// 0x9D) to U+0081, U+008D, U+008F, U+0090 and U+009D (x/text decodes and
// encodes them as U+FFFD and refuses). KIND is
//
//   - decode: the charset and the bytes; the text (always, as decode's
//     lossy: x/text and the Encoding Standard replace, never refuse);
//   - strict: the charset and the bytes; "ok " and the text when the
//     decoder replaces nothing, else "err" (std/charset's strict decode
//     refuses where x/text replaces);
//   - encode: the charset and the text; the bytes, or "err" when the
//     charset cannot hold a character.
//
// Shift JIS, EUC-KR and GBK are x/text's japanese, korean and
// simplifiedchinese encodings (task #1457); the invalid byte rules the
// strict check has to match are those decoders' own.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

// whatwgUTF8 is the Encoding Standard's UTF-8 decoder (8.1.1): each
// maximal subpart of an invalid sequence is one U+FFFD.
func whatwgUTF8(b []byte) string {
	var o strings.Builder
	need, seen, lo, hi := 0, 0, 0x80, 0xBF
	var cp rune
	for i := 0; i < len(b); i++ {
		c := int(b[i])
		if need == 0 {
			switch {
			case c < 0x80:
				o.WriteByte(b[i])
			case c >= 0xC2 && c <= 0xDF:
				need, cp = 1, rune(c&0x1F)
			case c >= 0xE0 && c <= 0xEF:
				if c == 0xE0 {
					lo = 0xA0
				}
				if c == 0xED {
					hi = 0x9F
				}
				need, cp = 2, rune(c&0xF)
			case c >= 0xF0 && c <= 0xF4:
				if c == 0xF0 {
					lo = 0x90
				}
				if c == 0xF4 {
					hi = 0x8F
				}
				need, cp = 3, rune(c&7)
			default:
				o.WriteRune(0xFFFD)
			}
			continue
		}
		if c < lo || c > hi {
			need, seen, lo, hi, cp = 0, 0, 0x80, 0xBF, 0
			o.WriteRune(0xFFFD)
			i-- // the byte starts afresh
			continue
		}
		lo, hi = 0x80, 0xBF
		cp = cp<<6 | rune(c&0x3F)
		seen++
		if seen == need {
			o.WriteRune(cp)
			need, seen, cp = 0, 0, 0
		}
	}
	if need != 0 {
		o.WriteRune(0xFFFD)
	}
	return o.String()
}

// utf16Decode is std/charset's UTF-16 decode: x/text's byte order mark
// rules, then Go's utf16.Decode on the code units, an odd last byte
// being U+FFFD.
func utf16Decode(in []byte, big, bom bool) string {
	if bom && len(in) >= 2 {
		if in[0] == 0xfe && in[1] == 0xff {
			big, in = true, in[2:]
		} else if in[0] == 0xff && in[1] == 0xfe {
			big, in = false, in[2:]
		}
	}
	var u []uint16
	for len(in) >= 2 {
		if big {
			u = append(u, uint16(in[0])<<8|uint16(in[1]))
		} else {
			u = append(u, uint16(in[1])<<8|uint16(in[0]))
		}
		in = in[2:]
	}
	out := string(utf16.Decode(u))
	if len(in) == 1 {
		out += "\ufffd"
	}
	return out
}

// the five windows-1252 bytes Microsoft left unassigned
func unassigned(b byte) bool {
	return b == 0x81 || b == 0x8d || b == 0x8f || b == 0x90 || b == 0x9d
}

func decodeWith(cs string, in []byte) (string, bool) {
	var e encoding.Encoding
	switch cs {
	case "Utf8":
		return whatwgUTF8(in), true
	case "Utf16Le":
		return utf16Decode(in, false, false), true
	case "Utf16Be":
		return utf16Decode(in, true, false), true
	case "Utf16Bom":
		return utf16Decode(in, false, true), true
	case "Latin1":
		e = charmap.ISO8859_1
	case "Windows1252":
		e = charmap.Windows1252
	case "sjis":
		e = japanese.ShiftJIS
	case "euckr":
		e = korean.EUCKR
	case "gbk":
		e = simplifiedchinese.GBK
	case "gb18030":
		e = simplifiedchinese.GB18030
	default:
		return "", false
	}
	out, err := e.NewDecoder().Bytes(in)
	if err != nil {
		return "", false
	}
	res := string(out)
	if cs == "Windows1252" {
		// x/text decodes the five unassigned bytes to U+FFFD; the
		// Encoding Standard's index maps them to their own control points
		var b strings.Builder
		for _, c := range in {
			if unassigned(c) {
				b.WriteRune(rune(c))
			} else {
				r, err := e.NewDecoder().Bytes([]byte{c})
				if err != nil {
					return "", false
				}
				b.Write(r)
			}
		}
		res = b.String()
	}
	return res, true
}

func encodeWith(cs, text string) (string, bool) {
	switch cs {
	case "Utf8":
		return text, true
	case "Utf16Le", "Utf16Be", "Utf16Bom":
		var e encoding.Encoding
		switch cs {
		case "Utf16Le":
			e = unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
		case "Utf16Be":
			e = unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)
		default:
			e = unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
		}
		out, err := e.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return "err", true
		}
		return string(out), true
	case "Latin1":
		out, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return "err", true
		}
		return string(out), true
	case "sjis":
		out, err := japanese.ShiftJIS.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return "err", true
		}
		return string(out), true
	case "euckr":
		out, err := korean.EUCKR.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return "err", true
		}
		return string(out), true
	case "gb18030":
		out, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return "err", true
		}
		return string(out), true
	case "gbk":
		out, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return "err", true
		}
		return string(out), true
	case "Windows1252":
		// the five unassigned bytes are unencodable in x/text; the
		// Encoding Standard's index maps their code points to them
		var all []byte
		for _, r := range text {
			if unassigned(byte(r)) && r < 0x100 {
				all = append(all, byte(r))
				continue
			}
			b, err := charmap.Windows1252.NewEncoder().Bytes([]byte(string(r)))
			if err != nil {
				return "err", true
			}
			all = append(all, b...)
		}
		return string(all), true
	}
	return "", false
}

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	switch kind {
	case "decode":
		if len(f) != 2 {
			return "", false
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return "", false
		}
		s, ok := decodeWith(f[0], b)
		if !ok {
			return "", false
		}
		return hex.EncodeToString([]byte(s)), true
	case "strict":
		if len(f) != 2 {
			return "", false
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return "", false
		}
		s, ok := decodeWith(f[0], b)
		if !ok {
			return "", false
		}
		if strings.ContainsRune(s, '�') {
			return hex.EncodeToString([]byte("err")), true
		}
		return hex.EncodeToString([]byte("ok " + hex.EncodeToString([]byte(s)))), true
	case "encode":
		if len(f) != 2 {
			return "", false
		}
		t, err := hex.DecodeString(f[1])
		if err != nil {
			return "", false
		}
		s, ok := encodeWith(f[0], string(t))
		if !ok {
			return "", false
		}
		return hex.EncodeToString([]byte(s)), true
	}
	return "", false
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 3 {
			continue
		}
		b, err := hex.DecodeString(f[2])
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "charset: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
