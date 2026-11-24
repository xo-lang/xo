package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"strings"

	"github.com/andybalholm/brotli"
)

func brEncode(data []byte, q, w int) []byte {
	var buf bytes.Buffer
	bw := brotli.NewWriterOptions(&buf, brotli.WriterOptions{Quality: q, LGWin: w})
	_, err := bw.Write(data)
	die(err)
	die(bw.Close())
	return buf.Bytes()
}

// brDecode is std/brotli's decode as andybalholm's Reader gives it, with
// Xo's max_size rule (spec 87: an error past max_size bytes of output).
func brDecode(stream []byte, max int) string {
	r := brotli.NewReader(bytes.NewReader(stream))
	var out bytes.Buffer
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		out.Write(buf[:n])
		if out.Len() > max {
			return fmt.Sprintf("E brotli: output exceeds max_size (%d bytes)", max)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "E " + err.Error()
		}
	}
	return fmt.Sprintf("OK %s %d", sh(out.Bytes()), out.Len())
}

var words = strings.Fields(`the of and to in is was that for it with as his on be at by
had are but from or have an they which one you were all her she there would their we him
been has when who will no more if out so up said what its about than into them can only
other time new some could these two may first then do any like my now over such our man
me even most made after also did many off before must well back through years much where
your way down should because each just those people how too little state good very make
world still see own men work long here get both between life being under never day same
another know while last might us great old year come since against go came right used take
three brotli compression window quality meta-block huffman <div class="x"> </div> <a href=
"https://example.com/"> function return var const { } ( ) ; = == === null undefined true false`)

func textOf(r *rand.Rand, n int) []byte {
	var b bytes.Buffer
	for b.Len() < n {
		b.WriteString(words[r.Intn(len(words))])
		switch r.Intn(12) {
		case 0:
			b.WriteString(".\n")
		case 1:
			b.WriteString(", ")
		default:
			b.WriteByte(' ')
		}
	}
	return b.Bytes()[:n]
}

func utf8Of(r *rand.Rand, n int) []byte {
	runes := []rune("aé日本語のテキスト Ωμέγα привет мир 😀🎉 ﬁ ß ́​")
	var b bytes.Buffer
	for b.Len() < n {
		b.WriteRune(runes[r.Intn(len(runes))])
	}
	return b.Bytes()
}

func randOf(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	r.Read(b)
	return b
}

type brInput struct {
	name string
	data []byte
}

func brInputs(r *rand.Rand) (small, large []brInput) {
	pattern := bytes.Repeat([]byte("abcabcabd0123"), 50000/13)
	mixed := append(append(textOf(r, 10000), randOf(r, 10000)...), textOf(r, 10000)...)
	small = []brInput{
		{"empty", nil},
		{"one", []byte{'x'}},
		{"hello", []byte("hello, hello, hello world")},
		{"text10k", textOf(r, 10000)},
		{"rand5k", randOf(r, 5000)},
		{"mixed30k", mixed},
		{"utf8", utf8Of(r, 8000)},
	}
	large = []brInput{
		{"text100k", textOf(r, 100000)},
		{"zeros200k", make([]byte, 200000)},
		{"rand70k", randOf(r, 70000)},
		{"pattern50k", pattern},
		{"text1m", textOf(r, 1<<20)},
	}
	return
}

