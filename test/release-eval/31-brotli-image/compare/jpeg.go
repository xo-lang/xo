package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
)

// A small baseline JPEG writer, for what Go's encoder does not write: every
// sampling factor, 1, 3 and 4 components, Adobe transforms, RGB component
// ids, restart intervals. jpegtran (libjpeg-turbo) makes progressive and
// arithmetic copies when it is installed.

type jcomp struct {
	id   byte
	h, v int
	tq   int
}

type jspec struct {
	w, h    int
	comps   []jcomp
	adobe   int // -1 none, else the transform
	jfif    bool
	restart int
	quality int
}

var zigzag = [64]int{0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5, 12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51, 58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63}

var stdQuant = [2][64]int{
	{16, 11, 10, 16, 24, 40, 51, 61, 12, 12, 14, 19, 26, 58, 60, 55, 14, 13, 16, 24, 40, 57, 69, 56, 14, 17, 22, 29, 51, 87, 80, 62,
		18, 22, 37, 56, 68, 109, 103, 77, 24, 35, 55, 64, 81, 104, 113, 92, 49, 64, 78, 87, 103, 121, 120, 101, 72, 92, 95, 98, 112, 100, 103, 99},
	{17, 18, 24, 47, 99, 99, 99, 99, 18, 21, 26, 66, 99, 99, 99, 99, 24, 26, 56, 99, 99, 99, 99, 99, 47, 66, 99, 99, 99, 99, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99},
}

type huffSpec struct {
	bits [16]byte
	vals []byte
}

var huffSpecs = [4]huffSpec{
	{[16]byte{0, 1, 5, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0}, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}},
	{[16]byte{0, 2, 1, 3, 3, 2, 4, 3, 5, 5, 4, 4, 0, 0, 1, 125}, []byte{
		0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21, 0x31, 0x41, 0x06, 0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xa1, 0x08,
		0x23, 0x42, 0xb1, 0xc1, 0x15, 0x52, 0xd1, 0xf0, 0x24, 0x33, 0x62, 0x72, 0x82, 0x09, 0x0a, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x25, 0x26, 0x27, 0x28,
		0x29, 0x2a, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59,
		0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89,
		0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6,
		0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe1, 0xe2,
		0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa}},
	{[16]byte{0, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0}, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}},
	{[16]byte{0, 2, 1, 2, 4, 4, 3, 4, 7, 5, 4, 4, 0, 1, 2, 119}, []byte{
		0x00, 0x01, 0x02, 0x03, 0x11, 0x04, 0x05, 0x21, 0x31, 0x06, 0x12, 0x41, 0x51, 0x07, 0x61, 0x71, 0x13, 0x22, 0x32, 0x81, 0x08, 0x14, 0x42, 0x91,
		0xa1, 0xb1, 0xc1, 0x09, 0x23, 0x33, 0x52, 0xf0, 0x15, 0x62, 0x72, 0xd1, 0x0a, 0x16, 0x24, 0x34, 0xe1, 0x25, 0xf1, 0x17, 0x18, 0x19, 0x1a, 0x26,
		0x27, 0x28, 0x29, 0x2a, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58,
		0x59, 0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87,
		0x88, 0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4,
		0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda,
		0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa}},
}

type hcode struct {
	code uint32
	n    uint
}

func huffTable(s huffSpec) map[byte]hcode {
	t := map[byte]hcode{}
	code, k := uint32(0), 0
	for l := 0; l < 16; l++ {
		for i := 0; i < int(s.bits[l]); i++ {
			t[s.vals[k]] = hcode{code, uint(l + 1)}
			code++
			k++
		}
		code <<= 1
	}
	return t
}

type bitw struct {
	b    bytes.Buffer
	acc  uint32
	nacc uint
}

