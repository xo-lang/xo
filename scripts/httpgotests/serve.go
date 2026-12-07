package main

// Part 5 of task #1643: net/http's server validation tables through
// std/http's server. TestServerValidatesHostHeader and
// TestServerValidatesHeaders (serve_test.go) each write one raw request to
// a server whose handler does nothing and check the status. Their rows
// are read with go/ast and the raw requests built as the tests build them;
// Go's status comes from a net/http Server on a loopback listener, the
// request written raw and the reply read with ReadResponse (a recorded
// loopback). The rows go into a marked block of std/native/http_test.xo,
// whose test sends each to http.server over loopback.

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type serveRow struct {
	T    string
	Raw  string
	Want string
}

func serveInputs(dir string) ([]serveRow, int, error) {
	fset := token.NewFileSet()
	st, err := parser.ParseFile(fset, filepath.Join(dir, "serve_test.go"), nil, 0)
	if err != nil {
		return nil, 0, err
	}
	var rows []serveRow
	skippedN := 0
	tl := testsLit(funcBody(st, "TestServerValidatesHostHeader"))
	if tl == nil {
		return nil, 0, fmt.Errorf("TestServerValidatesHostHeader has no tests literal")
	}
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		proto, ok1 := strExpr(el.Elts[0])
		host, ok2 := strExpr(el.Elts[1])
		if !ok1 || !ok2 {
			skippedN++
			continue
		}
		mt := "GET / "
		if !strings.HasPrefix(proto, "HTTP/") {
			mt = ""
		}
		rows = append(rows, serveRow{T: "TestServerValidatesHostHeader", Raw: mt + proto + "\r\n" + host + "\r\n"})
	}
	tl = testsLit(funcBody(st, "TestServerValidatesHeaders"))
	if tl == nil {
		return nil, 0, fmt.Errorf("TestServerValidatesHeaders has no tests literal")
	}
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		h, ok := strExpr(el.Elts[0])
		if !ok {
			skippedN++
			continue
		}
		rows = append(rows, serveRow{T: "TestServerValidatesHeaders", Raw: "GET / HTTP/1.1\r\nHost: foo\r\n" + h + "\r\n"})
	}
	return rows, skippedN, nil
}

const serveProgram = `package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

type serveRow struct {
	T    string
	Raw  string
	Want string
}

func main() {
	var rows []serveRow
	if err := json.NewDecoder(os.Stdin).Decode(&rows); err != nil {
		panic(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	// a ServeMux with "/" as the Router the Xo side serves (std/http's
	// server always routes): the Go tests' bare HandlerFunc answers 200
	// where a ServeMux answers a request target * with 400 and
	// redirects a CONNECT's empty path
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(http.ResponseWriter, *http.Request) {})
	srv := &http.Server{
		ErrorLog: log.New(io.Discard, "", 0),
		Handler:  mux,
	}
	go srv.Serve(ln)
	for i, r := range rows {
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			panic(err)
		}
		c.SetDeadline(time.Now().Add(10 * time.Second))
		c.Write([]byte(r.Raw))
		res, err := http.ReadResponse(bufio.NewReader(c), nil)
		if err != nil {
			rows[i].Want = "noresp"
		} else {
			rows[i].Want = strconv.Itoa(res.StatusCode)
		}
		c.Close()
	}
	json.NewEncoder(os.Stdout).Encode(rows)
}
`

func serveAnswers(rows []serveRow, goMod string) error {
	tmp, err := os.MkdirTemp("", "httpgotests-serve")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "main.go"), []byte(serveProgram), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(goMod), 0o644); err != nil {
		return err
	}
	in, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GO111MODULE=on", "GODEBUG=", "GOFLAGS=-mod=mod")
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("the serve program: %v\n%s", err, stderr.String())
	}
	var got []serveRow
	if err := json.Unmarshal(out, &got); err != nil {
		return err
	}
	if len(got) != len(rows) {
		return fmt.Errorf("the serve program answered %d of %d", len(got), len(rows))
	}
	copy(rows, got)
	return nil
}

const serveBegin = "// BEGIN scripts/httpgotests serve rows"
const serveEnd = "// END scripts/httpgotests serve rows"