func genBrotli(c *corpus, r *rand.Rand, n int) {
	small, large := brInputs(r)
	paths := map[string]string{}
	for _, in := range append(append([]brInput{}, small...), large...) {
		paths[in.name] = c.file("in-"+in.name, in.data)
	}
	const max = 64 << 20
	var bases [][]byte
	wins := []int{0, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24}
	// 1. every quality and window on the small inputs; the large ones at
	//    windows 0, 16 and 24 (text1m below quality 10)
	encode := func(in brInput, q, w int) {
		s := brEncode(in.data, q, w)
		c.add("benc", fmt.Sprintf("%s %d %d", paths[in.name], q, w), fmt.Sprintf("%s %d", sh(s), len(s)))
		p := c.file(fmt.Sprintf("br-%d", c.next()), s)
		c.add("bdec", fmt.Sprintf("%s %d", p, max), fmt.Sprintf("OK %s %d", sh(in.data), len(in.data)))
		if len(in.data) > 1000 && r.Intn(12) == 0 {
			bases = append(bases, s)
		}
	}
	for q := 0; q <= 11; q++ {
		for _, w := range wins {
			for _, in := range small {
				encode(in, q, w)
			}
		}
		for _, w := range []int{0, 16, 24} {
			for _, in := range large {
				if in.name == "text1m" && q >= 10 {
					continue
				}
				encode(in, q, w)
			}
		}
	}
	// 2. max_size at the edge (spec 87)
	for _, in := range small[3:5] {
		s := brEncode(in.data, 5, 0)
		p := c.file(fmt.Sprintf("br-edge-%s", in.name), s)
		c.addSpec("bdec", fmt.Sprintf("%s %d", p, len(in.data)), fmt.Sprintf("OK %s %d", sh(in.data), len(in.data)), "87: max_size bytes of output are allowed")
		c.addSpec("bdec", fmt.Sprintf("%s %d", p, len(in.data)-1), fmt.Sprintf("E brotli: output exceeds max_size (%d bytes)", len(in.data)-1), "87: an error past max_size bytes of output")
	}
	// 3. streaming compressors: Write/Flush/Close sequences
	allIn := append(append([]brInput{}, small...), large[:4]...)
	for k := 0; k < 300*n; k++ {
		in := allIn[r.Intn(len(allIn))]
		q := r.Intn(12)
		if len(in.data) > 60000 && q >= 10 {
			q = r.Intn(10)
		}
		w := wins[r.Intn(len(wins))]
		var buf bytes.Buffer
		bw := brotli.NewWriterOptions(&buf, brotli.WriterOptions{Quality: q, LGWin: w})
		var ops, flushes []string
		pos := 0
		for pos < len(in.data) || len(ops) < 2 {
			switch x := r.Intn(10); {
			case x < 3:
				die(bw.Flush())
				ops = append(ops, "f")
				flushes = append(flushes, sh(buf.Bytes()))
			case x == 3:
				_, err := bw.Write(nil)
				die(err)
				ops = append(ops, "w0")
			default:
				sizes := []int{1, 7, 100, 1000, 4096, 65536, 70000}
				m := sizes[r.Intn(len(sizes))]
				if r.Intn(3) == 0 {
					m = 1 + r.Intn(20000)
				}
				m = min(m, len(in.data)-pos)
				_, err := bw.Write(in.data[pos : pos+m])
				die(err)
				pos += m
				ops = append(ops, fmt.Sprintf("w%d", m))
			}
			if len(ops) > 60 && pos < len(in.data) {
				m := len(in.data) - pos
				_, err := bw.Write(in.data[pos:])
				die(err)
				pos += m
				ops = append(ops, fmt.Sprintf("w%d", m))
			}
		}
		die(bw.Close())
		fl := "-"
		if len(flushes) > 0 {
			fl = strings.Join(flushes, ",")
		}
		s := buf.Bytes()
		c.add("bstream", fmt.Sprintf("%s %d %d %s", paths[in.name], q, w, strings.Join(ops, ",")), fmt.Sprintf("%s %s %d", fl, sh(s), len(s)))
		if r.Intn(4) == 0 {
			bases = append(bases, append([]byte(nil), s...))
		}
		if k%3 == 0 {
			// the flushed stream decoded by Xo
			p := c.file(fmt.Sprintf("br-%d", c.next()), s)
			c.add("bdec", fmt.Sprintf("%s %d", p, max), fmt.Sprintf("OK %s %d", sh(in.data), len(in.data)))
		}
	}
	// 4. damaged streams, whole and in pieces
	for k := 0; k < 2500*n; k++ {
		base := bases[r.Intn(len(bases))]
		m := mutate(r, base)
		p := c.file(fmt.Sprintf("br-%d", c.next()), m)
		want := brDecode(m, max)
		c.add("bdec", fmt.Sprintf("%s %d", p, max), want)
		if k%8 == 0 {
			c.add("bpieces", fmt.Sprintf("%s %d %s", p, max, pieces(r)), want)
		}
	}
	for k := 0; k < 150*n; k++ {
		base := bases[r.Intn(len(bases))]
		p := c.file(fmt.Sprintf("br-%d", c.next()), base)
		c.add("bpieces", fmt.Sprintf("%s %d %s", p, max, pieces(r)), brDecode(base, max))
	}
}

func pieces(r *rand.Rand) string {
	var ps []string
	for i := 0; i < 1+r.Intn(4); i++ {
		sizes := []int{1, 2, 7, 100, 1000, 32768, 33000}
		m := sizes[r.Intn(len(sizes))]
		if r.Intn(3) == 0 {
			m = 1 + r.Intn(33000)
		}
		ps = append(ps, fmt.Sprint(m))
	}
	return strings.Join(ps, ",")
}

func unbr(p string) {
	f, err := openFile(p)
	die(err)
	_, err = io.Copy(stdout(), brotli.NewReader(f))
	die(err)
}
