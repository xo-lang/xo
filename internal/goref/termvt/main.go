// Command termvt is the reference program of std/term/vt (decision 0827,
// task #2404): each `ID session HEX` line in, the hex of a session spec,
// and out `ID ANSWER`, the hex of what github.com/charmbracelet/x/vt
// v0.1.0 makes of it. A spec is lines: `size ROWS COLS` first (the
// emulator, 2000 lines of scrollback, every callback recorded), then
// `data HEX` (bytes written) and `size ROWS COLS` (a resize, after a
// snapshot) in order; a snapshot at the end. The answer's text is
// std/term/vt_test.xo's vt_session_text: per snapshot the size, cursor,
// String, Render, cell widths and links of the screen and of every
// scrollback line; then the replies and the callbacks (a write of RIS
// alone has its callbacks sorted: vt v0.1.0 sends them in a map's order), as
// bench/perf/termvt/govendor/vtref records them for the captures.
//
// `termvt -sessions N -seed S` writes std/evidence/term/vt/stress's
// data/sessions.txt instead: N generated sessions, one `SPEC_HEX SHA256`
// line each, the SHA-256 of the answer text (not its hex) in its reduced
// form (see reduced); a session vt
// v0.1.0 panics on is skipped (decision 0828). The pieces are
// std/term/vt_test.xo's VT_PIECES, as its property generates them.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"image/color"
	"io"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

const scrollbackLines = 2000

// reduced: the -sessions form of the answer text, which a program outside
// std/term/vt can make with its public API: a scrollback line is its
// String and Render only, an event its kind (the text before a tab).
var reduced bool

func hx(s string) string { return hex.EncodeToString([]byte(s)) }

