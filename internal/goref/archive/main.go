// Command archive is std/archive's untar and unzip reference program
// (decision 0764 item 7): each `ID KIND HEX` line in, Go's answer out as
// `ID ANSWER`, the answer the hex of its text. KIND is untar or unzip and
// the input the archive's bytes; the answer is Go's archive/tar or
// archive/zip reader with std's entry rules (moved here from
// internal/stdtest/archiveref_test.go, std/rt's archive.go until the Go
// backend was removed, decision 0746 stage 4): a path that is empty,
// absolute, holds a zero byte or leaves the root through `..` is an
// error, as are entries that are not files, directories or links; a
// PAX global header is skipped. A symbolic or hard link entry has no
// data (std/archive returns its kind and link). unzip's max_size is std's default, 1 GiB.
//
// The answer is `ok ` and per entry `PATHHEX:MODE:ISDIR:MS:DATAHEX;`
// (MS the time in Unix milliseconds, rounded down), or `err archive: `
// and the error's text, as archive.ArchiveErr displays it.
package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"testing/fstest"
	"time"
	"unicode/utf8"
)

// entry is std/archive's Entry.
type entry struct {
	path     string
	data     []byte
	mode     int64
	isDir    bool
	modified int64 // ns since the Unix epoch
}

// text is s from outside as text: each byte that is not UTF-8 becomes
// U+FFFD (std/rt textOf, decision 0259).
func text(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			b.WriteString("�")
		} else {
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

// cleanPath checks an entry's path: relative, inside the archive's root,
// `/` separated; directories end without `/`.
func cleanPath(p string) (string, bool) {
	p = strings.ReplaceAll(p, "\\", "/")
	if p == "" || strings.Contains(p, "\x00") || strings.HasPrefix(p, "/") || len(p) >= 2 && p[1] == ':' {
		return "", false
	}
	clean := path.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, "../") || clean == "." {
		return "", false
	}
	return clean, true
}

func pathWhy(name string) string {
	if strings.Contains(name, "\x00") {
		return " contains a NUL byte"
	}
	return " leaves the archive"
}

func untar(data []byte) ([]entry, error) {
	r := tar.NewReader(strings.NewReader(string(data)))
	var out []entry
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("untar: " + err.Error())
		}
		// errors quote the name's bytes as Go does (\xNN for a byte outside
		// UTF-8), as std/archive's go_q does (decision 0259): the entry path
		// is text, the message quotes the archive's bytes. Task #2156 quoted
		// text() because parse_pax stored the text conversion; task #2257
		// fixed parse_pax and the zip name case (fuzz seed 402)
		p, ok := cleanPath(text(h.Name))
		if !ok {
			return nil, errors.New("untar: entry path " + strconv.Quote(h.Name) + pathWhy(h.Name))
		}
		e := entry{path: p, mode: h.Mode & 0o7777, modified: h.ModTime.UnixNano()}
		switch h.Typeflag {
		case tar.TypeDir:
			e.isDir = true
		case tar.TypeXGlobalHeader:
			// describes the archive, not an entry: skipped (std.md 18)
			continue
		case tar.TypeReg:
			b, err := io.ReadAll(r)
			if err != nil {
				return nil, errors.New("untar: " + err.Error())
			}
			e.data = b
		case tar.TypeSymlink, tar.TypeLink:
			// a link entry: no data (std's untar returns kind and link)
		default:
			return nil, errors.New("untar: entry " + strconv.Quote(h.Name) + " is not a file or a directory")
		}
		out = append(out, e)
	}
	return out, nil
}

func unzip(data []byte, max int64) ([]entry, error) {
	r, err := zip.NewReader(strings.NewReader(string(data)), int64(len(data)))
	if err != nil {
		return nil, errors.New("unzip: " + err.Error())
	}
	// the declared sizes bound what reading may hold, so check their sum
	var declared uint64
	for _, f := range r.File {
		declared += f.UncompressedSize64
		if declared > uint64(max) {
			return nil, errors.New("unzip: zip: files exceed max_size (" + strconv.FormatInt(max, 10) + " bytes)")
		}
	}
	var out []entry
	for _, f := range r.File {
		p, ok := cleanPath(text(f.Name))
		if !ok {
			return nil, errors.New("unzip: entry path " + strconv.Quote(f.Name) + pathWhy(f.Name))
		}
		m := f.Mode()
		e := entry{path: p, mode: int64(m.Perm()), modified: f.Modified.UnixNano()}
		switch {
		case m.IsDir():
			e.isDir = true
		case m.IsRegular():
			rc, err := f.Open()
			if err != nil {
				return nil, errors.New("unzip: " + err.Error())
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, errors.New("unzip: " + err.Error())
			}
			e.data = b
		default:
			return nil, errors.New("unzip: entry " + strconv.Quote(f.Name) + " is not a file or a directory")
		}
		out = append(out, e)
	}
	return out, nil
}

