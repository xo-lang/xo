// Command archive is std/archive's untar and unzip reference program
// (decision 0764 item 7): each `ID KIND HEX` line in, Go's answer out as
// `ID ANSWER`, the answer the hex of its text. KIND is untar or unzip and
// the input the archive's bytes; the answer is Go's archive/tar or
// archive/zip reader with std's entry rules (moved here from
// internal/stdtest/archiveref_test.go, std/rt's archive.go until the Go
// backend was removed, decision 0746 stage 4): a path that is empty,
// absolute, holds a zero byte or leaves the root through `..` is an
// error, and so is an entry that is not a file or a directory; a PAX
// global header is skipped. unzip's max_size is std's default, 1 GiB.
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
	"os"
	"path"
	"strconv"
	"strings"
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
