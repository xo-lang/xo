package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand"
	"strings"
)

// A raw record, how compare/ hands an image to main.xo: one header line of
// key=value fields, then the blobs its `lens` field counts.
type rawRec struct {
	fields []string
	blobs  [][]byte
}

func (r *rawRec) set(k string, v any) { r.fields = append(r.fields, fmt.Sprintf("%s=%v", k, v)) }

func ints(xs []int) string {
	if len(xs) == 0 {
		return "-"
	}
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = fmt.Sprint(x)
	}
	return strings.Join(s, ",")
}

func palText(p []uint32) string {
	if len(p) == 0 {
		return "-"
	}
	s := make([]string, len(p))
	for i, x := range p {
		s[i] = fmt.Sprintf("%08x", x)
	}
	return strings.Join(s, ",")
}

func rawBytes(recs ...rawRec) []byte {
	var b bytes.Buffer
	for _, r := range recs {
		var lens []int
		for _, x := range r.blobs {
			lens = append(lens, len(x))
		}
		b.WriteString(strings.Join(r.fields, " "))
		fmt.Fprintf(&b, " lens=%s\n", ints(lens))
		for _, x := range r.blobs {
			b.Write(x)
		}
	}
	return b.Bytes()
}

// rawImage is the record for an image of the types Go's png, gif and jpeg
// packages take, in std/image's layout (tight rows, corner at min).
func rawImage(m image.Image) rawRec {
	var r rawRec
	b := m.Bounds()
	if y, ok := m.(*image.YCbCr); ok {
		r.set("model", "YCbCr")
		r.set("w", b.Dx())
		r.set("h", b.Dy())
		r.set("minx", b.Min.X)
		r.set("miny", b.Min.Y)
		r.set("sub", subName(y.SubsampleRatio))
		cw, ch := chromaSize(b.Dx(), b.Dy(), y.SubsampleRatio)
		r.blobs = [][]byte{nil, tight(y.Y, y.YStride, b.Dx(), b.Dy()), tight(y.Cb, y.CStride, cw, ch), tight(y.Cr, y.CStride, cw, ch)}
		return r
	}
	name, pix, pal := pixOf(m)
	r.set("model", name)
	r.set("w", b.Dx())
	r.set("h", b.Dy())
	r.set("minx", b.Min.X)
	r.set("miny", b.Min.Y)
	r.set("pal", palText(pal))
	r.blobs = [][]byte{pix}
	return r
}

func chromaSize(w, h int, s image.YCbCrSubsampleRatio) (int, int) {
	switch s {
	case image.YCbCrSubsampleRatio422:
		return (w + 1) / 2, h
	case image.YCbCrSubsampleRatio420:
		return (w + 1) / 2, (h + 1) / 2
	case image.YCbCrSubsampleRatio440:
		return w, (h + 1) / 2
	case image.YCbCrSubsampleRatio411:
		return (w + 3) / 4, h
	case image.YCbCrSubsampleRatio410:
		return (w + 3) / 4, (h + 1) / 2
	}
	return w, h
}

func subName(s image.YCbCrSubsampleRatio) string {
	return map[image.YCbCrSubsampleRatio]string{
		image.YCbCrSubsampleRatio444: "S444", image.YCbCrSubsampleRatio422: "S422", image.YCbCrSubsampleRatio420: "S420",
		image.YCbCrSubsampleRatio440: "S440", image.YCbCrSubsampleRatio411: "S411", image.YCbCrSubsampleRatio410: "S410",
	}[s]
}

func encAnswer(c *corpus, kind string, raw []byte, arg string, out []byte, err error) {
	id := c.next()
	p := c.file(fmt.Sprintf("raw-%d", id), raw)
	if err != nil {
		c.add(kind, p+" "+arg, "E "+err.Error())
		return
	}
	c.file(fmt.Sprintf("goenc-%d", id), out)
	c.add(kind, p+" "+arg, fmt.Sprintf("OK %s %d", sh(out), len(out)))
}

