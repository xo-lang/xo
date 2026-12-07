package main

// Parts 6 and 7 of task #1643: net/http's TestShouldCopyHeaderOnRedirect
// and TestReferer
// (client_test.go) through the client's redirect rule
// (std/native/llrt/http1.xo copy_on_redirect). Go's
// shouldCopyHeaderOnRedirect is unexported (the test reaches it through
// export_test.go), so a row's answer is the test's own want, the value
// Go's test asserts for it.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type redirRow struct {
	From, To string
	Want     bool
}

type refRow struct {
	Last, New, Explicit, Want string
}

// refererInputs is TestReferer's rows: refererForURL is unexported too, so
// each want is the test's own.
func refererInputs(dir string) ([]refRow, error) {
	fset := token.NewFileSet()
	ct, err := parser.ParseFile(fset, filepath.Join(dir, "client_test.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	tl := testsLit(funcBody(ct, "TestReferer"))
	if tl == nil {
		return nil, fmt.Errorf("TestReferer has no tests literal")
	}
	var rows []refRow
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		var r refRow
		for _, f := range []struct {
			key string
			dst *string
		}{{"lastReq", &r.Last}, {"newReq", &r.New}, {"explicitRef", &r.Explicit}, {"want", &r.Want}} {
			if x := field(el, f.key, -1); x != nil {
				v, ok := strExpr(x)
				if !ok {
					return nil, fmt.Errorf("TestReferer: %s is not literal", f.key)
				}
				*f.dst = v
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func redirectInputs(dir string) ([]redirRow, error) {
	fset := token.NewFileSet()
	ct, err := parser.ParseFile(fset, filepath.Join(dir, "client_test.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	tl := testsLit(funcBody(ct, "TestShouldCopyHeaderOnRedirect"))
	if tl == nil {
		return nil, fmt.Errorf("TestShouldCopyHeaderOnRedirect has no tests literal")
	}
	var rows []redirRow
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		a, ok1 := strExpr(el.Elts[0])
		b, ok2 := strExpr(el.Elts[1])
		w, ok3 := el.Elts[2].(*ast.Ident)
		if !ok1 || !ok2 || !ok3 {
			return nil, fmt.Errorf("TestShouldCopyHeaderOnRedirect: a row is not literal")
		}
		rows = append(rows, redirRow{From: a, To: b, Want: w.Name == "true"})
	}
	return rows, nil
}

const redirBegin = "// BEGIN scripts/httpgotests redirect rows"
const redirEnd = "// END scripts/httpgotests redirect rows"

func redirBlock(rows []redirRow, refs []refRow, goVersion string) string {
	var b strings.Builder
	b.WriteString(redirBegin + "\n")
	fmt.Fprintf(&b, `// net/http's TestShouldCopyHeaderOnRedirect (%s; Go's net/http tests
// are Copyright 2009 The Go Authors, BSD-style license) through
// copy_on_redirect (task #1643, part 6): whether a redirect from the
// first URL to the second keeps Authorization and cookies. Go's
// shouldCopyHeaderOnRedirect is unexported, so each want is the one Go's
// test asserts. Do not edit: regenerate with go run ./scripts/httpgotests
// -write.

/// (initial URL, redirect URL, Go's answer)
const RD_GO: List[(Str, Str, Bool)] = [
`, goVersion)
	for _, r := range rows {
		fmt.Fprintf(&b, "  // go: TestShouldCopyHeaderOnRedirect\n  (%s, %s, %t),\n", xoStr(r.From), xoStr(r.To), r.Want)
	}
	b.WriteString(`]

/// net/http's TestReferer through referer_for: (the last URL, the
/// redirect URL, the Referer the request set, Go's answer; each the test's
/// own, as refererForURL is unexported)
const RF_GO: List[(Str, Str, Str, Str)] = [
`)
	for _, r := range refs {
		fmt.Fprintf(&b, "  // go: TestReferer\n  (%s, %s, %s, %s),\n", xoStr(r.Last), xoStr(r.New), xoStr(r.Explicit), xoStr(r.Want))
	}
	b.WriteString(`]

test "net/http's TestReferer agrees with referer_for (task #1643)" {
  var bad: List[Str] = []
  for r in RF_GO {
    let scheme = match r.1.find("://") {
      Some(i) => r.1[..i]
      None => ""
    }
    let got = referer_for(r.0, scheme, r.2)
    if got != r.3 {
      bad.push("${r.0} => ${r.1} (${r.2}): got ${got}, Go ${r.3}")
    }
  }
  expect(bad) == []
}

/// The host field of an absolute URL (between "//" and the next "/").
fn rd_host(u: Str) -> Str {
  let rest = match u.find("//") {
    Some(i) => u[i + 2..]
    None => u
  }
  match rest.find("/") {
    Some(i) => rest[..i]
    None => rest
  }
}

test "net/http's TestShouldCopyHeaderOnRedirect agrees with copy_on_redirect (task #1643)" {
  var bad: List[Str] = []
  for r in RD_GO {
    if copy_on_redirect(rd_host(r.0), rd_host(r.1)) != r.2 {
      bad.push("${r.0} => ${r.1}: Go ${r.2}")
    }
  }
  expect(bad) == []
}
`)
	b.WriteString(redirEnd + "\n")
	return b.String()
}

// runRedirect writes the rows into std/native/llrt/http1_test.xo's
// marked block (appended the first time).
func runRedirect(root, dir, goVersion string, write bool) error {
	rows, err := redirectInputs(dir)
	if err != nil {
		return err
	}
	refs, err := refererInputs(dir)
	if err != nil {
		return err
	}
	block := redirBlock(rows, refs, goVersion)
	if !write {
		fmt.Print(block)
		return nil
	}
	p := filepath.Join(root, "std", "native", "llrt", "http1_test.xo")
	old, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(old)
	i, j := strings.Index(s, redirBegin), strings.Index(s, redirEnd)
	switch {
	case i < 0 && j < 0:
		s = strings.TrimRight(s, "\n") + "\n\n" + block
	case i >= 0 && j > i:
		s = s[:i] + block + s[j+len(redirEnd)+1:]
	default:
		return fmt.Errorf("%s: unbalanced %q markers", p, redirBegin)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}

// methodRedirects is a testRedirectsByMethod call's table and log:
// TestPostRedirects and TestDeleteRedirects (part 7). The log of
// requests the server saw is the test's own wantSegments.
type methodRedirects struct {
	Test, Method string
	Rows         [][3]string // suffix, want status, body
	Log          []string
}

func methodRedirectInputs(dir string) ([]methodRedirects, error) {
	fset := token.NewFileSet()
	ct, err := parser.ParseFile(fset, filepath.Join(dir, "client_test.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var out []methodRedirects
	for _, name := range []string{"TestPostRedirects", "TestDeleteRedirects"} {
		body := funcBody(ct, name)
		if body == nil {
			return nil, fmt.Errorf("client_test.go has no %s", name)
		}
		m := methodRedirects{Test: name}
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				if len(n.Rhs) != 1 {
					return true
				}
				cl, ok := n.Rhs[0].(*ast.CompositeLit)
				if !ok {
					return true
				}
				id, _ := n.Lhs[0].(*ast.Ident)
				if id == nil {
					return true
				}
				if id.Name == "wantSegments" {
					m.Log = lits(cl)
				} else if strings.HasSuffix(id.Name, "RedirectTests") {
					for _, e := range cl.Elts {
						el := e.(*ast.CompositeLit)
						suffix, _ := strExpr(el.Elts[0])
						code := ""
						if l, ok := el.Elts[1].(*ast.BasicLit); ok {
							code = l.Value
						}
						bodyS, _ := strExpr(el.Elts[2])
						m.Rows = append(m.Rows, [3]string{suffix, code, bodyS})
					}
				}
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "testRedirectsByMethod" && len(n.Args) >= 3 {
					m.Method, _ = strExpr(n.Args[2])
				}
			}
			return true
		})
		if m.Method == "" || len(m.Rows) == 0 || len(m.Log) == 0 {
			return nil, fmt.Errorf("%s: no method, table or wantSegments", name)
		}
		out = append(out, m)
	}
	return out, nil
}

const rmBegin = "// BEGIN scripts/httpgotests method redirect rows"
const rmEnd = "// END scripts/httpgotests method redirect rows"

func rmBlock(ms []methodRedirects, goVersion string) string {
	var b strings.Builder
	b.WriteString(rmBegin + "\n")
	fmt.Fprintf(&b, `// net/http's TestPostRedirects and TestDeleteRedirects (%s; Go's net/http
// tests are Copyright 2009 The Go Authors, BSD-style license) against the
// client (task #1643, part 7): each request goes with its body to a
// loopback server that logs "METHOD URI \"BODY\"" and answers ?code=N with
// N and a Location to ?code=FIRST&next=REST of its next list, as
// testRedirectsByMethod's handler; the status and the whole log are the
// test's own. Do not edit: regenerate with go run ./scripts/httpgotests -write.

/// (Go test, method, rows "SUFFIX\tSTATUS\tBODY" joined by "\n", Go's log)
const RM_GO: List[(Str, Str, Str, Str)] = [
`, goVersion)
	for _, m := range ms {
		var rows []string
		for _, r := range m.Rows {
			rows = append(rows, r[0]+"\t"+r[1]+"\t"+r[2])
		}
		fmt.Fprintf(&b, "  // go: %s\n  (%s, %s, %s, %s),\n", m.Test, xoStr(m.Test), xoStr(m.Method), xoStr(strings.Join(rows, "\n")), xoStr(strings.Join(m.Log, "\n")))
	}
	b.WriteString(`]

test "net/http's TestPostRedirects and TestDeleteRedirects agree with the client (task #1643)" uses net {
  for m in RM_GO {
    let l = os.net.listen("127.0.0.1:0").or_fault("listen")
    let base = "http://${l.addr()}"
    let log: Chan[Str] = Chan.new(64)
    var r = http.router()
    r.handle("/", fn(req: http.Request) -> http.Response {
      let uri = if req.raw_query().is_empty() { req.path } else { "${req.path}?${req.raw_query()}" }
      log.send("${req.method} ${uri} ${req.body.to_str_lossy().quote()}")
      match req.query("code") {
        None => http.Response{status: 200, headers: {}, body: b""}
        Some(v) => {
          var location = base
          if let Some(next) = req.query("next") {
            let (first, rest) = match next.find(",") {
              Some(i) => (next[..i], next[i + 1..])
              None => (next, "")
            }
            location = "${location}?code=${first}"
            if !rest.is_empty() {
              location = "${location}&next=${rest}"
            }
          }
          let code = Int.parse(v) ?? 0
          let headers: Map[Str, Str] = if code / 100 == 3 { {"Location": location} } else { {} }
          http.Response{status: code, headers: headers, body: b""}
        }
      }
    })
    let hs = http.server(l, r)
    scope s {
      s.spawn_background(fn() { hs.serve().ignore_err("the test ends the server") })
      let c = http.client(os.net)
      for row in m.2.split("\n") {
        let f = row.split("\t")
        let resp = c.send(http.new_request(m.1, base + f[0], body: f[2].bytes())).or_fault("${m.1} ${f[0]}")
        expect("${m.0} ${f[0]}: ${resp.status}") == "${m.0} ${f[0]}: ${f[1]}"
      }
    }
    var got: List[Str] = []
    while let Some(x) = log.try_recv() {
      got.push(x)
    }
    expect(got.join("\n")) == m.3
  }
}
`)
	b.WriteString(rmEnd + "\n")
	return b.String()
}

// runMethodRedirects writes the rows into std/native/http_test.xo's
// marked block (appended the first time).
func runMethodRedirects(root, dir, goVersion string, write bool) error {
	ms, err := methodRedirectInputs(dir)
	if err != nil {
		return err
	}
	block := rmBlock(ms, goVersion)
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
	i, j := strings.Index(s, rmBegin), strings.Index(s, rmEnd)
	switch {
	case i < 0 && j < 0:
		s = strings.TrimRight(s, "\n") + "\n\n" + block
	case i >= 0 && j > i:
		s = s[:i] + block + s[j+len(rmEnd)+1:]
	default:
		return fmt.Errorf("%s: unbalanced %q markers", p, rmBegin)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}
