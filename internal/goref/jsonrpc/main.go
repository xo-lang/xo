// Command jsonrpc is std/jsonrpc's reference program (decision 0764 item
// 7, task #1393): each `ID KIND HEX` line in, github.com/modelcontextprotocol/
// go-sdk v1.8.0's jsonrpc answer out as `ID ANSWER`, the answer the hex of
// its text. One kind, dec: the input is a message text, decoded by
// jsonrpc.DecodeMessage and rendered as scripts/stdcorpus/jsonrpcoracle's
// render does: "error", or the kind, id, method or result or error, with
// params, result and data canonically (keys sorted, numbers as float64).
// A batch is not a message here (the oracle's render panics on one).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

// canon is v's JSON with object keys sorted and numbers as float64, the
// form scripts/stdcorpus/jsonrpcoracle renders params, results and data
// in.
func canon(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "-"
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		panic(err)
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		panic(err)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func renderID(id jsonrpc.ID) string {
	switch v := id.Raw().(type) {
	case nil:
		return "none"
	case int64:
		return fmt.Sprintf("int %d", v)
	case string:
		return "str " + v
	}
	panic("id")
}

func renderMsg(m jsonrpc.Message) string {
	switch m := m.(type) {
	case *jsonrpc.Request:
		return fmt.Sprintf("request id=%s method=%s params=%s", renderID(m.ID), m.Method, canon(m.Params))
	case *jsonrpc.Response:
		s := fmt.Sprintf("response id=%s", renderID(m.ID))
		if m.Error != nil {
			we := m.Error.(*jsonrpc.Error)
			return s + fmt.Sprintf(" error=%d/%s/%s", we.Code, we.Message, canon(we.Data))
		}
		return s + " result=" + canon(m.Result)
	}
	panic("message")
}

func answer(kind, in string) (string, bool) {
	if kind != "dec" {
		return "", false
	}
	m, err := jsonrpc.DecodeMessage([]byte(in))
	if err != nil {
		return hex.EncodeToString([]byte("error")), true
	}
	return hex.EncodeToString([]byte(renderMsg(m))), true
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
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "jsonrpc: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
