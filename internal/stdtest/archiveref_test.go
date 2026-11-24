package stdtest

// The archive fuzz's reference: std/archive's untar and unzip on Go's
// archive/tar and archive/zip, as std/rt's archive.go did them (moved
// here when the Go backend was removed, decision 0746 stage 4).

import (
	"archive/tar"
	"archive/zip"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

// afEntry is std/archive's Entry.
type afEntry struct {
	path     string
	data     []byte
	mode     int64
	isDir    bool
	modified int64 // ns since the Unix epoch
}

// afText is s from outside as text: each byte that is not UTF-8 becomes
// U+FFFD (std/rt textOf, decision 0259).
func afText(s string) string {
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

// afPath checks an entry's path: relative, inside the archive's root,
// `/` separated; directories end without `/`.
func afPath(p string) (string, bool) {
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

func afPathWhy(name string) string {
	if strings.Contains(name, "\x00") {
		return " contains a NUL byte"
	}
	return " leaves the archive"
}

// afUntar is archive.untar(data); the error is ArchiveErr's message.
func afUntar(data []byte) ([]afEntry, error) {
	r := tar.NewReader(strings.NewReader(string(data)))
	var out []afEntry
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("untar: " + err.Error())
		}
		p, ok := afPath(afText(h.Name))
		if !ok {
			return nil, errors.New("untar: entry path " + strconv.Quote(h.Name) + afPathWhy(h.Name))
		}
		e := afEntry{path: p, mode: h.Mode & 0o7777, modified: h.ModTime.UnixNano()}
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

// afUnzip is archive.unzip(data, max).
func afUnzip(data []byte, max int64) ([]afEntry, error) {
	if max < 0 {
		max = 0
	}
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
	var out []afEntry
	for _, f := range r.File {
		p, ok := afPath(afText(f.Name))
		if !ok {
			return nil, errors.New("unzip: entry path " + strconv.Quote(f.Name) + afPathWhy(f.Name))
		}
		m := f.Mode()
		e := afEntry{path: p, mode: int64(m.Perm()), modified: f.Modified.UnixNano()}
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
