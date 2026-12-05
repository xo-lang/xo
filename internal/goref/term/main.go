// Command term is the reference program of std/term's line editor
// (decision 0764 item 7, task #1539, the port of the term corpus fuzz,
// scripts/stdcorpus/termoracle): each `ID session HEX` line in, the hex of
// a session spec (width height bytes-per-read prompt-hex autocomplete
// input-hex ops, as termoracle writes it), and out `ID ANSWER`, the hex
// of golang.org/x/term v0.48.0's results over terminal_test.go's
// MockTerminal: each op's result joined by |, then ; and the bytes
// written in hex (termoracle's run, Copyright 2011 The Go Authors,
// BSD-style license, for the mock).
package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/term"
)

// mock is terminal_test.go's MockTerminal: reads give at most perRead
// bytes (all that fit when 0), io.EOF when the input is used up.
type mock struct {
	mu       sync.Mutex
	toSend   []byte
	perRead  int
	received []byte
}

func (c *mock) Read(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(data)
	if n == 0 {
		return 0, nil
	}
	if n > len(c.toSend) {
		n = len(c.toSend)
	}
	if n == 0 {
		return 0, io.EOF
	}
	if c.perRead > 0 && n > c.perRead {
		n = c.perRead
	}
	copy(data, c.toSend[:n])
	c.toSend = c.toSend[n:]
	return n, nil
}

func (c *mock) Write(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.received = append(c.received, data...)
	return len(data), nil
}

// complete is the sessions' autocomplete: Tab appends "!" at the cursor
// and moves past it; any other key is left to the editor.
func complete(line string, pos int, key rune) (string, int, bool) {
	if key != '\t' {
		return "", 0, false
	}
	return line[:pos] + "!" + line[pos:], pos + 1, true
}

type session struct {
	width, height, perRead int
	prompt                 string
	auto                   bool
	in                     []byte
	ops                    []string // R, P<hex prompt>, S<w>x<h>, W<hex>, B0, B1
}

func run(s session) string {
	c := &mock{toSend: s.in, perRead: s.perRead}
	t := term.NewTerminal(c, s.prompt)
	if s.auto {
		t.AutoCompleteCallback = complete
	}
	var res []string
	if s.width != 80 || s.height != 24 {
		if err := t.SetSize(s.width, s.height); err != nil {
			panic(err)
		}
	}
	for _, op := range s.ops {
		switch op[0] {
		case 'R':
			line, err := t.ReadLine()
			res = append(res, outcome(line, err))
		case 'P':
			p, _ := hex.DecodeString(op[1:])
			line, err := t.ReadPassword(string(p))
			res = append(res, outcome(line, err))
		case 'S':
			var w, h int
			fmt.Sscanf(op[1:], "%dx%d", &w, &h)
			if err := t.SetSize(w, h); err != nil {
				panic(err)
			}
			res = append(res, "s")
		case 'W':
			b, _ := hex.DecodeString(op[1:])
			if _, err := t.Write(b); err != nil {
				panic(err)
			}
			res = append(res, "w")
		case 'B':
			t.SetBracketedPasteMode(op[1] == '1')
			res = append(res, "b")
		}
	}
	return strings.Join(res, "|") + ";" + hex.EncodeToString(c.received)
}

// outcome is ok:<hex line>:<0 or 1 for pasted>, or eof.
func outcome(line string, err error) string {
	switch {
	case err == nil:
		return "ok:" + hex.EncodeToString([]byte(line)) + ":0"
	case errors.Is(err, term.ErrPasteIndicator):
		return "ok:" + hex.EncodeToString([]byte(line)) + ":1"
	case err == io.EOF:
		if line != "" {
			panic("a line with EOF")
		}
		return "eof"
	}
	panic(err)
}

func parse(spec string) (session, bool) {
	f := strings.Split(spec, " ")
	if len(f) != 7 {
		return session{}, false
	}
	var s session
	var e [3]error
	s.width, e[0] = strconv.Atoi(f[0])
	s.height, e[1] = strconv.Atoi(f[1])
	s.perRead, e[2] = strconv.Atoi(f[2])
	p, e3 := hex.DecodeString(f[3])
	in, e4 := hex.DecodeString(f[5])
	if e[0] != nil || e[1] != nil || e[2] != nil || e3 != nil || e4 != nil {
		return session{}, false
	}
	s.prompt, s.auto, s.in = string(p), f[4] == "true", in
	if f[6] != "" {
		s.ops = strings.Split(f[6], ",")
	}
	return s, true
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		ok := len(f) == 3 && f[1] == "session"
		var a string
		if ok {
			b, err := hex.DecodeString(f[2])
			var s session
			s, ok = parse(string(b))
			ok = ok && err == nil
			if ok {
				a = run(s)
			}
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "term: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
