package rt

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// The Go reference half of `xo test --fuzz --ref` (decision 0764 items 7
// and 8) for the Go backend; compiler/xo/test.xo's ref_* functions do the
// same for the native backends.

// expectCall is one testing.Gen.expect of a case: what the reference
// program is asked (kind, the input in hex) and Xo's answer.
type expectCall struct {
	kind, hex, answer string
}

func (e expectCall) key() string { return e.kind + " " + e.hex }

// The module testing.reference named in the last case (tests run one at
// a time).
var (
	propRefMu sync.Mutex
	propRef   string
)

func (x Testing_Gen) M_expect(_ *Task, kind string, input Bytes, answer string) {
	if kind == "" || strings.ContainsAny(kind, " \n") {
		FaultHere("testing.Gen.expect: kind %q is not a word", kind)
	}
	if strings.Contains(answer, "\n") {
		FaultHere("testing.Gen.expect: the answer is more than one line")
	}
	x.g.expects = append(x.g.expects, expectCall{kind: kind, hex: fmt.Sprintf("%x", []byte(input)), answer: answer})
}

// Testing_reference is testing.reference.
func Testing_reference(_ *Task, module string) {
	if module == "" || strings.ContainsAny(module, " \n") || strings.Contains(module, "..") {
		FaultHere("testing.reference: %q is not a module name", module)
	}
	propRefMu.Lock()
	propRef = module
	propRefMu.Unlock()
}

func takePropRef() string {
	propRefMu.Lock()
	defer propRefMu.Unlock()
	m := propRef
	propRef = ""
	return m
}

// expectMismatch is the report of the first expect whose answer is not
// the one in answers (by the expect's kind and input; one missing is not
// checked), "" when none differs.
func expectMismatch(calls []expectCall, answers map[string]string, who string) string {
	for _, c := range calls {
		if w, ok := answers[c.key()]; ok && w != c.answer {
			return fmt.Sprintf("expect %s %s: Xo answered %s, %s %s\n", c.kind, c.hex, quoteAnswer(c.answer), who, quoteAnswer(w))
		}
	}
	return ""
}

func quoteAnswer(a string) string { return strconv.Quote(a) }

// wantAnswers is a corpus file's stored answers (`want KIND HEX ANSWER`
// lines) by kind and input.
func wantAnswers(wants []string) map[string]string {
	m := map[string]string{}
	for _, w := range wants {
		f := strings.SplitN(w, " ", 3)
		if len(f) < 2 {
			continue
		}
		a := ""
		if len(f) == 3 {
			a = f[2]
		}
		m[f[0]+" "+f[1]] = a
	}
	return m
}

// goRef is a built reference program (internal/goref/MODULE).
type goRef struct {
	module, bin, err string
}

// buildRef builds internal/goref/module, found in the working directory
// (the test's module) or a directory above it, into dir.
func buildRef(module, dir string) *goRef {
	r := &goRef{module: module}
	wd, _ := os.Getwd()
	src := ""
	for d := wd; ; d = filepath.Dir(d) {
		if st, err := os.Stat(filepath.Join(d, "internal", "goref", module)); err == nil && st.IsDir() {
			src = filepath.Join(d, "internal", "goref", module)
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	if src == "" {
		r.err = fmt.Sprintf("the reference program internal/goref/%s is in no directory from %s up", module, wd)
		return r
	}
	r.bin = filepath.Join(dir, "goref-"+module)
	cmd := exec.Command("go", "build", "-o", r.bin, ".")
	cmd.Dir = src
	if out, err := cmd.CombinedOutput(); err != nil {
		r.err = fmt.Sprintf("go build of %s: %v\n%s", src, err, out)
	}
	return r
}

// ask sends calls to the reference program, one `ID KIND HEX` line each,
// and returns its answers (its `ID ANSWER` lines) by kind and input.
func (r *goRef) ask(calls []expectCall) (map[string]string, string) {
	if r.err != "" {
		return nil, r.err
	}
	var in bytes.Buffer
	for i, c := range calls {
		fmt.Fprintf(&in, "%d %s %s\n", i, c.kind, c.hex)
	}
	cmd := exec.Command(r.bin)
	cmd.Stdin = &in
	var errb bytes.Buffer
	cmd.Stderr = &errb
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Sprintf("the reference program %s: %v\n%s", r.module, err, errb.String())
	}
	m := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		id, a, _ := strings.Cut(sc.Text(), " ")
		i, err := strconv.Atoi(id)
		if err != nil || i < 0 || i >= len(calls) {
			return nil, fmt.Sprintf("the reference program %s printed %q, not `ID ANSWER`", r.module, sc.Text())
		}
		m[calls[i].key()] = a
	}
	for _, c := range calls {
		if _, ok := m[c.key()]; !ok {
			return nil, fmt.Sprintf("the reference program %s gave no answer for %s %s", r.module, c.kind, c.hex)
		}
	}
	return m, ""
}

// wantLines is the `want` lines of calls answered by answers.
func wantLines(calls []expectCall, answers map[string]string) []string {
	var out []string
	for _, c := range calls {
		if a, ok := answers[c.key()]; ok {
			out = append(out, "want "+c.key()+" "+a)
		}
	}
	return out
}
