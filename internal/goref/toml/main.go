// Command toml is std/toml's reference program (decision 0764 item 7,
// task #1396): each `ID KIND HEX` line in, github.com/pelletier/go-toml/v2
// v2.4.3's answer out as an `ID HEX` line.
//
//   - decode: the input is TOML text; Unmarshal into an any, the answer
//     "err" and the error's row when it fails (DecodeError.Position), else
//     json.Marshal of the value (a time as its text; "jsonerr" when it
//     holds a NaN or an infinite float, which JSON cannot write).
//   - nonfinite: "yes" when the document's decoded value holds a NaN or an
//     infinite float, else "no".
//   - encode: the input is JSON text; json.Unmarshal into an any, Marshal
//     as TOML of it, the answer "err" when either fails.
//   - strict: the input is TOML text; a Decoder with
//     DisallowUnknownFields into the fixed schema below, the answer "ok",
//     "err other" for a syntax or type error, or the StrictMissingError's
//     positions "err row:col,row:col".
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// The strict decode's target: std/toml's own strict tests' shape.
type server struct {
	Host string `toml:"host"`
	Port int    `toml:"port"`
}

type schema struct {
	Name   string `toml:"name"`
	Server server `toml:"server"`
}

// answer is the answer for kind on the input bytes.
func answer(kind string, in []byte) string {
	switch kind {
	case "decode":
		var v any
		if err := toml.Unmarshal(in, &v); err != nil {
			var de *toml.DecodeError
			row := 0
			if errors.As(err, &de) {
				row, _ = de.Position()
			}
			return fmt.Sprintf("err %d", row)
		}
		j, err := json.Marshal(v)
		if err != nil {
			return "jsonerr"
		}
		return string(j)
	case "nonfinite":
		var v any
		if toml.Unmarshal(in, &v) != nil {
			return "no"
		}
		if nonFinite(v) {
			return "yes"
		}
		return "no"
	case "encode":
		// Numbers keep ints as ints, as Xo's json.Value does (Go's plain
		// json.Unmarshal into an any makes every number a float64, and
		// toml.Marshal writes 1.0 for it).
		d := json.NewDecoder(bytes.NewReader(in))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			return "err"
		}
		out, err := toml.Marshal(intness(v))
		if err != nil {
			return "err"
		}
		return string(out)
	case "strict":
		d := toml.NewDecoder(bytes.NewReader(in))
		d.DisallowUnknownFields()
		var s schema
		err := d.Decode(&s)
		if err == nil {
			return "ok"
		}
		var se *toml.StrictMissingError
		if errors.As(err, &se) {
			pos := make([]string, 0, len(se.Errors))
			for i := range se.Errors {
				row, col := se.Errors[i].Position()
				pos = append(pos, fmt.Sprintf("%d:%d", row, col))
			}
			return "err " + strings.Join(pos, ",")
		}
		return "err other"
	}
	return ""
}

// nonFinite is whether v holds a NaN or an infinite float64, which JSON
// cannot write (std/toml's to_json is JSON and refuses them).
func nonFinite(v any) bool {
	switch c := v.(type) {
	case float64:
		return math.IsNaN(c) || math.IsInf(c, 0)
	case map[string]any:
		for _, x := range c {
			if nonFinite(x) {
				return true
			}
		}
	case []any:
		for _, x := range c {
			if nonFinite(x) {
				return true
			}
		}
	}
	return false
}

// intness is v with a json.Number that is an integer given as int64, and
// any other as float64.
func intness(v any) any {
	switch c := v.(type) {
	case json.Number:
		if n, err := c.Int64(); err == nil && !strings.ContainsAny(c.String(), ".eE") {
			return n
		}
		f, _ := c.Float64()
		return f
	case map[string]any:
		for k, x := range c {
			c[k] = intness(x)
		}
		return c
	case []any:
		for i, x := range c {
			c[i] = intness(x)
		}
		return c
	}
	return v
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
			fmt.Fprintf(os.Stderr, "toml: bad hex: %v\n", err)
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], b))))
	}
}