func colorStr(c color.Color) string {
	if c == nil {
		return "default"
	}
	r, g, b, a := c.RGBA()
	if a == 0 {
		return "transparent"
	}
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

func shapeStr(s vt.CursorStyle) string {
	switch s {
	case vt.CursorBlock:
		return "block"
	case vt.CursorUnderline:
		return "underline"
	default:
		return "bar"
	}
}

func modeStr(m ansi.Mode, set int) string {
	switch x := m.(type) {
	case ansi.DECMode:
		return fmt.Sprintf("mode\t%d\t1\t%d", int(x), set)
	case ansi.ANSIMode:
		return fmt.Sprintf("mode\t%d\t0\t%d", int(x), set)
	}
	return ""
}

// snap: one snapshot's lines of the answer text.
func snap(b *strings.Builder, em *vt.Emulator) {
	pos := em.CursorPosition()
	fmt.Fprintf(b, "snapshot %d %d %d %d %t\n", em.Height(), em.Width(), pos.Y, pos.X, em.CursorHidden())
	fmt.Fprintf(b, "text %s\nrender %s\n", hx(em.String()), hx(em.Render()))
	for y := 0; y < em.Height(); y++ {
		var wb strings.Builder
		var links []string
		for x := 0; x < em.Width(); x++ {
			c := em.CellAt(x, y)
			if c == nil {
				wb.WriteByte('?')
				continue
			}
			wb.WriteByte(byte('0' + c.Width))
			if c.Link.URL != "" || c.Link.Params != "" {
				links = append(links, fmt.Sprintf("%d,%s,%s", x, hx(c.Link.URL), hx(c.Link.Params)))
			}
		}
		fmt.Fprintf(b, "row %s %s\n", wb.String(), strings.Join(links, ";"))
	}
	if sb := em.Scrollback(); sb != nil {
		for _, l := range sb.Lines() {
			if reduced {
				fmt.Fprintf(b, "line %s %s\n", hx(l.String()), hx(l.Render()))
				continue
			}
			var wb strings.Builder
			var links []string
			for x := 0; x < len(l); x++ {
				c := l[x]
				wb.WriteByte(byte('0' + c.Width))
				if c.Link.URL != "" || c.Link.Params != "" {
					links = append(links, fmt.Sprintf("%d,%s,%s", x, hx(c.Link.URL), hx(c.Link.Params)))
				}
			}
			fmt.Fprintf(b, "line %s %s %s %s\n", hx(l.String()), hx(l.Render()), wb.String(), strings.Join(links, ";"))
		}
	}
}

func session(spec string) (ans string) {
	defer func() {
		if r := recover(); r != nil {
			ans = fmt.Sprintf("panic %v", r)
		}
	}()
	var b strings.Builder
	var em *vt.Emulator
	var replies []byte
	var mu sync.Mutex
	var drained sync.WaitGroup
	var evs []string
	add := func(s string) {
		if s != "" {
			evs = append(evs, s)
		}
	}
	for _, ln := range strings.Split(spec, "\n") {
		f := strings.Fields(ln)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "size":
			rows, _ := strconv.Atoi(f[1])
			cols, _ := strconv.Atoi(f[2])
			if em != nil {
				snap(&b, em)
				em.Resize(cols, rows)
				continue
			}
			em = vt.NewEmulator(cols, rows)
			em.SetScrollbackSize(scrollbackLines)
			em.SetCallbacks(vt.Callbacks{
				Bell:             func() { add("bell") },
				Title:            func(t string) { add("title\t" + t) },
				IconName:         func(t string) { add("icon\t" + t) },
				AltScreen:        func(on bool) { add(fmt.Sprintf("alt\t%t", on)) },
				CursorVisibility: func(vis bool) { add(fmt.Sprintf("cursor\t%t", vis)) },
				CursorStyle: func(st vt.CursorStyle, steady bool) {
					add(fmt.Sprintf("shape\t%s\t%t", shapeStr(st), steady))
				},
				CursorColor:      func(c color.Color) { add("cursor_color\t" + colorStr(c)) },
				BackgroundColor:  func(c color.Color) { add("background_color\t" + colorStr(c)) },
				ForegroundColor:  func(c color.Color) { add("foreground_color\t" + colorStr(c)) },
				WorkingDirectory: func(u string) { add("cwd\t" + u) },
				EnableMode:       func(m ansi.Mode) { add(modeStr(m, 1)) },
				DisableMode:      func(m ansi.Mode) { add(modeStr(m, 0)) },
			})
			// the replies go through a pipe that blocks the writer until
			// they are read
			drained.Add(1)
			go func(em *vt.Emulator) {
				defer drained.Done()
				buf := make([]byte, 4096)
				for {
					n, err := em.Read(buf)
					mu.Lock()
					replies = append(replies, buf[:n]...)
					mu.Unlock()
					if err != nil {
						return
					}
				}
			}(em)
		case "data":
			if em == nil {
				return "error data before size"
			}
			data, err := hex.DecodeString(f[1])
			if err != nil {
				return "error " + err.Error()
			}
			start := len(evs)
			if _, err := em.Write(data); err != nil {
				return "error " + err.Error()
			}
			if f[1] == "1b63" {
				// RIS reports its mode resets in a map's order
				sort.Strings(evs[start:])
			}
		}
	}
	if em == nil {
		return "error no size"
	}
	snap(&b, em)
	if pw, ok := em.InputPipe().(*io.PipeWriter); ok {
		pw.Close()
	}
	drained.Wait()
	fmt.Fprintf(&b, "replies %s\n", hex.EncodeToString(replies))
	for _, e := range evs {
		if reduced {
			e, _, _ = strings.Cut(e, "\t")
		}
		fmt.Fprintf(&b, "event %s\n", hx(e))
	}
	return hx(b.String())
}

