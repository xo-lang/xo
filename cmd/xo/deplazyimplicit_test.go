package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestDepLazyImplicitEffects (task #1614): a dependency method whose
// receiver and result leave their effect argument out
// (`fn (p: Policy) auth() -> Auth { Auth{cache: p.cache, src: p.src} }`,
// azure runtime's BearerTokenPolicy.authorizer) has two implicit effect
// parameters that only its body ties together. The SSA builder's lazy check
// of the body (task #1518) checked its obligations after the whole-program
// solve, with the two still apart: "this value's type has effects `fx`,
// but the expected type `Cache[fx]` has `fx`" (XO0701), and the build
// failed whenever the builder checked the body itself rather than taking a
// speculative worker's entry: always with XO_FE_SPEC=1, in 5 of 16
// concurrent cold builds by default. xo check, an eager check, passes.
func TestDepLazyImplicitEffects(t *testing.T) {
	src := t.TempDir()
	mod := "module github.com/acme/pol\nedition preview\n"
	core := `pub interface Src[fx: Effects] {
  fn get(self, n: Int) -> Int ! Str uses (clock, fx)
}
`
	lib := `use github.com/acme/pol/core

pub struct Cache[fx: Effects] {
  pub src: core.Src[fx]
  pub clock: Clock[clock]
  last: Mutex[Int?]
}

pub fn cache[fx: Effects](src: core.Src[fx], clock: Clock[clock]) -> Cache[fx] {
  Cache{src: src, clock: clock, last: Mutex.new(None)}
}

pub fn (c: Cache) get() -> Int ! Str uses clock {
  c.src.get(1)
}

struct Auth[fx: Effects] {
  cache: Cache[fx]
  src: core.Src[fx]
  extra: Str
}

pub fn (a: Auth) n() -> Int ! Str uses clock {
  Ok(a.cache.get()? + a.src.get(2)?)
}

pub struct Handler[fx: Effects] {
  pub on: Option[fn(Auth[fx]) -> Int ! Str uses (clock, fx, sync)] = None
}

pub struct Policy[fx: Effects] {
  pub src: core.Src[fx]
  pub clock: Clock[clock]
  pub handler: Handler[fx] = Handler{}
  cache: Cache[fx]
}

pub fn policy[fx: Effects](src: core.Src[fx], clock: Clock[clock]) -> Policy[fx] {
  Policy{src: src, clock: clock, cache: cache(src, clock)}
}

pub fn (p: Policy) n() -> Int ! Str uses clock {
  match p.handler.on {
    Some(f) => f(p.auth("h"))
    None => p.auth("").n()
  }
}

fn (p: Policy) auth(extra: Str) -> Auth {
  Auth{cache: p.cache, src: p.src, extra: extra}
}
`
	modtest.WriteFiles(t, src, map[string]string{
		"github.com/acme/pol@v1.0.0/xo.mod":       mod,
		"github.com/acme/pol@v1.0.0/pol/pol.xo":   lib,
		"github.com/acme/pol@v1.0.0/core/core.xo": core,
	})
	modSetup(t, src)
	app := filepath.Join(t.TempDir(), "app")
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":  "module example.com/app\nedition preview\n",
		"main.xo": "use github.com/acme/pol/pol\n\nstruct Four {}\n\nfn (s: Four) get(n: Int) -> Int ! Str {\n  Ok(3 + n)\n}\n\nfn main(os: Os) {\n  os.stdio.println(\"${pol.policy(Four{}, os.clock).n().ok() ?? 0}\")\n}\n",
	})
	setenv(t, "XO_GET_CHECK", "0")
	xo(t, "get", "--dir", app, "github.com/acme/pol@v1.0.0").want(0)
	chdir(t, app)
	if r := xo(t, "check", "."); r.code != 0 {
		t.Fatalf("check: exit %d\n%s%s", r.code, r.out, r.err)
	}
	for _, spec := range []string{"1", ""} {
		setenv(t, "XO_FE_SPEC", spec)
		setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
		bin := filepath.Join(t.TempDir(), "app")
		r := xo(t, "build", "-o", bin, ".")
		if r.code != 0 || strings.Contains(r.out+r.err, "XO0701") {
			t.Errorf("XO_FE_SPEC=%q: build: exit %d, want 0 and no XO0701\n%s%s", spec, r.code, r.out, r.err)
			continue
		}
		if out, err := exec.Command(bin).Output(); err != nil || string(out) != "9\n" {
			t.Errorf("XO_FE_SPEC=%q: run: %v %q, want 9", spec, err, out)
		}
	}
}
