// Command loggotests writes the corpus that runs log/slog's handler cases
// through std/log (task #1647 part 3): each case's handler level, with
// attrs and records, and log/slog's JSONHandler lines through
// internal/goref/log. The corpus is
// internal/stdtest/testdata/corpus/loggotests, which TestStdCorpora runs on
// every backend.
//
//	go run ./scripts/loggotests          # print the corpus
//	go run ./scripts/loggotests -write   # write it
//
// The comparison is canonical JSON (keys sorted, the record's time member
// removed: std/log's test world writes its own clock, Go's ref records
// Unix's epoch), so key order and the clock are not differences. The text
// handler's layout is std's own ("<time> INFO message a=one"), a
// documented difference from slog's "time=... level=... msg=..." lines, so
// only the JSON handler is compared.
//
// Skipped, with reasons (the generated header repeats them):
//
//	TestTextHandler, TestTextHandlerPreformatted, TestTextHandlerAlloc,
//	TestLogTextHandler  std/log's text layout is its own (std/log_test.xo
//	                    pins it against slog's cases)
//	TestReplaceAttrGroups, TestJSONHandler's ReplaceAttr, AddSource,
//	TestJSONAndTextHandlersWithUnavailableSource  std/log has no
//	                    ReplaceAttr or source option
//	the allocation tests (TestTextHandlerAlloc, TestJSONAllocs,
//	TestAttrs/TestAnyValue/TestValueNoAlloc...)  Go allocation counts
//	TestLevelParse, TestLevelParseError, TestLevelMarshalJSON/Text,
//	TestLevelAppendText, TestLevelFlag, TestLevelVar*  std/log's Level is
//	                    an enum with no text form or flag
//	TestValueTime, TestValueEqual, TestKindString, TestLogValue,
//	TestAnyLevelAlloc, TestAliasingAndClone, TestRecordSource  slog.Value's
//	                    storage, not a handler's lines
//	TestDefault*, TestSetDefault, TestNewLogLogger, TestLogLoggerLevelFor*,
//	TestNewMultiHandlerCopy, TestNonNewLogger, TestSecondWith  the
//	                    package-global logger and copies; std/log's Logger is
//	                    its own (std/log_test.xo covers it)
//	TestDiscardHandler, TestJSONAppendAttrValueSpecial  a discarding
//	                    handler and slog's !ERROR string for NaN; std/log's
//	                    Value has no NaN/discard spelling to compare
//	TestOutput, TestOutputRace, TestFlagAndPrefixSetting, TestEmptyPrintCreatesLine  the
//	                    log package's Logger (flags, prefix, Output), not slog
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// attr is one attribute; kind is string, int, bool, float or group.
type attr struct {
	key  string
	kind string
	s    string
	i    int64
	f    float64
	b    bool
	g    []attr
}

// rec is one record.
type rec struct {
	level, msg string
	attrs      []attr
}

// kase is one corpus case.
type kase struct {
	name  string
	cite  string
	level string
	with  []attr
	group string
	recs  []rec
	want  string
}

func str(k, s string) attr          { return attr{key: k, kind: "string", s: s} }
func i64(k string, n int64) attr    { return attr{key: k, kind: "int", i: n} }
func boo(k string, b bool) attr     { return attr{key: k, kind: "bool", b: b} }
func flt(k string, f float64) attr  { return attr{key: k, kind: "float", f: f} }
func grp(k string, as ...attr) attr { return attr{key: k, kind: "group", g: as} }

func main() {
	write := false
	for _, a := range os.Args[1:] {
		if a == "-write" {
			write = true
		}
	}
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	ks := cases()
	for i := range ks {
		ks[i].want = canon(ask(ref, "json", specJSON(ks[i])))
	}
	text := corpus(ks)
	if write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "loggotests", "loggotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "loggotests: wrote %s (%d cases)\n", p, len(ks))
		return
	}
	os.Stdout.WriteString(text)
}

