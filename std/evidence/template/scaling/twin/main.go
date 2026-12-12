// A Go twin of the template scaling program's range and many_actions cases
// (task #2003, decision 0769 as amended 2026-12-09): the same inputs built by
// the same rules and the same parse+render work through text/template and
// encoding/json, the loop timed alone. `stdproven scaling template` runs it at
// n and 10n in the same run as the Xo case, and a case fails only when Xo
// grows over 1.5x this twin's growth: a growth the platform's (a map or a byte
// buffer outgrowing the cache) is not std/template's.
//
//	twin range|many_actions N
//	                                 prints input=BYTES work_ns=T sum=S
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/template"
	"time"
)

// build mirrors main.xo's build for the two cases, byte for byte, so both
// programs parse the same input.
func build(name string, n int) []byte {
	var b bytes.Buffer
	if name == "many_actions" {
		b.Grow(n + 64)
		for b.Len() < n {
			b.WriteString("x{{.a}}y{{if .b}}z{{end}} ")
		}
		return b.Bytes()
	}
	b.Grow(n + 64)
	b.WriteString(`{"items": [`)
	var i int
	for b.Len() < n {
		fmt.Fprintf(&b, `{"n": %d}, `, i)
		i++
	}
	b.WriteString(`{"n": 0}]}`)
	return b.Bytes()
}

func run1(name string, input []byte) (int, error) {
	s := string(input)
	if name == "many_actions" {
		t, err := template.New("t").Parse(s)
		if err != nil {
			return 0, err
		}
		var d map[string]any
		if err := json.Unmarshal([]byte(`{"a": 1, "b": true}`), &d); err != nil {
			return 0, err
		}
		var out bytes.Buffer
		if err := t.Execute(&out, d); err != nil {
			return 0, err
		}
		return out.Len(), nil
	}
	var d map[string]any
	if err := json.Unmarshal(input, &d); err != nil {
		return 0, err
	}
	t, err := template.New("t").Parse("{{range .items}}<{{.n}}>{{end}}")
	if err != nil {
		return 0, err
	}
	var out bytes.Buffer
	if err := t.Execute(&out, d); err != nil {
		return 0, err
	}
	return out.Len(), nil
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: twin range|many_actions N one|bytes")
		os.Exit(2)
	}
	name := os.Args[1]
	if name != "range" && name != "many_actions" {
		fmt.Fprintf(os.Stderr, "twin: no case %q\n", name)
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "twin: %v\n", err)
		os.Exit(2)
	}
	input := build(name, n)
	start := time.Now()
	sum, err := run1(name, input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "twin: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("input=%d work_ns=%d sum=%d\n", len(input), time.Since(start).Nanoseconds(), sum&0xffff)
}
