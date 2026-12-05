// Command gguf is std/gguf's reference (decision 0764 item 7, task
// #1443): each `ID KIND HEX` line in, github.com/gpustack/gguf-parser-go
// v0.28.4's answer out. One kind:
//
//   - load: the whole file's bytes, "err" when the parser refuses it, or
//     "v<VERSION> a<ALIGNMENT> " and every tensor in the file's order (the
//     name's bytes in hex, the type number, each dimension followed by a
//     comma, the offset, the size, its data in hex, then ";"), then the
//     metadata by sorted key ("<key hex>=<value>;", a value as the module
//     shows it: i<INT>, n<the float's 64 bit bits>, b0/b1,
//     s<bytes hex>, [item,...]).
//
// The answer is hex encoded, as the property compares it with Xo's.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	gguf "github.com/gpustack/gguf-parser-go"
)

// xoStr is s as the module holds it: a Str, so each byte that is not UTF-8
// is U+FFFD (Go's range over the string).
func xoStr(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(r)
	}
	return b.String()
}

func show(v any) string {
	switch c := v.(type) {
	case uint8:
		return fmt.Sprintf("i%d", int64(c))
	case int8:
		return fmt.Sprintf("i%d", int64(c))
	case uint16:
		return fmt.Sprintf("i%d", int64(c))
	case int16:
		return fmt.Sprintf("i%d", int64(c))
	case uint32:
		return fmt.Sprintf("i%d", int64(c))
	case int32:
		return fmt.Sprintf("i%d", int64(c))
	case uint64:
		return fmt.Sprintf("i%d", int64(c))
	case int64:
		return fmt.Sprintf("i%d", c)
	case float32:
		return fmt.Sprintf("n%d", int64(math.Float64bits(float64(c))))
	case float64:
		return fmt.Sprintf("n%d", int64(math.Float64bits(c)))
	case bool:
		if c {
			return "b1"
		}
		return "b0"
	case string:
		return "s" + hex.EncodeToString([]byte(xoStr(c)))
	case gguf.GGUFMetadataKVArrayValue:
		var s strings.Builder
		s.WriteString("[")
		for _, a := range c.Array {
			s.WriteString(show(a))
			s.WriteString(",")
		}
		s.WriteString("]")
		return s.String()
	}
	return "?"
}

func summary(buffer []byte) string {
	f, err := os.CreateTemp("", "ggufref*.gguf")
	if err != nil {
		return "err"
	}
	path := f.Name()
	defer os.Remove(path)
	if _, err := f.Write(buffer); err != nil {
		f.Close()
		return "err"
	}
	f.Close()
	gf, err := gguf.ParseGGUFFile(path)
	if err != nil {
		return "err: " + err.Error()
	}
	alignment := uint32(32)
	for _, kv := range gf.Header.MetadataKV {
		if kv.Key == "general.alignment" {
			if v, ok := kv.Value.(uint32); ok {
				alignment = v
			}
		}
	}
	var s strings.Builder
	fmt.Fprintf(&s, "v%d a%d ", uint32(gf.Header.Version), alignment)
	for _, ti := range gf.TensorInfos {
		size := ti.Bytes()
		at := gf.TensorDataStartOffset + int64(ti.Offset)
		if ti.Offset > uint64(len(buffer)) || at < 0 || size > uint64(len(buffer)) || at+int64(size) > int64(len(buffer)) {
			return "err"
		}
		s.WriteString(hex.EncodeToString([]byte(xoStr(ti.Name))))
		s.WriteString(" ")
		fmt.Fprintf(&s, "%d ", uint32(ti.Type))
		for _, d := range ti.Dimensions {
			fmt.Fprintf(&s, "%d,", d)
		}
		fmt.Fprintf(&s, " %d %d ", ti.Offset, size)
		s.WriteString(hex.EncodeToString(buffer[at : at+int64(size)]))
		s.WriteString(";")
	}
	kvs := make([]gguf.GGUFMetadataKV, len(gf.Header.MetadataKV))
	copy(kvs, gf.Header.MetadataKV)
	sort.Slice(kvs, func(i, j int) bool { return xoStr(kvs[i].Key) < xoStr(kvs[j].Key) })
	for _, kv := range kvs {
		s.WriteString(hex.EncodeToString([]byte(xoStr(kv.Key))))
		s.WriteString("=")
		s.WriteString(show(kv.Value))
		s.WriteString(";")
	}
	return s.String()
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
		if err != nil || f[1] != "load" {
			fmt.Fprintf(os.Stderr, "gguf: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(summary(b))))
	}
}
