package llvm

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestRaceSignalHandlersUnchecked checks the IR of the runtime's signal
// handlers in both --race modes: no function of them is sanitize_thread,
// each access, atomics included, is !nosanitize, and they do not call
// poll.ev, whose load the checked runtime's mode instruments. The handler may
// interrupt ThreadSanitizer while it holds a lock, and an atomic of its own
// then waits for that lock for ever: TestGoldenTasks/signal_notify hung for
// 125 minutes in public CI run 51315945211.
func TestRaceSignalHandlersUnchecked(t *testing.T) {
	dir := filepath.Join("testdata", "golden", "signal_notify")
	access := regexp.MustCompile(`^\s*(%\S+ = )?(load|store|atomicrmw|cmpxchg) `)
	for _, mode := range []struct {
		name string
		ir   func(string) ([]byte, error)
	}{{"--race", xotool.LLVMIRRace}, {"XO_TSAN_RUNTIME=1", xotool.LLVMIRRaceRuntime}} {
		ir, err := mode.ir(dir)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		atomics, in := 0, ""
		for _, l := range strings.Split(string(ir), "\n") {
			if strings.HasPrefix(l, "define ") {
				for _, f := range []string{`@"x.poll.on_signal"(`, `@"x.poll.on_quit"(`, `@"x.cabi.on_signal"(`, `@"x.cabi.on_quit"(`, "@xo_x_on_signal(", "@xo_x_on_quit("} {
					if strings.Contains(l, f) {
						in, seen[f] = f, true
						if !strings.Contains(l, " #13 ") {
							t.Errorf("%s: a signal handler is checked: %s", mode.name, l)
						}
					}
				}
				continue
			}
			if l == "}" {
				in = ""
			}
			if in == "" {
				continue
			}
			if strings.Contains(l, `@"x.poll.ev"(`) {
				t.Errorf("%s: %s calls poll.ev: %s", mode.name, in, strings.TrimSpace(l))
			}
			if access.MatchString(l) {
				if strings.Contains(l, "atomic") {
					atomics++
				}
				if !strings.Contains(l, "!nosanitize") {
					t.Errorf("%s: %s has a checked access: %s", mode.name, in, strings.TrimSpace(l))
				}
			}
		}
		if len(seen) != 6 || atomics < 6 {
			t.Errorf("%s: found %d of the 6 handler functions and %d atomics (at least 6), so this proves nothing", mode.name, len(seen), atomics)
		}
	}
}
