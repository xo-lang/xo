package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestStdioTermTestWorld: task #2226's FakeStdio forms, so tests need no
// terminal: size after set_tty (24 rows) and set_size, a set_size that
// changes the size sends Signal.WindowChange to Proc.notify's channel,
// and a read of an input hold_input keeps open fails with
// IoErr.Timeout while a read deadline is set.
func TestStdioTermTestWorld(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a module's tests")
	}
	var out, errb bytes.Buffer
	code := run(t, []string{"test", "testdata/term_testworld"}, &out, &errb)
	if code != 0 || !strings.Contains(out.String(), "ok: 4 passed") {
		t.Errorf("want the four tests to pass, exit %d:\n%s%s", code, out.String(), errb.String())
	}
}
