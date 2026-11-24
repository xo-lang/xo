package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"math/rand"
)

const maxPixels = 100000000

// pngSpec describes a PNG this file writes itself (Go's encoder writes no
// 1, 2 or 4 bit gray, no gray with alpha, no interlacing and no tRNS for
// gray or truecolor).
type pngSpec struct {
	w, h, ct, depth, interlace int
	plte                       [][3]byte
	trns                       []byte
	filter                     int // -1 random per row
	level                      int
	split                      int // IDAT chunk size, 0 one chunk
	extraRows                  int // rows of pixel data past the image
	afterIEND                  []byte
}

func channels(ct int) int {
	switch ct {
	case 0, 3:
		return 1
	case 2:
		return 3
	case 4:
		return 2
	}
	return 4
}

func chunk(b *bytes.Buffer, typ string, data []byte) {
	var l [4]byte
	binary.BigEndian.PutUint32(l[:], uint32(len(data)))
	b.Write(l[:])
	b.WriteString(typ)
	b.Write(data)
	crc := crc32.NewIEEE()
	crc.Write([]byte(typ))
	crc.Write(data)
	binary.BigEndian.PutUint32(l[:], crc.Sum32())
	b.Write(l[:])
}

func paeth(a, b, c int) int {
	p := a + b - c
	pa, pb, pc := abs(p-a), abs(p-b), abs(p-c)
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// writePNG makes the file; samples are random below 1<<depth (palette
// indexes sometimes past the palette).
func writePNG(r *rand.Rand, s pngSpec) []byte {
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], uint32(s.w))
	binary.BigEndian.PutUint32(ihdr[4:], uint32(s.h))
	ihdr[8], ihdr[9], ihdr[12] = byte(s.depth), byte(s.ct), byte(s.interlace)
	chunk(&b, "IHDR", ihdr)
	if r.Intn(3) == 0 {
		chunk(&b, "gAMA", []byte{0, 0, 0xb1, 0x8f})
	}
	if s.plte != nil {
		var p []byte
		for _, e := range s.plte {
			p = append(p, e[:]...)
		}
		chunk(&b, "PLTE", p)
	}
	if s.trns != nil {
		chunk(&b, "tRNS", s.trns)
	}
	if r.Intn(4) == 0 {
		chunk(&b, "tEXt", []byte("Comment\x00made by compare/png.go"))
	}
	nch := channels(s.ct)
	bitsPP := nch * s.depth
	bpp := max(1, bitsPP/8)
	maxv := 1<<s.depth - 1
	if s.ct == 3 && len(s.plte) > 0 && r.Intn(4) != 0 {
		maxv = min(maxv, len(s.plte)-1)
	}
	var raw bytes.Buffer
	type pass struct{ x0, y0, dx, dy int }
	passes := []pass{{0, 0, 1, 1}}
	if s.interlace == 1 {
		passes = []pass{{0, 0, 8, 8}, {4, 0, 8, 8}, {0, 4, 4, 8}, {2, 0, 4, 4}, {0, 2, 2, 4}, {1, 0, 2, 2}, {0, 1, 1, 2}}
	}
	for pi, p := range passes {
		pw := (s.w - p.x0 + p.dx - 1) / p.dx
		ph := (s.h - p.y0 + p.dy - 1) / p.dy
		if pw <= 0 || ph <= 0 {
			continue
		}
		if pi == len(passes)-1 {
			ph += s.extraRows
		}
		rowLen := (pw*bitsPP + 7) / 8
		prev := make([]byte, rowLen)
		for y := 0; y < ph; y++ {
			row := make([]byte, rowLen)
			bit := 0
			for x := 0; x < pw; x++ {
				for c := 0; c < nch; c++ {
					v := r.Intn(maxv + 1)
					if r.Intn(5) == 0 {
						v = []int{0, maxv}[r.Intn(2)]
					}
					switch s.depth {
					case 16:
						row[bit/8] = byte(v >> 8)
						row[bit/8+1] = byte(v)
					case 8:
						row[bit/8] = byte(v)
					default:
						row[bit/8] |= byte(v << (8 - s.depth - bit%8))
					}
					bit += s.depth
				}
			}
			ft := s.filter
			if ft < 0 {
				ft = r.Intn(5)
			}
			out := make([]byte, rowLen)
			for i := range row {
				a, up, c := 0, int(prev[i]), 0
				if i >= bpp {
					a, c = int(row[i-bpp]), int(prev[i-bpp])
				}
				var pr int
				switch ft {
				case 1:
					pr = a
				case 2:
					pr = up
				case 3:
					pr = (a + up) / 2
				case 4:
					pr = paeth(a, up, c)
				}
				out[i] = byte(int(row[i]) - pr)
			}
			raw.WriteByte(byte(ft))
			raw.Write(out)
			prev = row
		}
	}
	var z bytes.Buffer
	zw, err := zlib.NewWriterLevel(&z, s.level)
	die(err)
	zw.Write(raw.Bytes())
	die(zw.Close())
	data := z.Bytes()
	if s.split <= 0 {
		chunk(&b, "IDAT", data)
	} else {
		for len(data) > 0 {
			n := min(len(data), s.split)
			chunk(&b, "IDAT", data[:n])
			data = data[n:]
		}
	}
	chunk(&b, "IEND", nil)
	b.Write(s.afterIEND)
	return b.Bytes()
}

