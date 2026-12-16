package stdtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestNativeCrashBundleRing: a `xo build --ring` binary run with
// XO_RING=N keeps the last N effects of main and of each accepted
// connection, and its crash bundle carries them (toolchain 11.3, task #844;
// std/rt replay.go's ring before decision 0746 stage 4). A bundle that
// kept every effect replays in a --seed build of the same program; one
// whose ring dropped effects, or whose effects went partly to another
// connection's ring, is refused with why; a binary built without --ring
// says that XO_RING does nothing; a bad XO_RING is named and the program
// runs without a ring.
func TestNativeCrashBundleRing(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("crash bundles are written on Linux and macOS")
	}
	xotool.EnableTestBinCache()
	build := func(t *testing.T, be, name string, flags ...string) string {
		res, err := xotool.Build([]string{filepath.Join("testdata", "crashbundle", name)}, xotool.Options{Backend: be, Flags: flags})
		if err != nil || res.Failed {
			t.Fatalf("build %s %v: %v %s", name, flags, err, res.Output)
		}
		return res.Binaries[xotool.Host()]
	}
	run := func(t *testing.T, bin, dir string, env ...string) (int, string, string) {
		cmd := testtmp.Guard(exec.Command(bin))
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), env...)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		err := cmd.Run()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), out.String(), errb.String()
		} else if err != nil {
			t.Fatal(err)
		}
		return 0, out.String(), errb.String()
	}
	// bundle runs bin with XO_RING=n and returns its one crash bundle's
	// path, its trace's header and the effect lines' count
	bundle := func(t *testing.T, bin, n string, code int) (string, map[string]any, int, string) {
		work := t.TempDir()
		crash := filepath.Join(work, "crash")
		os.Mkdir(crash, 0o755)
		c, out, errs := run(t, bin, work, "XO_RING="+n, "XO_CRASH_DIR="+crash)
		if c != code {
			t.Fatalf("XO_RING=%s: exit %d, want %d\n%s", n, c, code, errs)
		}
		ms, _ := filepath.Glob(filepath.Join(crash, "*.xocrash"))
		if len(ms) != 1 {
			t.Fatalf("XO_RING=%s: %d bundles; stderr:\n%s", n, len(ms), errs)
		}
		raw, err := os.ReadFile(ms[0])
		if err != nil {
			t.Fatal(err)
		}
		var b map[string]any
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatalf("bundle is not JSON: %v\n%s", err, raw)
		}
		tr, _ := b["trace"].([]any)
		if len(tr) < 2 {
			t.Fatalf("XO_RING=%s: bundle trace has %d lines:\n%s", n, len(tr), raw)
		}
		h, _ := tr[0].(map[string]any)
		if h["mode"] != "ring" || h["redacted"] != true {
			t.Errorf("XO_RING=%s: trace header %v, want mode ring, redacted", n, h)
		}
		return ms[0], h, len(tr) - 2, out
	}
	for _, be := range backends() {
		if be == xotool.BackendWasm {
			continue
		}
		t.Run(be, func(t *testing.T) {
			if why := xotool.Arm64Skip(be); why != "" {
				t.Skip(why)
			}
			for _, c := range []struct {
				name string
				code int
			}{{"rfault", 70}, {"rerror", 1}, {"rclock", 70}} {
				t.Run(c.name, func(t *testing.T) {
					ring := build(t, be, c.name, "--ring")
					det := build(t, be, c.name, "--seed=1")
					f, _, effs, recOut := bundle(t, ring, "50", c.code)
					if effs == 0 {
						t.Fatalf("the bundle kept no effect")
					}
					rc, repOut, repErr := run(t, det, t.TempDir(), "XO_REPLAY="+f)
					if rc != c.code || repOut != recOut || !strings.Contains(repErr, "xo replay: reproduced the crash") {
						t.Fatalf("replay: exit %d, want %d\n--- stdout\n%s--- recorded\n%s--- stderr\n%s", rc, c.code, repOut, recOut, repErr)
					}
					// a ring of one effect drops the run's first ones
					f1, h1, _, _ := bundle(t, ring, "1", c.code)
					if d, _ := h1["dropped"].(map[string]any); d["0"] == nil {
						t.Errorf("XO_RING=1: header %v, want main's ring dropped", h1)
					}
					if rc, _, e := run(t, det, t.TempDir(), "XO_REPLAY="+f1); rc != 3 || !strings.Contains(e, "the ring buffer of main dropped its first") {
						t.Errorf("replay of a dropped ring: exit %d\n%s", rc, e)
					}
					if rc, _, e := run(t, ring, t.TempDir(), "XO_RING=abc"); rc != c.code || !strings.Contains(e, `XO_RING must be a positive number of effects, got "abc"`) {
						t.Errorf("XO_RING=abc: exit %d\n%s", rc, e)
					}
				})
			}
			t.Run("plain", func(t *testing.T) {
				plain := build(t, be, "rerror")
				if _, _, e := run(t, plain, t.TempDir(), "XO_RING=5"); !strings.Contains(e, "this program was not built with xo build --ring") {
					t.Errorf("XO_RING on a binary built without --ring:\n%s", e)
				}
			})
			// a server: the connection's effects go to its own ring, so
			// main's bundle skips their numbers and is refused
			t.Run("rserver", func(t *testing.T) {
				ring := build(t, be, "rserver", "--ring")
				det := build(t, be, "rserver", "--seed=1")
				f, _, _, _ := bundle(t, ring, "200", 70)
				if rc, _, e := run(t, det, t.TempDir(), "XO_REPLAY="+f); rc != 3 || !strings.Contains(e, "are in the ring of another connection") {
					t.Errorf("replay of a bundle with another connection's effects: exit %d\n%s", rc, e)
				}
			})
		})
	}
}
