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
use std/cookiejar

fn main(os: Os) uses stdio, fs.write, log, clock {
  log.configure_handler(log.text_handler(log.stderr_sink(os.stdio)))
  let f = os.fs.create("x.log").ok() ?? fault("open")
  log.configure_handler(log.json_handler(log.file_sink(f)))
  log.info("hi")
  let c = http.client(os.net).with_jar(cookiejar.new_with(), os.clock)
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
		{File: "main.xo", Line: 6, Call: "log.configure_handler", Effects: "stdio"},
		{File: "main.xo", Line: 8, Call: "log.configure_handler", Effects: "fs.write, stdio"},
		{File: "main.xo", Line: 10, Call: "http.with_jar", Effects: "clock"},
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