func genPNGEnc(c *corpus, r *rand.Rand) {
	levels := []png.CompressionLevel{png.DefaultCompression, png.NoCompression, png.BestSpeed, png.BestCompression}
	names := []string{"Default", "None", "Speed", "Best"}
	imgs := goImages(r)
	// Go's encoder panics on an empty palette; spec 48 says Format
	empty := image.NewPaletted(image.Rect(0, 0, 3, 3), nil)
	for _, name := range names {
		p := c.file(fmt.Sprintf("raw-%d", c.next()), rawBytes(rawImage(empty)))
		c.addSpec("pngenc", p+" "+name, "E png: invalid format: bad palette length: 0", "48: Format for a bad palette length")
	}
	for _, m := range imgs {
		for i, lv := range levels {
			var b bytes.Buffer
			err := (&png.Encoder{CompressionLevel: lv}).Encode(&b, m)
			encAnswer(c, "pngenc", rawBytes(rawImage(m)), names[i], b.Bytes(), err)
		}
	}
}

func genJPEGEnc(c *corpus, r *rand.Rand) {
	var imgs []image.Image
	for _, sz := range [][2]int{{1, 1}, {17, 9}, {64, 64}, {33, 50}} {
		rect := image.Rect(0, 0, sz[0], sz[1])
		g := image.NewGray(rect)
		smooth(r, g.Pix, sz[0], sz[1], 1)
		rgba := image.NewRGBA(rect)
		smooth(r, rgba.Pix, sz[0], sz[1], 4)
		cm := image.NewCMYK(rect)
		smooth(r, cm.Pix, sz[0], sz[1], 4)
		imgs = append(imgs, g, rgba, cm)
		for _, s := range []image.YCbCrSubsampleRatio{image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio422, image.YCbCrSubsampleRatio420,
			image.YCbCrSubsampleRatio440, image.YCbCrSubsampleRatio411, image.YCbCrSubsampleRatio410} {
			y := image.NewYCbCr(rect, s)
			smooth(r, y.Y, sz[0], sz[1], 1)
			r.Read(y.Cb)
			r.Read(y.Cr)
			imgs = append(imgs, y)
		}
	}
	qs := []int{1, 25, 50, 75, 90, 100, 0, 150}
	for i, m := range imgs {
		for _, q := range []int{qs[i%8], qs[(i+3)%8], 75} {
			var b bytes.Buffer
			err := jpeg.Encode(&b, m, &jpeg.Options{Quality: q})
			encAnswer(c, "jpegenc", rawBytes(rawImage(m)), fmt.Sprint(q), b.Bytes(), err)
		}
	}
}

// smooth fills pix (n channels a pixel) with gradients and some noise.
func smooth(r *rand.Rand, pix []byte, w, h, n int) {
	a, b2, c2 := r.Intn(9)-4, r.Intn(9)-4, r.Intn(256)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for k := 0; k < n; k++ {
				v := c2 + a*x + b2*y + k*40 + r.Intn(24)
				pix[(y*w+x)*n+k] = byte(v)
			}
		}
	}
}

func genGIFEnc(c *corpus, r *rand.Rand) {
	var imgs []image.Image
	for _, sz := range [][2]int{{1, 1}, {16, 9}, {50, 40}} {
		all := goImages(r)
		for _, m := range all {
			sub := m.(interface {
				SubImage(image.Rectangle) image.Image
			}).SubImage(image.Rect(0, 0, sz[0], sz[1]))
			imgs = append(imgs, copyImage(sub))
		}
	}
	for i, m := range imgs {
		for _, nc := range []int{256, []int{16, 2, 1, 0, 300, 255}[i%6]} {
			var b bytes.Buffer
			err := gif.Encode(&b, m, &gif.Options{NumColors: nc})
			encAnswer(c, "gifenc", rawBytes(rawImage(m)), fmt.Sprint(nc), b.Bytes(), err)
		}
	}
	// EncodeAll: animations with local and global palettes, offsets,
	// delays, disposal and loop counts
	for k := 0; k < 30; k++ {
		g, recs := randGIF(r)
		var b bytes.Buffer
		err := gif.EncodeAll(&b, g)
		encAnswer(c, "gifall", rawBytes(recs...), "-", b.Bytes(), err)
	}
}

