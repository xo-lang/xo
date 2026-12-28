package main

import "testing"

func TestParseContentDisposition12612(t *testing.T) {
	cases := []struct {
		in   string
		name string
		file string
	}{
		// Seed 372 / 348 repro: duplicate RFC 2231 continuation parameter is ignored
		// by Go 1.26.12's internal/mediatype.ParseParams, so name="f" is preserved.
		{`form-data; name="f"; filename*0=a; filename*0=b`, "f", ""},
		{`form-data; name="f"; filename*0=a; filename*1=b`, "f", ""},
		{`form-data; name="foo"; filename="bar.txt"`, "foo", "bar.txt"},
		{`form-data; name="foo"; filename="fallback.txt"; filename*=UTF-8''bar-%c3%a4.txt`, "foo", "bar-ä.txt"},
		{`form-data; name="foo"; name="bar"`, "", ""},
		{`form-data; name="foo"; name="foo"`, "foo", ""},
		{`attachment; name="foo"; filename="bar.txt"`, "", "bar.txt"},
	}
	for _, tc := range cases {
		gotName, gotFile := parseContentDisposition(tc.in)
		if gotName != tc.name || gotFile != tc.file {
			t.Errorf("parseContentDisposition(%q) = (%q, %q), want (%q, %q)", tc.in, gotName, gotFile, tc.name, tc.file)
		}
	}
}
