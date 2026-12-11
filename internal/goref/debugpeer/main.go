// Command debugpeer is Go's side of std/debug's interop evidence (decision
// 0769 item 1, task #1933): Go's debug/elf and debug/dwarf reading the
// binary whose std/debug server served a profile, against the locations
// the program symbolized itself (the XORAW1 container's table, decision
// 0240). Every location's outermost frame must name, for its pc, the
// function (debug/dwarf's subprogram, else debug/elf's symbol table) and
// file:line (the DWARF line table at pc-1, as the Xo symbolizer reads it)
// that these readers give. A location holding inlined frames is checked
// by function only: the profile's outer file:line is then the inline
// call site, not the pc's line.
//
//	debugpeer check URL BINARY PID [SECONDS]
//
// asks PID's server at URL for a CPU profile of SECONDS (2 by default),
// then checks it. The pid is read for /proc/PID/maps: a position
// independent binary's pcs are runtime addresses, and its load bias is
// its first mapping's start minus that segment's file offset. Prints
// `ok LOCATIONS FRAMES`, or `FAIL WHY` and exits 1.
package main

import (
	"debug/dwarf"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type frame struct {
	name int
	line uint64
	file string
}

type table struct {
	locs   []uint64
	frames [][]frame
	names  []string
}

type reader struct {
	b   []byte
	at  int
	bad bool
}

func (r *reader) word() uint64 {
	if r.bad || r.at+8 > len(r.b) {
		r.bad = true
		return 0
	}
	v := binary.LittleEndian.Uint64(r.b[r.at:])
	r.at += 8
	return v
}

func (r *reader) text() string {
	n := r.word()
	if r.bad || uint64(r.at)+n > uint64(len(r.b)) {
		r.bad = true
		return ""
	}
	s := string(r.b[r.at : r.at+int(n)])
	r.at += int(n)
	return s
}

// parseProfile finds the CPU section (type 16) and reads its table: the
// header's kind word is 2, sections start at 64, each with a type, a
// length, then its payload (all little endian 64 bit words).
func parseProfile(b []byte) (*table, error) {
	if len(b) < 64 || string(b[:6]) != "XORAW1" {
		return nil, fmt.Errorf("not an xo raw file (no XORAW1 header)")
	}
	if binary.LittleEndian.Uint64(b[8:])&0xffffffff != 2 {
		return nil, fmt.Errorf("not a profile (kind %d)", binary.LittleEndian.Uint64(b[8:])&0xffffffff)
	}
	for at := 64; at+16 <= len(b); {
		typ := binary.LittleEndian.Uint64(b[at:])
		n := binary.LittleEndian.Uint64(b[at+8:])
		if at+16+int(n) > len(b) {
			return nil, fmt.Errorf("a section runs past the end of the file")
		}
		payload := b[at+16 : at+16+int(n)]
		at += 16 + int(n)
		if typ != 16 {
			continue
		}
		r := &reader{b: payload}
		r.word() // hz
		r.word() // period
		r.word() // duration
		r.word() // lost
		ns := r.word()
		for i := uint64(0); i < ns && !r.bad; i++ {
			d := r.word()
			for j := uint64(0); j < d && !r.bad; j++ {
				r.word()
			}
		}
		var t table
		nl := r.word()
		for i := uint64(0); i < nl && !r.bad; i++ {
			t.locs = append(t.locs, r.word())
			nf := r.word()
			var fs []frame
			for j := uint64(0); j < nf && !r.bad; j++ {
				f := frame{name: int(r.word()), line: r.word()}
				f.file = r.text()
				fs = append(fs, f)
			}
			t.frames = append(t.frames, fs)
		}
		nn := r.word()
		for i := uint64(0); i < nn && !r.bad; i++ {
			t.names = append(t.names, r.text())
		}
		if r.bad {
			return nil, fmt.Errorf("a truncated CPU profile section")
		}
		return &t, nil
	}
	return nil, fmt.Errorf("no CPU section")
}

type region struct {
	low, high uint64
	name      string
}

// bias reads /proc/PID/maps for the first mapping of binary: its start
// minus its file offset, added to a position independent binary's vaddr.
func bias(pid int, binary string) (uint64, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/maps", pid))
	if err != nil {
		return 0, err
	}
	want, err := filepath.Abs(binary)
	if err != nil {
		return 0, err
	}
	var best uint64
	found := false
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		path := strings.Join(f[5:], " ")
		path = strings.TrimSuffix(path, " (deleted)")
		if path != want {
			continue
		}
		var start, off uint64
		if _, err := fmt.Sscanf(f[0], "%x-%x", &start, new(uint64)); err != nil {
			continue
		}
		if _, err := fmt.Sscanf(f[2], "%x", &off); err != nil {
			continue
		}
		v := start - off
		if !found || v < best {
			best = v
			found = true
		}
	}
	if !found {
		return 0, fmt.Errorf("%s is not mapped in pid %d", want, pid)
	}
	return best, nil
}

