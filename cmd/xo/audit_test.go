package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestAudit checks `xo audit` (decision 0156): per dependency effects,
// lock state and ceiling; the consuming module's attenuations and the
// capabilities it passes into dependencies; an unused vouch; the exit
// status. (Its `use go` dependency's escape hatch went with `use go` in
// 0.56, decision 0746; TestVouchesC has the C one.)
func TestAudit(t *testing.T) {
	t.Parallel()
	repoWorld(t, map[string]string{
		"github.com/acme/weather@v1.0.0/xo.mod": "module github.com/acme/weather\nedition preview\n",
		"github.com/acme/weather@v1.0.0/w.xo":   "pub fn ping(n: Net) -> Bool uses net.dial { n.dial(\"api.test:443\").is_ok() }\n\npub fn conf(e: Env) -> Str? uses env { e.get(\"W_KEY\") }\n",
	})
	ws := t.TempDir()
	app := filepath.Join(ws, "app")
	xomod := "module example.com/app\nedition preview\n\nrequire github.com/acme/weather v1.0.0 uses net.dial, env\n\nvouch github.com/acme/gone v1.0.0 go \"os/exec\"\n"
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod": xomod,
		"main/main.xo": `use github.com/acme/weather

fn main(os: Os) {
  let api = os.net.only(["api.test"])
  let up = weather.ping(api)
  let key = weather.conf(os.env)
  os.stdio.println("${up} ${key ?? ""}")
}
`,
	})
	xo(t, "mod", "tidy", "--dir", app).want(0)
	r := xo(t, "audit", "--json", "--dir", app+"/...").want(0)
	var rep auditReport
	if err := json.Unmarshal([]byte(r.out), &rep); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, r.out)
	}
	if rep.Module != "example.com/app" || len(rep.Dependencies) != 1 {
		t.Fatalf("report: %s", r.out)
	}
	w := rep.Dependencies[0]
	if w.Lock != "ok" || w.Ceiling != "uses net.dial, env" || strings.Join(w.Effects, ",") != "env,net.dial" {
		t.Errorf("weather: %+v", w)
	}
	if len(rep.Attenuations) != 1 || rep.Attenuations[0].Method != "only" || !rep.Attenuations[0].Constant || strings.Join(rep.Attenuations[0].Args, ",") != "api.test" {
		t.Errorf("attenuations: %+v", rep.Attenuations)
	}
	if len(rep.Capabilities) != 2 || !rep.Capabilities[0].Attenuated || rep.Capabilities[0].Via != "Net.only(api.test)" || rep.Capabilities[1].Attenuated || rep.Capabilities[1].Capability != "Env" {
		t.Errorf("capabilities: %+v", rep.Capabilities)
	}
	if len(rep.UnusedVouches) != 1 || !strings.Contains(rep.UnusedVouches[0].Text, "acme/gone") {
		t.Errorf("unused vouches: %+v", rep.UnusedVouches)
	}
	if rep.Summary.UnattenuatedCaps != 1 || rep.Summary.Unvouched != 0 || rep.Summary.Errors != 0 {
		t.Errorf("summary: %+v", rep.Summary)
	}

	// with the lock recording less: exit 1
	lock := filepath.Join(app, "xo.lock")
	data, _ := os.ReadFile(lock)
	os.WriteFile(lock, []byte(strings.Replace(string(data), "weather effects env,net.dial", "weather effects env", 1)), 0o644)
	r = xo(t, "audit", "--json", "--dir", app+"/...").want(1)
	rep = auditReport{}
	json.Unmarshal([]byte(r.out), &rep)
	if rep.Summary.Widened != 1 || rep.Dependencies[0].Lock != "widened" || strings.Join(rep.Dependencies[0].Added, ",") != "net.dial" {
		t.Errorf("widened: %+v\n%s", rep.Summary, r.out)
	}
	if got := diagCodes(t, r.out); got != "XO1317" {
		t.Errorf("audit diagnostics: %s", got)
	}
	// the text form is for a terminal only (stdout is a pipe here, so
	// JSON); the Go printer this compared went with decision 0215
}

// TestAuditInstalls: xo audit lists the calls that install code run later
// under another effect, with the effects they charge (the installer pays,
// owner 2026-11-12; ADR 0617 C).
func TestAuditInstalls(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod": "module example.com/app\nedition preview\n",
		"main.xo": `use std/log
use std/http

struct EmptyJar {}
fn (j: EmptyJar) set_cookies(_u: http.Url, _cs: List[http.Cookie], _now: Time) {}
fn (j: EmptyJar) cookies(_u: http.Url, _now: Time) -> List[http.Cookie] { [] }

fn main(os: Os) uses stdio, fs.write, log, clock {
  log.configure_handler(log.text_handler(log.stderr_sink(os.stdio)))
  let f = os.fs.create("x.log").ok() ?? fault("open")
  log.configure_handler(log.json_handler(log.file_sink(f)))
  log.info("hi")
  let c = http.client(os.net).with_jar(EmptyJar{}, os.clock)
  let _ = c
}
`,
	})
	r := xo(t, "audit", "--json", "--dir", app).want(0)
	var rep auditReport
	if err := json.Unmarshal([]byte(r.out), &rep); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, r.out)
	}
	want := []auditInstall{
		{File: "main.xo", Line: 9, Call: "log.configure_handler", Effects: "stdio"},
		{File: "main.xo", Line: 11, Call: "log.configure_handler", Effects: "fs.write, stdio"},
		{File: "main.xo", Line: 13, Call: "http.with_jar", Effects: "clock"},
	}
	if len(rep.Installs) != len(want) {
		t.Fatalf("installs: %+v\n%s", rep.Installs, r.out)
	}
	for i, w := range want {
		g := rep.Installs[i]
		if filepath.Base(g.File) != w.File || g.Line != w.Line || g.Call != w.Call || g.Effects != w.Effects {
			t.Errorf("install %d: got %+v, want %+v", i, g, w)
		}
	}
}

