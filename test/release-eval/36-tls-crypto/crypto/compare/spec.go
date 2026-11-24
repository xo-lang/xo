package main

import (
	"strings"
	"unicode/utf8"
)

// knownDiff names a difference the spec documents (the reason is the
// section), or a filed bug by a stable pattern; "" for any other.
func knownDiff(kind string, args []string, want, got string) string {
	switch kind {
	case "ECK":
		// see bugs/b104-ecdsa-raw-private-key-overflow-text: natively a
		// scalar above the order is "ecdsa: invalid public key encoding"
		// (Go: "input overflows the modulus")
		if want == "E input overflows the modulus" && got == "E ecdsa: invalid public key encoding" {
			return "bugs/b104-ecdsa-raw-private-key-overflow-text"
		}
	case "PU":
		// spec 57 (std/otp Key): "The text fields are as std/url decodes
		// them: a byte that is not UTF-8 stays its %XX escape (Go keeps
		// the byte)."
		w := strings.Split(want, " ")
		if len(w) > 3 && (!utf8.Valid(unhx(w[1])) || !utf8.Valid(unhx(w[2])) || !utf8.Valid(unhx(w[3]))) {
			return "spec-57-otp-uri-non-utf8"
		}
	}
	return ""
}
