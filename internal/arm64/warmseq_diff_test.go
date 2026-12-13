package arm64

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"debug/elf"
	"debug/macho"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// warmDiff says where two builds of one program differ: the first
// differing offset, the sizes and the section that holds the offset (ELF
// or Mach-O), for TestWarmBuildSequence's "differs from its cold build"
// (task #471, 2026-11-20: one gate in about 130 failed that way on
// derive_skip and the test kept nothing to look at).
func warmDiff(warm, cold []byte) string {
	n := min(len(warm), len(cold))
	off := n
	for i := 0; i < n; i++ {
		if warm[i] != cold[i] {
			off = i
			break
		}
	}
	s := fmt.Sprintf("first difference at offset %#x (sizes %d warm, %d cold)", off, len(warm), len(cold))
	if sec := sectionAt(cold, off); sec != "" {
		s += " in " + sec
	}
	if sym := symbolAt(cold, off); sym != "" {
		s += " at " + sym
	}
	return s
}

// symbolAt names the symbol that holds bin's file offset off, as
// NAME+0xDELTA (the nearest symbol at or below its address in the same
// section), "" when there is none: which function or datum differs, for
// a difference whose binaries were not kept (task #476).
func symbolAt(bin []byte, off int) string {
	o := uint64(off)
	if f, err := elf.NewFile(bytes.NewReader(bin)); err == nil {
		syms, _ := f.Symbols()
		for i, s := range f.Sections {
			if s.Type == elf.SHT_NOBITS || o < s.Offset || o >= s.Offset+s.FileSize {
				continue
			}
			addr := s.Addr + (o - s.Offset)
			best := -1
			for j, y := range syms {
				if int(y.Section) == i && y.Name != "" && y.Value <= addr && (best < 0 || y.Value > syms[best].Value) {
					best = j
				}
			}
			if best >= 0 {
				return fmt.Sprintf("%s+%#x", syms[best].Name, addr-syms[best].Value)
			}
			return ""
		}
		return ""
	}
	if f, err := macho.NewFile(bytes.NewReader(bin)); err == nil && f.Symtab != nil {
		for i, s := range f.Sections {
			if o < uint64(s.Offset) || o >= uint64(s.Offset)+s.Size {
				continue
			}
			addr := s.Addr + (o - uint64(s.Offset))
			best := -1
			for j, y := range f.Symtab.Syms {
				if int(y.Sect) == i+1 && y.Name != "" && y.Value <= addr && (best < 0 || y.Value > f.Symtab.Syms[best].Value) {
					best = j
				}
			}
			if best >= 0 {
				y := f.Symtab.Syms[best]
				return fmt.Sprintf("%s+%#x", y.Name, addr-y.Value)
			}
			return ""
		}
	}
	return ""
}

// sectionAt names the section of bin's file offset off, "" when bin is
// not an ELF or Mach-O file or no section holds it.
func sectionAt(bin []byte, off int) string {
	o := uint64(off)
	if f, err := elf.NewFile(bytes.NewReader(bin)); err == nil {
		for _, s := range f.Sections {
			if s.Type != elf.SHT_NOBITS && o >= s.Offset && o < s.Offset+s.FileSize {
				return s.Name
			}
		}
		return ""
	}
	if f, err := macho.NewFile(bytes.NewReader(bin)); err == nil {
		for _, s := range f.Sections {
			if o >= uint64(s.Offset) && o < uint64(s.Offset)+s.Size {
				return s.Seg + "," + s.Name
			}
		}
	}
	return ""
}

// keepWarmDiff copies both builds to $XO_WARMSEQ_KEEP/NAME (scripts/gate.sh
// sets it to the step's logs), so a rare difference can be disassembled
// after the test removed its work directory; "" when unset or on error.
func keepWarmDiff(name string, warm, cold []byte) string {
	k := os.Getenv("XO_WARMSEQ_KEEP")
	if k == "" {
		return ""
	}
	d := filepath.Join(k, name)
	if os.MkdirAll(d, 0o755) != nil || os.WriteFile(filepath.Join(d, "warm"), warm, 0o755) != nil || os.WriteFile(filepath.Join(d, "cold"), cold, 0o755) != nil {
		return ""
	}
	return "; both kept in " + d
}

// keepWarmCache keeps the shared cache dir as NAME.tar.gz under
// $XO_WARMSEQ_KEEP, once per *once (task #1992: GitHub runners hit a
// cached build that differs from the cache-off one, deterministically
// from what the cache held, which the offload hosts never reproduced;
// the cache lets `XO_BACKEND_CACHE_DIR` rebuilds bisect its layers).
func keepWarmCache(once *sync.Once, name, dir string) string {
	k := os.Getenv("XO_WARMSEQ_KEEP")
	if k == "" {
		return ""
	}
	msg := ""
	once.Do(func() {
		out := filepath.Join(k, name+".tar.gz")
		if err := tarDir(dir, out); err != nil {
			msg = "; the cache was not kept: " + err.Error()
			return
		}
		msg = "; the shared cache kept in " + out
	})
	return msg
}

