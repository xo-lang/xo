// Command gif is std/gif's reference program (decision 0764 item 7): each
// `ID KIND HEX` line in, Go's image/gif answer out as `ID ANSWER`, the
// answer the hex of its text. KIND is gif and the input is a GIF stream;
// the text is four lines, as std/gif_test.xo's gt_answer writes them:
//
//   - DecodeAll: the screen, loop count, background index, global palette
//     and frame count, then each frame's bounds, delay, disposal, palette
//     and pixels;
//   - Decode: the first frame;
//   - DecodeConfig: the screen and global palette;
//   - EncodeAll of what DecodeAll gave, in hex ("-" when it failed).
//
// A failure is `ERR ` and Go's error text. The summaries are the ones the
// removed internal/stdtest/giffuzz_test.go's gfSummaries wrote.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"os"
	"strings"
)

func palInts(p color.Palette) string {
	parts := make([]string, len(p))
	for i, c := range p {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		parts[i] = fmt.Sprintf("%08x", int(n.R)<<24|int(n.G)<<16|int(n.B)<<8|int(n.A))
	}
	return strings.Join(parts, ",")
}

func frame(m *image.Paletted, delay, disposal int) string {
	b := m.Bounds()
	pix := make([]byte, 0, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := m.PixOffset(b.Min.X, y)
		pix = append(pix, m.Pix[i:i+b.Dx()]...)
	}
	return fmt.Sprintf("|%d,%d,%d,%d,d%d,p%d,[%s],%s", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), delay, disposal, palInts(m.Palette), hex.EncodeToString(pix))
}

func answer(data []byte) string {
	var all, enc, first, conf string
	if g, err := gif.DecodeAll(bytes.NewReader(data)); err != nil {
		all, enc = "ERR "+err.Error(), "-"
	} else {
		var gp color.Palette
		if p, ok := g.Config.ColorModel.(color.Palette); ok {
			gp = p
		}
		all = fmt.Sprintf("%dx%d loop=%d bg=%d gpal=[%s] frames=%d", g.Config.Width, g.Config.Height, g.LoopCount, g.BackgroundIndex, palInts(gp), len(g.Image))
		for i, m := range g.Image {
			d := 0
			if g.Disposal != nil {
				d = int(g.Disposal[i])
			}
			all += frame(m, g.Delay[i], d)
		}
		var b bytes.Buffer
		if err := gif.EncodeAll(&b, g); err != nil {
			enc = "ERR " + err.Error()
		} else {
			enc = hex.EncodeToString(b.Bytes())
		}
	}
	if im, err := gif.Decode(bytes.NewReader(data)); err != nil {
		first = "ERR " + err.Error()
	} else {
		first = frame(im.(*image.Paletted), 0, 0)
	}
	if c, err := gif.DecodeConfig(bytes.NewReader(data)); err != nil {
		conf = "ERR " + err.Error()
	} else {
		var gp color.Palette
		if p, ok := c.ColorModel.(color.Palette); ok {
			gp = p
		}
		conf = fmt.Sprintf("%dx%d gpal=[%s]", c.Width, c.Height, palInts(gp))
	}
	return all + "\n" + first + "\n" + conf + "\n" + enc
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
		if err != nil || f[1] != "gif" {
			fmt.Fprintf(os.Stderr, "gif: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(b))))
	}
}