func serveBlock(rows []serveRow, skippedN int, goVersion string) string {
	var b strings.Builder
	b.WriteString(serveBegin + "\n")
	fmt.Fprintf(&b, `// net/http's server validation tables (%s; Go's net/http tests are
// Copyright 2009 The Go Authors, BSD-style license) through http.server
// (task #1643, part 5): TestServerValidatesHostHeader's and
// TestServerValidatesHeaders' raw requests, built as the tests build them,
// each sent over loopback to a server whose handler answers 200 with no
// body; Go's status is a net/http Server's on loopback with a ServeMux
// whose "/" handler does nothing (the tests' bare handler is not a
// router, which std/http's server always is), read with ReadResponse ("noresp" when it sent none). %d
// table elements whose request is built at run time are not here. Do not
// edit: regenerate with go run ./scripts/httpgotests -write.

/// (Go test, raw request hex, Go's status)
const SV_GO: List[(Str, Str, Str)] = [
`, goVersion, skippedN)
	for _, r := range rows {
		fmt.Fprintf(&b, "  // go: %s\n  (%s, %s, %s),\n", r.T, xoStr(r.T), xoStr(hex.EncodeToString([]byte(r.Raw))), xoStr(r.Want))
	}
	b.WriteString(`]

/// The status in a reply, "noresp" when the server closed first.
fn sv_go_status(text: Str) -> Str {
  if !text.starts_with("HTTP/") {
    return "noresp"
  }
  text.split(" ").get(1) ?? "noresp"
}

/// The rows whose status is not Go's.
fn sv_go_check[fx: Effects](send: fn(Bytes) -> Str uses fx, rows: List[(Str, Str, Str)]) -> List[Str] uses fx {
  var bad: List[Str] = []
  for r in rows {
    let raw = Bytes.from_hex(r.1).or_fault("hex")
    let got = sv_go_status(send(raw))
    if got != r.2 {
      bad.push("${r.0} ${raw.to_str_lossy().quote()}: got ${got}, Go ${r.2}")
    }
  }
  bad
}

test "net/http's server validation tables agree with http.server (task #1643)" {
  let l = os.net.listen("127.0.0.1:0").or_fault("listen")
  var r = http.router()
  r.handle("/", fn(_req) { http.text(200, "") })
  let hs = http.server(l, r)
  scope s {
    s.spawn_background(fn() { hs.serve().ignore_err("the test ends the server") })
    // the reply to one raw request (os is the test's capability)
    let send = fn(raw: Bytes) -> Str {
      let c = os.net.dial(hs.addr()).or_fault("dial")
      c.write(raw).or_fault("write")
      var text = ""
      while !wire_complete(text) {
        match c.read(4096) {
          Ok(Some(b)) => text = text + b.to_str_lossy()
          _ => break
        }
      }
      c.close()
      text
    }
    let bad = sv_go_check(send, SV_GO)
    if !bad.is_empty() {
      fault("${bad.len()} of ${SV_GO.len()} cases differ:\n${bad.join("\n")}")
    }
    // the rows catch a wrong answer: every corrupted status differs
    let diff = sv_go_check(send, SV_GO.map(fn(x) -> (Str, Str, Str) { (x.0, x.1, x.2 + "!") }))
    expect(diff.len()) == SV_GO.len()
  }
}
`)
	b.WriteString(serveEnd + "\n")
	return b.String()
}

// runServe writes the serve rows into std/native/http_test.xo's marked
// block (appended the first time).
func runServe(root, dir, goVersion, goMod string, write bool) error {
	rows, skippedN, err := serveInputs(dir)
	if err != nil {
		return err
	}
	if err := serveAnswers(rows, goMod); err != nil {
		return err
	}
	block := serveBlock(rows, skippedN, goVersion)
	if !write {
		fmt.Print(block)
		return nil
	}
	p := filepath.Join(root, "std", "native", "http_test.xo")
	old, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(old)
	i, j := strings.Index(s, serveBegin), strings.Index(s, serveEnd)
	switch {
	case i < 0 && j < 0:
		s = strings.TrimRight(s, "\n") + "\n\n" + block
	case i >= 0 && j > i:
		s = s[:i] + block + s[j+len(serveEnd)+1:]
	default:
		return fmt.Errorf("%s: unbalanced %q markers", p, serveBegin)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}