// tarDir writes dir's regular files into a gzipped tar at out, with paths
// relative to dir; a file that goes away while it walks is skipped.
func tarDir(dir, out string) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(f)
	tw := tar.NewWriter(zw)
	werr := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if err := tw.WriteHeader(&tar.Header{Name: filepath.ToSlash(rel), Mode: 0o644, Size: int64(len(b))}); err != nil {
			return err
		}
		_, err = tw.Write(b)
		return err
	})
	for _, c := range []io.Closer{tw, zw, f} {
		if err := c.Close(); err != nil && werr == nil {
			werr = err
		}
	}
	return werr
}

// firstDiffFunc is the Xo name (XO_DUMP_FN's) of the lowest addressed
// function symbol whose size or bytes differ between two ELF binaries
// with the same symbols, "" when none does or they are not ELF.
func firstDiffFunc(a, b []byte) string {
	fa, err := elf.NewFile(bytes.NewReader(a))
	if err != nil {
		return ""
	}
	fb, err := elf.NewFile(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	sa, err := fa.Symbols()
	if err != nil {
		return ""
	}
	sb, err := fb.Symbols()
	if err != nil {
		return ""
	}
	byName := map[string]elf.Symbol{}
	for _, s := range sb {
		byName[s.Name] = s
	}
	text := func(f *elf.File, s elf.Symbol) []byte {
		sec := f.Section(".text")
		if sec == nil || s.Value < sec.Addr || s.Value+s.Size > sec.Addr+sec.Size {
			return nil
		}
		d, err := sec.Data()
		if err != nil {
			return nil
		}
		return d[s.Value-sec.Addr : s.Value-sec.Addr+s.Size]
	}
	best, bestAddr := "", uint64(0)
	for _, s := range sa {
		if elf.ST_TYPE(s.Info) != elf.STT_FUNC || !strings.HasPrefix(s.Name, "xo_f_") {
			continue
		}
		o, ok := byName[s.Name]
		if !ok {
			continue
		}
		if s.Size == o.Size && bytes.Equal(maskBranches(text(fa, s)), maskBranches(text(fb, o))) {
			continue
		}
		if best == "" || s.Value < bestAddr {
			best, bestAddr = s.Name, s.Value
		}
	}
	return xoName(best)
}

// maskBranches clears the immediate fields of arm64 instructions that
// hold pc-relative or absolute addresses (b, bl, adrp, add's low 12 bits
// after adrp, ldr literal), so a function moved by an earlier one's size
// compares equal to itself.
func maskBranches(code []byte) []byte {
	out := append([]byte(nil), code...)
	for i := 0; i+4 <= len(out); i += 4 {
		w := uint32(out[i]) | uint32(out[i+1])<<8 | uint32(out[i+2])<<16 | uint32(out[i+3])<<24
		switch {
		case w&0x7c000000 == 0x14000000: // b, bl
			w &^= 0x03ffffff
		case w&0x9f000000 == 0x90000000: // adrp
			w &^= 0x60ffffe0
		case w&0xff800000 == 0x91000000: // add (immediate), 64-bit
			w &^= 0x003ffc00
		case w&0xff000000 == 0x54000000, w&0x7e000000 == 0x34000000: // b.cond, cbz/cbnz
			w &^= 0x00ffffe0
		case w&0x7e000000 == 0x36000000: // tbz/tbnz
			w &^= 0x0007ffe0
		}
		out[i], out[i+1], out[i+2], out[i+3] = byte(w), byte(w>>8), byte(w>>16), byte(w>>24)
	}
	return out
}

// xoName undoes the symbol mangling of a function (xo_f_ then the name
// with "_XX" a byte in hex and "__" an underscore): xo_f_sql_2edate__time
// is sql.date_time.
func xoName(sym string) string {
	s, ok := strings.CutPrefix(sym, "xo_f_")
	if !ok {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '_' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 < len(s) && s[i+1] == '_' {
			b.WriteByte('_')
			i++
			continue
		}
		if i+2 < len(s) {
			var v byte
			if _, err := fmt.Sscanf(s[i+1:i+3], "%02x", &v); err == nil {
				b.WriteByte(v)
				i += 2
				continue
			}
		}
		b.WriteByte('_')
	}
	return b.String()
}

func TestXoName(t *testing.T) {
	for sym, want := range map[string]string{
		"xo_f_sql_2edate__time":            "sql.date_time",
		"xo_f_sql_2edecode__all_5bUser_5d": "sql.decode_all[User]",
		"xo_f_num_2eappend__int":           "num.append_int",
		"rt_x":                             "",
	} {
		if got := xoName(sym); got != want {
			t.Errorf("xoName(%q) = %q, want %q", sym, got, want)
		}
	}
}

func TestKeepWarmCache(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "fe", "ab"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "fe", "ab", "entry"), []byte("body"), 0o644); err != nil {
		t.Fatal(err)
	}
	keep := t.TempDir()
	t.Setenv("XO_WARMSEQ_KEEP", keep)
	var once sync.Once
	if m := keepWarmCache(&once, "c", src); !strings.Contains(m, "kept in") {
		t.Fatalf("first keep: %q", m)
	}
	if m := keepWarmCache(&once, "c", src); m != "" {
		t.Errorf("second keep: %q, want nothing (once)", m)
	}
	f, err := os.Open(filepath.Join(keep, "c.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	h, err := tar.NewReader(zr).Next()
	if err != nil || h.Name != "fe/ab/entry" || h.Size != 4 {
		t.Errorf("tar's first file: %+v %v", h, err)
	}
}

func TestWarmDiff(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cold, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	// the test binary's own text section: one byte changed inside it
	name, off := "", 0
	if f, err := elf.NewFile(bytes.NewReader(cold)); err == nil {
		s := f.Section(".text")
		name, off = ".text", int(s.Offset+s.FileSize/2)
	} else if f, err := macho.NewFile(bytes.NewReader(cold)); err == nil {
		s := f.Section("__text")
		name, off = "__TEXT,__text", int(uint64(s.Offset)+s.Size/2)
	} else {
		t.Skip("the test binary is neither ELF nor Mach-O")
	}
	warm := append([]byte(nil), cold...)
	warm[off] ^= 0xff
	want := fmt.Sprintf("first difference at offset %#x (sizes %d warm, %d cold) in %s", off, len(warm), len(cold), name)
	if got := warmDiff(warm, cold); got != want {
		t.Errorf("warmDiff = %q, want %q", got, want)
	}
	// a longer warm build that matches the cold one up to its end
	if got, want := warmDiff(append(cold[:16:16], 1), cold[:16]), "first difference at offset 0x10 (sizes 17 warm, 16 cold)"; got != want {
		t.Errorf("warmDiff = %q, want %q", got, want)
	}
	t.Setenv("XO_WARMSEQ_KEEP", t.TempDir())
	if got := keepWarmDiff("p", warm[:8], cold[:8]); got == "" {
		t.Error("keepWarmDiff kept nothing")
	} else if b, err := os.ReadFile(filepath.Join(os.Getenv("XO_WARMSEQ_KEEP"), "p", "warm")); err != nil || !bytes.Equal(b, warm[:8]) {
		t.Errorf("kept warm = %v, %v", b, err)
	}
}

// TestSymbolAt: symbolAt names the function at a file offset of a small
// Go program built here (ELF on linux, Mach-O on darwin; the test binary
// itself has no symbol table, since go test links with -s), 4 bytes into
// it.
func TestSymbolAt(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go tool")
	}
	dir := t.TempDir()
	src := "package main\n\n//go:noinline\nfunc symbolTarget(n int) int { return n*7 + 1 }\n\nfunc main() { println(symbolTarget(3)) }\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "p")
	cmd := exec.Command(gobin, "build", "-o", exe, "main.go")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GO111MODULE=off", "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	bin, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	// debug/macho names it without nm's leading underscore
	const want = "main.symbolTarget"
	off, name := -1, ""
	if f, err := elf.NewFile(bytes.NewReader(bin)); err == nil {
		syms, _ := f.Symbols()
		for _, y := range syms {
			if y.Name == want && int(y.Section) < len(f.Sections) {
				s := f.Sections[y.Section]
				off, name = int(s.Offset+(y.Value-s.Addr))+4, y.Name
				break
			}
		}
	} else if f, err := macho.NewFile(bytes.NewReader(bin)); err == nil && f.Symtab != nil {
		for _, y := range f.Symtab.Syms {
			if (y.Name == want || y.Name == "_"+want) && y.Sect > 0 && int(y.Sect) <= len(f.Sections) {
				s := f.Sections[y.Sect-1]
				off, name = int(uint64(s.Offset)+(y.Value-s.Addr))+4, y.Name
				break
			}
		}
	}
	if off < 0 {
		t.Fatalf("no %s symbol in %s", want, exe)
	}
	if got := symbolAt(bin, off); got != name+"+0x4" {
		t.Errorf("symbolAt(%#x) = %q, want %q", off, got, name+"+0x4")
	}
	if got := symbolAt([]byte("not a binary"), 3); got != "" {
		t.Errorf("symbolAt(not a binary) = %q, want empty", got)
	}
}
