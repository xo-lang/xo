// Command bufio is std/bufio's reference program (decision 0764 item 7,
// task #1365): each `ID KIND HEX` line in, Go's bufio answer out as `ID
// ANSWER`, the answer the hex of its text. The input is
// `SIZE:OPS:DATA`, SIZE a decimal buffer size, OPS a comma list, and DATA
// the stream's bytes; KIND is "ops". OPS:
//
//   - L: ReadString('\n'), "\n" and a preceding "\r" trimmed, invalid
//     UTF-8 bytes replaced by U+FFFD (std/bufio's read_line), until the
//     end;
//   - U<d>: ReadBytes of byte d until the end (a last chunk without the
//     delimiter is that chunk);
//   - E<n>: io.ReadFull of n bytes, "eeof" when the stream ends first;
//   - P<n>: Peek(n), "efull" when n is past the buffer (ErrBufferFull);
//   - R<n>: Read of n bytes, "n" at the end.
//
// The answer is "ok " and each result hexed and joined by ";": "d<hex>"
// for data ("d" for none), "n" for the end, "eeof" and "efull". The scan
// kind's answer adds "!<error text>" when the Scanner erred and "&<hex>"
// of Text() of the last token (lossy, as std's Scanner.text).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// lossy is std/bufio's lossy: each invalid UTF-8 byte is U+FFFD.
func lossy(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); {
		r, sz := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && sz == 1 {
			out = append(out, "�"...)
			i++
			continue
		}
		out = append(out, b[i:i+sz]...)
		i += sz
	}
	return out
}

func line(s string) string {
	if strings.HasSuffix(s, "\n") {
		s = s[:len(s)-1]
		if strings.HasSuffix(s, "\r") {
			s = s[:len(s)-1]
		}
	}
	return string(lossy([]byte(s)))
}

func run(size int, ops []string, data []byte) string {
	r := bufio.NewReaderSize(bytes.NewReader(data), size)
	var out []string
	for _, op := range ops {
		switch {
		case op == "L":
			s, err := r.ReadString('\n')
			if s == "" && err == io.EOF {
				out = append(out, "n")
				continue
			}
			if err != nil && err != io.EOF {
				out = append(out, "eneterr")
				continue
			}
			out = append(out, "d"+hex.EncodeToString([]byte(line(s))))
		case strings.HasPrefix(op, "U"):
			d, err := strconv.Atoi(op[1:])
			if err != nil || d < 0 || d > 255 {
				return ""
			}
			b, err := r.ReadBytes(byte(d))
			if len(b) == 0 && err == io.EOF {
				out = append(out, "n")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(b))
		case strings.HasPrefix(op, "E"):
			n, err := strconv.Atoi(op[1:])
			if err != nil || n < 0 {
				return ""
			}
			buf := make([]byte, n)
			_, err = io.ReadFull(r, buf)
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				out = append(out, "eeof")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(buf))
		case strings.HasPrefix(op, "P"):
			n, err := strconv.Atoi(op[1:])
			if err != nil || n < 0 {
				return ""
			}
			if n > r.Size() {
				out = append(out, "efull")
				continue
			}
			b, err := r.Peek(n)
			if err == bufio.ErrBufferFull {
				out = append(out, "efull")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(b))
		case strings.HasPrefix(op, "R"):
			n, err := strconv.Atoi(op[1:])
			if err != nil || n < 0 {
				return ""
			}
			buf := make([]byte, n)
			m, err := r.Read(buf)
			if m == 0 && err == io.EOF {
				out = append(out, "n")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(buf[:m]))
		default:
			return ""
		}
	}
	return "ok " + strings.Join(out, ";")
}

// partial is TestPartialReadEOF's sequence: a 10 byte eofReader, Read(5),
// Buffered, Read(0), Read(5), Read(5).
func partial() string {
	src := &eofReader{buf: []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}
	r := bufio.NewReader(src)
	var out []string
	p := make([]byte, 5)
	n, err := r.Read(p)
	if err != nil {
		return ""
	}
	out = append(out, "d"+hex.EncodeToString(p[:n]))
	out = append(out, strconv.Itoa(r.Buffered()))
	n, err = r.Read([]byte{})
	if err != nil || n != 0 {
		return ""
	}
	out = append(out, "d")
	n, err = r.Read(p)
	if err != nil {
		return ""
	}
	out = append(out, "d"+hex.EncodeToString(p[:n]))
	n, err = r.Read(p)
	if n == 0 && err == io.EOF {
		out = append(out, "n")
	} else if err == nil {
		out = append(out, "d"+hex.EncodeToString(p[:n]))
	} else {
		return ""
	}
	return "ok " + strings.Join(out, ";")
}

type eofReader struct{ buf []byte }

