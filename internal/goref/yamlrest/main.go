// Command yamlrest is std/yaml's reference program for the yaml.v3 unit
// tests the existing yaml corpus does not cover (task #1752): each `ID
// KIND HEX(arg)` line in, yaml.v3 v3.0.1's answer out as `ID HEX`.
// KIND is
//
//   - nodert TEXT: Unmarshal into a Node, then Encode with indent 2;
//   - zero_node: Marshal of the zero Node;
//   - decoder_err TEXT: Unmarshal into a Node's error text, or "ok";
//   - ts TEXT: a Time field, formatted with Go's layout;
//   - duration TEXT: a Duration field, "ok" or the error text (time.Duration
//     spelled Duration);
//   - strict TEXT: KnownFields on an A, B struct, "err LINE" or "ok";
//   - nan TEXT: a Float field, "nan" or "notnan";
//   - nullmap TEXT: an S1, S2, S3 struct after a null;
//   - omitempty: Marshal of A with a zero Node field.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type ts struct {
	T time.Time `yaml:"t"`
}

type dur struct {
	D time.Duration `yaml:"d"`
}

type known struct {
	A int `yaml:"a"`
	B int `yaml:"b"`
}

type nanF struct {
	F float64 `yaml:"f"`
}

type nulls struct {
	S1 int `yaml:"s1"`
	S2 int `yaml:"s2"`
	S3 int `yaml:"s3"`
}

type withNode struct {
	A int       `yaml:"a"`
	B yaml.Node `yaml:"b,omitempty"`
}

const layout = "2006-01-02T15:04:05.999999999Z07:00"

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
		in := ""
		if len(f) > 2 {
			b, err := hex.DecodeString(f[2])
			if err != nil {
				fail(sc.Text())
			}
			in = string(b)
		}
		a, ok := want(f[1], in)
		if !ok {
			fail(sc.Text())
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

func fail(line string) {
	fmt.Fprintf(os.Stderr, "yamlrest: bad line %q\n", line)
	os.Exit(2)
}

func want(kind, in string) (string, bool) {
	switch kind {
	case "nodert":
		var n yaml.Node
		if err := yaml.Unmarshal([]byte(in), &n); err != nil {
			return "err", true
		}
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(&n); err != nil {
			return "err", true
		}
		if err := enc.Close(); err != nil {
			return "err", true
		}
		return buf.String(), true
	case "zero_node":
		b, err := yaml.Marshal(&yaml.Node{})
		if err != nil {
			return "err", true
		}
		return string(b), true
	case "decoder_err":
		var n yaml.Node
		if err := yaml.Unmarshal([]byte(in), &n); err != nil {
			return err.Error(), true
		}
		return "ok", true
	case "ts":
		var v ts
		if err := yaml.Unmarshal([]byte(in), &v); err != nil {
			return "err", true
		}
		return v.T.Format(layout), true
	case "duration":
		var v dur
		if err := yaml.Unmarshal([]byte(in), &v); err != nil {
			return strings.ReplaceAll(err.Error(), "time.Duration", "Duration"), true
		}
		return "ok", true
	case "strict":
		var v known
		dec := yaml.NewDecoder(strings.NewReader(in))
		dec.KnownFields(true)
		if err := dec.Decode(&v); err != nil {
			return "err " + lineOf(err.Error()), true
		}
		return "ok", true
	case "nan":
		var v nanF
		if err := yaml.Unmarshal([]byte(in), &v); err != nil {
			return "err", true
		}
		if math.IsNaN(v.F) {
			return "nan", true
		}
		return "notnan", true
	case "nullmap":
		var v nulls
		if err := yaml.Unmarshal([]byte(in), &v); err != nil {
			return "err", true
		}
		return fmt.Sprintf("%d %d %d", v.S1, v.S2, v.S3), true
	case "encmulti":
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		if err := enc.Encode(map[string]string{"a": "b"}); err != nil {
			return "err", true
		}
		if err := enc.Encode(map[string]string{"c": "d"}); err != nil {
			return "err", true
		}
		if err := enc.Close(); err != nil {
			return "err", true
		}
		return buf.String(), true
	case "omitempty":
		b, err := yaml.Marshal(withNode{A: 1})
		if err != nil {
			return "err", true
		}
		return string(b), true
	}
	return "", false
}

// lineOf is the "line N" of a decode error, or "?".
func lineOf(msg string) string {
	m := regexp.MustCompile(`line (\d+)`).FindStringSubmatch(msg)
	if m == nil {
		return "?"
	}
	return m[1]
}
