package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestPreludeGenericsCheckToBackendMatrix enforces the invariant across
// all 15 generic types in std/prelude.xo (List, Map, Set, Buf, Chan,
// Mutex, Atomic, Secret, Range, View, NumBuf, Option, Result, Task,
// CopyErr) and their key constructors/methods against a battery of
// representative element types:
//
//	For every (Container, T) pair, either `xo check` rejects it with a
//	normal XOxxxx diagnostic (never an internal error or a leak into
//	std/native/), or both the native and LLVM backends compile it with
//	zero internal backend errors.
//
// Phase 1 runs `xo check --json` in parallel per case; Phase 2 compiles
// all check-accepted cases together in one module per backend so the
// full ~500-case matrix completes in a few seconds for the gate.
func TestPreludeGenericsCheckToBackendMatrix(t *testing.T) {
	t.Parallel()
	setenv(t, "XO_NO_SERVE", "1")

	type elemSpec struct {
		name     string
		ty       string
		val      string
		isTParam bool
		argTy    string
		argVal   string
	}
	elems := []elemSpec{
		{name: "Int", ty: "Int", val: "1"},
		{name: "Bool", ty: "Bool", val: "true"},
		{name: "Float", ty: "Float", val: "1.0"},
		{name: "Float32", ty: "Float32", val: "Float32(1.0)"},
		{name: "UInt8", ty: "UInt8", val: "UInt8.wrapping_from(1)"},
		{name: "Str", ty: "Str", val: `"a"`},
		{name: "Bytes", ty: "Bytes", val: `b"a"`},
		{name: "OptInt", ty: "Int?", val: "Some(1)"},
		{name: "OptStr", ty: "Str?", val: `Some("a")`},
		{name: "Struct", ty: "MyS", val: "MyS{x: 1}"},
		{name: "Enum", ty: "MyE", val: "MyE.A(1)"},
		{name: "Closure", ty: "fn(Int) -> Int", val: "fn(n: Int) -> Int { n }"},
		{name: "Handle", ty: "Mutex[Int]", val: "Mutex[Int].new(1)"},
		{name: "TParamInt", ty: "T", val: "v", isTParam: true, argTy: "Int", argVal: "1"},
		{name: "TParamStr", ty: "T", val: "v", isTParam: true, argTy: "Str", argVal: `"a"`},
	}

	type caseSpec struct {
		name string
		body func(T, v string) string
	}
	cases := []caseSpec{
		// 1. List
		{"List.lit", func(T, v string) string { return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.len()", T, v) }},
		{"List.with_cap", func(T, v string) string {
			return fmt.Sprintf("  var xs = List[%s].with_capacity(4)\n  xs.push(%s)\n  let _ = xs.pop()", T, v)
		}},
		{"List.contains", func(T, v string) string {
			return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.contains(%s)", T, v, v)
		}},
		{"List.index_of", func(T, v string) string {
			return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.index_of(%s)", T, v, v)
		}},
		{"List.sort", func(T, v string) string { return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.sort()", T, v) }},
		{"List.sort_in_place", func(T, v string) string { return fmt.Sprintf("  var xs: List[%s] = [%s]\n  xs.sort_in_place()", T, v) }},
		{"List.binary_search", func(T, v string) string {
			return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.binary_search(%s)", T, v, v)
		}},
		{"List.max", func(T, v string) string { return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.max()", T, v) }},
		{"List.min", func(T, v string) string { return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.min()", T, v) }},
		{"List.is_sorted", func(T, v string) string {
			return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.is_sorted()", T, v)
		}},
		{"List.dedup", func(T, v string) string { return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.dedup()", T, v) }},
		{"List.to_set", func(T, v string) string { return fmt.Sprintf("  let xs: List[%s] = [%s]\n  let _ = xs.to_set()", T, v) }},
		{"List.heap_push", func(T, v string) string {
			return fmt.Sprintf("  var xs: List[%s] = []\n  xs.heap_push(%s)\n  let _ = xs.heap_pop()", T, v)
		}},
		// 2. Map
		{"Map.key", func(T, v string) string {
			return fmt.Sprintf("  var m: Map[%s, Int] = {}\n  m[%s] = 1\n  let _ = m.get(%s)", T, v, v)
		}},
		{"Map.val", func(T, v string) string {
			return fmt.Sprintf("  var m: Map[Int, %s] = {}\n  m[1] = %s\n  let _ = m.get(1)", T, v)
		}},
		// 3. Set
		{"Set.elem", func(T, v string) string {
			return fmt.Sprintf("  var s: Set[%s] = #{}\n  s.add(%s)\n  let _ = s.contains(%s)", T, v, v)
		}},
		// 4. Buf
		{"Buf.new", func(T, v string) string {
			return fmt.Sprintf("  var b = Buf[%s].new()\n  b.push(%s)\n  let _ = b.freeze()", T, v)
		}},
		// 5. Chan
		{"Chan.new", func(T, v string) string {
			return fmt.Sprintf("  let c = Chan[%s].new(1)\n  c.send(%s)\n  let _ = c.recv()", T, v)
		}},
		// 6. Mutex
		{"Mutex.new", func(T, v string) string {
			return fmt.Sprintf("  let m = Mutex[%s].new(%s)\n  let _ = m.with(fn(var _x: %s) -> Int { 1 })", T, v, T)
		}},
		// 7. Atomic
		{"Atomic.new", func(T, v string) string { return fmt.Sprintf("  let a = Atomic[%s].new(%s)\n  let _ = a.get()", T, v) }},
		// 8. Secret
		{"Secret.new", func(T, v string) string {
			return fmt.Sprintf("  let s = Secret[%s].new(%s)\n  let _ = s.reveal()", T, v)
		}},
		// 9. Range
		{"Range.param", func(T, v string) string { return fmt.Sprintf("  let f = fn(_r: Range[%s]) {}\n  let _ = f", T) }},
		{"Range.expr", func(T, v string) string { return fmt.Sprintf("  let _r = (%s)..(%s)", v, v) }},
		// 10. View
		{"View.param", func(T, v string) string { return fmt.Sprintf("  let f = fn(_v: View[%s]) {}\n  let _ = f", T) }},
		{"View.at", func(T, v string) string {
			return fmt.Sprintf("  let f = fn(v: View[%s]) -> %s { v.at(0) }\n  let _ = f", T, T)
		}},
		{"View.index", func(T, v string) string {
			return fmt.Sprintf("  let f = fn(v: View[%s]) -> %s { v[0] }\n  let _ = f", T, T)
		}},
		{"View.for", func(T, v string) string {
			return fmt.Sprintf("  let f = fn(v: View[%s]) { for _ in v {} }\n  let _ = f", T)
		}},
		{"View.view_of", func(T, v string) string { return fmt.Sprintf("  let _ = view_of[%s]([%s])", T, v) }},
		// 11. NumBuf
		{"NumBuf.zeroed", func(T, v string) string { return fmt.Sprintf("  let b = NumBuf[%s].zeroed(2)\n  let _ = b.len()", T) }},
		{"NumBuf.at_set", func(T, v string) string {
			return fmt.Sprintf("  var b = NumBuf[%s].zeroed(2)\n  b.set(0, %s)\n  let _ = b.at(0)", T, v)
		}},
		{"NumBuf.freeze", func(T, v string) string {
			return fmt.Sprintf("  let b = NumBuf[%s].zeroed(2)\n  let _ = b.freeze()", T)
		}},
		{"NumBuf.param", func(T, v string) string { return fmt.Sprintf("  let f = fn(_b: NumBuf[%s]) {}\n  let _ = f", T) }},
		// 12. Option
		{"Option.some", func(T, v string) string {
			return fmt.Sprintf("  let o: Option[%s] = Some(%s)\n  let _ = o.is_some()", T, v)
		}},
		// 13. Result
		{"Result.ok", func(T, v string) string {
			return fmt.Sprintf("  let r: Result[%s, Str] = Ok(%s)\n  let _ = r.is_ok()", T, v)
		}},
		{"Result.err", func(T, v string) string {
			return fmt.Sprintf("  let r: Result[Int, %s] = Err(%s)\n  let _ = r.is_err()", T, v)
		}},
		// 14. Task
		{"Task.spawn", func(T, v string) string {
			return fmt.Sprintf("  scope s {\n    let t = s.spawn(fn() -> %s { %s })\n    let _ = t.await\n  }", T, v)
		}},
		{"Task.err_param", func(T, v string) string { return fmt.Sprintf("  let f = fn(_t: Task[Int, %s]) {}\n  let _ = f", T) }},
		// 15. CopyErr
		{"CopyErr.read", func(T, v string) string {
			return fmt.Sprintf("  let e: CopyErr[%s, Str] = CopyErr.Read(%s)\n  let _ = e", T, v)
		}},
		{"CopyErr.write", func(T, v string) string {
			return fmt.Sprintf("  let e: CopyErr[Str, %s] = CopyErr.Write(%s)\n  let _ = e", T, v)
		}},
	}

	const header = "struct MyS { x: Int }\nenum MyE {\n  A(n: Int)\n  B\n}\n"

	type matrixItem struct {
		idx     int
		cname   string
		ename   string
		fnCode  string
		fullSrc string
	}
	var items []matrixItem
	for _, cs := range cases {
		for _, es := range elems {
			idx := len(items)
			body := cs.body(es.ty, es.val)
			var fnCode string
			if es.isTParam {
				fnCode = fmt.Sprintf("fn p%d[T](v: T) {\n%s\n}\nfn call_p%d() { p%d[%s](%s) }\n", idx, body, idx, idx, es.argTy, es.argVal)
			} else {
				fnCode = fmt.Sprintf("fn p%d() {\n%s\n}\nfn call_p%d() { p%d() }\n", idx, body, idx, idx)
			}
			fullSrc := header + "\n" + fnCode + fmt.Sprintf("\nfn main() { call_p%d() }\n", idx)
			items = append(items, matrixItem{
				idx:     idx,
				cname:   cs.name,
				ename:   es.name,
				fnCode:  fnCode,
				fullSrc: fullSrc,
			})
		}
	}

	// Known, intentional XO1201 planned-support boundaries (not checker bugs):
	//  - Float/Float32 as Map key or Set element (tested explicitly by cmd/xo/llvm_test.go)
	//  - First-class Range[Int/UInt8] values (native lowers RangeExpr inline only)
	isAllowedXO1201 := func(cname, ename, msg string) bool {
		if (cname == "Map.key" || cname == "Set.elem" || cname == "List.to_set") && (ename == "Float" || ename == "Float32") && strings.Contains(msg, "Map key or Set element") {
			return true
		}
		if strings.HasPrefix(cname, "Range.") && (ename == "Int" || ename == "UInt8" || ename == "TParamInt") && (strings.Contains(msg, "the type `Range[") || strings.Contains(msg, "a range outside")) {
			return true
		}
		return false
	}

	root := t.TempDir()
	type checkOutcome struct {
		accepted bool
		errMsg   string
	}
	outcomes := make([]checkOutcome, len(items))

	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers < 2 {
		workers = 2
	}
	ch := make(chan matrixItem, len(items))
	for _, it := range items {
		ch <- it
	}
	close(ch)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range ch {
				dir := filepath.Join(root, fmt.Sprintf("c%d", it.idx))
				if err := os.MkdirAll(dir, 0o755); err != nil {
					outcomes[it.idx] = checkOutcome{errMsg: err.Error()}
					continue
				}
				_ = os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module example.com/matrix\n"), 0o644)
				_ = os.WriteFile(filepath.Join(dir, "main.xo"), []byte(it.fullSrc), 0o644)
				r := xo(t, "check", "--json", dir)
				if r.code == 0 {
					outcomes[it.idx] = checkOutcome{accepted: true}
					continue
				}
				var parsed struct {
					Ok          bool
					Diagnostics []diagnostic
				}
				if err := json.Unmarshal([]byte(r.out), &parsed); err != nil || len(parsed.Diagnostics) == 0 {
					outcomes[it.idx] = checkOutcome{
						errMsg: fmt.Sprintf("%s x %s: xo check exited %d without valid XOxxxx JSON diagnostics:\nout=%s\nerr=%s", it.cname, it.ename, r.code, r.out, r.err),
					}
					continue
				}
				for _, d := range parsed.Diagnostics {
					if !strings.HasPrefix(d.Code, "XO") {
						outcomes[it.idx] = checkOutcome{
							errMsg: fmt.Sprintf("%s x %s: non-XO diagnostic: %+v", it.cname, it.ename, d),
						}
						break
					}
					if d.Code == "XO1201" && !isAllowedXO1201(it.cname, it.ename, d.Message) {
						outcomes[it.idx] = checkOutcome{
							errMsg: fmt.Sprintf("%s x %s: leaked past checker into backend XO1201 at %s:%d: %s", it.cname, it.ename, d.Span.File, d.Span.Line, d.Message),
						}
						break
					}
					if strings.Contains(d.Span.File, "std/native/") && !(d.Code == "XO1201" && isAllowedXO1201(it.cname, it.ename, d.Message)) {
						outcomes[it.idx] = checkOutcome{
							errMsg: fmt.Sprintf("%s x %s: diagnostic leaked into std/native/ (%s:%d): %s %s", it.cname, it.ename, d.Span.File, d.Span.Line, d.Code, d.Message),
						}
						break
					}
				}
			}
		}()
	}
	wg.Wait()

	var accepted []matrixItem
	for i, oc := range outcomes {
		if oc.errMsg != "" {
			t.Errorf("%s", oc.errMsg)
		}
		if oc.accepted {
			accepted = append(accepted, items[i])
		}
	}
	if len(accepted) == 0 {
		t.Fatalf("no matrix cases were accepted by xo check")
	}

	// Phase 2: compile all check-accepted cases together on both native and LLVM.
	var sb strings.Builder
	sb.WriteString(header)
	sb.WriteString("\n")
	for _, it := range accepted {
		sb.WriteString(it.fnCode)
		sb.WriteString("\n")
	}
	sb.WriteString("fn main() {\n")
	for _, it := range accepted {
		fmt.Fprintf(&sb, "  if false { call_p%d() }\n", it.idx)
	}
	sb.WriteString("}\n")

	allDir := filepath.Join(root, "all_accepted")
	modtest.WriteFiles(t, allDir, map[string]string{"main.xo": sb.String()})

	backends := []string{xotool.NativeBackend()}
	if _, err := xotool.Clang(); err == nil && xotool.NativeBackend() != xotool.BackendLLVM {
		backends = append(backends, xotool.BackendLLVM)
	}
	for _, backend := range backends {
		outBin := filepath.Join(root, "matrix_"+backend)
		r := xo(t, "build", "--backend="+backend, "-o", outBin, allDir)
		if r.code != 0 {
			t.Errorf("combined matrix (%d accepted cases) failed on backend %s (exit %d):\n%s\n%s", len(accepted), backend, r.code, r.out, r.err)
		}
	}
}