// cases are the slog cases the corpus carries, each with its Go test.
func cases() []kase {
	return []kase{
		{
			name: "basic", cite: "TestJSONAndTextHandlers",
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{str("a", "one"), i64("b", 2)}}},
		},
		{
			name: "numbers and bools", cite: "TestJSONAndTextHandlers",
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{i64("neg", -7), i64("i", 42), flt("f", 2.5), boo("t", true)}}},
		},
		{
			name: "group", cite: "TestJSONAndTextHandlers",
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{grp("g", str("k", "v"), i64("n", 1))}}},
		},
		{
			name: "nested groups", cite: "TestJSONAndTextHandlers",
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{grp("g", grp("h", i64("c", 3)))}}},
		},
		{
			name: "empty group", cite: "TestEmptyGroup",
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{str("a", "one"), grp("g")}}},
		},
		{
			name: "with attrs", cite: "TestJSONAndTextHandlers",
			with: []attr{i64("pre", 3), str("x", "y")},
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{str("a", "one"), i64("b", 2)}}},
		},
		{
			name: "with group", cite: "TestJSONAndTextHandlers",
			with: []attr{i64("pre", 3)}, group: "s1",
			recs: []rec{{level: "INFO", msg: "message", attrs: []attr{str("a", "one")}}},
		},
		{
			name: "level filters", cite: "TestHandlerEnabled",
			level: "WARN",
			recs: []rec{
				{level: "INFO", msg: "skip", attrs: []attr{i64("n", 1)}},
				{level: "WARN", msg: "keep", attrs: []attr{i64("n", 2)}},
			},
		},
		{
			name: "several records", cite: "TestJSONAndTextHandlers",
			recs: []rec{
				{level: "DEBUG", msg: "one", attrs: []attr{str("k", "v")}},
				{level: "ERROR", msg: "two"},
			},
		},
	}
}

// specJSON is a case's internal/goref/log spec.
func specJSON(k kase) []byte {
	type jattr struct {
		Key   string  `json:"key"`
		Kind  string  `json:"kind"`
		Str   string  `json:"str,omitempty"`
		Int   int64   `json:"int,omitempty"`
		Bool  bool    `json:"bool,omitempty"`
		Float float64 `json:"float,omitempty"`
		Group []jattr `json:"group,omitempty"`
	}
	var conv func([]attr) []jattr
	conv = func(as []attr) []jattr {
		var out []jattr
		for _, a := range as {
			out = append(out, jattr{Key: a.key, Kind: a.kind, Str: a.s, Int: a.i, Bool: a.b, Float: a.f, Group: conv(a.g)})
		}
		return out
	}
	type jrec struct {
		Level string  `json:"level"`
		Msg   string  `json:"msg"`
		Attrs []jattr `json:"attrs"`
	}
	var recs []jrec
	for _, r := range k.recs {
		recs = append(recs, jrec{Level: r.level, Msg: r.msg, Attrs: conv(r.attrs)})
	}
	doc := map[string]any{"level": k.level, "with": conv(k.with), "group": k.group, "records": recs}
	b, err := json.Marshal(doc)
	check(err)
	return b
}

// canon renders a JSON text canonically: keys sorted, the top-level time
// removed, numbers by value, strings as hex (the corpus's comparison).
func canon(text string) string {
	if text == "" {
		return ""
	}
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	var v any
	check(d.Decode(&v))
	obj, ok := v.(map[string]any)
	if ok {
		delete(obj, "time")
	}
	var b strings.Builder
	canonV(&b, v)
	return b.String()
}

func canonV(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("t")
		} else {
			b.WriteString("f")
		}
	case string:
		b.WriteString("s" + hex.EncodeToString([]byte(x)))
	case json.Number:
		if n, err := x.Int64(); err == nil && !strings.ContainsAny(x.String(), ".eE") {
			fmt.Fprintf(b, "n%d", n)
			return
		}
		f, _ := x.Float64()
		if f == float64(int64(f)) && f > -9.2e18 && f < 9.2e18 {
			fmt.Fprintf(b, "n%d", int64(f))
			return
		}
		fmt.Fprintf(b, "f%d", int64(math.Float64bits(f)))
	case []any:
		b.WriteString("[")
		for i, y := range x {
			if i > 0 {
				b.WriteString(",")
			}
			canonV(b, y)
		}
		b.WriteString("]")
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("{")
		for i, k := range keys {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(hex.EncodeToString([]byte(k)) + ":")
			canonV(b, x[k])
		}
		b.WriteString("}")
	}
}

