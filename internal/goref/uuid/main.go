// Command uuid is std/uuid's reference program (decision 0764 item 7,
// task #1389): each `ID KIND HEX` line in, github.com/google/uuid
// v1.6.0's answer out as `ID ANSWER`. Kinds:
//
//   - parse: Parse of the input as a string, "ok" and the canonical
//     text, version, variant number and the 16 bytes, or "err";
//   - frombytes: FromBytes of the input, "ok" and the text and bytes,
//     or "err" (any length but 16);
//   - string: String of the first 16 bytes, "ok" and the text;
//   - version, variant: Version and Variant of the first 16 bytes, "ok"
//     and the number (Variant: Invalid 0, RFC4122 1, Reserved 2,
//     Microsoft 3, Future 4);
//   - md5, sha1: NewMD5 and NewSHA1 of a 16 byte namespace and the rest
//     the name, "ok" and the text.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
)

// first16 is the input's bytes in a UUID, zero padded and cut short.
func first16(in []byte) uuid.UUID {
	var u uuid.UUID
	copy(u[:], in)
	return u
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "parse":
		u, err := uuid.Parse(string(in))
		if err != nil {
			return "err", true
		}
		return fmt.Sprintf("ok %s %d %d %x", u.String(), u.Version(), u.Variant(), u[:]), true
	case "frombytes":
		u, err := uuid.FromBytes(in)
		if err != nil {
			return "err", true
		}
		return fmt.Sprintf("ok %s %x", u.String(), u[:]), true
	case "string":
		return "ok " + first16(in).String(), true
	case "version":
		return fmt.Sprintf("ok %d", first16(in).Version()), true
	case "variant":
		return fmt.Sprintf("ok %d", first16(in).Variant()), true
	case "md5":
		if len(in) < 16 {
			return "", false
		}
		return "ok " + uuid.NewMD5(first16(in), in[16:]).String(), true
	case "sha1":
		if len(in) < 16 {
			return "", false
		}
		return "ok " + uuid.NewSHA1(first16(in), in[16:]).String(), true
	}
	return "", false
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
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "uuid: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
