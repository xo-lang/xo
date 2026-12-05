// Command safetensors is std/safetensors's reference (decision 0764 item
// 7, task #1442): each `ID KIND HEX` line in, github.com/nlpodyssey/
// safetensors's answer out. One kind:
//
//   - load: the whole file's bytes, "err" when the reader refuses it, or
//     every tensor in header order (the name's bytes in hex, the
//     dtype, each dimension followed by a comma, the begin and the end of
//     its data offsets, its data in hex, then ";") and the metadata by
//     sorted key ("<key hex>=<value hex>;").
//
// The answer is hex encoded, as the property compares it with Xo's.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/nlpodyssey/safetensors"
)

// headerOrder is the header object's keys as the file writes them (Go's
// json decodes into a map, which loses the order the module keeps).
func headerOrder(header []byte) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(header))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var order []string
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		k, ok := t.(string)
		if !ok {
			return nil, fmt.Errorf("header key is not a string")
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
		order = append(order, k)
	}
	return order, nil
}

func summary(buffer []byte) string {
	n, md, err := safetensors.ReadMetadata(buffer)
	if err != nil {
		return "err"
	}
	st, err := safetensors.Deserialize(buffer)
	if err != nil {
		return "err"
	}
	order, err := headerOrder(buffer[8 : 8+n])
	if err != nil {
		return "err"
	}
	info := md.Tensors()
	var s strings.Builder
	for _, name := range order {
		if name == "__metadata__" {
			continue
		}
		ti, ok := info[name]
		if !ok {
			return "err"
		}
		tv, ok := st.Tensor(name)
		if !ok {
			return "err"
		}
		s.WriteString(hex.EncodeToString([]byte(name)))
		s.WriteString(" ")
		s.WriteString(tv.DType().String())
		s.WriteString(" ")
		for _, d := range tv.Shape() {
			fmt.Fprintf(&s, "%d,", d)
		}
		fmt.Fprintf(&s, " %d %d ", ti.DataOffsets[0], ti.DataOffsets[1]-ti.DataOffsets[0])
		s.WriteString(hex.EncodeToString(tv.Data()))
		s.WriteString(";")
	}
	var keys []string
	for k := range md.Metadata() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s.WriteString(hex.EncodeToString([]byte(k)))
		s.WriteString("=")
		s.WriteString(hex.EncodeToString([]byte(md.Metadata()[k])))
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
			fmt.Fprintf(os.Stderr, "safetensors: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(summary(b))))
	}
}