func (w *bitw) put(v uint32, n uint) {
	for i := int(n) - 1; i >= 0; i-- {
		w.acc = w.acc<<1 | (v>>uint(i))&1
		w.nacc++
		if w.nacc == 8 {
			w.b.WriteByte(byte(w.acc))
			if byte(w.acc) == 0xff {
				w.b.WriteByte(0)
			}
			w.acc, w.nacc = 0, 0
		}
	}
}

func (w *bitw) align() {
	for w.nacc != 0 {
		w.put(1, 1)
	}
}

func bitLen(v int) uint {
	v = abs(v)
	n := uint(0)
	for v > 0 {
		n++
		v >>= 1
	}
	return n
}

// writeJPEG writes planes[c] (each component at its own resolution, cw x ch).
func writeJPEG(s jspec, planes [][]byte) []byte {
	var out bytes.Buffer
	seg := func(m byte, data []byte) {
		out.Write([]byte{0xff, m})
		var l [2]byte
		binary.BigEndian.PutUint16(l[:], uint16(len(data)+2))
		out.Write(l[:])
		out.Write(data)
	}
	out.Write([]byte{0xff, 0xd8})
	if s.jfif {
		seg(0xe0, []byte{'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0})
	}
	if s.adobe >= 0 {
		seg(0xee, []byte{'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, byte(s.adobe)})
	}
	var quant [2][64]int
	q := s.quality
	scale := 5000 / q
	if q >= 50 {
		scale = 200 - 2*q
	}
	for t := 0; t < 2; t++ {
		data := []byte{byte(t)}
		for i := 0; i < 64; i++ {
			v := (stdQuant[t][i]*scale + 50) / 100
			v = max(1, min(255, v))
			quant[t][i] = v
			data = append(data, byte(v))
		}
		seg(0xdb, data)
	}
	hmax, vmax := 1, 1
	for _, c := range s.comps {
		hmax, vmax = max(hmax, c.h), max(vmax, c.v)
	}
	sof := []byte{8, byte(s.h >> 8), byte(s.h), byte(s.w >> 8), byte(s.w), byte(len(s.comps))}
	for _, c := range s.comps {
		sof = append(sof, c.id, byte(c.h<<4|c.v), byte(c.tq))
	}
	seg(0xc0, sof)
	for i, hs := range huffSpecs {
		data := []byte{byte((i%2)<<4 | i/2)}
		data = append(data, hs.bits[:]...)
		data = append(data, hs.vals...)
		seg(0xc4, data)
	}
	if s.restart > 0 {
		seg(0xdd, []byte{byte(s.restart >> 8), byte(s.restart)})
	}
	sos := []byte{byte(len(s.comps))}
	for i, c := range s.comps {
		t := min(i, 1)
		if c.tq == 0 {
			t = 0
		}
		sos = append(sos, c.id, byte(t<<4|t))
	}
	sos = append(sos, 0, 63, 0)
	seg(0xda, sos)
	tabs := [4]map[byte]hcode{}
	for i := range huffSpecs {
		tabs[i] = huffTable(huffSpecs[i])
	}
	var bw bitw
	pred := make([]int, len(s.comps))
	cdims := func(c jcomp) (int, int) {
		return (s.w*c.h + hmax - 1) / hmax, (s.h*c.v + vmax - 1) / vmax
	}
	block := func(ci, bx, by int) {
		c := s.comps[ci]
		cw, ch := cdims(c)
		var f [64]float64
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				sx, sy := min(bx+x, cw-1), min(by+y, ch-1)
				f[y*8+x] = float64(planes[ci][sy*cw+sx]) - 128
			}
		}
		var coef [64]int
		for v := 0; v < 8; v++ {
			for u := 0; u < 8; u++ {
				sum := 0.0
				for y := 0; y < 8; y++ {
					for x := 0; x < 8; x++ {
						sum += f[y*8+x] * math.Cos(float64(2*x+1)*float64(u)*math.Pi/16) * math.Cos(float64(2*y+1)*float64(v)*math.Pi/16)
					}
				}
				cu, cv := 1.0, 1.0
				if u == 0 {
					cu = 1 / math.Sqrt2
				}
				if v == 0 {
					cv = 1 / math.Sqrt2
				}
				coef[v*8+u] = int(math.Round(sum * cu * cv / 4 / float64(quant[c.tq][v*8+u])))
			}
		}
		t := 0
		if c.tq != 0 {
			t = 2
		}
		dc := coef[0] - pred[ci]
		pred[ci] = coef[0]
		n := bitLen(dc)
		hc := tabs[t][byte(n)]
		bw.put(hc.code, hc.n)
		if dc < 0 {
			dc += 1<<n - 1
		}
		bw.put(uint32(dc), n)
		run := 0
		for k := 1; k < 64; k++ {
			a := coef[zigzag[k]]
			if a == 0 {
				run++
				continue
			}
			for run > 15 {
				hc := tabs[t+1][0xf0]
				bw.put(hc.code, hc.n)
				run -= 16
			}
			n := bitLen(a)
			hc := tabs[t+1][byte(run<<4)|byte(n)]
			bw.put(hc.code, hc.n)
			if a < 0 {
				a += 1<<n - 1
			}
			bw.put(uint32(a), n)
			run = 0
		}
		if run > 0 {
			hc := tabs[t+1][0]
			bw.put(hc.code, hc.n)
		}
	}
	mcu := 0
	rst := 0
	emitRestart := func(last bool) {
		mcu++
		if s.restart > 0 && mcu%s.restart == 0 && !last {
			bw.align()
			bw.b.Write([]byte{0xff, byte(0xd0 + rst%8)})
			rst++
			for i := range pred {
				pred[i] = 0
			}
		}
	}
	if len(s.comps) == 1 {
		cw, ch := cdims(s.comps[0])
		bx, by := (cw+7)/8, (ch+7)/8
		for y := 0; y < by; y++ {
			for x := 0; x < bx; x++ {
				block(0, x*8, y*8)
				emitRestart(y == by-1 && x == bx-1)
			}
		}
	} else {
		mx, my := (s.w+8*hmax-1)/(8*hmax), (s.h+8*vmax-1)/(8*vmax)
		for y := 0; y < my; y++ {
			for x := 0; x < mx; x++ {
				for ci, c := range s.comps {
					for v := 0; v < c.v; v++ {
						for h := 0; h < c.h; h++ {
							block(ci, (x*c.h+h)*8, (y*c.v+v)*8)
						}
					}
				}
				emitRestart(y == my-1 && x == mx-1)
			}
		}
	}
	bw.align()
	out.Write(bw.b.Bytes())
	out.Write([]byte{0xff, 0xd9})
	return out.Bytes()
}

func jpegPlanes(r *rand.Rand, s jspec) [][]byte {
	hmax, vmax := 1, 1
	for _, c := range s.comps {
		hmax, vmax = max(hmax, c.h), max(vmax, c.v)
	}
	var planes [][]byte
	for _, c := range s.comps {
		cw, ch := (s.w*c.h+hmax-1)/hmax, (s.h*c.v+vmax-1)/vmax
		p := make([]byte, cw*ch)
		smooth(r, p, cw, ch, 1)
		planes = append(planes, p)
	}
	return planes
}

func jpegModel(m image.Image) (name, sub string, pix, y, cb, cr []byte) {
	b := m.Bounds()
	w, h := b.Dx(), b.Dy()
	switch t := m.(type) {
	case *image.Gray:
		return "Gray", "S444", tight(t.Pix, t.Stride, w, h), nil, nil, nil
	case *image.CMYK:
		return "CMYK", "S444", tight(t.Pix, t.Stride, 4*w, h), nil, nil, nil
	case *image.RGBA:
		return "RGBA", "S444", tight(t.Pix, t.Stride, 4*w, h), nil, nil, nil
	case *image.YCbCr:
		cw, ch := chromaSize(w, h, t.SubsampleRatio)
		return "YCbCr", subName(t.SubsampleRatio), nil, tight(t.Y, t.YStride, w, h), tight(t.Cb, t.CStride, cw, ch), tight(t.Cr, t.CStride, cw, ch)
	}
	return fmt.Sprintf("%T", m), "-", nil, nil, nil, nil
}

// beforeSOS: the file cut just before its first SOS marker (segments
// walked by their lengths), or nil.
func beforeSOS(b []byte) []byte {
	p := 2
	for p+4 <= len(b) {
		if b[p] != 0xff {
			return nil
		}
		m := b[p+1]
		if m == 0xff {
			p++
			continue
		}
		if m == 0xda {
			return b[:p]
		}
		if m == 0xd8 || (m >= 0xd0 && m <= 0xd7) || m == 0x01 {
			p += 2
			continue
		}
		p += 2 + int(binary.BigEndian.Uint16(b[p+2:]))
	}
	return nil
}

func jpegAnswer(data []byte) (ans string, spec bool) {
	cfg, cerr := jpeg.DecodeConfig(bytes.NewReader(data))
	big := cerr == nil && int64(cfg.Width)*int64(cfg.Height) > maxPixels
	if big {
		// spec 49: Xo refuses at the first SOS, where Go allocates; an
		// error Go finds before the SOS comes first
		cut := beforeSOS(data)
		_, err := jpeg.Decode(bytes.NewReader(cut))
		if cut != nil && err != nil && err.Error() == "unexpected EOF" {
			ans, spec = "E invalid JPEG format: image too large", true
		} else if err != nil {
			ans = "E " + err.Error()
		} else {
			ans = "E ?"
		}
	} else {
		ans = safe(func() string {
			m, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil {
				return "E " + err.Error()
			}
			name, sub, pix, y, cb, cr := jpegModel(m)
			b := m.Bounds()
			rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
			draw.Draw(rgba, rgba.Bounds(), m, b.Min, draw.Src)
			return fmt.Sprintf("OK %s %s %d %d %s %s %s %s %s", name, sub, b.Dx(), b.Dy(), sh(pix), sh(y), sh(cb), sh(cr), sh(rgba.Pix))
		})
	}
	if cerr != nil {
		return ans + " | CE " + cerr.Error(), spec
	}
	return ans + fmt.Sprintf(" | C %s %d %d", modelName(cfg.ColorModel), cfg.Width, cfg.Height), spec
}

func genJPEG(c *corpus, r *rand.Rand, n int) {
	var bases [][]byte
	tmp, err := os.MkdirTemp("", "jt")
	die(err)
	defer os.RemoveAll(tmp)
	jt, _ := exec.LookPath("jpegtran")
	if jt == "" {
		fmt.Fprintln(os.Stderr, "note: no jpegtran; no progressive or arithmetic JPEGs")
	}
	tran := func(data []byte, args ...string) []byte {
		if jt == "" {
			return nil
		}
		in := filepath.Join(tmp, "in.jpg")
		die(os.WriteFile(in, data, 0o644))
		out, err := exec.Command(jt, append(args, in)...).Output()
		if err != nil {
			return nil
		}
		return out
	}
	addDec := func(data []byte, base bool) {
		if data == nil {
			return
		}
		p := c.file(fmt.Sprintf("jpg-%d", c.next()), data)
		ans, spec := jpegAnswer(data)
		if spec {
			c.addSpec("jpeg", p, ans, "49: a frame over max_pixels is refused at the first SOS")
		} else {
			c.add("jpeg", p, ans)
		}
		if base {
			bases = append(bases, data)
		}
	}
	ycc := func(yh, yv int) []jcomp {
		return []jcomp{{1, yh, yv, 0}, {2, 1, 1, 1}, {3, 1, 1, 1}}
	}
	type variant struct {
		name  string
		comps []jcomp
		adobe int
	}
	vars := []variant{
		{"gray", []jcomp{{1, 1, 1, 0}}, -1},
		{"gray22", []jcomp{{1, 2, 2, 0}}, -1},
		{"444", ycc(1, 1), -1}, {"422", ycc(2, 1), -1}, {"420", ycc(2, 2), -1},
		{"440", ycc(1, 2), -1}, {"411", ycc(4, 1), -1}, {"410", ycc(4, 2), -1},
		{"420adobe1", ycc(2, 2), 1},
		{"rgb-adobe", []jcomp{{1, 1, 1, 0}, {2, 1, 1, 0}, {3, 1, 1, 0}}, 0},
		{"rgb-ids", []jcomp{{'R', 1, 1, 0}, {'G', 1, 1, 0}, {'B', 1, 1, 0}}, -1},
		{"cmyk", []jcomp{{1, 1, 1, 0}, {2, 1, 1, 0}, {3, 1, 1, 0}, {4, 1, 1, 0}}, 0},
		{"ycck", []jcomp{{1, 1, 1, 0}, {2, 1, 1, 1}, {3, 1, 1, 1}, {4, 1, 1, 0}}, 2},
		{"ycck22", []jcomp{{1, 2, 2, 0}, {2, 1, 1, 1}, {3, 1, 1, 1}, {4, 2, 2, 0}}, 2},
		{"cmyk-noadobe", []jcomp{{1, 1, 1, 0}, {2, 1, 1, 0}, {3, 1, 1, 0}, {4, 1, 1, 0}}, -1},
		{"odd-chroma", []jcomp{{1, 1, 1, 0}, {2, 2, 2, 1}, {3, 1, 1, 1}}, -1},
		{"odd-31", []jcomp{{1, 3, 1, 0}, {2, 1, 1, 1}, {3, 1, 1, 1}}, -1},
		{"two", []jcomp{{1, 1, 1, 0}, {2, 1, 1, 1}}, -1},
	}
	for _, v := range vars {
		for k := 0; k < 3; k++ {
			s := jspec{comps: v.comps, adobe: v.adobe, jfif: v.adobe < 0 && k != 2, quality: []int{50, 90, 20}[k]}
			switch k {
			case 0:
				s.w, s.h = 1+r.Intn(9), 1+r.Intn(9)
			case 1:
				s.w, s.h = 8+r.Intn(60), 8+r.Intn(60)
				s.restart = 1 + r.Intn(3)
			case 2:
				s.w, s.h = 40+r.Intn(90), 30+r.Intn(70)
			}
			data := writeJPEG(s, jpegPlanes(r, s))
			addDec(data, true)
			if k > 0 {
				addDec(tran(data, "-progressive"), true)
				addDec(tran(data, "-optimize"), false)
			}
			if k == 1 {
				addDec(tran(data, "-progressive", "-restart", "1"), true)
				addDec(tran(data, "-arithmetic"), false)
			}
		}
	}
	// Go's own encoder
	for _, m := range goJPEGSources(r) {
		for _, q := range []int{1, 50, 100} {
			var b bytes.Buffer
			die(jpeg.Encode(&b, m, &jpeg.Options{Quality: q}))
			addDec(b.Bytes(), q == 50)
		}
	}
	for k := 0; k < 2000*n; k++ {
		addDec(mutate(r, bases[r.Intn(len(bases))]), false)
	}
	genJPEGEnc(c, r)
}

func goJPEGSources(r *rand.Rand) []image.Image {
	var out []image.Image
	for _, sz := range [][2]int{{1, 1}, {31, 17}, {100, 80}} {
		rect := image.Rect(0, 0, sz[0], sz[1])
		g := image.NewGray(rect)
		smooth(r, g.Pix, sz[0], sz[1], 1)
		rgba := image.NewRGBA(rect)
		smooth(r, rgba.Pix, sz[0], sz[1], 4)
		out = append(out, g, rgba)
	}
	return out
}
