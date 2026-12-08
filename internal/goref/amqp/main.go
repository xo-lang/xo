// Command amqp is std/amqp's reference program (decision 0764 item 7,
// task #1366): each `ID KIND HEX` line in, go-amqp v1.7.0's answer out as
// `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - msg: the input is an encoded message's sections, decoded by
//     Message.UnmarshalBinary and encoded again by Message.MarshalBinary:
//     "err" when either fails or a decoded str or sym is not UTF-8 (go-amqp
//     keeps those bytes, a departure std/amqp documents at decode_message),
//     else "ok" and the hex of the bytes MarshalBinary wrote.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/Azure/go-amqp"
)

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
		in, err := hex.DecodeString(h)
		if err != nil || (f[1] != "msg" && f[1] != "enc") {
			fmt.Fprintf(os.Stderr, "amqp: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		ans := answer(in)
		if f[1] == "enc" {
			ans = encode(string(in))
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
}

// encode is the message scripts/amqpgotests names, as go-amqp marshals it:
// the cases of message_test.go that build a Message and MarshalBinary it.
func encode(name string) (a string) {
	defer func() {
		if r := recover(); r != nil {
			a = "err"
		}
	}()
	var m *amqp.Message
	switch name {
	case "null":
		m = &amqp.Message{Value: amqp.Null{}}
	case "header":
		// the specification's default priority 4 (go-amqp's zero MessageHeader is 0): std/amqp's Header defaults to 4
		m = &amqp.Message{Header: &amqp.MessageHeader{Priority: 4}}
	case "sequence":
		m = &amqp.Message{Sequence: [][]any{
			{"hello1", "world1", 11, 12, 13},
			{"hello2", "world2", 21, 22, 23},
		}}
	default:
		return "bad"
	}
	b, err := m.MarshalBinary()
	if err != nil {
		return "err"
	}
	return "ok " + hex.EncodeToString(b)
}

func answer(in []byte) (a string) {
	defer func() {
		if r := recover(); r != nil {
			a = "panic"
			// go-amqp v1.7.0's Annotations.Unmarshal (exported_types.go:272)
			// panics on a binary key ([]byte is not a map key): it reads no
			// message from such input, as std/amqp's err says
			if e, ok := r.(error); ok && strings.Contains(e.Error(), "unhashable type []uint8") {
				a = "err"
			}
		}
	}()
	var m amqp.Message
	if err := m.UnmarshalBinary(in); err != nil {
		return "err"
	}
	if !utf8ok(reflect.ValueOf(m)) {
		return "err"
	}
	out, err := m.MarshalBinary()
	if err != nil {
		return "err"
	}
	return "ok " + hex.EncodeToString(out)
}

// utf8ok reports whether every string in v (exported fields, elements, map
// keys and values, interfaces) is UTF-8.
func utf8ok(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return utf8.ValidString(v.String())
	case reflect.Pointer, reflect.Interface:
		return v.IsNil() || utf8ok(v.Elem())
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if !utf8ok(v.Index(i)) {
				return false
			}
		}
	case reflect.Map:
		it := v.MapRange()
		for it.Next() {
			if !utf8ok(it.Key()) || !utf8ok(it.Value()) {
				return false
			}
		}
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if t.Field(i).IsExported() && !utf8ok(v.Field(i)) {
				return false
			}
		}
	}
	return true
}