// renderEntries is the entry list as "path:size:dir" joined by ",", the
// part of an entry both std and go express.
func renderEntries(es []entry) string {
	var parts []string
	for _, e := range es {
		kind := "f"
		if e.isDir {
			kind = "d"
		}
		parts = append(parts, fmt.Sprintf("%s:%d:%s", e.path, len(e.data), kind))
	}
	return strings.Join(parts, ",")
}

// zipentries reads the archive with std's entry rules and renders it.
func zipentries(b []byte) string {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "err " + err.Error()
	}
	var es []entry
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return "err " + err.Error()
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return "err " + err.Error()
		}
		es = append(es, entry{path: strings.TrimSuffix(f.Name, "/"), data: data, isDir: f.FileInfo().IsDir()})
	}
	return renderEntries(es)
}

// ziptime is go's TestWriterTime archive: one entry whose time carries a
// -7h zone, byte for byte.
func ziptime() string {
	var buf bytes.Buffer
	h := &zip.FileHeader{Name: "test.txt", Modified: time.Date(2017, 10, 31, 21, 11, 57, 0, time.FixedZone("", -7*60*60))}
	w := zip.NewWriter(&buf)
	if _, err := w.CreateHeader(h); err != nil {
		return "err " + err.Error()
	}
	if err := w.Close(); err != nil {
		return "err " + err.Error()
	}
	// read the archive back and answer its entry's time, as std's reader
	// names it: the MS-DOS time and the extended timestamp round trip to
	// the same instant
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		return "err " + err.Error()
	}
	f := zr.File[0]
	return fmt.Sprintf("%s %d", f.Name, f.Modified.UnixNano())
}

// zipcopy writes two files, copies them into a second archive, and renders
// the copy, as go's TestWriterCopy does.
func zipcopy() string {
	var a bytes.Buffer
	w := zip.NewWriter(&a)
	for _, f := range []struct {
		name, data string
	}{{"a.txt", "hello"}, {"dir/b", "x"}} {
		fw, err := w.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Deflate})
		if err != nil {
			return "err " + err.Error()
		}
		if _, err := fw.Write([]byte(f.data)); err != nil {
			return "err " + err.Error()
		}
	}
	if err := w.Close(); err != nil {
		return "err " + err.Error()
	}
	ar, err := zip.NewReader(bytes.NewReader(a.Bytes()), int64(a.Len()))
	if err != nil {
		return "err " + err.Error()
	}
	var b bytes.Buffer
	bw := zip.NewWriter(&b)
	for _, f := range ar.File {
		if err := bw.Copy(f); err != nil {
			return "err " + err.Error()
		}
	}
	if err := bw.Close(); err != nil {
		return "err " + err.Error()
	}
	return zipentries(b.Bytes())
}

// zipoffset writes two files at a 9 byte offset and renders the archive as
// go's Reader sees it, as go's TestWriterOffset does.
func zipoffset() string {
	var buf bytes.Buffer
	buf.Write([]byte{1, 2, 3, 1, 2, 3, 1, 2, 3})
	w := zip.NewWriter(&buf)
	w.SetOffset(9)
	for _, f := range []struct {
		name, data string
	}{{"a.txt", "hello"}, {"b", "x"}} {
		fw, err := w.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Deflate})
		if err != nil {
			return "err " + err.Error()
		}
		if _, err := fw.Write([]byte(f.data)); err != nil {
			return "err " + err.Error()
		}
	}
	if err := w.Close(); err != nil {
		return "err " + err.Error()
	}
	return zipentries(buf.Bytes())
}

// ustarlong writes and rereads one entry whose path needs the USTAR prefix
// split, as go's TestUSTARLongName does.
func ustarlong() string {
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	h := &tar.Header{Name: strings.Repeat("d", 60) + "/" + strings.Repeat("e", 60) + "/file.txt", Mode: 0o644, Size: 1}
	if err := w.WriteHeader(h); err != nil {
		return "err " + err.Error()
	}
	if _, err := w.Write([]byte("x")); err != nil {
		return "err " + err.Error()
	}
	if err := w.Close(); err != nil {
		return "err " + err.Error()
	}
	tr := tar.NewReader(bytes.NewReader(buf.Bytes()))
	th, err := tr.Next()
	if err != nil {
		return "err " + err.Error()
	}
	return th.Name
}

// taraddfs writes a small tree with go's Writer.AddFS and renders it, as
// go's TestWriterAddFS does.
func taraddfs() string {
	tree := fstest.MapFS{
		"a.txt":   {Data: []byte("hello")},
		"d":       {Mode: fs.ModeDir | 0o755},
		"d/b.txt": {Data: []byte("x")},
	}
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	if err := w.AddFS(tree); err != nil {
		return "err " + err.Error()
	}
	if err := w.Close(); err != nil {
		return "err " + err.Error()
	}
	// untar with std's rules, rendered like renderEntries
	r := tar.NewReader(bytes.NewReader(buf.Bytes()))
	var es []entry
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "err " + err.Error()
		}
		data, err := io.ReadAll(r)
		if err != nil {
			return "err " + err.Error()
		}
		es = append(es, entry{path: strings.TrimSuffix(h.Name, "/"), data: data, isDir: h.Typeflag == tar.TypeDir})
	}
	return renderEntries(es)
}

