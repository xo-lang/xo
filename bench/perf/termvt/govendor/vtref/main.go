// vtref writes std/term/testdata/term_vt/NAME.vt.json, the oracle of
// std/term/vt_test.xo's capture test (decision 0827): what
// charmbracelet/x/vt v0.1.0 makes of the capture NAME.json, untrimmed. At
// each resize after the first size and at the end, a snapshot: the size,
// String(), Render() (styles as SGR, links as OSC 8), the cursor, each
// screen row's cell widths (a digit per cell) and linked cells, and every
// scrollback line's String(), Render(), widths and links (2000 lines
// kept); then every byte the emulator wrote back (base64) and every vt
// callback in order (decision 0828). A capture is a JSON list of events:
// {"k":"size","c":COLS,"r":ROWS} or {"k":"data","b":BASE64}.
//
// ds-1 wrote the widths, links and callbacks for task #2333; task #2334
// put the generator in the tree. From bench/perf/termvt/govendor:
//
//	go run -mod=vendor ./vtref ../../../../std/term/testdata/term_vt NAME...
//
// with no NAME, every NAME.json in the directory. Two runs write identical
// files; -check compares instead of writing and exits 1 on a difference.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

const scrollbackLines = 2000

type event struct {
	K string `json:"k"`
	C int    `json:"c,omitempty"`
	R int    `json:"r,omitempty"`
	B string `json:"b,omitempty"`
}

type line struct {
	String string   `json:"string"`
	Render string   `json:"render"`
	Widths string   `json:"widths"`
	Links  []string `json:"links"`
}

type snapshot struct {
	Cols       int      `json:"cols"`
	Rows       int      `json:"rows"`
	String     string   `json:"string"`
	Render     string   `json:"render"`
	Scrollback []line   `json:"scrollback"`
	CursorX    int      `json:"cursor_x"`
	CursorY    int      `json:"cursor_y"`
	Hidden     bool     `json:"cursor_hidden"`
	Widths     []string `json:"widths"`
	Links      []string `json:"links"`
}

type reference struct {
	Library   string     `json:"library"`
	Snapshots []snapshot `json:"snapshots"`
	Replies   string     `json:"replies"`
	Events    []string   `json:"events"`
}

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

// modeStr is a mode event: the number, 1 for a DEC mode or 0 for an ANSI
// mode, and 1 when set or 0 when reset.
func modeStr(m ansi.Mode, set int) string {
	switch x := m.(type) {
	case ansi.DECMode:
		return fmt.Sprintf("mode\t%d\t1\t%d", int(x), set)
	case ansi.ANSIMode:
		return fmt.Sprintf("mode\t%d\t0\t%d", int(x), set)
	}
	return ""
}

func run(events []event) (*reference, error) {
	var em *vt.Emulator
	var replies []byte
	var mu sync.Mutex
	var drained sync.WaitGroup
	evs := []string{}
	ref := &reference{Library: "github.com/charmbracelet/x/vt v0.1.0"}
	add := func(s string) {
		if s != "" {
			evs = append(evs, s)
		}
	}
	for _, ev := range events {
		switch ev.K {
		case "size":
			if em == nil {
				em = vt.NewEmulator(ev.C, ev.R)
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
				// the emulator's replies go through a pipe that blocks the
				// writer until they are read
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
				continue
			}
			ref.Snapshots = append(ref.Snapshots, snap(em))
			em.Resize(ev.C, ev.R)
		case "data":
			if em == nil {
				return nil, fmt.Errorf("data before the first size")
			}
			b, err := base64.StdEncoding.DecodeString(ev.B)
			if err != nil {
				return nil, err
			}
			if _, err := em.Write(b); err != nil {
				return nil, err
			}
		}
	}
	if em == nil {
		return nil, fmt.Errorf("no size event")
	}
	ref.Snapshots = append(ref.Snapshots, snap(em))
	if pw, ok := em.InputPipe().(*io.PipeWriter); ok {
		pw.Close()
	}
	drained.Wait()
	ref.Replies = base64.StdEncoding.EncodeToString(replies)
	ref.Events = evs
	return ref, nil
}

func snap(em *vt.Emulator) snapshot {
	s := snapshot{
		Cols:   em.Width(),
		Rows:   em.Height(),
		String: em.String(),
		Render: em.Render(),
		Hidden: em.CursorHidden(),
		Widths: make([]string, em.Height()),
		Links:  []string{},
	}
	pos := em.CursorPosition()
	s.CursorX, s.CursorY = pos.X, pos.Y
	for y := 0; y < em.Height(); y++ {
		var wb strings.Builder
		for x := 0; x < em.Width(); x++ {
			c := em.CellAt(x, y)
			if c == nil {
				wb.WriteByte('?')
				continue
			}
			wb.WriteByte(byte('0' + c.Width))
			if c.Link.URL != "" || c.Link.Params != "" {
				s.Links = append(s.Links, fmt.Sprintf("%d,%d,%s,%s", y, x, hx(c.Link.URL), hx(c.Link.Params)))
			}
		}
		s.Widths[y] = wb.String()
	}
	s.Scrollback = []line{}
	if sb := em.Scrollback(); sb != nil {
		for _, l := range sb.Lines() {
			ls := line{String: l.String(), Render: l.Render(), Links: []string{}}
			var wb strings.Builder
			for x := 0; x < len(l); x++ {
				c := l[x]
				wb.WriteByte(byte('0' + c.Width))
				if c.Link.URL != "" || c.Link.Params != "" {
					ls.Links = append(ls.Links, fmt.Sprintf("%d,%s,%s", x, hx(c.Link.URL), hx(c.Link.Params)))
				}
			}
			ls.Widths = wb.String()
			s.Scrollback = append(s.Scrollback, ls)
		}
	}
	return s
}

func main() {
	check := flag.Bool("check", false, "compare with the files instead of writing them; exit 1 on a difference")
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: vtref [-check] DIR [NAME...]")
		os.Exit(2)
	}
	dir := flag.Arg(0)
	names := flag.Args()[1:]
	if len(names) == 0 {
		all, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			panic(err)
		}
		for _, p := range all {
			if n := filepath.Base(p); !strings.HasSuffix(n, ".vt.json") {
				names = append(names, strings.TrimSuffix(n, ".json"))
			}
		}
	}
	bad := 0
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name+".json"))
		if err != nil {
			panic(err)
		}
		var events []event
		if err := json.Unmarshal(raw, &events); err != nil {
			panic(fmt.Sprintf("%s: %v", name, err))
		}
		r, err := run(events)
		if err != nil {
			panic(fmt.Sprintf("%s: %v", name, err))
		}
		data, err := json.MarshalIndent(r, "", " ")
		if err != nil {
			panic(err)
		}
		path := filepath.Join(dir, name+".vt.json")
		if *check {
			old, _ := os.ReadFile(path)
			if !bytes.Equal(old, data) {
				fmt.Printf("%s: differs from what vt v0.1.0 makes of %s.json\n", path, name)
				bad++
			}
			continue
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			panic(err)
		}
	}
	if bad > 0 {
		os.Exit(1)
	}
}
