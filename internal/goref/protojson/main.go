// Command protojson is std/protojson's reference program (decision 0764
// item 7, task #1430): each `ID KIND HEX` line in, protobuf-go
// v1.36.12's answer out as `ID ANSWER`, the answer the hex of its text.
// The input is a uvarint length, a FileDescriptorProto of that length, a
// uvarint length and a message's full name, then the payload. KIND is
//
//   - umj: protojson.Unmarshal of the payload (JSON text) into a
//     dynamicpb message, "ok " and the hex of
//     proto.MarshalOptions{Deterministic: true}, or "err " and the error's
//     text;
//   - mj: proto.Unmarshal of the payload (wire bytes), then
//     protojson.Marshal, "ok " and the JSON text, or "err " and the
//     error's text.
//
// The well known types are read and written by protojson from their full
// names, as the descriptors say. protobuf-go adds a random space between
// some words of its errors (internal/detrand), so a run of spaces inside
// an error is written as one here: the answer is compared as text.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	// The well known types, registered for protojson's Any resolution.
	_ "google.golang.org/protobuf/types/known/anypb"
	_ "google.golang.org/protobuf/types/known/durationpb"
	_ "google.golang.org/protobuf/types/known/emptypb"
	_ "google.golang.org/protobuf/types/known/fieldmaskpb"
	_ "google.golang.org/protobuf/types/known/structpb"
	_ "google.golang.org/protobuf/types/known/timestamppb"
	_ "google.golang.org/protobuf/types/known/wrapperspb"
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

// norm writes a run of spaces as one and "proto: " as "proto: ".
func norm(s string) string {
	s = strings.ReplaceAll(s, "proto:\u00a0", "proto: ")
	if !utf8.ValidString(s) {
		s = string([]rune(s))
	}
	var b strings.Builder
	q := byte(0)
	for i := 0; i < len(s); i++ {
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
		case c == ' ' || c == '\t' || c == '\n':
			// JSON's whitespace outside a string is insignificant
			// (protobuf-go's detrand writes some at random)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// kindOf is std/protojson_test.xo's pj_kind: Xo's error texts differ from
// protobuf-go's in their prefix and position, so a property compares the
// kind alone.
func kindOf(s string) string {
	switch {
	case strings.Contains(s, "unexpected EOF"):
		return "eof"
	case strings.Contains(s, "invalid path"):
		return "invalid path"
	case strings.Contains(s, "invalid value"):
		return "invalid"
	case strings.Contains(s, "duplicate field"):
		return "duplicate"
	case strings.Contains(s, "unknown field"):
		return "unknown"
	case strings.Contains(s, "syntax") || strings.Contains(s, "unexpected token"):
		return "syntax"
	}
	return "other"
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
	case "umj":
		if err := protojson.Unmarshal(payload, m); err != nil {
			return "err " + kindOf(err.Error()), true
		}
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			return "err marshal", true
		}
		return "ok " + hex.EncodeToString(b), true
	case "mj":
		if err := proto.Unmarshal(payload, m); err != nil {
			return "err wire", true
		}
		b, err := protojson.Marshal(m)
		if err != nil {
			// The inner failure's text has no Xo counterpart
			// (a packed Any's value, say): the kind alone.
			return "err", true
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
			fmt.Fprintf(os.Stderr, "protojson: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