func main() {
	if len(os.Args) < 5 || os.Args[1] != "check" {
		fmt.Println("usage: debugpeer check URL BINARY PID [SECONDS]")
		os.Exit(2)
	}
	url, binary := os.Args[2], os.Args[3]
	pid, err := strconv.Atoi(os.Args[4])
	if err != nil {
		fmt.Println("FAIL pid:", err)
		os.Exit(2)
	}
	secs := 2
	if len(os.Args) > 5 {
		if secs, err = strconv.Atoi(os.Args[5]); err != nil {
			fmt.Println("FAIL seconds:", err)
			os.Exit(2)
		}
	}
	if err := check(url, binary, pid, secs); err != nil {
		fmt.Println("FAIL", err)
		os.Exit(1)
	}
}

func check(url, binary string, pid, secs int) error {
	c := &http.Client{Timeout: time.Duration(secs+30) * time.Second}
	resp, err := c.Get(fmt.Sprintf("%s/profile?seconds=%d", strings.TrimSuffix(url, "/"), secs))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != 200 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return fmt.Errorf("profile: status %d: %s", resp.StatusCode, msg)
	}
	t, err := parseProfile(body)
	if err != nil {
		return err
	}
	ef, err := elf.Open(binary)
	if err != nil {
		return err
	}
	// An ET_EXEC binary's pcs are already its vaddrs; a position
	// independent one's are its vaddrs plus the load bias.
	var base uint64
	if ef.Type != elf.ET_EXEC {
		if base, err = bias(pid, binary); err != nil {
			return err
		}
	}
	defer ef.Close()
	d, err := ef.DWARF()
	if err != nil {
		return err
	}
	var sub []region
	var cus []*dwarf.Entry
	dr := d.Reader()
	for {
		e, err := dr.Next()
		if err != nil {
			return err
		}
		if e == nil {
			break
		}
		if e.Tag == dwarf.TagCompileUnit {
			cus = append(cus, e)
			continue
		}
		if e.Tag != dwarf.TagSubprogram {
			continue
		}
		name, _ := e.Val(dwarf.AttrName).(string)
		rngs, err := d.Ranges(e)
		if err != nil {
			continue
		}
		for _, r := range rngs {
			if r[1] > r[0] {
				sub = append(sub, region{low: r[0], high: r[1], name: name})
			}
		}
	}
	sort.Slice(sub, func(i, j int) bool { return sub[i].low < sub[j].low })
	syms, _ := ef.Symbols()
	sort.Slice(syms, func(i, j int) bool { return syms[i].Value < syms[j].Value })
	// Go's debug/dwarf panics on LineReader(nil) for this binary (a nil
	// entry in its first unit), so each unit gets its own reader, kept
	// with the unit's ranges: a pc's line entry comes from its unit.
	type lunit struct {
		rngs [][2]uint64
		lr   *dwarf.LineReader
	}
	var lines []lunit
	for _, cu := range cus {
		rngs, err := d.Ranges(cu)
		if err != nil || len(rngs) == 0 {
			continue
		}
		if lr := lineReader(d, cu); lr != nil {
			lines = append(lines, lunit{rngs: rngs, lr: lr})
		}
	}

	subAt := func(pc uint64) string {
		i := sort.Search(len(sub), func(i int) bool { return sub[i].low > pc })
		for ; i > 0; i-- {
			if sub[i-1].low <= pc && pc < sub[i-1].high {
				return sub[i-1].name
			}
			if sub[i-1].low+0x100000 < pc {
				break
			}
		}
		return ""
	}
	symAt := func(pc uint64) string {
		i := sort.Search(len(syms), func(i int) bool { return syms[i].Value > pc })
		for ; i > 0; i-- {
			s := syms[i-1]
			if s.Value <= pc && (s.Size == 0 || pc < s.Value+s.Size) && elf.ST_TYPE(s.Info) == elf.STT_FUNC {
				return s.Name
			}
			if s.Value+0x100000 < pc {
				break
			}
		}
		return ""
	}
	nameAt := func(pc uint64) string {
		if n := subAt(pc); n != "" {
			return n
		}
		return symAt(pc)
	}
	lineAt := func(pc uint64) (string, uint64, bool) {
		for _, u := range lines {
			for _, r := range u.rngs {
				if r[0] <= pc && pc < r[1] {
					var e dwarf.LineEntry
					if err := u.lr.SeekPC(pc-1, &e); err != nil {
						return "", 0, false
					}
					return filepath.Base(e.File.Name), uint64(e.Line), true
				}
			}
		}
		return "", 0, false
	}

	var locs, frames, bad int
	var problems []string
	for i, pc := range t.locs {
		v := pc - base
		fs := t.frames[i]
		if len(fs) == 0 {
			continue
		}
		outer := fs[len(fs)-1]
		if outer.name >= len(t.names) {
			return fmt.Errorf("location %d: name index %d of %d", i, outer.name, len(t.names))
		}
		want := t.names[outer.name]
		locs++
		frames++
		got := demangle(nameAt(v))
		if got == "xo_entry" {
			// the profile's table names the entry main (prof.xo's resolve)
			got = "main"
		}
		if got != want {
			bad++
			if len(problems) < 5 {
				problems = append(problems, fmt.Sprintf("loc %d pc %#x: debug/dwarf names %q, the profile %q", i, v, got, want))
			}
			continue
		}
		if len(fs) > 1 || outer.line == 0 {
			// the profile's outer file:line is the inline call site, or
			// unknown: only the function is checked here
			continue
		}
		f, l, ok := lineAt(v)
		if !ok {
			bad++
			if len(problems) < 5 {
				problems = append(problems, fmt.Sprintf("loc %d pc %#x (%s): no DWARF line", i, v, want))
			}
			continue
		}
		wf := filepath.Base(outer.file)
		if f != wf || l != outer.line {
			bad++
			if len(problems) < 5 {
				problems = append(problems, fmt.Sprintf("loc %d pc %#x (%s): debug/dwarf %s:%d, the profile %s:%d", i, v, want, f, l, wf, outer.line))
			}
		}
	}
	if locs == 0 {
		return fmt.Errorf("the profile has no locations")
	}
	if bad != 0 {
		return fmt.Errorf("%d of %d locations differ from debug/elf and debug/dwarf: %s", bad, locs, strings.Join(problems, "; "))
	}
	fmt.Printf("ok %d %d\n", locs, frames)
	return nil
}