// fixCRCs rewrites every chunk's CRC it can find.
func fixCRCs(b []byte) []byte {
	if len(b) < 8 {
		return b
	}
	p := 8
	for p+12 <= len(b) {
		n := int(binary.BigEndian.Uint32(b[p:]))
		if n < 0 || p+12+n > len(b) || n > 1<<30 {
			break
		}
		binary.BigEndian.PutUint32(b[p+8+n:], crc32.ChecksumIEEE(b[p+4:p+8+n]))
		p += 12 + n
	}
	return b
}

func modelName(m color.Model) string {
	switch m {
	case color.GrayModel:
		return "Gray"
	case color.Gray16Model:
		return "Gray16"
	case color.RGBAModel:
		return "RGBA"
	case color.NRGBAModel:
		return "NRGBA"
	case color.RGBA64Model:
		return "RGBA64"
	case color.NRGBA64Model:
		return "NRGBA64"
	case color.YCbCrModel:
		return "YCbCr"
	case color.CMYKModel:
		return "CMYK"
	}
	if _, ok := m.(color.Palette); ok {
		return "Paletted"
	}
	return fmt.Sprintf("%T", m)
}

func paletteInts(p color.Palette) []uint32 {
	out := make([]uint32, len(p))
	for i, c := range p {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		out[i] = uint32(n.R)<<24 | uint32(n.G)<<16 | uint32(n.B)<<8 | uint32(n.A)
	}
	return out
}

// tight returns rows of rowBytes from pix laid out with stride.
func tight(pix []byte, stride, rowBytes, h int) []byte {
	if stride == rowBytes {
		return pix[:rowBytes*h]
	}
	out := make([]byte, 0, rowBytes*h)
	for y := 0; y < h; y++ {
		out = append(out, pix[y*stride:y*stride+rowBytes]...)
	}
	return out
}

// pixOf is the model name, tight pixel bytes and palette of the image
// types image/png and image/gif decode to.
func pixOf(m image.Image) (string, []byte, []uint32) {
	b := m.Bounds()
	w, h := b.Dx(), b.Dy()
	switch t := m.(type) {
	case *image.Gray:
		return "Gray", tight(t.Pix, t.Stride, w, h), nil
	case *image.Gray16:
		return "Gray16", tight(t.Pix, t.Stride, 2*w, h), nil
	case *image.Paletted:
		return "Paletted", tight(t.Pix, t.Stride, w, h), paletteInts(t.Palette)
	case *image.RGBA:
		return "RGBA", tight(t.Pix, t.Stride, 4*w, h), nil
	case *image.NRGBA:
		return "NRGBA", tight(t.Pix, t.Stride, 4*w, h), nil
	case *image.RGBA64:
		return "RGBA64", tight(t.Pix, t.Stride, 8*w, h), nil
	case *image.NRGBA64:
		return "NRGBA64", tight(t.Pix, t.Stride, 8*w, h), nil
	case *image.CMYK:
		return "CMYK", tight(t.Pix, t.Stride, 4*w, h), nil
	}
	return fmt.Sprintf("%T", m), nil, nil
}

