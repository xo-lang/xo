package repotest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// maxDriverFnLines caps the length of the build driver's functions in
// compiler/xo/main.xo (task #1096). x.build_native was about 1,900 lines,
// 7,276 LLVM IR blocks, and clang's InstCombine took 583 s on it in every
// instrumented LLVM build of xo (gotchas/golden-trace-build-native-instcombine.md);
// split into phase functions its largest piece is about 600 lines. A function
// past the cap goes into phase functions too, not a higher cap.
const maxDriverFnLines = 700

// driverFns are the functions the cap covers: build_native and the phase
// functions split out of it.
var driverFns = []string{"build_native", "build_llvm", "link_target", "win_amd64_target", "win_arm64_target", "build_wasm_native"}

func TestBuildNativeSplit(t *testing.T) {
	sizes := fnSizes(t, filepath.Join("compiler", "xo", "main.xo"))
	for _, f := range driverFns {
		n, ok := sizes[f]
		if !ok {
			t.Errorf("compiler/xo/main.xo: no fn %s (renamed or moved: update driverFns)", f)
			continue
		}
		if n > maxDriverFnLines {
			t.Errorf("compiler/xo/main.xo: fn %s is %d lines, over %d: split it into phase functions (task #1096, gotchas/golden-trace-build-native-instcombine.md)", f, n, maxDriverFnLines)
		}
	}
}

// maxInlineRTLines caps each piece of the inline_rt chain of the arm64 and
// llvm emitters (task #1099). One inline_rt of 1,437 lines (arm64) and
// 1,259 lines (llvm) made the two largest functions of xo's LLVM build,
// 6,880 and 6,147 IR blocks, the only ones the golden trace's optnone.sh
// (removed with #1099) still marked; split into inline_rt, inline_rt_2, ... of about 250 lines, each
// trying the next for a name it does not match, none is near 4,000 blocks.
// A piece past the cap is split again, not the cap raised.
const maxInlineRTLines = 400

func TestInlineRTSplit(t *testing.T) {
	for _, f := range []string{filepath.Join("compiler", "arm64", "calls.xo"), filepath.Join("compiler", "llvm", "call.xo")} {
		sizes := fnSizes(t, f)
		if _, ok := sizes["inline_rt"]; !ok {
			t.Errorf("%s: no fn inline_rt (renamed or moved: update TestInlineRTSplit)", f)
		}
		for name, n := range sizes {
			if (name == "inline_rt" || strings.HasPrefix(name, "inline_rt_")) && n > maxInlineRTLines {
				t.Errorf("%s: fn %s is %d lines, over %d: move its later arms into the next inline_rt_N (task #1099)", f, name, n, maxInlineRTLines)
			}
		}
	}
}

// fnSizes maps each top level fn of the .xo file rel (relative to the
// repository root), a method by its bare name, to its length in lines.
func fnSizes(t *testing.T, rel string) map[string]int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	sizes := map[string]int{}
	start, name := -1, ""
	for i, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "fn ") {
			n := strings.TrimPrefix(l, "fn ")
			if strings.HasPrefix(n, "(") {
				if j := strings.Index(n, ") "); j > 0 {
					n = n[j+2:]
				}
			}
			if j := strings.IndexAny(n, "(["); j > 0 {
				name, start = n[:j], i
			}
			continue
		}
		if l == "}" && start >= 0 {
			sizes[name] = i - start + 1
			start = -1
		}
	}
	return sizes
}
