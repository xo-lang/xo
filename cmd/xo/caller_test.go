package main

import (
	"bytes"
	"strings"
	"testing"
)

// Caller location (core 6.6, decision 0800, task #1699): the checker's
// rules. CallSite.caller() only in a function marked `uses caller`
// (XO1406, a closure inside one included), a marked function only called
// directly (XO1407), and a marked method satisfies no interface method.
// The sites themselves are the caller_location golden on every backend.
func TestCallerLocationCheck(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      []string // codes, in order; none for a clean check
	}{
		{"clean", `fn note(msg: Str) -> Str uses caller {
  let at = CallSite.caller()
  "${at.file}:${at.line} ${at.function} ${msg}"
}

fn wrap(msg: Str) -> Str uses caller { note(msg) }

fn main(os: Os) uses stdio {
  os.stdio.println(wrap("x"))
  let f = fn(m: Str) -> Str { note(m) }
  os.stdio.println(f("y"))
}
`, nil},
		{"read outside", `fn plain() -> Int {
  CallSite.caller().line
}

fn main(os: Os) uses stdio {
  os.stdio.println("${plain()}")
}
`, []string{"XO1406"}},
		{"read in a closure", `fn marked() -> Int uses caller {
  let f = fn() -> Int { CallSite.caller().line }
  f()
}

fn main(os: Os) uses stdio {
  os.stdio.println("${marked()}")
}
`, []string{"XO1406"}},
		{"function value", `fn marked() -> Int uses caller {
  CallSite.caller().line
}

fn main(os: Os) uses stdio {
  let g = marked
  os.stdio.println("${g()}")
}
`, []string{"XO1407"}},
		{"method value", `struct B {
  n: Int
}

fn (b: B) at() -> Int uses caller {
  CallSite.caller().line + b.n
}

fn main(os: Os) uses stdio {
  let g = B{n: 1}.at
  os.stdio.println("${g()}")
}
`, []string{"XO1407"}},
		{"interface", `interface Liner {
  fn line(self) -> Int
}

struct B {
  n: Int
}

fn (b: B) line() -> Int uses caller {
  CallSite.caller().line + b.n
}

fn show(l: Liner) -> Int { l.line() }

fn main(os: Os) uses stdio {
  os.stdio.println("${show(B{n: 1})}")
}
`, []string{"XO0401"}},
		{"interface unmarked", `interface Liner {
  fn line(self) -> Int
}

struct B {
  n: Int
}

fn (b: B) line() -> Int {
  b.n
}

fn show(l: Liner) -> Int { l.line() }

fn main(os: Os) uses stdio {
  os.stdio.println("${show(B{n: 1})}")
}
`, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := writeFiles(t, map[string]string{"xo.mod": "module c\n", "main.xo": c.src})
			var out, errOut bytes.Buffer
			code := run(t, []string{"check", "--json", dir}, &out, &errOut)
			var got []string
			for _, l := range strings.Split(out.String(), "\n") {
				if i := strings.Index(l, `"code": "XO`); i >= 0 {
					got = append(got, l[i+9:i+15])
				}
			}
			if c.want == nil {
				if code != 0 {
					t.Fatalf("exit %d, want a clean check\n%s%s", code, out.String(), errOut.String())
				}
				return
			}
			if code == 0 || strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Fatalf("exit %d, codes %v, want %v\n%s%s", code, got, c.want, out.String(), errOut.String())
			}
		})
	}
}
