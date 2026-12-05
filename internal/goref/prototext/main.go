// Command prototext is std/prototext's reference program (decision 0764
// item 7, task #1361): each `ID KIND HEX` line in, protobuf-go v1.36.12's
// answer out as `ID ANSWER`, the answer the hex of its text. The input is
// a uvarint length, a FileDescriptorProto of that length, a uvarint
// length and a message's full name, then the payload. KIND is
//
//   - um: prototext.Unmarshal of the payload into a dynamicpb message,
//     "ok " and the hex of proto.MarshalOptions{Deterministic: true}, or
//     "err " and the error's text;
//   - mt, mtm: proto.Unmarshal of the payload (wire bytes), then
//     prototext.Marshal (mtm: Multiline), "ok " and the text, or "err ";
//     mta with EmitASCII, mtu with EmitUnknown (the retired corpus fuzz's
//     options, task #1539).
//
// protobuf-go adds a random second space between tokens and a random
// U+00A0 after "proto:" in its errors (internal/detrand), so runs of
// spaces outside quoted strings and past a line's indentation are
// written as one and "proto:\u00a0" as
// "proto: ".
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

var files = map[string]*protoregistry.Files{}

func chunk(in []byte) ([]byte, []byte, bool) {
	n, k := binary.Uvarint(in)
	if k <= 0 || uint64(len(in)-k) < n {
		return nil, nil, false
	}
	return in[k : k+int(n)], in[k+int(n):], true
}

func msgType(desc []byte, name string) (protoreflect.MessageType, error) {
	reg, ok := files[string(desc)]
	if !ok {
		var fdp descriptorpb.FileDescriptorProto
		if err := proto.Unmarshal(desc, &fdp); err != nil {
			return nil, err
		}
		fd, err := protodesc.NewFile(&fdp, protoregistry.GlobalFiles)
		if err != nil {
			return nil, err
		}
		reg = new(protoregistry.Files)
		if err := reg.RegisterFile(fd); err != nil {
			return nil, err
		}
		files[string(desc)] = reg
	}
	d, err := reg.FindDescriptorByName(protoreflect.FullName(name))
	if err != nil {
		return nil, err
	}
	return dynamicpb.NewMessageType(d.(protoreflect.MessageDescriptor)), nil
}

func norm(s string) string {
	s = strings.ReplaceAll(s, "proto:\u00a0", "proto: ")
	if !utf8.ValidString(s) {
		// An error quoting an invalid byte: Xo's Str is UTF-8, so its
		// text has U+FFFD for each such byte, as Go's []rune(s) reads it.
		s = string([]rune(s))
	}
	var b strings.Builder
	q := byte(0)
	lead := true // in a line's indentation, which is not random
	for i := 0; i < len(s); i++ {
		if c := s[i]; c == '\n' {
			lead = true
		} else if c != ' ' {
			lead = false
		}
		c := s[i]
		switch {
		case q != 0:
			b.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				b.WriteByte(s[i])
			} else if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			q = c
			b.WriteByte(c)
		case c == ' ' && !lead && i > 0 && s[i-1] == ' ':
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func answer(kind string, in []byte) (string, bool) {
	desc, rest, ok := chunk(in)
	if !ok {
		return "", false
	}
	name, payload, ok := chunk(rest)
	if !ok {
		return "", false
	}
	mt, err := msgType(desc, string(name))
	if err != nil {
		return "bad descriptor " + err.Error(), true
	}
	m := mt.New().Interface()
	switch kind {
	case "um":
		if err := prototext.Unmarshal(payload, m); err != nil {
			return norm("err " + err.Error()), true
		}
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			return norm("err marshal " + err.Error()), true
		}
		return "ok " + hex.EncodeToString(b), true
	case "mt", "mtm", "mta", "mtu":
		if err := proto.Unmarshal(payload, m); err != nil {
			return "err", true
		}
		b, err := prototext.MarshalOptions{Multiline: kind == "mtm", EmitASCII: kind == "mta", EmitUnknown: kind == "mtu"}.Marshal(m)
		if err != nil {
			return norm("err " + err.Error()), true
		}
		return "ok " + norm(string(b)), true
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
			fmt.Fprintf(os.Stderr, "prototext: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