// zipdirwrite writes to a directory entry, as go's TestWriterDir does: the
// empty write is fine and the second fails.
func zipdirwrite() string {
	w := zip.NewWriter(io.Discard)
	dw, err := w.Create("dir/")
	if err != nil {
		return "err " + err.Error()
	}
	if _, err := dw.Write(nil); err != nil {
		return "err " + err.Error()
	}
	if _, err := dw.Write([]byte("hello")); err == nil {
		return "no error"
	} else if strings.Contains(err.Error(), "write to directory") {
		return "write to directory"
	} else {
		return "err " + err.Error()
	}
}

// atoi is b as an int, 0 when it is not one.
func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// zipcomment writes an empty zip carrying the comment, as go's
// TestWriterComment does: "ok " and the comment read back, or "long" when
// the writer refuses it.
func zipcomment(comment string) string {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	if err := w.SetComment(comment); err != nil {
		return "long"
	}
	if err := w.Close(); err != nil {
		return "long"
	}
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		return "err"
	}
	if r.Comment != comment {
		return "err"
	}
	if strings.HasPrefix(comment, "aaaa") && len(comment) > 1000 {
		return fmt.Sprintf("ok len=%d", len(comment))
	}
	return "ok " + r.Comment
}

// zipflags writes one file with the name and comment, as go's
// TestWriterUTF8 does, and reads its header back: the flags, name and
// comment, separated by spaces.
func zipflags(in string) string {
	name, comment, _ := strings.Cut(in, "\x1f")
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	if _, err := w.Create(name); err != nil {
		return "err"
	}
	if err := w.SetComment(comment); err != nil {
		return "err"
	}
	if err := w.Close(); err != nil {
		return "err"
	}
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		return "err"
	}
	return fmt.Sprintf("%d %s %s", r.File[0].Flags, r.File[0].Name, r.Comment)
}

// trunc reads the archive one header at a time, as archive/tar's
// TestReadTruncation does: the count of headers read and the end class
// ("eof", "unexpected", "header", or "other: " and the error).
func trunc(data []byte) string {
	r := tar.NewReader(strings.NewReader(string(data)))
	n := 0
	for {
		h, err := r.Next()
		if err == io.EOF {
			return fmt.Sprintf("%d:eof", n)
		}
		if err != nil {
			switch err {
			case io.ErrUnexpectedEOF:
				return fmt.Sprintf("%d:unexpected", n)
			case tar.ErrHeader:
				return fmt.Sprintf("%d:header", n)
			}
			return fmt.Sprintf("%d:other: %v", n, err)
		}
		// std's entry rules (untar): a path outside the archive and an entry
		// that is not a file or a directory stop the archive; a global PAX
		// header is not an entry
		if _, ok := cleanPath(text(h.Name)); !ok {
			return fmt.Sprintf("%d:entry", n)
		}
		switch h.Typeflag {
		case tar.TypeXGlobalHeader:
			continue
		case tar.TypeDir, tar.TypeReg:
			n++
		default:
			return fmt.Sprintf("%d:entry", n)
		}
	}
}

func render(entries []entry, err error) string {
	if err != nil {
		return "err archive: " + err.Error()
	}
	var o strings.Builder
	o.WriteString("ok ")
	for _, e := range entries {
		ns := e.modified
		ms := ns / 1e6
		if ns%1e6 < 0 {
			ms--
		}
		fmt.Fprintf(&o, "%x:%d:%t:%d:%x;", e.path, e.mode, e.isDir, ms, string(e.data))
	}
	return o.String()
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
		var a string
		switch {
		case err != nil:
		case f[1] == "untar":
			a = render(untar(b))
		case f[1] == "unzip":
			a = render(unzip(b, 1<<30))
		case f[1] == "trunc":
			a = trunc(b)
		case f[1] == "zipcomment":
			a = zipcomment(string(b))
		case f[1] == "zipflags":
			a = zipflags(string(b))
		case f[1] == "zipcommentlen":
			a = zipcomment(strings.Repeat("a", atoi(string(b))))
		case f[1] == "ziptime":
			a = ziptime()
		case f[1] == "zipcopy":
			a = zipcopy()
		case f[1] == "zipoffset":
			a = zipoffset()
		case f[1] == "ustarlong":
			a = ustarlong()
		case f[1] == "taraddfs":
			a = taraddfs()
		case f[1] == "zipdirwrite":
			a = zipdirwrite()
		default:
			err = errors.New("kind")
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "archive: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
