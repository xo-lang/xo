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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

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
