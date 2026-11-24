package main

import (
	"bytes"
	"compress/lzw"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"math/rand"
	"strings"
)

// A GIF writer for what gif.EncodeAll does not write: interlaced frames,
// any LZW code size, sub-blocks of any length, comment and plain text
// extensions, a transparent index past the palette, no global table.

type gframe struct {
	x, y, w, h  int
	local       []byte // RGB triples, nil for none
	interlace   bool
	litWidth    int
	pix         []byte // row order as displayed
	gce         bool
	disposal    int
	delay       int
	transparent int // -1 none
	block       int // sub-block size
}

type gfile struct {
	vers      string
	w, h      int
	global    []byte
	bg        int
	loop      int // -1 none
	frames    []gframe
	extras    bool
	noTrailer bool
}

func tableBits(n int) int { // the size field for a table of n entries
	b := 0
	for 2<<b < n {
		b++
	}
	return b
}

func padTable(t []byte) []byte {
	n := len(t) / 3
	want := 2 << tableBits(n)
	return append(append([]byte(nil), t...), make([]byte, 3*(want-n))...)
}

func writeGIF(g gfile) []byte {
	var b bytes.Buffer
	b.WriteString(g.vers)
	var hdr [7]byte
	binary.LittleEndian.PutUint16(hdr[0:], uint16(g.w))
	binary.LittleEndian.PutUint16(hdr[2:], uint16(g.h))
	if g.global != nil {
		hdr[4] = 0x80 | byte(tableBits(len(g.global)/3)) | 0x70
	}
	hdr[5] = byte(g.bg)
	b.Write(hdr[:])
	if g.global != nil {
		b.Write(padTable(g.global))
	}
	if g.loop >= 0 {
		b.Write([]byte{0x21, 0xff, 11})
		b.WriteString("NETSCAPE2.0")
		b.Write([]byte{3, 1, byte(g.loop), byte(g.loop >> 8), 0})
	}
	if g.extras {
		b.Write([]byte{0x21, 0xfe, 5})
		b.WriteString("hello")
		b.Write([]byte{0})
		b.Write([]byte{0x21, 0x01, 12, 0, 0, 0, 0, 10, 0, 10, 0, 8, 8, 1, 0, 3, 'a', 'b', 'c', 0})
		b.Write([]byte{0x21, 0xff, 11})
		b.WriteString("XMP DataXMP")
		b.Write([]byte{2, 'h', 'i', 0})
	}
	for _, f := range g.frames {
		if f.gce {
			flags := byte(f.disposal << 2)
			ti := 0
			if f.transparent >= 0 {
				flags |= 1
				ti = f.transparent
			}
			b.Write([]byte{0x21, 0xf9, 4, flags, byte(f.delay), byte(f.delay >> 8), byte(ti), 0})
		}
		var d [10]byte
		d[0] = 0x2c
		binary.LittleEndian.PutUint16(d[1:], uint16(f.x))
		binary.LittleEndian.PutUint16(d[3:], uint16(f.y))
		binary.LittleEndian.PutUint16(d[5:], uint16(f.w))
		binary.LittleEndian.PutUint16(d[7:], uint16(f.h))
		if f.local != nil {
			d[9] = 0x80 | byte(tableBits(len(f.local)/3))
		}
		if f.interlace {
			d[9] |= 0x40
		}
		b.Write(d[:])
		if f.local != nil {
			b.Write(padTable(f.local))
		}
		rows := f.pix
		if f.interlace {
			rows = nil
			for _, p := range [][2]int{{0, 8}, {4, 8}, {2, 4}, {1, 2}} {
				for y := p[0]; y < f.h; y += p[1] {
					rows = append(rows, f.pix[y*f.w:(y+1)*f.w]...)
				}
			}
		}
		var z bytes.Buffer
		lw := lzw.NewWriter(&z, lzw.LSB, f.litWidth)
		lw.Write(rows)
		lw.Close()
		b.WriteByte(byte(f.litWidth))
		data := z.Bytes()
		for len(data) > 0 {
			n := min(len(data), f.block)
			b.WriteByte(byte(n))
			b.Write(data[:n])
			data = data[n:]
		}
		b.WriteByte(0)
	}
	if !g.noTrailer {
		b.WriteByte(0x3b)
	}
	return b.Bytes()
}

func randGfile(r *rand.Rand) gfile {
	g := gfile{vers: []string{"GIF89a", "GIF87a"}[r.Intn(4)/3], w: 1 + r.Intn(48), h: 1 + r.Intn(48), loop: -1, extras: r.Intn(3) == 0}
	if r.Intn(3) != 0 {
		g.loop = []int{0, 1, 5, 65535}[r.Intn(4)]
	}
	if r.Intn(4) != 0 {
		g.global = randOf(r, 3*(1+r.Intn(256)))
		g.bg = r.Intn(len(g.global) / 3)
	}
	nf := 1 + r.Intn(4)
	for i := 0; i < nf; i++ {
		f := gframe{w: 1 + r.Intn(g.w), h: 1 + r.Intn(g.h), interlace: r.Intn(2) == 0, gce: r.Intn(3) != 0, transparent: -1, block: []int{255, 1 + r.Intn(255)}[r.Intn(2)]}
		f.x, f.y = r.Intn(g.w-f.w+1), r.Intn(g.h-f.h+1)
		f.disposal, f.delay = r.Intn(4), r.Intn(500)
		if g.global == nil || r.Intn(3) == 0 {
			f.local = randOf(r, 3*(1+r.Intn(256)))
		}
		np := len(g.global) / 3
		if f.local != nil {
			np = len(f.local) / 3
		}
		f.litWidth = max(2, tableBits(np)+1)
		if r.Intn(6) == 0 {
			f.litWidth = min(8, f.litWidth+1+r.Intn(3))
		}
		if f.gce && r.Intn(2) == 0 {
			f.transparent = r.Intn(np + 3)
		}
		f.pix = make([]byte, f.w*f.h)
		lim := min(np, 1<<f.litWidth)
		if r.Intn(8) == 0 {
			lim = min(1<<f.litWidth, np+2) // pixel values past the palette
		}
		for j := range f.pix {
			f.pix[j] = byte(r.Intn(lim))
		}
		g.frames = append(g.frames, f)
	}
	return g
}