// copyImage makes a sub image's pixels start at (0, 0) of a new image of
// the same type, so its record has tight rows.
func copyImage(m image.Image) image.Image {
	b := m.Bounds()
	r := image.Rect(0, 0, b.Dx(), b.Dy())
	switch t := m.(type) {
	case *image.Gray:
		n := image.NewGray(r)
		for y := 0; y < b.Dy(); y++ {
			copy(n.Pix[y*n.Stride:], t.Pix[t.PixOffset(b.Min.X, b.Min.Y+y):][:n.Stride])
		}
		return n
	case *image.Paletted:
		n := image.NewPaletted(r, t.Palette)
		for y := 0; y < b.Dy(); y++ {
			copy(n.Pix[y*n.Stride:], t.Pix[t.PixOffset(b.Min.X, b.Min.Y+y):][:n.Stride])
		}
		return n
	}
	type px interface {
		image.Image
		Set(x, y int, c color.Color)
	}
	var n px
	switch m.(type) {
	case *image.Gray16:
		n = image.NewGray16(r)
	case *image.RGBA:
		n = image.NewRGBA(r)
	case *image.NRGBA:
		n = image.NewNRGBA(r)
	case *image.RGBA64:
		n = image.NewRGBA64(r)
	case *image.NRGBA64:
		n = image.NewNRGBA64(r)
	}
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			n.Set(x, y, m.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return n
}

func randPalette(r *rand.Rand, n int) color.Palette {
	p := make(color.Palette, n)
	for i := range p {
		p[i] = color.RGBA{byte(r.Intn(256)), byte(r.Intn(256)), byte(r.Intn(256)), 255}
	}
	return p
}

// randGIF is a gif.GIF for EncodeAll and its records for main.xo: a
// header record (kind=gif) and one per frame.
func randGIF(r *rand.Rand) (*gif.GIF, []rawRec) {
	g := &gif.GIF{LoopCount: []int{-1, 0, 3}[r.Intn(3)]}
	w, h := 1+r.Intn(40), 1+r.Intn(40)
	var global color.Palette
	switch r.Intn(3) {
	case 0:
		global = randPalette(r, 1+r.Intn(256))
	case 1:
		global = palette.Plan9[:1+r.Intn(256)]
	}
	if r.Intn(4) != 0 {
		g.Config = image.Config{ColorModel: global, Width: w, Height: h}
		if global == nil {
			g.Config.ColorModel = nil
		}
		g.BackgroundIndex = byte(r.Intn(4))
	}
	nf := 1 + r.Intn(5)
	withDisposal := r.Intn(2) == 0
	var frecs []rawRec
	for i := 0; i < nf; i++ {
		fw, fh := 1+r.Intn(w), 1+r.Intn(h)
		x0, y0 := r.Intn(w-fw+1), r.Intn(h-fh+1)
		pal := global
		if pal == nil || r.Intn(3) == 0 {
			pal = randPalette(r, 1+r.Intn(256))
		}
		m := image.NewPaletted(image.Rect(x0, y0, x0+fw, y0+fh), pal)
		for j := range m.Pix {
			m.Pix[j] = byte(r.Intn(len(pal)))
		}
		g.Image = append(g.Image, m)
		g.Delay = append(g.Delay, r.Intn(300))
		if withDisposal {
			g.Disposal = append(g.Disposal, byte(r.Intn(4)))
		}
		frecs = append(frecs, rawImage(m))
	}
	var head rawRec
	head.set("model", "gif")
	head.set("frames", nf)
	head.set("w", g.Config.Width)
	head.set("h", g.Config.Height)
	head.set("loop", g.LoopCount)
	head.set("bg", g.BackgroundIndex)
	var gp []uint32
	if p, ok := g.Config.ColorModel.(color.Palette); ok {
		gp = paletteInts(p)
	}
	head.set("pal", palText(gp))
	head.set("delay", ints(g.Delay))
	var disp []int
	for _, d := range g.Disposal {
		disp = append(disp, int(d))
	}
	head.set("disp", ints(disp))
	return g, append([]rawRec{head}, frecs...)
}
