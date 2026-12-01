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
	b, err := os.ReadFile(filepath.Join(root, "compiler", "xo", "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	sizes := map[string]int{}
	start, name := -1, ""
	for i, l := range lines {
		if strings.HasPrefix(l, "fn ") {
			n := strings.TrimPrefix(l, "fn ")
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
