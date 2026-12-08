// Command json is std/json's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's encoding/json answer out as
// `ID ANSWER`, the answer the hex of its text. The input is the raw JSON
// bytes; KIND is
//
//   - decode: json.Unmarshal into any, "err" or "ok " and the value
//     rendered as the test's jf_r writes it (object fields sorted,
//     strings as hex of their bytes, a number with no fraction or
//     exponent that fits an Int as that Int, any other as its Float bits;
//     Go's json.Number read with UseNumber, decision 0299);
//   - compact: json.Compact, "err" or "ok " and the hex of the bytes;
//   - rec, one, map: Unmarshal into a struct of three optional fields (a
//     Int, b Float, s Str), a struct of one (a Int) and a map of ints:
//     "err" or the fields;
//   - fields: Unmarshal into a record of a Time, a Bytes and a Duration
//     (the Duration a string run through time.ParseDuration after
//     strings.TrimSpace, as Duration.parse reads it); "err" or each field
//     as the test prints it. A Time outside Int nanoseconds (decision
//     0364) or not in RFC 3339's grammar is an error;
//   - goerr: Unmarshal into any's error text, or "none" (scripts/
//     jsongotests's SyntaxError texts against DecodeErr.go_text, task
//     #1624);
//   - valid: json.Valid, "ok t" or "ok f";
//   - indent, indent0: json.Indent with prefix "", indent "\t" (the Go
//     tests' Indent) and "", "" (TestIndentErrors), "ok " and the hex of
//     the bytes, or "err " and Go's text;
//   - tokens: Decoder.Token until an error, one step a token:
//     "o<before>m<0|1>a<after><token>" (the InputOffset before, More
//     before and the offset after), then "eof<offset>" or
//     "err<offset><text>";
//   - stream: Decode into any with UseNumber until io.EOF, each value
//     rendered as decode does, joined by "|";
//   - encoder, encoderno, encindent: the same values written with
//     Encoder (SetIndent(">", ".") for encindent, SetEscapeHTML(false)
//     for encoderno), "ok " and the hex of the text;
//   - vmarshal, vmarshalno: one value parsed with UseNumber and written
//     with Encoder, escape HTML on (vmarshal) or off, the trailing
//     newline trimmed;
//   - marshalstr: json.Marshal of the input as a string, "ok " and hex;
//   - htmlescape: json.HTMLEscape, "ok " and hex;
//   - raw: Unmarshal into RawMessage then json.Marshal, "ok " and hex;
//   - numacc: a json.Number's Int64 and Float64: "i<value or err text>|
//     f<value bits or err text>";
//   - compacterr: json.Compact's error text, or "none".
//
// Moved from internal/stdtest/jsonfuzz_test.go (jfGo, jfRender,
// jfTypedGo, jfFieldsGo) with the decision 0364 Time range and the RFC
// 3339 grammar Xo's parse_rfc3339 holds to.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

func decode(raw []byte) string {
	var plain any
	if json.Unmarshal(raw, &plain) != nil {
		return "err"
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		panic(fmt.Sprintf("%q: Unmarshal took it, UseNumber did not: %v", raw, err))
	}
	return "ok " + render(v)
}

func render(v any) string {
	switch v := v.(type) {
	case nil:
		return "n"
	case bool:
		if v {
			return "t"
		}
		return "f"
	case json.Number:
		t := string(v)
		// "-0" stays a Num (negative zero), as json.Value keeps it
		if !strings.ContainsAny(t, ".eE") && t != "-0" {
			if i, err := strconv.ParseInt(t, 10, 64); err == nil {
				return "i" + strconv.FormatInt(i, 10)
			}
		}
		f, _ := strconv.ParseFloat(t, 64)
		return "d" + strconv.FormatInt(int64(math.Float64bits(f)), 10)
	case string:
		return fmt.Sprintf("s%x", v)
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = render(x)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]any:
		parts := make([]string, 0, len(v))
		for k, x := range v {
			parts = append(parts, fmt.Sprintf("%x:%s", k, render(x)))
		}
		sort.Strings(parts)
		return "{" + strings.Join(parts, ",") + "}"
	}
	panic(fmt.Sprintf("render: %T", v))
}

func compact(raw []byte) string {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return "err"
	}
	return "ok " + hex.EncodeToString(b.Bytes())
}

func opt(p *int64) string {
	if p == nil {
		return "none"
	}
	return strconv.FormatInt(*p, 10)
}

