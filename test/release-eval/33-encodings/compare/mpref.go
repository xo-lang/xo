package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"sort"
	"strings"
)

func mpHead(name, filename string, h textproto.MIMEHeader) string {
	var t strings.Builder
	t.WriteString("part " + q(lossy(name)) + " " + q(lossy(filename)) + "\n")
	m := map[string]string{}
	for k, vs := range h {
		if len(vs) > 0 {
			m[lossy(k)] = lossy(vs[0])
		}
	}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.WriteString("  " + q(k) + ": " + q(m[k]) + "\n")
	}
	return t.String()
}

type mpPart struct {
	name, filename string
	header         textproto.MIMEHeader
	data           []byte
}

func mpParse(body []byte, boundary string) ([]mpPart, error) {
	r := multipart.NewReader(bytes.NewReader(body), boundary)
	var ps []mpPart
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			return ps, nil
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(p)
		if err != nil {
			return nil, err
		}
		ps = append(ps, mpPart{p.FormName(), p.FileName(), p.Header, data})
	}
}

// mpWrite is Writer with SetBoundary: each part's headers (first values),
// and a Content-Disposition from name and filename when it has none
// (spec std.md 26, `write`)
func mpWrite(ps []mpPart, boundary string) []byte {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	w.SetBoundary(boundary)
	for _, p := range ps {
		h := textproto.MIMEHeader{}
		for k, vs := range p.header {
			h[lossy(k)] = []string{lossy(vs[0])}
		}
		if _, ok := h["Content-Disposition"]; !ok {
			if p.filename != "" {
				h.Set("Content-Disposition", multipart.FileContentDisposition(lossy(p.name), lossy(p.filename)))
				h.Set("Content-Type", "application/octet-stream")
			} else {
				h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"`, strings.NewReplacer("\\", "\\\\", `"`, "\\\"").Replace(lossy(p.name))))
			}
		}
		pw, _ := w.CreatePart(h)
		pw.Write(p.data)
	}
	w.Close()
	return b.Bytes()
}

func mpCase(o *out, in []byte) {
	at := bytes.IndexByte(in, 0)
	if at < 0 {
		at = 0
	}
	boundary := lossy(string(in[:at]))
	body := in
	if len(in) > 0 {
		body = in[at+1:]
	}
	ps, err := mpParse(body, boundary)
	dump := func() string {
		var t strings.Builder
		for _, p := range ps {
			t.WriteString(mpHead(p.name, p.filename, p.header))
			t.WriteString("  data " + qb(p.data) + "\n")
		}
		return t.String()
	}
	if o.on("MP") {
		if err != nil {
			o.bad("MP", err.Error())
		} else {
			o.ok("MP", dump())
			o.ok("MP.write", fmt.Sprintf("%x", mpWrite(ps, "b0und")))
		}
	}
	if o.on("MPR") {
		// the same parts, read through the streaming reader
		if err != nil {
			o.bad("MPR", err.Error())
		} else {
			o.ok("MPR", dump())
		}
	}
	if o.on("MPF") {
		f, err := multipart.NewReader(bytes.NewReader(body), boundary).ReadForm(32 << 20)
		if err != nil {
			o.bad("MPF", err.Error())
			return
		}
		var t strings.Builder
		var keys []string
		for k := range f.Value {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.WriteString("value " + q(lossy(k)))
			for _, v := range f.Value[k] {
				t.WriteString(" " + q(lossy(v)))
			}
			t.WriteString("\n")
		}
		keys = nil
		for k := range f.File {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.WriteString("file " + q(lossy(k)) + "\n")
			for _, fh := range f.File[k] {
				fr, err := fh.Open()
				if err != nil {
					o.bad("MPF", "open: "+err.Error())
					return
				}
				data, _ := io.ReadAll(fr)
				t.WriteString(mpHead(k, fh.Filename, fh.Header))
				t.WriteString("  data " + qb(data) + "\n")
			}
		}
		o.ok("MPF", t.String())
	}
}

var _ = errors.New