func frameText(m *image.Paletted) string {
	b := m.Bounds()
	_, pix, pal := pixOf(m)
	return fmt.Sprintf("%d,%d,%d,%d,%s,%s", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), palHash(pal), sh(pix))
}

// bigFrame walks the blocks as image/gif does and returns the offset of
// the first image descriptor over max_pixels (inside the screen), or -1.
func bigFrame(b []byte) int {
	if len(b) < 13 {
		return -1
	}
	sw, shh := int(binary.LittleEndian.Uint16(b[6:])), int(binary.LittleEndian.Uint16(b[8:]))
	p := 13
	if b[10]&0x80 != 0 {
		p += 3 * (2 << (b[10] & 7))
	}
	subs := func() bool {
		for p < len(b) {
			n := int(b[p])
			p += 1 + n
			if n == 0 {
				return true
			}
		}
		return false
	}
	for p < len(b) {
		switch b[p] {
		case 0x21:
			p += 2
			if !subs() {
				return -1
			}
		case 0x2c:
			if p+10 > len(b) {
				return -1
			}
			x, y := int(binary.LittleEndian.Uint16(b[p+1:])), int(binary.LittleEndian.Uint16(b[p+3:]))
			w, h := int(binary.LittleEndian.Uint16(b[p+5:])), int(binary.LittleEndian.Uint16(b[p+7:]))
			if x+w <= sw && y+h <= shh && w*h > maxPixels {
				return p
			}
			fl := b[p+9]
			p += 10
			if fl&0x80 != 0 {
				p += 3 * (2 << (fl & 7))
			}
			p++
			if !subs() {
				return -1
			}
		default:
			return -1
		}
	}
	return -1
}

func gifAnswer(data []byte) (string, bool) {
	spec := false
	var all, first string
	if at := bigFrame(data); at >= 0 {
		// Xo refuses that frame at its descriptor; what Go finds before it
		// comes first (spec 76)
		_, err := gif.DecodeAll(bytes.NewReader(data[:at]))
		if err != nil && err.Error() == "gif: reading frames: unexpected EOF" {
			all, spec = "E image too large", true
		} else if err != nil {
			all = "E " + err.Error()
		} else {
			all = "E ?"
		}
		m, err := gif.Decode(bytes.NewReader(data[:at]))
		switch {
		case err == nil:
			first = "D " + frameText(m.(*image.Paletted))
		case err.Error() == "gif: reading frames: unexpected EOF":
			first = "DE image too large"
		default:
			first = "DE " + err.Error()
		}
	} else {
		all = safe(func() string {
			g, err := gif.DecodeAll(bytes.NewReader(data))
			if err != nil {
				return "E " + err.Error()
			}
			var fr []string
			for _, m := range g.Image {
				fr = append(fr, frameText(m))
			}
			var disp []int
			for _, d := range g.Disposal {
				disp = append(disp, int(d))
			}
			var gp []uint32
			if p, ok := g.Config.ColorModel.(color.Palette); ok {
				gp = paletteInts(p)
			}
			return fmt.Sprintf("OK %d %d %d %d %d %s %s %s %s", len(g.Image), g.Config.Width, g.Config.Height, g.BackgroundIndex, g.LoopCount,
				palHash(gp), ints(g.Delay), ints(disp), strings.Join(fr, " "))
		})
		first = safe(func() string {
			m, err := gif.Decode(bytes.NewReader(data))
			if err != nil {
				return "DE " + err.Error()
			}
			return "D " + frameText(m.(*image.Paletted))
		})
	}
	cfg, err := gif.DecodeConfig(bytes.NewReader(data))
	conf := ""
	if err != nil {
		conf = "CE " + err.Error()
	} else {
		var gp []uint32
		if p, ok := cfg.ColorModel.(color.Palette); ok {
			gp = paletteInts(p)
		}
		conf = fmt.Sprintf("C %d %d %s", cfg.Width, cfg.Height, palHash(gp))
	}
	return all + " | " + first + " | " + conf, spec
}

func genGIF(c *corpus, r *rand.Rand, n int) {
	var bases [][]byte
	addDec := func(data []byte, base bool) {
		p := c.file(fmt.Sprintf("gif-%d", c.next()), data)
		ans, spec := gifAnswer(data)
		if spec {
			c.addSpec("gif", p, ans, "76: a frame over max_pixels is refused")
		} else {
			c.add("gif", p, ans)
		}
		if base {
			bases = append(bases, data)
		}
	}
	for k := 0; k < 120; k++ {
		g := randGfile(r)
		if k%20 == 0 {
			g.noTrailer = true
		}
		addDec(writeGIF(g), k%2 == 0)
	}
	for k := 0; k < 30; k++ {
		g, _ := randGIF(r)
		var b bytes.Buffer
		if gif.EncodeAll(&b, g) == nil {
			addDec(b.Bytes(), true)
		}
	}
	for k := 0; k < 1500*n; k++ {
		addDec(mutate(r, bases[r.Intn(len(bases))]), false)
	}
	genGIFEnc(c, r)
}