func rec(in []byte) string {
	var r struct {
		A *int64   `json:"a"`
		B *float64 `json:"b"`
		S *string  `json:"s"`
	}
	if json.Unmarshal(in, &r) != nil {
		return "err"
	}
	b, s := "none", "none"
	if r.B != nil {
		b = strconv.FormatInt(int64(math.Float64bits(*r.B)), 10)
	}
	if r.S != nil {
		s = *r.S
	}
	return "a=" + opt(r.A) + "|b=" + b + "|s=" + s
}

func one(in []byte) string {
	var r struct {
		A *int64 `json:"a"`
	}
	if json.Unmarshal(in, &r) != nil {
		return "err"
	}
	return "a=" + opt(r.A)
}

func intMap(in []byte) string {
	var m map[string]int64
	if json.Unmarshal(in, &m) != nil {
		return "err"
	}
	parts := make([]string, 0, len(m))
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("%s=%d", k, v))
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// rfc3339 is RFC 3339's grammar: Go's time.Parse also takes a one digit
// hour and, through its lenient fallback (go.dev/issue/54580), zone
// minutes to 60 and hours to 24; Xo's parse_rfc3339 refuses both
// (spec/std.md 2, Time; jsonfuzz seed 254, 2026-11-13).
var rfc3339 = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func fields(in []byte) string {
	var r struct {
		When *time.Time `json:"when"`
		Data []byte     `json:"data"`
		Dur  *string    `json:"dur"`
	}
	if json.Unmarshal(in, &r) != nil {
		return "err"
	}
	w := "none"
	if r.When != nil {
		var raw struct {
			When string `json:"when"`
		}
		if json.Unmarshal(in, &raw) != nil || !rfc3339.MatchString(raw.When) {
			return "err"
		}
		// a Time holds Int nanoseconds since 1970, 1677-09-21T00:12:43.145224192Z
		// to 2262-04-11T23:47:16.854775807Z (decision 0364; the harness's
		// 1678 to 2261 years were short of both ends)
		if r.When.Before(time.Unix(0, math.MinInt64)) || r.When.After(time.Unix(0, math.MaxInt64)) {
			return "err"
		}
		w = strconv.FormatInt(r.When.UnixNano(), 10)
	}
	d := "none"
	if r.Data != nil {
		d = fmt.Sprintf("%x", r.Data)
	}
	u := "none"
	if r.Dur != nil {
		x, err := time.ParseDuration(strings.TrimSpace(*r.Dur))
		if err != nil {
			return "err"
		}
		u = strconv.FormatInt(int64(x), 10)
	}
	return "when=" + w + "|data=" + d + "|dur=" + u
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "decode":
		return decode(in), true
	case "compact":
		return compact(in), true
	case "rec":
		return rec(in), true
	case "one":
		return one(in), true
	case "map":
		return intMap(in), true
	case "fields":
		return fields(in), true
	case "goerr":
		return goErr(in), true
	case "compacterr":
		return compactErr(in), true
	case "valid":
		return valid(in), true
	case "indent":
		return indent(in, "", "\t"), true
	case "indent0":
		return indent(in, "", ""), true
	case "tokens":
		return tokens(in), true
	case "tokerr":
		return tokErr(in), true
	case "stream":
		return stream(in), true
	case "encoder":
		return reencode(in, true, false), true
	case "encoderno":
		return reencode(in, false, false), true
	case "encindent":
		return reencode(in, true, true), true
	case "vmarshal":
		return vmarshal(in, true), true
	case "vmarshalno":
		return vmarshal(in, false), true
	case "marshalstr":
		return marshalStr(in), true
	case "htmlescape":
		return htmlEscape(in), true
	case "raw":
		return raw(in), true
	case "numacc":
		return numAcc(in), true
	case "mbytes":
		// json.Marshal of a []byte: its base64 text
		b, err := json.Marshal(in)
		if err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + hex.EncodeToString(b), true
	case "dbytes":
		// json.Unmarshal of a base64 text into []byte
		var b []byte
		if err := json.Unmarshal(in, &b); err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + hex.EncodeToString(b), true
	}
	return "", false
}

// goErr is Unmarshal into any's error text (the SyntaxError and
// UnmarshalTypeError texts DecodeErr.go_text reproduces, decision 0553).
func goErr(in []byte) string {
	var v any
	if err := json.Unmarshal(in, &v); err != nil {
		return err.Error()
	}
	return "none"
}

