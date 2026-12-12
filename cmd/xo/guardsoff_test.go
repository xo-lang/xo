package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestScalingGuardsOff checks XO_TEST_GUARDS=off (task #2078): a scaling
// guard that fails on its timing (testing.growth over limit) passes with
// the variable set, while the guard's own check still runs: what
// internal/arm64's TestFrontCacheAcrossPrograms sets in its std pass,
// which failed when std:base32's guard measured 77.3 under the pass's 8
// jobs (ctier 8479eb1c73 on host 4). The forced failure: linear work
// gives growth about 8, over a limit of 2.
func TestScalingGuardsOff(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, ".build"))
	setenv(t, "XO_WORK", "off")
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod": "module example.com/guards\nedition preview\n",
		"lib.xo": `/// A serial chain of n multiplies (no vector form), so its time is
/// linear in n and long enough to time at n / 8.
pub fn chain(n: Int) -> Int {
  var s = 1
  for i in 0..n {
    s = (s * 31 + i) % 1000000007
  }
  s
}
`,
		"lib_test.xo": `use std/testing

test "a guard forced to fail on its timing" {
  let g = testing.growth(80000000, fn(n: Int) -> Int ! Str {
    Ok(chain(n))
  }, limit: 2.0)
  expect(g.or_fault("growth")) < 2.0
}

test "a guard's own check still runs" {
  let g = testing.growth(8, fn(n: Int) -> Int ! Str {
    if n == 8 { Err("checked ${n}") } else { Ok(n) }
  })
  expect(g.err()) == Some("checked 8")
}
`,
	})
	r := xo(t, "test", dir).want(1)
	if !strings.Contains(r.out+r.err, "1 failed") || !strings.Contains(r.out+r.err, "a guard forced to fail on its timing") {
		t.Fatalf("xo test without XO_TEST_GUARDS: want the timing guard to fail:\n%s\n%s", r.out, r.err)
	}
	setenv(t, "XO_TEST_GUARDS", "off")
	r = xo(t, "test", dir).want(0)
	if !strings.Contains(r.out, "2 passed") {
		t.Errorf("xo test with XO_TEST_GUARDS=off: %s %s", r.out, r.err)
	}
}