// lineReader is d.LineReader(cu), None for a unit Go's reader cannot
// read: a panic there is a fact about the reader, not the profile.
func lineReader(d *dwarf.Data, cu *dwarf.Entry) (lr *dwarf.LineReader) {
	defer func() {
		if recover() != nil {
			lr = nil
		}
	}()
	lr, _ = d.LineReader(cu)
	return lr
}

func hexv(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	}
	return -1
}

// demangle is prof.xo's demangle: the profile's table holds the names the
// runtime gives, which are its symbols' mangled xo_f_ names decoded.
func demangle(s string) string {
	if strings.HasPrefix(s, "x.") {
		return s[2:]
	}
	if strings.HasPrefix(s, "xo_x_") {
		return s[5:]
	}
	if !strings.HasPrefix(s, "xo_f_") {
		return s
	}
	var b strings.Builder
	for i := 5; i < len(s); {
		c := s[i]
		if c == '_' && i+1 < len(s) && s[i+1] == '_' {
			b.WriteByte('_')
			i += 2
		} else if c == '_' && i+2 < len(s) && hexv(s[i+1]) >= 0 && hexv(s[i+2]) >= 0 {
			b.WriteByte(byte(16*hexv(s[i+1]) + hexv(s[i+2])))
			i += 3
		} else {
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}
