package main

import (
	"os"
	"strings"
	"testing"
)

// TestXoTestMaxMem checks task #1188: `xo test` gives each test process
// a heap budget (decision 0349's XO_MAX_MEM), so a test that allocates
// without end fails with the budget's line instead of taking the
// machine's memory. --max-mem sets the budget, an invalid size is a
// usage error, and with neither the flag nor XO_MAX_MEM a test process
// sees the default.
func TestXoTestMaxMem(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs tests")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := writeFiles(t, map[string]string{
		"grow/xo.mod": "module grow\n",
		"grow/lib.xo": "pub fn chunk(i: Int) -> Str { \"x\".repeat(4194304) + \"${i}\" }\n",
		"grow/lib_test.xo": `test "grows without end" {
  var keep: List[Str] = []
  var i = 0
  while true {
    keep.push(chunk(i))
    i += 1
  }
}

test "small" { expect(chunk(1).len()) == 4194305 }

test "sees its budget" uses env {
  expect((os.env.get("XO_MAX_MEM") ?? "").is_empty()) == false
}
`,
	})
	grow := dir + "/grow"
	r := xo(t, "test", "--count=1", "--max-mem=64M", "--run=grows", grow).want(1)
	if !strings.Contains(r.out+r.err, "grows without end") || !strings.Contains(r.out+r.err, "memory budget exceeded") || !strings.Contains(r.out+r.err, "more than XO_MAX_MEM (64 MB)") {
		t.Errorf("--max-mem=64M: the growing test did not fail with the budget line:\n%s\n%s", r.out, r.err)
	}
	if r := xo(t, "test", "--count=1", "--max-mem=64M", "--run=small", grow); r.code != 0 {
		t.Errorf("--max-mem=64M: a test under the budget failed (exit %d):\n%s\n%s", r.code, r.out, r.err)
	}
	r = xo(t, "test", "--max-mem=lots", grow).want(2)
	if !strings.Contains(r.err, "-max-mem") {
		t.Errorf("--max-mem=lots: want a usage error naming the flag:\n%s", r.err)
	}
	if os.Getenv("XO_MAX_MEM") == "" {
		// the default reaches the test process when nothing names a budget
		if r := xo(t, "test", "--count=1", "--real", "--run=sees", grow); r.code != 0 {
			t.Errorf("without --max-mem or XO_MAX_MEM the test process saw no budget (exit %d):\n%s\n%s", r.code, r.out, r.err)
		}
	}
}