// ihdrTooLarge: the file starts with an IHDR Go's parseIHDR accepts (its
// CRC is checked after) whose size is over max_pixels: spec 48 refuses it at the header.
func ihdrTooLarge(b []byte) bool {
	if len(b) < 33 || string(b[:8]) != "\x89PNG\r\n\x1a\n" || string(b[12:16]) != "IHDR" || binary.BigEndian.Uint32(b[8:]) != 13 {
		return false
	}
	w, h := int64(binary.BigEndian.Uint32(b[16:])), int64(binary.BigEndian.Uint32(b[20:]))
	if w <= 0 || h <= 0 || w > 1<<31-1 || h > 1<<31-1 {
		return false
	}
	d, ct := b[24], b[25]
	ok := map[byte][]byte{0: {1, 2, 4, 8, 16}, 2: {8, 16}, 3: {1, 2, 4, 8}, 4: {8, 16}, 6: {8, 16}}[ct]
	if !bytes.Contains(ok, []byte{d}) || b[26] != 0 || b[27] != 0 || b[28] > 1 {
		return false
	}
	return w*h > maxPixels && w*h <= 1152921504606846975
}

func pngAnswer(data []byte) (ans string, spec bool) {
	if ihdrTooLarge(data) {
		ans, spec = "E png: invalid format: image too large", true
	} else {
		ans = safe(func() string {
			m, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return "E " + err.Error()
			}
			name, pix, pal := pixOf(m)
			return fmt.Sprintf("OK %s %d %d %s %s", name, m.Bounds().Dx(), m.Bounds().Dy(), sh(pix), palHash(pal))
		})
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ans + " | CE " + err.Error(), spec
	}
	return ans + fmt.Sprintf(" | C %s %d %d", modelName(cfg.ColorModel), cfg.Width, cfg.Height), spec
}

func safe(f func() string) (s string) {
	defer func() {
		if e := recover(); e != nil {
			s = fmt.Sprintf("PANIC %v", e)
		}
	}()
	return f()
}

var depths = map[int][]int{0: {1, 2, 4, 8, 16}, 2: {8, 16}, 3: {1, 2, 4, 8}, 4: {8, 16}, 6: {8, 16}}

func genPNG(c *corpus, r *rand.Rand, n int) {
	var bases [][]byte
	addDec := func(data []byte, base bool) {
		p := c.file(fmt.Sprintf("png-%d", c.next()), data)
		ans, spec := pngAnswer(data)
		if spec {
			c.addSpec("png", p, ans, "48: a header over max_pixels is refused")
		} else {
			c.add("png", p, ans)
		}
		if base {
			bases = append(bases, data)
		}
	}
	sizes := func() (int, int) {
		switch r.Intn(6) {
		case 0:
			return 1, 1 + r.Intn(20)
		case 1:
			return 1 + r.Intn(20), 1
		default:
			return 1 + r.Intn(40), 1 + r.Intn(40)
		}
	}
	// 1. every color type and bit depth, interlaced or not, with and without tRNS
	for _, ct := range []int{0, 2, 3, 4, 6} {
		for _, d := range depths[ct] {
			for il := 0; il < 2; il++ {
				for k := 0; k < 3; k++ {
					w, h := sizes()
					s := pngSpec{w: w, h: h, ct: ct, depth: d, interlace: il, filter: -1, level: r.Intn(10) - 1}
					if r.Intn(3) == 0 {
						s.split = 1 + r.Intn(64)
					}
					if ct == 3 {
						np := 1 + r.Intn(1<<d)
						if k == 0 {
							np = 1 << d
						}
						for i := 0; i < np; i++ {
							s.plte = append(s.plte, [3]byte{byte(r.Intn(256)), byte(r.Intn(256)), byte(r.Intn(256))})
						}
						if k == 1 {
							s.trns = randOf(r, 1+r.Intn(np))
						}
					}
					if (ct == 0 || ct == 2) && k == 1 {
						if ct == 0 {
							s.trns = []byte{0, byte(r.Intn(1 << min(d, 8)))}
						} else {
							s.trns = randOf(r, 6)
							if d == 8 {
								s.trns[0], s.trns[2], s.trns[4] = 0, 0, 0
							}
						}
					}
					addDec(writePNG(r, s), true)
				}
			}
		}
	}
	// 2. odd files: each filter type alone, extra rows, data after IEND,
	//    bad filter type, tRNS where it does not belong, empty IDATs
	for ft := 0; ft < 5; ft++ {
		addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 6, depth: 8, filter: ft, level: 6}), false)
	}
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 2, depth: 8, filter: 5, level: 6}), false)
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 2, depth: 8, filter: -1, level: 6, extraRows: 2}), false)
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 0, depth: 4, filter: -1, level: 6, interlace: 1, extraRows: 1}), false)
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 2, depth: 8, filter: -1, level: 6, afterIEND: []byte("trailing junk")}), false)
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 4, depth: 8, filter: -1, level: 6, trns: []byte{0, 1}}), false)
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 3, depth: 8, filter: -1, level: 6}), false) // no PLTE
	addDec(writePNG(r, pngSpec{w: 9, h: 7, ct: 3, depth: 2, filter: -1, level: 6, plte: make([][3]byte, 5)}), false)
	addDec(writePNG(r, pngSpec{w: 300, h: 200, ct: 6, depth: 16, filter: -1, level: 0, split: 32768}), true)
	addDec(writePNG(r, pngSpec{w: 1000, h: 3, ct: 0, depth: 1, filter: -1, level: 9, interlace: 1}), true)
	// 3. Go's own encoder over each image type and level
	for _, m := range goImages(r) {
		for _, lv := range []png.CompressionLevel{png.DefaultCompression, png.NoCompression, png.BestSpeed, png.BestCompression} {
			var b bytes.Buffer
			if err := (&png.Encoder{CompressionLevel: lv}).Encode(&b, m); err == nil {
				addDec(b.Bytes(), lv == png.DefaultCompression)
			}
		}
	}
	// 4. damaged files; half have their CRCs made right again
	for k := 0; k < 2000*n; k++ {
		m := mutate(r, bases[r.Intn(len(bases))])
		if r.Intn(2) == 0 {
			m = fixCRCs(m)
		}
		addDec(m, false)
	}
	// 5. encode: every model at every level
	genPNGEnc(c, r)
}

