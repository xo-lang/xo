// Command protowire is std/protowire's reference program (decision 0764
// item 7, task #1365): each `ID KIND HEX` line in, protobuf-go v1.36.12's
// encoding/protowire answer out as `ID ANSWER`, the answer the hex of its
// text. KIND is
//
//   - varint, tag, fixed32, fixed64, bytes: ConsumeVarint, ConsumeTag,
//     ConsumeFixed32, ConsumeFixed64 and ConsumeBytes of the input; the
//     answer "ok <v> <n>" (varint and fixed64 as signed 64 bit bits,
//     fixed32 unsigned), "ok <number> <type> <n>", "ok <hex or -> <n>",
//     or "err <kind>" with the error's code named as std maps it:
//     truncated, badtag, overflow, badwire, endgroup, recursion;
//   - group<N>: ConsumeGroup(N, input), "ok <hex or -> <n>" (n includes
//     the end group marker) or "err <kind>";
//   - fields: ConsumeField until the input ends, "ok " and
//     "<number>/<type>/<raw hex>" joined by ";", or "err <kind>";
//   - appvarint (eight bytes, big endian), apptag (four bytes of number
//     and one of type) and appbytes: AppendVarint, AppendTag and
//     AppendBytes, "ok <hex>" of the bytes they append.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
)

// ekind names a parse error code as std/protobuf's ProtoErr does.
func ekind(n int) string {
	switch n {
	case -1:
		return "truncated"
	case -2:
		return "badtag"
	case -3:
		return "overflow"
	case -4:
		return "badwire"
	case -5:
		return "endgroup"
	case -6:
		return "recursion"
	}
	return "parse"
}

// dataText is a value's hex, "-" for empty.
func dataText(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return hex.EncodeToString(b)
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "varint":
		v, n := protowire.ConsumeVarint(in)
		if n < 0 {
			return "err " + ekind(n), true
		}
		return fmt.Sprintf("ok %d %d", int64(v), n), true
	case "tag":
		num, typ, n := protowire.ConsumeTag(in)
		if n < 0 {
			return "err " + ekind(n), true
		}
		return fmt.Sprintf("ok %d %d %d", num, typ, n), true
	case "fixed32":
		v, n := protowire.ConsumeFixed32(in)
		if n < 0 {
			return "err " + ekind(n), true
		}
		return fmt.Sprintf("ok %d %d", uint64(v), n), true
	case "fixed64":
		v, n := protowire.ConsumeFixed64(in)
		if n < 0 {
			return "err " + ekind(n), true
		}
		return fmt.Sprintf("ok %d %d", int64(v), n), true
	case "bytes":
		v, n := protowire.ConsumeBytes(in)
		if n < 0 {
			return "err " + ekind(n), true
		}
		return fmt.Sprintf("ok %s %d", dataText(v), n), true
	case "fields":
		var out []string
		at := 0
		for at < len(in) {
			num, typ, n := protowire.ConsumeField(in[at:])
			if n < 0 {
				return "err " + ekind(n), true
			}
			out = append(out, fmt.Sprintf("%d/%d/%s", num, typ, hex.EncodeToString(in[at:at+n])))
			at += n
		}
		return "ok " + strings.Join(out, ";"), true
	case "appvarint":
		if len(in) != 8 {
			return "", false
		}
		v := binary.BigEndian.Uint64(in)
		return "ok " + hex.EncodeToString(protowire.AppendVarint(nil, v)), true
	case "apptag":
		if len(in) != 5 {
			return "", false
		}
		num := binary.BigEndian.Uint32(in[:4])
		return "ok " + hex.EncodeToString(protowire.AppendTag(nil, protowire.Number(num), protowire.Type(in[4]))), true
	case "appbytes":
		return "ok " + hex.EncodeToString(protowire.AppendBytes(nil, in)), true
	}
	if strings.HasPrefix(kind, "group") {
		num, err := strconv.Atoi(strings.TrimPrefix(kind, "group"))
		if err != nil || num < 0 {
			return "", false
		}
		v, n := protowire.ConsumeGroup(protowire.Number(num), in)
		if n < 0 {
			return "err " + ekind(n), true
		}
		return fmt.Sprintf("ok %s %d", dataText(v), n), true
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
			fmt.Fprintf(os.Stderr, "protowire: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
