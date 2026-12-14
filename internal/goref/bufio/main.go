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
//
// KIND "chunkops" is `SIZES:OPS:DATA`: SIZES a comma list of the source's
// chunk sizes (std/bufio's BfFake, 0 an empty read), OPS as above. KIND
// "chunkscan" is `MAX:SPLIT:CHUNK:DATA`, the Scanner over a source that
// returns CHUNK bytes a read. Both answer the neutral tokens, without Go's
// error texts: chunkops "ok " and "d<hex>"/"n"/"eof"/"err" joined by ";",
// chunkscan "ok " and the tokens hexed and joined by ";" with a final "!"
// when the Scanner erred.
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
	return scanReader(max, split, bytes.NewReader(data))
}

func scanReader(max int, split string, rd io.Reader) string {
	fn := splitFunc(split)
	if fn == nil {
		return ""
	}
	s := bufio.NewScanner(rd)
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

// chunkReader is a source that returns the drawn chunk sizes in turn,
// cycling, capped by the read's length and the data left, as std/bufio's
// BfFake does; a 0 size is an empty read.
type chunkReader struct {
	data  []byte
	sizes []int
	k     int
	pos   int
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if c.pos >= len(c.data) || len(c.sizes) == 0 {
		return 0, io.EOF
	}
	n := c.sizes[c.k%len(c.sizes)]
	c.k++
	if n > len(p) {
		n = len(p)
	}
	if n > len(c.data)-c.pos {
		n = len(c.data) - c.pos
	}
	copy(p, c.data[c.pos:c.pos+n])
	c.pos += n
	return n, nil
}

// chunkOps runs OPS over a bufio.Reader whose source returns the chunk
// sizes in SIZES (std/bufio's BfFake, so the chunking is the test's), with
// neutral tokens: "d<hex>" data, "n" the end, "eof" a short io.ReadFull,
// "err" any other error. Same op letters as run().
func chunkOps(sizes []int, ops []string, data []byte) string {
	r := bufio.NewReader(&chunkReader{data: data, sizes: sizes})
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
				out = append(out, "err")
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
			if err != nil && err != io.EOF {
				out = append(out, "err")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(b))
		case strings.HasPrefix(op, "E"):
			n, err := strconv.Atoi(op[1:])
			if err != nil || n < 0 {
				return ""
			}
			buf := make([]byte, n)
			if _, err := io.ReadFull(r, buf); err != nil {
				out = append(out, "eof")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(buf))
		case strings.HasPrefix(op, "P"):
			n, err := strconv.Atoi(op[1:])
			if err != nil || n < 0 {
				return ""
			}
			b, err := r.Peek(n)
			// std/bufio's peek returns the bytes it has at the end with no
			// error (its own TestPeek case), where Go also returns io.EOF:
			// the bytes are what is compared here
			if err != nil && err != io.EOF {
				out = append(out, "err")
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
			if err != nil && err != io.EOF {
				out = append(out, "err")
				continue
			}
			out = append(out, "d"+hex.EncodeToString(buf[:m]))
		default:
			return ""
		}
	}
	return "ok " + strings.Join(out, ";")
}

// chunkScan is scan over a source that returns one chunk size (the
// Scanner's chunking), with neutral tokens: "ok " and the tokens hexed and
// joined by ";" and a final "!" when the Scanner erred.
func chunkScan(max int, split string, chunk int, data []byte) string {
	s := bufio.NewScanner(&chunkReader{data: data, sizes: []int{chunk}})
	s.Split(splitFunc(split))
	if max > 0 {
		s.Buffer(make([]byte, max), max)
	}
	var out []string
	for s.Scan() {
		out = append(out, hex.EncodeToString(s.Bytes()))
	}
	a := "ok " + strings.Join(out, ";")
	if s.Err() != nil {
		a += "!"
	}
	return a
}

// splitFunc is the splitter SPLIT names in a scan kind's input.
func splitFunc(split string) bufio.SplitFunc {
	switch split {
	case "bytes":
		return bufio.ScanBytes
	case "runes":
		return bufio.ScanRunes
	case "lines":
		return bufio.ScanLines
	case "words":
		return bufio.ScanWords
	}
	if len(split) < 2 || (split[0] != 'x' && split[0] != 'f') {
		return nil
	}
	b, err := hex.DecodeString(split[1:])
	if err != nil || len(b) != 1 {
		return nil
	}
	d := b[0]
	final := split[0] == 'f'
	return func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, d); i >= 0 {
			return i + 1, data[:i], nil
		}
		if final {
			return 0, data, bufio.ErrFinalToken
		}
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	}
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
	if kind == "chunkops" {
		// SIZES:OPS:DATA: SIZES a comma list of the source's chunk sizes
		// (0 is an empty read), OPS as in ops, DATA the stream. The
		// tokens are neutral: "d<hex>", "n", "eof", "err".
		parts := bytes.SplitN(in, []byte(":"), 3)
		if len(parts) != 3 {
			return "", false
		}
		var sizes []int
		for _, f := range strings.Split(string(parts[0]), ",") {
			if f == "" {
				continue
			}
			n, err := strconv.Atoi(f)
			if err != nil || n < 0 {
				return "", false
			}
			sizes = append(sizes, n)
		}
		if len(sizes) == 0 {
			return "", false
		}
		var ops []string
		if opstr := string(parts[1]); opstr != "" {
			ops = strings.Split(opstr, ",")
		}
		a := chunkOps(sizes, ops, parts[2])
		if a == "" {
			return "", false
		}
		return a, true
	}
	if kind == "chunkscan" {
		// MAX:SPLIT:CHUNK:DATA: the Scanner over a source that returns
		// CHUNK bytes a read; neutral tokens plus a final "!" on an error
		parts := bytes.SplitN(in, []byte(":"), 4)
		if len(parts) != 4 {
			return "", false
		}
		max, err := strconv.Atoi(string(parts[0]))
		if err != nil || max < 0 {
			return "", false
		}
		chunk, err := strconv.Atoi(string(parts[2]))
		if err != nil || chunk < 1 {
			return "", false
		}
		split := string(parts[1])
		if splitFunc(split) == nil {
			return "", false
		}
		return chunkScan(max, split, chunk, parts[3]), true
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