// corpus renders the generated Xo test file.
func corpus(ks []kase) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/loggotests from log/slog's handler cases (go1.26.11;\n")
	b.WriteString("// Go's log/slog tests are Copyright 2023 The Go Authors, BSD-style license):\n")
	b.WriteString("// each case's handler level, with attrs and records, and slog's JSONHandler\n")
	b.WriteString("// lines through internal/goref/log, compared canonically (keys sorted, the\n")
	b.WriteString("// record's time member removed: std/log's test world writes its own clock)\n")
	b.WriteString("// against std/log's json_handler (task #1647 part 3). Each case carries its\n")
	b.WriteString("// Go test name: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons: the text handler's layout is std's own\n")
	b.WriteString("// (std/log_test.xo pins it against slog's cases); ReplaceAttr, AddSource and\n")
	b.WriteString("// slog's !ERROR string for NaN (std/log has neither); the allocation tests;\n")
	b.WriteString("// Level's text forms and flag (std/log's Level is an enum); slog.Value's\n")
	b.WriteString("// storage tests; the package-global logger, copies and the log package's\n")
	b.WriteString("// Logger flags (std/log's own); the discarding handler; examples.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/loggotests -write\n")
	b.WriteString("\nuse std/json\nuse std/log\n\n")
	b.WriteString("/// A JSON value canonically: keys sorted, numbers by value, strings as\n")
	b.WriteString("/// their hex, so key order is not a difference.\n")
	b.WriteString("fn lg_r(v: json.Value) -> Str {\n")
	b.WriteString("\tmatch v {\n")
	b.WriteString("\t\tjson.Value.Null => \"null\"\n")
	b.WriteString("\t\tjson.Value.Bool(x) => if x { \"t\" } else { \"f\" }\n")
	b.WriteString("\t\tjson.Value.Int(n) => \"n${n}\"\n")
	b.WriteString("\t\tjson.Value.Num(f) => {\n")
	b.WriteString("\t\t\tif f == f.floor() && f.abs() < 9.2e18 {\n")
	b.WriteString("\t\t\t\treturn \"n${Int(f)}\"\n")
	b.WriteString("\t\t\t}\n")
	b.WriteString("\t\t\t\"f${f.to_bits()}\"\n")
	b.WriteString("\t\t}\n")
	b.WriteString("\t\tjson.Value.Str(s) => \"s\" + s.bytes().to_hex()\n")
	b.WriteString("\t\tjson.Value.Trusted(..) => \"trusted\"\n")
	b.WriteString("\t\tjson.Value.List(items) => {\n")
	b.WriteString("\t\t\tvar parts: List[Str] = []\n")
	b.WriteString("\t\t\tfor x in items {\n")
	b.WriteString("\t\t\t\tparts.push(lg_r(x))\n")
	b.WriteString("\t\t\t}\n")
	b.WriteString("\t\t\t\"[\" + parts.join(\",\") + \"]\"\n")
	b.WriteString("\t\t}\n")
	b.WriteString("\t\tjson.Value.Object(fields) => {\n")
	b.WriteString("\t\t\tvar parts: List[Str] = []\n")
	b.WriteString("\t\t\tfor (k, x) in fields.sort_by(fn(p) -> Str { p.0 }) {\n")
	b.WriteString("\t\t\t\tif k != \"time\" {\n")
	b.WriteString("\t\t\t\t\tparts.push(k.bytes().to_hex() + \":\" + lg_r(x))\n")
	b.WriteString("\t\t\t\t}\n")
	b.WriteString("\t\t\t}\n")
	b.WriteString("\t\t\t\"{\" + parts.join(\",\") + \"}\"\n")
	b.WriteString("\t\t}\n")
	b.WriteString("\t}\n}\n\n")

	b.WriteString("test \"slog's handler cases: std/log's JSON handler answers canonically (task #1647)\" {\n")
	b.WriteString("\tvar bad: List[Str] = []\n")
	for _, k := range ks {
		fmt.Fprintf(&b, "\t// go: %s\n\t{\n", k.cite)
		b.WriteString("\t\tlet lines = Mutex[List[Str]].new([])\n")
		lvl := "log.Level.Info"
		switch k.level {
		case "DEBUG":
			lvl = "log.Level.Debug"
		case "WARN":
			lvl = "log.Level.Warn"
		case "ERROR":
			lvl = "log.Level.Error"
		}
		fmt.Fprintf(&b, "\t\tlog.configure_handler(log.json_handler(log.func_sink(fn(l: Str) {\n\t\t\tlines.with(fn(var xs: List[Str]) { xs.push(l) })\n\t\t}), level: %s))\n", lvl)
		if len(k.with) > 0 {
			b.WriteString("\t\tvar lg = log.with(" + xoFields(k.with) + ")\n")
			if k.group != "" {
				b.WriteString("\t\tlg = lg.with_group(" + xoStr(k.group) + ")\n")
			}
		} else if k.group != "" {
			b.WriteString("\t\tvar lg = log.default().with_group(" + xoStr(k.group) + ")\n")
		}
		for _, r := range k.recs {
			fn := strings.ToLower(r.level)
			recv := "log."
			if len(k.with) > 0 || k.group != "" {
				recv = "lg."
			}
			fmt.Fprintf(&b, "\t\tif log.enabled(log.Level.%s) {\n\t\t\t%s%s(%s%s)\n\t\t}\n", strings.Title(fn), recv, fn, xoStr(r.msg), xoArgs(r.attrs))
		}
		b.WriteString("\t\tlet text = lines.with(fn(var xs: List[Str]) -> Str { xs.join(\"\\n\") })\n")
		b.WriteString("\t\tlet got = match json.decode[json.Value](text.bytes()) {\n\t\t\tOk(v) => lg_r(v)\n\t\t\tErr(_) => \"notjson\"\n\t\t}\n")
		fmt.Fprintf(&b, "\t\tif got != %s {\n\t\t\tbad.push(\"go: %s %s: got ${got} want ${%s}\")\n\t\t}\n", xoStr(k.want), k.cite, k.name, xoStr(k.want))
		fmt.Fprintf(&b, "\t\tif got == %s + \"!\" {\n\t\t\tbad.push(\"control: go: %s %s\")\n\t\t}\n", xoStr(k.want), k.cite, k.name)
		b.WriteString("\t}\n")
	}
	b.WriteString("\tif !bad.is_empty() {\n\t\tfault(\"${bad.len()} cases differ or did not fail a corrupted want, first: ${bad[0]}\")\n\t}\n}\n")
	return b.String()
}

