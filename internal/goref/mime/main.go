// Command mime is std/mime's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's answer out as `ID ANSWER`, the answer
// the hex of its text.
//
//   - parse: the input is a media type; mime.ParseMediaType's answer as
//     "ok " and the hex of the type, then ";NAME=VALUE" in hex for each
//     parameter sorted by name, or "err " and the error's text (Go also
//     returns the type with ErrInvalidMediaParameter; Xo the error alone).
//   - format: the input is the type, then names and values, each ended by
//     a zero byte; mime.FormatMediaType's answer (a repeated name: the
//     last wins).
//   - detect: the input is data; net/http's DetectContentType.
//   - ext: the input is an extension; "some " and the type from Go's
//     builtin table (std/mime reads only that table, the same on every
//     OS; mime.TypeByExtension adds the host's files, so the table is read
//     from this Go's mime/type.go), or "none".
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

func parse(v string) string {
	kind, params, err := mime.ParseMediaType(v)
	if err != nil {
		return "err " + err.Error()
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var o strings.Builder
	fmt.Fprintf(&o, "ok %x", kind)
	for _, k := range keys {
		fmt.Fprintf(&o, ";%x=%x", k, params[k])
	}
	return o.String()
}

func format(b []byte) string {
	f := strings.Split(string(b), "\x00")
	if len(f) < 2 || len(f)%2 != 0 {
		fmt.Fprintf(os.Stderr, "mime: bad format input %q\n", b)
		os.Exit(2)
	}
	m := map[string]string{}
	for i := 1; i+1 < len(f); i += 2 {
		m[f[i]] = f[i+1]
	}
	return mime.FormatMediaType(f[0], m)
}

// builtin is builtinTypesLower from this Go's mime/type.go.
func builtin() map[string]string {
	p := filepath.Join(runtime.GOROOT(), "src", "mime", "type.go")
	f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mime: %v\n", err)
		os.Exit(2)
	}
	out := map[string]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "builtinTypesLower" || len(vs.Values) != 1 {
			return true
		}
		lit, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range lit.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			k, ok1 := kv.Key.(*ast.BasicLit)
			v, ok2 := kv.Value.(*ast.BasicLit)
			if !ok1 || !ok2 {
				continue
			}
			ks, err1 := strconv.Unquote(k.Value)
			vs, err2 := strconv.Unquote(v.Value)
			if err1 == nil && err2 == nil {
				out[ks] = vs
			}
		}
		return false
	})
	if len(out) < 20 {
		fmt.Fprintf(os.Stderr, "mime: %d entries in %s's builtinTypesLower\n", len(out), p)
		os.Exit(2)
	}
	return out
}

func main() {
	table := builtin()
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
			fmt.Fprintf(os.Stderr, "mime: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		var a string
		switch f[1] {
		case "parse":
			a = parse(string(b))
		case "format":
			a = format(b)
		case "detect":
			a = http.DetectContentType(b)
		case "ext":
			a = "none"
			if t, ok := table[strings.ToLower(string(b))]; ok {
				a = "some " + t
			}
		default:
			fmt.Fprintf(os.Stderr, "mime: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "mime: %v\n", err)
		os.Exit(2)
	}
}
