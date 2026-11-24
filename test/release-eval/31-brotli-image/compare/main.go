// Reference side of tests/31-brotli-image: std/brotli against
// github.com/andybalholm/brotli v1.2.2 (the version Xo ports) and
// std/png, std/jpeg, std/gif against Go 1.26's image/png, image/jpeg,
// image/gif.
//
//	compare gen W N        write W/cases.txt (`ID KIND args`), W/expect.txt
//	                       (`ID answer`, what main.xo must print), W/spec.txt
//	                       (ids whose answer comes from a spec rule, with the
//	                       rule) and the inputs under W/d
//	compare verify W       decode every stream and image Xo wrote to W/out/ID
//	                       (the encode cases) with Go; one line per problem
//	compare bombs W        write the bomb files (W/bomb/*)
//	compare http URL       Brotli response encoding checks on a running
//	                       `main.xo serve`; PASS/FAIL lines
//	compare unbr FILE      decode a Brotli file to stdout (for curl checks)
//	compare godec KIND F   decode a bomb file with Go: OK w h, or E msg
//
// Answers (main.xo prints the same text):
//
//	benc     <sha> <len>                       the encoded stream
//	bstream  <sha at each flush,...|-> <sha> <len>
//	bdec, bpieces  OK <sha> <len> | E <message>
//	png      OK <Model> <w> <h> <pix> <pal> | E <msg>, then | C <Model> <w> <h> or | CE <msg>
//	jpeg     OK <Model> <Sub> <w> <h> <pix> <y> <cb> <cr> <rgba> | E <msg>, then the config
//	gif      OK <n> <w> <h> <bg> <loop> <pal> <delays> <disposal> <frames...> | E <msg>,
//	         then | D <frame> or | DE <msg> (gif.Decode), then | C <w> <h> <pal> or | CE <msg>
//	pngenc, jpegenc, gifenc, gifall   OK <sha> <len> | E <msg>
//
// <sha> is the first 16 hex digits of SHA-256; a palette is hashed from
// its 0xRRGGBBAA entries ("-" when empty).
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func sh(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

func palHash(p []uint32) string {
	if len(p) == 0 {
		return "-"
	}
	var sb strings.Builder
	for i, v := range p {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, "%08x", v)
	}
	return sh([]byte(sb.String()))
}

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// corpus collects the cases.
type corpus struct {
	dir    string
	n      int
	cases  *bufio.Writer
	expect *bufio.Writer
	spec   *bufio.Writer
}

func (c *corpus) file(name string, data []byte) string {
	p := filepath.Join(c.dir, "d", name)
	die(os.WriteFile(p, data, 0o644))
	return p
}

// add writes a case and its expected answer; it returns the id.
func (c *corpus) add(kind string, args string, answer string) int {
	c.n++
	fmt.Fprintf(c.cases, "%d %s %s\n", c.n, kind, args)
	fmt.Fprintf(c.expect, "%d %s\n", c.n, answer)
	return c.n
}

// addSpec is add for an answer a spec rule gives instead of Go.
func (c *corpus) addSpec(kind, args, answer, rule string) int {
	id := c.add(kind, args, answer)
	fmt.Fprintf(c.spec, "%d %s\n", id, rule)
	return id
}

// next is the id the next add returns.
func (c *corpus) next() int { return c.n + 1 }

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: compare gen W N | verify W | bombs W | http URL | unbr FILE")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "gen":
		n, _ := strconv.Atoi(os.Args[3])
		if n < 1 {
			n = 1
		}
		gen(os.Args[2], n, os.Args[4:])
	case "verify":
		verify(os.Args[2])
	case "bombs":
		bombs(os.Args[2])
	case "http":
		os.Exit(httpCheck(os.Args[2]))
	case "unbr":
		unbr(os.Args[2])
	case "godec":
		godec(os.Args[2], os.Args[3])
	default:
		fmt.Fprintln(os.Stderr, "unknown command", os.Args[1])
		os.Exit(2)
	}
}

func gen(w string, n int, only []string) {
	die(os.MkdirAll(filepath.Join(w, "d"), 0o755))
	open := func(name string) (*os.File, *bufio.Writer) {
		f, err := os.Create(filepath.Join(w, name))
		die(err)
		return f, bufio.NewWriter(f)
	}
	f1, cw := open("cases.txt")
	f2, ew := open("expect.txt")
	f3, sw := open("spec.txt")
	c := &corpus{dir: w, cases: cw, expect: ew, spec: sw}
	want := func(s string) bool {
		if len(only) == 0 {
			return true
		}
		for _, o := range only {
			if o == s {
				return true
			}
		}
		return false
	}
	if want("brotli") {
		genBrotli(c, rand.New(rand.NewSource(31)), n)
	}
	if want("png") {
		genPNG(c, rand.New(rand.NewSource(32)), n)
	}
	if want("jpeg") {
		genJPEG(c, rand.New(rand.NewSource(33)), n)
	}
	if want("gif") {
		genGIF(c, rand.New(rand.NewSource(34)), n)
	}
	for _, b := range []*bufio.Writer{cw, ew, sw} {
		die(b.Flush())
	}
	for _, f := range []*os.File{f1, f2, f3} {
		die(f.Close())
	}
}

// mutate returns a deterministic damaged copy of data.
func mutate(r *rand.Rand, data []byte) []byte {
	b := append([]byte(nil), data...)
	if len(b) == 0 {
		return []byte{byte(r.Intn(256))}
	}
	pos := func() int {
		if r.Intn(10) < 4 && len(b) > 1 {
			return r.Intn(min(len(b), 64))
		}
		return r.Intn(len(b))
	}
	ops := 1
	if r.Intn(5) == 0 {
		ops = 2 + r.Intn(4)
	}
	for k := 0; k < ops && len(b) > 0; k++ {
		switch r.Intn(9) {
		case 0, 1:
			p := pos()
			b[p] ^= 1 << uint(r.Intn(8))
		case 2:
			b[pos()] = byte(r.Intn(256))
		case 3:
			b = b[:r.Intn(len(b))]
		case 4:
			p := pos()
			ins := make([]byte, 1+r.Intn(8))
			r.Read(ins)
			b = append(b[:p], append(ins, b[p:]...)...)
		case 5:
			p := pos()
			e := min(len(b), p+1+r.Intn(16))
			b = append(b[:p], b[e:]...)
		case 6:
			p := pos()
			e := min(len(b), p+1+r.Intn(64))
			q := pos()
			seg := append([]byte(nil), b[p:e]...)
			b = append(b[:q], append(seg, b[q:]...)...)
		case 7:
			p := pos()
			vals := [][]byte{{0, 0, 0, 0}, {0xff, 0xff, 0xff, 0xff}, {0x7f, 0xff, 0xff, 0xff}, {0x80, 0, 0, 0}, {0, 0, 0xff, 0xff}, {0, 1, 0, 0}}
			v := vals[r.Intn(len(vals))]
			for i := 0; i < 4 && p+i < len(b); i++ {
				b[p+i] = v[i]
			}
		case 8:
			ext := make([]byte, 1+r.Intn(16))
			r.Read(ext)
			b = append(b, ext...)
		}
	}
	return b
}