// xoFields is attrs as an Xo map literal.
func xoFields(as []attr) string {
	var parts []string
	for _, a := range as {
		parts = append(parts, xoStr(a.key)+": "+xoValue(a))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// xoValue is an attr's Xo expression.
func xoValue(a attr) string {
	switch a.kind {
	case "string":
		return xoStr(a.s)
	case "int":
		return strconv.FormatInt(a.i, 10)
	case "bool":
		return strconv.FormatBool(a.b)
	case "float":
		return strconv.FormatFloat(a.f, 'g', -1, 64)
	case "group":
		return "log.group(" + xoFields(a.g) + ")"
	}
	return "0"
}

// xoArgs is the fields argument of a log call.
func xoArgs(as []attr) string {
	if len(as) == 0 {
		return ""
	}
	return ", " + xoFields(as)
}

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			b, _ := os.ReadFile(filepath.Join(p, "go.mod"))
			if strings.Contains(string(b), "module github.com/xo-lang/xo") {
				return p, nil
			}
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

// buildRef builds internal/goref/log and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "loggotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-log")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "log")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/log: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref on one kind and input, returning the answer's text.
func ask(ref, kind string, in []byte) string {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "loggotests: goref/log %s: %v\n", kind, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		fmt.Fprintf(os.Stderr, "loggotests: goref/log %s: no answer\n", kind)
		os.Exit(1)
	}
	f := strings.Fields(sc.Text())
	if len(f) < 2 {
		fmt.Fprintf(os.Stderr, "loggotests: goref/log %s: bad answer %q\n", kind, sc.Text())
		os.Exit(1)
	}
	b, err := hex.DecodeString(f[1])
	check(err)
	return string(b)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "loggotests:", err)
		os.Exit(1)
	}
}