// TestAuditTrustBoundaryManifest checks the one-file trust-boundary manifest
// in both --json and --text modes (#2531): C FFI boundaries, .ignore_err calls,
// per-package entry-point effects/capabilities, debug-only contracts, and
// std/native imports.
func TestAuditTrustBoundaryManifest(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod": "module example.com/trustapp\nedition preview\n",
		"tiny.h": "int tiny_add(int a, int b);\n",
		"main.xo": `use c "tiny.h" link "m" as ct

pub fn checked_sum(a: Int, b: Int) -> Int
  requires(debug) a >= 0
  ensures(debug) result >= a
{
  a + b
}

pub fn read_cfg(fs: Fs, path: Str) -> Str uses fs.read {
  let _ = fs.read_text(path).ignore_err("fallback to empty config")
  ""
}

pub fn c_bridge(x: Int) -> Int as c "my_bridge" {
  x + 1
}

fn main(os: Os) uses stdio, fs.read, ffi {
  let _ = ct.tiny_add(1, 2)
  let _ = checked_sum(1, 2)
  let _ = read_cfg(os.fs, "missing.conf")
  let _ = c_bridge(1)
  os.stdio.println("ok")
}
`,
	})

	r := xo(t, "audit", "--no-gc", "--json", "--dir", app).want(0)
	var rep auditReport
	if err := json.Unmarshal([]byte(r.out), &rep); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, r.out)
	}

	// 1. C FFI boundaries (use c + as c export)
	if rep.Summary.FfiImports != 2 || len(rep.FfiImports) != 2 {
		t.Fatalf("ffi_imports: want 2, got %+v\n%s", rep.FfiImports, r.out)
	}
	if rep.FfiImports[0].Kind != "use_c" || rep.FfiImports[0].Target != "tiny.h" || strings.Join(rep.FfiImports[0].Links, ",") != "m" {
		t.Errorf("ffi[0]: got %+v", rep.FfiImports[0])
	}
	if rep.FfiImports[1].Kind != "c_export" || rep.FfiImports[1].Target != "my_bridge" {
		t.Errorf("ffi[1]: got %+v", rep.FfiImports[1])
	}

	// 2. .ignore_err("reason")
	if rep.Summary.IgnoredErrors != 1 || len(rep.IgnoredErrors) != 1 {
		t.Fatalf("ignored_errors: want 1, got %+v\n%s", rep.IgnoredErrors, r.out)
	}
	if rep.IgnoredErrors[0].Reason != "fallback to empty config" || rep.IgnoredErrors[0].Line != 11 {
		t.Errorf("ignored_errors[0]: got %+v", rep.IgnoredErrors[0])
	}

	// 3. Declared capabilities / uses effects per package & entry point
	if len(rep.PackageEffects) != 1 || rep.PackageEffects[0].Package != "example.com/trustapp" {
		t.Fatalf("package_effects: got %+v\n%s", rep.PackageEffects, r.out)
	}
	pe := rep.PackageEffects[0]
	if strings.Join(pe.Effects, ",") != "ffi,fs.read,stdio" {
		t.Errorf("pkg effects: got %v, want [ffi fs.read stdio]", pe.Effects)
	}
	if len(pe.EntryPoints) != 2 {
		t.Fatalf("entry_points: want 2 (read_cfg, main), got %+v", pe.EntryPoints)
	}
	if pe.EntryPoints[0].Name != "read_cfg" || strings.Join(pe.EntryPoints[0].Capabilities, ",") != "Fs" {
		t.Errorf("entry_points[0]: got %+v", pe.EntryPoints[0])
	}
	if pe.EntryPoints[1].Name != "main" || strings.Join(pe.EntryPoints[1].Capabilities, ",") != "Os" {
		t.Errorf("entry_points[1]: got %+v", pe.EntryPoints[1])
	}

	// 4. Debug-only contracts
	if rep.Summary.DebugContracts != 2 || len(rep.DebugContracts) != 2 {
		t.Fatalf("debug_contracts: want 2, got %+v\n%s", rep.DebugContracts, r.out)
	}
	if rep.DebugContracts[0].Kind != "requires(debug)" || rep.DebugContracts[0].Func != "checked_sum" {
		t.Errorf("debug_contracts[0]: got %+v", rep.DebugContracts[0])
	}
	if rep.DebugContracts[1].Kind != "ensures(debug)" || rep.DebugContracts[1].Func != "checked_sum" {
		t.Errorf("debug_contracts[1]: got %+v", rep.DebugContracts[1])
	}

	// 5. Deterministic --text report
	t1 := xo(t, "audit", "--no-gc", "--text", "--dir", app).want(0)
	t2 := xo(t, "audit", "--no-gc", "--text", "--dir", app).want(0)
	if t1.out != t2.out {
		t.Errorf("--text output is not deterministic")
	}
	for _, wantSub := range []string{
		"C FFI boundaries:",
		`use c "tiny.h" link m`,
		`as c "my_bridge" (c_bridge)`,
		"ignored errors (.ignore_err):",
		`"fallback to empty config"`,
		"package effects & entry points:",
		"example.com/trustapp: uses ffi, fs.read, stdio",
		"debug-only contracts (stripped in --release):",
		"checked_sum: requires(debug)",
		"checked_sum: ensures(debug)",
		"2 FFI boundaries, 1 ignored errors, 2 debug-only contracts, 0 native imports",
	} {
		if !strings.Contains(t1.out, wantSub) {
			t.Errorf("--text missing %q:\n%s", wantSub, t1.out)
		}
	}
}