// goImages: one random image of each type png.Encode takes.
func goImages(r *rand.Rand) []image.Image {
	var out []image.Image
	for _, sz := range [][2]int{{1, 1}, {13, 7}, {40, 30}, {200, 170}} {
		rect := image.Rect(0, 0, sz[0], sz[1])
		g := image.NewGray(rect)
		r.Read(g.Pix)
		g16 := image.NewGray16(rect)
		r.Read(g16.Pix)
		rgba := image.NewRGBA(rect)
		r.Read(rgba.Pix)
		opaque := r.Intn(2) == 0
		for i := 0; i < len(rgba.Pix); i += 4 {
			a := rgba.Pix[i+3]
			if opaque {
				a = 255
			}
			rgba.Pix[i+3] = a
			for j := 0; j < 3; j++ {
				rgba.Pix[i+j] = byte(int(rgba.Pix[i+j]) * int(a) / 255)
			}
		}
		nrgba := image.NewNRGBA(rect)
		r.Read(nrgba.Pix)
		if r.Intn(2) == 0 {
			for i := 3; i < len(nrgba.Pix); i += 4 {
				nrgba.Pix[i] = 255
			}
		}
		rgba64 := image.NewRGBA64(rect)
		for i := 0; i < len(rgba64.Pix); i += 8 {
			a := uint16(r.Intn(65536))
			if r.Intn(3) == 0 {
				a = 0xffff
			}
			for j := 0; j < 3; j++ {
				v := uint16(r.Intn(int(a) + 1))
				binary.BigEndian.PutUint16(rgba64.Pix[i+2*j:], v)
			}
			binary.BigEndian.PutUint16(rgba64.Pix[i+6:], a)
		}
		nrgba64 := image.NewNRGBA64(rect)
		r.Read(nrgba64.Pix)
		np := []int{1, 2, 3, 4, 5, 16, 17, 256}[r.Intn(8)]
		pal := make(color.Palette, np)
		for i := range pal {
			if r.Intn(3) == 0 {
				pal[i] = color.NRGBA{byte(r.Intn(256)), byte(r.Intn(256)), byte(r.Intn(256)), byte(r.Intn(256))}
			} else {
				pal[i] = color.RGBA{byte(r.Intn(256)), byte(r.Intn(256)), byte(r.Intn(256)), 255}
			}
		}
		pm := image.NewPaletted(rect, pal)
		for i := range pm.Pix {
			pm.Pix[i] = byte(r.Intn(np))
		}
		out = append(out, g, g16, rgba, nrgba, rgba64, nrgba64, pm)
	}
	return out
}
