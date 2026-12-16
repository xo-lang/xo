// vtdump: the oracle of internal/stdtest TestTermVtDifferential (task
// #2334). It reads cases from the file named by its argument, one a line:
// ROWS COLS CHUNK..., where a chunk is hex bytes for one Write or
// R:ROWS:COLS for a Resize, and prints what charmbracelet/x/vt v0.1.0
// makes of each in the format internal/stdtest/testdata/vtdiff prints for
// std/term/vt: the cursor, the alt screen, String and Render, every
// scrollback line, and every cell's content, width and link, text as hex.
// A case vt panics on prints "panic" (decision 0828: std/term/vt must not
// fault there). Run from this module: go run -mod=vendor ./vtdump FILE.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/vt"
)

func h(s string) string { return hex.EncodeToString([]byte(s)) }

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	n := 0
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		rows, _ := strconv.Atoi(fs[0])
		cols, _ := strconv.Atoi(fs[1])
		if !runCase(out, n, rows, cols, fs[2:]) {
			fmt.Fprintf(out, "case %d\npanic\n", n)
		}
		n++
	}
}

func runCase(out *bufio.Writer, n, rows, cols int, chunks []string) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	var buf strings.Builder
	{
		out := &buf
		e := vt.NewEmulator(cols, rows)
		e.SetScrollbackSize(50)
		for _, c := range chunks {
			if strings.HasPrefix(c, "R:") {
				p := strings.Split(c, ":")
				r, _ := strconv.Atoi(p[1])
				cc, _ := strconv.Atoi(p[2])
				e.Resize(cc, r)
				continue
			}
			b, err := hex.DecodeString(c)
			if err != nil {
				panic(err)
			}
			e.Write(b)
		}
		fmt.Fprintf(out, "case %d\n", n)
		pos := e.CursorPosition()
		fmt.Fprintf(out, "cursor %d %d\n", pos.X, pos.Y)
		fmt.Fprintf(out, "alt %v\n", e.IsAltScreen())
		fmt.Fprintf(out, "text %s\n", h(e.String()))
		fmt.Fprintf(out, "render %s\n", h(e.Render()))
		sb := e.Scrollback()
		fmt.Fprintf(out, "sb %d\n", sb.Len())
		for i := 0; i < sb.Len(); i++ {
			l := sb.Line(i)
			fmt.Fprintf(out, "sbline %d %s %s\n", i, h(l.String()), h(l.Render()))
		}
		for y := 0; y < e.Height(); y++ {
			for x := 0; x < e.Width(); x++ {
				c := e.CellAt(x, y)
				if c == nil {
					fmt.Fprintf(out, "cell %d %d nil\n", y, x)
					continue
				}
				fmt.Fprintf(out, "cell %d %d %s %d %s %s\n", y, x, h(c.Content), c.Width, h(c.Link.URL), h(c.Link.Params))
			}
		}
	}
	out.WriteString(buf.String())
	return true
}