func (r *eofReader) Read(p []byte) (int, error) {
	if len(r.buf) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}

// readZero is TestReadZero at bufio.NewReaderSize(r, size): four Reads of
// 50 bytes from "abc" then a reader that returns 0, nil once before "def".
func readZero(size int) string {
	src := io.MultiReader(strings.NewReader("abc"), &emptyThenNonEmptyReader{r: strings.NewReader("def"), n: 1})
	r := bufio.NewReaderSize(src, size)
	var out []string
	for i := 0; i < 4; i++ {
		p := make([]byte, 50)
		n, err := r.Read(p)
		if n == 0 && err == io.EOF {
			out = append(out, "n")
			continue
		}
		if err != nil && err != io.EOF {
			out = append(out, "x")
			continue
		}
		out = append(out, "d"+hex.EncodeToString(p[:n]))
	}
	return "ok " + strings.Join(out, ";")
}

type emptyThenNonEmptyReader struct {
	r io.Reader
	n int
}

func (r *emptyThenNonEmptyReader) Read(p []byte) (int, error) {
	if r.n > 0 {
		r.n--
		return 0, nil
	}
	return r.r.Read(p)
}

// scan is Go's Scanner with split over data: each token hexed, joined by
// ";", then "!" and Go's error text when Err is not nil (too long).
func scan(max int, split string, data []byte) string {
	var fn bufio.SplitFunc
	switch split {
	case "bytes":
		fn = bufio.ScanBytes
	case "runes":
		fn = bufio.ScanRunes
	case "lines":
		fn = bufio.ScanLines
	case "words":
		fn = bufio.ScanWords
	default:
		if len(split) < 2 || (split[0] != 'x' && split[0] != 'f') {
			return ""
		}
		b, err := hex.DecodeString(split[1:])
		if err != nil || len(b) != 1 {
			return ""
		}
		d := b[0]
		final := split[0] == 'f'
		fn = func(data []byte, atEOF bool) (int, []byte, error) {
			if i := bytes.IndexByte(data, d); i >= 0 {
				return i + 1, data[:i], nil
			}
			if final {
				// scan_test.go's commaSplit: the rest is the last token,
				// an empty one included (ErrFinalToken)
				return 0, data, bufio.ErrFinalToken
			}
			if atEOF && len(data) > 0 {
				return len(data), data, nil
			}
			return 0, nil, nil
		}
	}
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Split(fn)
	if max > 0 {
		s.Buffer(make([]byte, max), max)
	}
	var out []string
	last := ""
	for s.Scan() {
		last = string(s.Text())
		out = append(out, hex.EncodeToString(s.Bytes()))
	}
	a := "ok " + strings.Join(out, ";")
	if err := s.Err(); err != nil {
		a += "!" + err.Error()
	}
	// Text() of the last token, lossy as std's Scanner.text
	return a + "&" + hex.EncodeToString(lossy([]byte(last)))
}

func answer(kind string, in []byte) (string, bool) {
	if kind == "scan" {
		// MAX:SPLIT:DATA: MAX 0 is Go's default 64 KiB, SPLIT is bytes,
		// runes, lines, words or x<hex byte> (a custom split on that byte)
		i := bytes.IndexByte(in, ':')
		if i < 0 {
			return "", false
		}
		max, err := strconv.Atoi(string(in[:i]))
		if err != nil || max < 0 {
			return "", false
		}
		rest := in[i+1:]
		j := bytes.IndexByte(rest, ':')
		if j < 0 {
			return "", false
		}
		a := scan(max, string(rest[:j]), rest[j+1:])
		if a == "" {
			return "", false
		}
		return a, true
	}
	if kind == "partial" {
		return partial(), true
	}
	if kind == "zero" {
		// TestReadZero's sequence: a Read hands back one source chunk, a
		// zero-length Read in the middle included, at buffer size SIZE
		size, err := strconv.Atoi(string(in))
		if err != nil || size < 1 {
			return "", false
		}
		return readZero(size), true
	}
	if kind != "ops" {
		return "", false
	}
	// SIZE:OPS:DATA: the first two colons split it, DATA may hold colons.
	i := bytes.IndexByte(in, ':')
	if i < 0 {
		return "", false
	}
	size, err := strconv.Atoi(string(in[:i]))
	if err != nil || size < 0 {
		return "", false
	}
	j := bytes.IndexByte(in[i+1:], ':')
	if j < 0 {
		return "", false
	}
	ops := strings.Split(string(in[i+1:i+1+j]), ",")
	data := in[i+1+j+1:]
	if len(ops) == 1 && ops[0] == "" {
		ops = nil
	}
	a := run(size, ops, data)
	if a == "" {
		return "", false
	}
	return a, true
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
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "bufio: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