var pieces = []string{
	"hello", "a", "xyz ", "0123456789", "\r\n", "\n", "\r", "\x08", "\t", "\x07",
	"é", "e\u0301", "漢字", "👍", "👍🏽", "🇺🇸", "x\u200dy",
	"\x1b[A", "\x1b[2B", "\x1b[3C", "\x1b[D", "\x1b[H", "\x1b[2;3H", "\x1b[9;99H", "\x1b[5G", "\x1b[3d",
	"\x1b[J", "\x1b[1J", "\x1b[2J", "\x1b[3J", "\x1b[K", "\x1b[1K", "\x1b[2K",
	"\x1b[L", "\x1b[2M", "\x1b[@", "\x1b[3P", "\x1b[2X", "\x1b[S", "\x1b[2T",
	"\x1b[1;31m", "\x1b[38;5;200m", "\x1b[48;2;10;20;30m", "\x1b[4:3m", "\x1b[0m", "\x1b[7m", "\x1b[22;39m", "\x1b[m",
	"\x1b[?25l", "\x1b[?25h", "\x1b[?1049h", "\x1b[?1049l", "\x1b[?7l", "\x1b[?7h", "\x1b[?6h", "\x1b[?6l", "\x1b[?2004h", "\x1b[4h", "\x1b[4l",
	"\x1b7", "\x1b8", "\x1bM", "\x1bD", "\x1bE", "\x1bH", "\x1b[g", "\x1b[3g", "\x1b[2 q", "\x1b[5 q",
	"\x1b[6n", "\x1b[5n", "\x1b[c", "\x1b[>c", "\x1b[?25$p",
	"\x1b]0;title\x07", "\x1b]2;t\x1b\\", "\x1b]1;icon\x07", "\x1b]7;file://h/p\x07",
	"\x1b]8;id=1;http://x\x1b\\link\x1b]8;;\x1b\\", "\x1b]11;?\x07", "\x1b]10;#102030\x07", "\x1b]112\x07",
	"\x1b[", "\x1b", "\x1b]", "\x1b[1;", "\x1bc",
}

// spec: one generated session, as std/term/vt_test.xo's vt_spec makes them
// (RIS alone in its write; DECSTBM only in a session that does not resize).
func spec(r *rand.Rand) string {
	in := func(lo, hi int) int { return lo + r.IntN(hi-lo+1) }
	rows, cols := in(1, 12), in(1, 40)
	var b strings.Builder
	fmt.Fprintf(&b, "size %d %d\n", rows, cols)
	resizes := r.IntN(3) == 0
	cur := rows
	for range in(1, 12) {
		var data []byte
		for range in(1, 16) {
			piece := pieces[r.IntN(len(pieces))]
			if !resizes && r.IntN(12) == 0 {
				top := in(1, cur)
				piece = fmt.Sprintf("\x1b[%d;%dr", top, in(top, cur))
			}
			if piece == "\x1bc" {
				if len(data) > 0 {
					fmt.Fprintf(&b, "data %s\n", hex.EncodeToString(data))
					data = nil
				}
				b.WriteString("data 1b63\n")
				continue
			}
			if r.IntN(10) == 0 {
				for range in(1, 6) {
					piece += piece
				}
			}
			data = append(data, piece...)
		}
		if len(data) > 0 {
			fmt.Fprintf(&b, "data %s\n", hex.EncodeToString(data))
		}
		if resizes && r.IntN(4) == 0 {
			cur = in(1, 12)
			fmt.Fprintf(&b, "size %d %d\n", cur, in(1, 40))
		}
	}
	return b.String()
}

func main() {
	n := flag.Int("sessions", 0, "write N generated sessions and their answers' SHA-256")
	seed := flag.Uint64("seed", 1, "the generator's seed")
	flag.Parse()
	if *n > 0 {
		reduced = true
		r := rand.New(rand.NewPCG(*seed, 2404))
		w := bufio.NewWriter(os.Stdout)
		defer w.Flush()
		for k := 0; k < *n; {
			sp := spec(r)
			a := session(sp)
			if strings.HasPrefix(a, "panic") || strings.HasPrefix(a, "error") {
				continue
			}
			text, _ := hex.DecodeString(a)
			sum := sha256.Sum256(text)
			fmt.Fprintf(w, "%s %s\n", hex.EncodeToString([]byte(sp)), hex.EncodeToString(sum[:]))
			k++
		}
		return
	}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<26)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for in.Scan() {
		f := strings.Fields(in.Text())
		if len(f) != 3 || f[1] != "session" {
			fmt.Fprintf(out, "%s error bad line\n", f[0])
			continue
		}
		spec, err := hex.DecodeString(f[2])
		if err != nil {
			fmt.Fprintf(out, "%s error %v\n", f[0], err)
			continue
		}
		fmt.Fprintf(out, "%s %s\n", f[0], session(string(spec)))
	}
}
