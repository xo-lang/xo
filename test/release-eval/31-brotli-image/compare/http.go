package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/andybalholm/brotli"
)

// The bodies main.xo's `serve` sends (the same formulas there).
func httpText() []byte {
	var b bytes.Buffer
	for i := 0; i < 3000; i++ {
		fmt.Fprintf(&b, "line %d: the quick brown fox jumps over the lazy dog\n", i)
	}
	return b.Bytes()
}

// httpCheck: std/http's encoded_responses with std/brotli's responses()
// inside gzip_responses (spec 4.x, 87), seen by Go's client with its own
// Accept-Encoding (Go's transport adds none then and decodes nothing).
func httpCheck(base string) int {
	fails := 0
	t := func(name string, ok bool, got string) {
		if ok {
			fmt.Printf("PASS  http: %s\n", name)
		} else {
			fails++
			fmt.Printf("FAIL  http: %s: %.400s\n", name, got)
		}
	}
	cl := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	get := func(path, ae string) (*http.Response, []byte, error) {
		req, _ := http.NewRequest("GET", base+path, nil)
		if ae != "" {
			req.Header.Set("Accept-Encoding", ae)
		}
		resp, err := cl.Do(req)
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		return resp, b, err
	}
	unbrB := func(b []byte) []byte {
		out, err := io.ReadAll(brotli.NewReader(bytes.NewReader(b)))
		if err != nil {
			return []byte("brotli error: " + err.Error())
		}
		return out
	}
	gunz := func(b []byte) []byte {
		zr, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			return []byte("gzip error: " + err.Error())
		}
		out, err := io.ReadAll(zr)
		if err != nil {
			return []byte("gzip error: " + err.Error())
		}
		return out
	}
	text := httpText()
	want5 := brEncode(text, 5, 0)
	for _, c := range []struct {
		ae, enc string
	}{
		{"br", "br"}, {"gzip, deflate, br", "br"}, {"gzip", "gzip"}, {"br;q=0, gzip", "gzip"},
		{"*", "br"}, {"identity", ""}, {"", ""}, {"br;q=0, gzip;q=0", ""}, {"deflate", ""},
	} {
		resp, b, err := get("/text", c.ae)
		if err != nil {
			t("Accept-Encoding "+c.ae, false, err.Error())
			continue
		}
		ce := resp.Header.Get("Content-Encoding")
		body := b
		switch ce {
		case "br":
			body = unbrB(b)
		case "gzip":
			body = gunz(b)
		}
		vary := strings.Join(resp.Header.Values("Vary"), ",")
		ok := ce == c.enc && bytes.Equal(body, text) && strings.Contains(vary, "Accept-Encoding")
		if cl := resp.Header.Get("Content-Length"); c.enc != "" && cl != "" {
			// the original length is dropped; one for the encoded body is fine
			ok = ok && cl == fmt.Sprint(len(b))
		}
		t(fmt.Sprintf("/text with Accept-Encoding %q is %q", c.ae, c.enc), ok,
			fmt.Sprintf("Content-Encoding %q, Vary %q, Content-Length %q, body %d bytes decoding to %d (want %d)", ce, vary, resp.Header.Get("Content-Length"), len(b), len(body), len(text)))
		if c.ae == "br" {
			t("/text br body is encode(body, 5) byte for byte (andybalholm quality 5)", bytes.Equal(b, want5), fmt.Sprintf("%d bytes %s, want %d %s", len(b), sh(b), len(want5), sh(want5)))
		}
	}
	for _, c := range []struct{ path, why string }{{"/small", "under min_size"}, {"/png", "image/png"}, {"/encoded", "own Content-Encoding"}} {
		resp, b, err := get(c.path, "br")
		if err != nil {
			t(c.path+" passed through", false, err.Error())
			continue
		}
		ce := resp.Header.Get("Content-Encoding")
		want := ""
		if c.path == "/encoded" {
			want = "x-custom"
		}
		t(fmt.Sprintf("%s (%s) passed through unencoded", c.path, c.why), ce == want && len(b) > 0, fmt.Sprintf("Content-Encoding %q, %d bytes", ce, len(b)))
	}
	resp, b, err := get("/etag", "br")
	if err == nil {
		t("a strong ETag is made weak", resp.Header.Get("ETag") == `W/"v1"` && resp.Header.Get("Content-Encoding") == "br" && bytes.Equal(unbrB(b), text),
			fmt.Sprintf("ETag %q, Content-Encoding %q", resp.Header.Get("ETag"), resp.Header.Get("Content-Encoding")))
	} else {
		t("a strong ETag is made weak", false, err.Error())
	}
	resp, b, err = get("/notype", "br")
	if err == nil {
		t("a body without Content-Type gets the sniffed type", resp.Header.Get("Content-Encoding") == "br" && strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") && bytes.HasPrefix(unbrB(b), []byte("<html>")),
			fmt.Sprintf("Content-Encoding %q, Content-Type %q", resp.Header.Get("Content-Encoding"), resp.Header.Get("Content-Type")))
	} else {
		t("a body without Content-Type gets the sniffed type", false, err.Error())
	}
	// a streamed body: the part before the handler's flush decodes before
	// the handler goes on (it waits 600 ms)
	req, _ := http.NewRequest("GET", base+"/stream", nil)
	req.Header.Set("Accept-Encoding", "br")
	start := time.Now()
	sresp, err := cl.Do(req)
	if err != nil {
		t("streamed br response", false, err.Error())
		return fails
	}
	defer sresp.Body.Close()
	br := brotli.NewReader(sresp.Body)
	first := make([]byte, 5000)
	_, err = io.ReadFull(br, first)
	early := time.Since(start)
	rest, err2 := io.ReadAll(br)
	total := time.Since(start)
	all := append(first, rest...)
	want := append(bytes.Repeat([]byte("part one. "), 500), bytes.Repeat([]byte("part two! "), 500)...)
	t("streamed br response: Content-Encoding br and the whole body", sresp.Header.Get("Content-Encoding") == "br" && err == nil && err2 == nil && bytes.Equal(all, want),
		fmt.Sprintf("Content-Encoding %q, err %v %v, %d bytes", sresp.Header.Get("Content-Encoding"), err, err2, len(all)))
	t("streamed br response: the flushed part arrives before the rest is written", early < 450*time.Millisecond && total >= 550*time.Millisecond,
		fmt.Sprintf("first 5000 bytes after %v, all after %v", early, total))
	return fails
}
