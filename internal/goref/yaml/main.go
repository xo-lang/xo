// Command yaml is std/yaml's reference program (decision 0764 item 7,
// task #1395): each `ID KIND HEX` line in, gopkg.in/yaml.v3 v3.0.1's
// answer out as an `ID HEX` line.
//
//   - decode: the input is YAML text; the answer is "err" when
//     Unmarshal into an any refuses it, "jsonerr" when json.Marshal
//     does (a mapping with a non-string key), else the JSON text.
//   - encode: the input is YAML text; the answer is "err" when
//     Unmarshal into a yaml.Node refuses it, else Marshal of that node
//     (the emitter's text).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// yDoc is the struct std/testing_test.xo's YDoc decodes into: one field
// of every kind std/yaml supports (task #1495's typed property).
type yDoc struct {
	Str  string         `yaml:"s"`
	Int  int            `yaml:"i"`
	Flt  float64        `yaml:"f"`
	Bool bool           `yaml:"b"`
	List []string       `yaml:"l"`
	Map  map[string]int `yaml:"m"`
	Sub  ySub           `yaml:"sub"`
}

type ySub struct {
	A string `yaml:"a"`
}

// renderFloat is the float as an integer when it is one (std/otp style
// rendering both sides share), else Go's shortest text.
func renderFloat(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// renderDoc is the answer: each field as bytes in hex, the float as
// Go's shortest text, the map by sorted key.
func renderDoc(d yDoc) string {
	var ls []string
	for _, v := range d.List {
		ls = append(ls, hex.EncodeToString([]byte(v)))
	}
	return "s=" + hex.EncodeToString([]byte(d.Str)) +
		"|i=" + strconv.Itoa(d.Int) +
		"|f=" + renderFloat(d.Flt) +
		"|b=" + strconv.FormatBool(d.Bool) +
		"|l=" + strings.Join(ls, ",") +
		"|m=(" + strconv.Itoa(d.Map["a"]) + "," + strconv.Itoa(d.Map["b"]) + ")" +
		"|sub=" + hex.EncodeToString([]byte(d.Sub.A))
}

// answer is the answer for kind on the input bytes.
func answer(kind string, in []byte) string {
	switch kind {
	case "decode":
		var v any
		if err := yaml.Unmarshal(in, &v); err != nil {
			return "err"
		}
		j, err := json.Marshal(v)
		if err != nil {
			return "jsonerr"
		}
		return string(j)
	case "typed":
		strict := len(in) > 0 && in[0] == '1'
		body := in
		if i := bytes.IndexByte(in, '\n'); i >= 0 {
			body = in[i+1:]
		}
		dec := yaml.NewDecoder(bytes.NewReader(body))
		dec.KnownFields(strict)
		var d yDoc
		if err := dec.Decode(&d); err != nil {
			// the class only: yaml.v3 names a field's type with Go's
			// spelling ("into int"), std/yaml with Xo's ("into Int")
			// (decision 0764 item 7, decision #717)
			return "err"
		}
		return renderDoc(d)
	case "encode":
		var n yaml.Node
		if err := yaml.Unmarshal(in, &n); err != nil {
			return "err"
		}
		out, err := yaml.Marshal(&n)
		if err != nil {
			return "err"
		}
		return string(out)
	}
	return ""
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
		if err != nil {
			fmt.Fprintf(os.Stderr, "yaml: bad hex: %v\n", err)
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], b))))
	}
}
