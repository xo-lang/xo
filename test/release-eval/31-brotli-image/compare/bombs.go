package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	"github.com/andybalholm/brotli"
)

// bombs writes small files that ask for huge outputs:
//
//	br-zeros.br      1.5 GiB of zeros (past decode's default max_size, 1 GiB)
//	png-huge.png     an IHDR of 100000 x 100000 RGBA (10^10 pixels)
//	png-overflow.png 2^31-1 x 2^31-1 at 16 bit RGBA (8 bytes a pixel overflow)
//	png-limit.png    10000 x 10000 RGBA64: max_pixels exactly, 800 MB as Go allocates it
//	jpg-huge.jpg     a frame of 65535 x 65535, 4:2:0
//	jpg-limit.jpg    10000 x 10000, 4:2:0
//	gif-huge.gif     a screen and frame of 65535 x 65535
//	gif-limit.gif    a 10000 x 10000 frame
//	gif-12k.gif      gif.Encode of a 12000 x 12000 frame (96 KB, 1.44e8 pixels)
func bombs(w string) {
	d := filepath.Join(w, "bomb")
	die(os.MkdirAll(d, 0o755))
	put := func(name string, b []byte) { die(os.WriteFile(filepath.Join(d, name), b, 0o644)) }

	var buf bytes.Buffer
	bw := brotli.NewWriterOptions(&buf, brotli.WriterOptions{Quality: 1, LGWin: 24})
	zero := make([]byte, 1<<20)
	for i := 0; i < 1536; i++ {
		_, err := bw.Write(zero)
		die(err)
	}
	die(bw.Close())
	put("br-zeros.br", buf.Bytes())

	pngOf := func(w, h uint32, depth, ct byte) []byte {
		var b bytes.Buffer
		b.WriteString("\x89PNG\r\n\x1a\n")
		ihdr := make([]byte, 13)
		binary.BigEndian.PutUint32(ihdr[0:], w)
		binary.BigEndian.PutUint32(ihdr[4:], h)
		ihdr[8], ihdr[9] = depth, ct
		chunk(&b, "IHDR", ihdr)
		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		zw.Write(make([]byte, 64))
		zw.Close()
		chunk(&b, "IDAT", z.Bytes())
		chunk(&b, "IEND", nil)
		return b.Bytes()
	}
	put("png-huge.png", pngOf(100000, 100000, 8, 6))
	put("png-overflow.png", pngOf(1<<31-1, 1<<31-1, 16, 6))
	put("png-limit.png", pngOf(10000, 10000, 16, 6))

	jpgOf := func(w, h int) []byte {
		s := jspec{w: 16, h: 16, comps: []jcomp{{1, 2, 2, 0}, {2, 1, 1, 1}, {3, 1, 1, 1}}, adobe: -1, quality: 50}
		data := writeJPEG(s, [][]byte{make([]byte, 256), make([]byte, 64), make([]byte, 64)})
		// the SOF's height and width are at its offset + 5
		i := bytes.Index(data, []byte{0xff, 0xc0})
		binary.BigEndian.PutUint16(data[i+5:], uint16(h))
		binary.BigEndian.PutUint16(data[i+7:], uint16(w))
		return data
	}
	put("jpg-huge.jpg", jpgOf(65535, 65535))
	put("jpg-limit.jpg", jpgOf(10000, 10000))

	gifOf := func(w, h int) []byte {
		g := gfile{vers: "GIF89a", w: w, h: h, loop: -1, global: make([]byte, 6),
			frames: []gframe{{w: 2, h: 2, litWidth: 2, pix: make([]byte, 4), transparent: -1, block: 255}}}
		data := writeGIF(g)
		// the frame descriptor's width and height
		i := bytes.IndexByte(data[13+6:], 0x2c) + 13 + 6
		binary.LittleEndian.PutUint16(data[i+5:], uint16(w))
		binary.LittleEndian.PutUint16(data[i+7:], uint16(h))
		return data
	}
	put("gif-huge.gif", gifOf(65535, 65535))
	put("gif-limit.gif", gifOf(10000, 10000))
	big := image.NewPaletted(image.Rect(0, 0, 12000, 12000), color.Palette{color.Black, color.White})
	var gb bytes.Buffer
	die(gif.Encode(&gb, big, nil))
	put("gif-12k.gif", gb.Bytes())
}

// godec decodes one bomb file as main.xo's `bomb` does (Go has no
// max_pixels): `OK` with the size, or `E` and the error.
func godec(kind, p string) {
	data, err := os.ReadFile(p)
	die(err)
	var w, h int
	switch kind {
	case "png":
		m, e := png.Decode(bytes.NewReader(data))
		err = e
		if e == nil {
			w, h = m.Bounds().Dx(), m.Bounds().Dy()
		}
	case "jpeg":
		m, e := jpeg.Decode(bytes.NewReader(data))
		err = e
		if e == nil {
			w, h = m.Bounds().Dx(), m.Bounds().Dy()
		}
	case "gif":
		m, e := gif.Decode(bytes.NewReader(data))
		err = e
		if e == nil {
			w, h = m.Bounds().Dx(), m.Bounds().Dy()
		}
	}
	if err != nil {
		fmt.Println("E " + err.Error())
		return
	}
	fmt.Printf("OK %d %d\n", w, h)
}
