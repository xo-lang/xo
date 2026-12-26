package progen_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/progen"
	"github.com/xo-lang/xo/internal/xotool"
)

const (
	typePerturbShort = 24
	typePerturbFull  = 50
)

// TestTypePerturbProperty tests the negative-boundary invariant across
// randomly perturbed generic type arguments on prelude types:
//
//	xo check == ok  ==>  xo build (native + llvm) != ICE
//
// When xo check rejects a perturbed program, every error must be a
// normal XOxxxx diagnostic (no crash, no leak into std/native/, and no
// unexpected XO1201).
func TestTypePerturbProperty(t *testing.T) {
	t.Parallel()
	n := typePerturbFull
	if testing.Short() {
		n = typePerturbShort
	}
	if v := os.Getenv("XO_TYPEPERTURB_PROPS"); v != "" {
		k, err := strconv.Atoi(v)
		if err != nil || k < 1 {
			t.Fatalf("XO_TYPEPERTURB_PROPS=%q: want a positive count", v)
		}
		n = k
	}
	first := 1
	if v := os.Getenv("XO_TYPEPERTURB_SEED"); v != "" {
		k, err := strconv.Atoi(v)
		if err != nil {
			t.Fatalf("XO_TYPEPERTURB_SEED=%q", v)
		}
		first, n = k, 1
	}

	native := xotool.NativeBackend()
	hasClang := false
	if _, err := xotool.Clang(); err == nil {
		hasClang = true
	}

	isAllowedXO1201 := func(msg string) bool {
		return strings.Contains(msg, "Map key or Set element") || strings.Contains(msg, "the type `Range[") || strings.Contains(msg, "a range outside")
	}

	for seed := first; seed < first+n; seed++ {
		seed := seed
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			src := progen.TypePerturb(int64(seed))
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module example.com/perturb\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}

			diags, err := xotool.Check([]string{dir})
			if err != nil {
				t.Fatalf("seed %d: xo check failed unexpectedly: %v\n--- program\n%s", seed, err, numbered(src))
			}

			hasErr := false
			for _, d := range diags {
				if d.Severity != "error" {
					continue
				}
				hasErr = true
				if !strings.HasPrefix(d.Code, "XO") {
					t.Fatalf("seed %d: non-XO diagnostic %+v\n--- program\n%s", seed, d, numbered(src))
				}
				if d.Code == "XO1201" && !isAllowedXO1201(d.Message) {
					t.Fatalf("seed %d: leaked past checker into backend XO1201 at %s:%d: %s\n--- program\n%s", seed, d.Span.File, d.Span.Line, d.Message, numbered(src))
				}
				if strings.Contains(d.Span.File, "std/native/") && !(d.Code == "XO1201" && isAllowedXO1201(d.Message)) {
					t.Fatalf("seed %d: diagnostic leaked into std/native/ (%s:%d): %s %s\n--- program\n%s", seed, d.Span.File, d.Span.Line, d.Code, d.Message, numbered(src))
				}
			}
			if hasErr {
				return
			}

			// xo check accepted the program: both native and LLVM must compile it cleanly.
			out := t.TempDir()
			if hasClang {
				res, err := xotool.Build([]string{dir}, xotool.Options{NoGC: true, Backend: xotool.BackendLLVM, Out: filepath.Join(out, "prog-llvm")})
				if err != nil || res.Failed {
					t.Fatalf("seed %d: xo check passed, but llvm build failed: %v\n%s\n--- program\n%s", seed, err, buildText(res), numbered(src))
				}
			}
			if native != xotool.BackendLLVM {
				nres, err := xotool.Build([]string{dir}, xotool.Options{NoGC: true, Backend: native, Out: filepath.Join(out, "prog-native")})
				if err != nil || nres.Failed {
					t.Fatalf("seed %d: xo check passed, but native (%s) build failed: %v\n%s\n--- program\n%s", seed, native, err, buildText(nres), numbered(src))
				}
			}
		})
	}
}