func compactErr(in []byte) string {
	var b bytes.Buffer
	if err := json.Compact(&b, in); err != nil {
		return err.Error()
	}
	return "none"
}

func valid(in []byte) string {
	if json.Valid(in) {
		return "ok t"
	}
	return "ok f"
}

func indent(in []byte, prefix, ind string) string {
	var b bytes.Buffer
	if err := json.Indent(&b, in, prefix, ind); err != nil {
		return "err " + err.Error()
	}
	return "ok " + hex.EncodeToString(b.Bytes())
}

// tokenText renders one Decoder.Token as tokens does.
func tokenText(t json.Token) string {
	switch v := t.(type) {
	case json.Delim:
		return string(v)
	case string:
		return fmt.Sprintf("s%x", v)
	case float64:
		return "f" + strconv.FormatInt(int64(math.Float64bits(v)), 10)
	case bool:
		if v {
			return "t"
		}
		return "f"
	case nil:
		return "n"
	}
	panic(fmt.Sprintf("tokenText: %T", t))
}

func tokens(in []byte) string {
	d := json.NewDecoder(bytes.NewReader(in))
	var steps []string
	for {
		before, more := d.InputOffset(), d.More()
		t, err := d.Token()
		if err != nil {
			if err == io.EOF {
				steps = append(steps, fmt.Sprintf("eof%d", before))
			} else {
				steps = append(steps, fmt.Sprintf("err%d%s", before, err.Error()))
			}
			break
		}
		m := 0
		if more {
			m = 1
		}
		steps = append(steps, fmt.Sprintf("o%dm%da%d%s", before, m, d.InputOffset(), tokenText(t)))
	}
	return strings.Join(steps, "|")
}

// tokErr is TestTokenTruncation's class of the first Token error: an
// input that ends mid-token is "end" whether Go called it io.EOF or
// io.ErrUnexpectedEOF, else the SyntaxError text.
func tokErr(in []byte) string {
	d := json.NewDecoder(bytes.NewReader(in))
	for {
		if _, err := d.Token(); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return "end"
			}
			return err.Error()
		}
	}
}

func stream(in []byte) string {
	d := json.NewDecoder(bytes.NewReader(in))
	d.UseNumber()
	var parts []string
	for {
		var v any
		if err := d.Decode(&v); err != nil {
			if err == io.EOF {
				break
			}
			parts = append(parts, "err:"+err.Error())
			break
		}
		parts = append(parts, render(v))
	}
	return strings.Join(parts, "|")
}

func reencode(in []byte, html, ind bool) string {
	d := json.NewDecoder(bytes.NewReader(in))
	d.UseNumber()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(html)
	if ind {
		enc.SetIndent(">", ".")
	}
	for {
		var v any
		if err := d.Decode(&v); err != nil {
			if err == io.EOF {
				break
			}
			return "err " + err.Error()
		}
		if err := enc.Encode(v); err != nil {
			return "err " + err.Error()
		}
	}
	return "ok " + hex.EncodeToString(b.Bytes())
}

func vmarshal(in []byte, html bool) string {
	d := json.NewDecoder(bytes.NewReader(in))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return "err " + err.Error()
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(html)
	if err := enc.Encode(v); err != nil {
		return "err " + err.Error()
	}
	return "ok " + hex.EncodeToString(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
}

func marshalStr(in []byte) string {
	b, err := json.Marshal(string(in))
	if err != nil {
		return "err " + err.Error()
	}
	return "ok " + hex.EncodeToString(b)
}

func htmlEscape(in []byte) string {
	var b bytes.Buffer
	json.HTMLEscape(&b, in)
	return "ok " + hex.EncodeToString(b.Bytes())
}

func raw(in []byte) string {
	var m json.RawMessage
	if err := json.Unmarshal(in, &m); err != nil {
		return "err " + err.Error()
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "err " + err.Error()
	}
	return "ok " + hex.EncodeToString(b)
}

func numAcc(in []byte) string {
	n := json.Number(string(in))
	i, ierr := n.Int64()
	f, ferr := n.Float64()
	is, fs := "i", "f"
	if ierr != nil {
		is = "i" + ierr.Error()
	} else {
		is = "i" + strconv.FormatInt(i, 10)
	}
	if ferr != nil {
		fs = "f" + ferr.Error()
	} else {
		fs = "f" + strconv.FormatInt(int64(math.Float64bits(f)), 10)
	}
	return is + "|" + fs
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
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "json: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
