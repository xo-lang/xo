package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestMain keeps a developer's running `xo serve` (built from other code)
// from answering the tests' check and query runs (XO_NO_SERVE); the serve
// test turns forwarding back on for its own temporary socket. Identical
// builds reuse one binary, within and across runs (XO_BIN_CACHE).
func TestMain(m *testing.M) {
	runPeakRSSWrapper() // exits in a peakRSSCommand wrapper (#1150)
	flag.Parse()
	// a -run that names no test fails (decision 0437)
	testtmp.RequireRunMatch(m)
	os.Setenv(serveDisableEnv, "1")
	if _, ok := os.LookupEnv("XO_BIN_CACHE"); !ok {
		if c, err := os.UserCacheDir(); err == nil {
			os.Setenv("XO_BIN_CACHE", filepath.Join(c, "xo", "testbin"))
		}
	}
	// a test must not write into std (the checkout's, or XO_CLI's): the
	// std/sqlite binding written mid run missed a cache (tier 69,
	// 2026-11-11; gotchas/test-writes-std-binding.md). xotool.Path writes
	// that binding before the first test, as a release ships it.
	var std string
	var before map[string]bool
	if bin, err := xotool.Path(); err == nil {
		std = xotool.StdDir(bin)
		before = listTree(std)
	}
	code := m.Run()
	xotool.CleanupTemp() // the builds without an output path (xotool.TempDir)
	if before != nil {
		var added []string
		for p := range listTree(std) {
			if !before[p] {
				added = append(added, p)
			}
		}
		if len(added) > 0 {
			sort.Strings(added)
			fmt.Fprintf(os.Stderr, "FAIL: the tests wrote into %s (a test must write only under its temporary directories): %s\n", std, strings.Join(added, ", "))
			code = 1
		}
	}
	os.Exit(code)
}

// listTree is every path under dir, relative to it.
func listTree(dir string) map[string]bool {
	m := map[string]bool{}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && p != dir {
			r, _ := filepath.Rel(dir, p)
			m[r] = true
		}
		return nil
	})
	return m
}

// The `xo serve` protocol (decision 0086): one JSON request per
// connection on a unix socket, one JSON response.
const (
	serveSocketEnv  = "XO_SERVE_SOCKET"
	serveDisableEnv = "XO_NO_SERVE"
)

type serveRequest struct {
	Op   string   `json:"op"`
	Args []string `json:"args,omitempty"`
	Cwd  string   `json:"cwd,omitempty"`
}

type serveResponse struct {
	Code   int         `json:"code"`
	Stdout string      `json:"stdout"`
	Stderr string      `json:"stderr"`
	Cached bool        `json:"cached"`
	Error  string      `json:"error,omitempty"`
	Stats  *serveStats `json:"stats,omitempty"`
}

type serveStats struct {
	Hits    int `json:"hits"`
	Misses  int `json:"misses"`
	Entries int `json:"entries"`
}

// serveCall sends req to the server at path and returns its response.
func serveCall(path string, req serveRequest) (*serveResponse, error) {
	conn, err := net.DialTimeout("unix", path, 5*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Minute))
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Write(append(data, '\n')); err != nil {
		return nil, err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return nil, err
	}
	var resp serveResponse
	if err := json.Unmarshal(line, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// startServe starts `xo serve --socket=sock` and waits until it answers.
func startServe(t *testing.T, sock string) *exec.Cmd {
	t.Helper()
	cmd := command(t, xoBin(t), "serve", "--socket="+sock)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		if _, err := serveCall(sock, serveRequest{Op: "ping"}); err == nil {
			return cmd
		}
		time.Sleep(50 * time.Millisecond)
	}
	cmd.Process.Kill() // the process this test started
	cmd.Wait()
	t.Fatalf("xo serve did not answer: %s", errOut.String())
	return nil
}

// startMCP starts `xo mcp` with pipes; wait closes its input and returns
// its exit status and standard error.
func startMCP(t *testing.T) (c *mcpClient, wait func() (int, string)) {
	t.Helper()
	return startMCPIn(t, "")
}

// startMCPIn is startMCP with the server's working directory dir ("" for
// the test's).
func startMCPIn(t *testing.T, dir string) (c *mcpClient, wait func() (int, string)) {
	t.Helper()
	return startMCPEnv(t, dir)
}

// startMCPEnv is startMCPIn with env (KEY=VALUE) added to the server's
// environment.
func startMCPEnv(t *testing.T, dir string, env ...string) (c *mcpClient, wait func() (int, string)) {
	t.Helper()
	cmd := command(t, xoBin(t), "mcp")
	if dir != "" {
		cmd.Dir = dir
		// xo reads its working directory from $PWD (decision 0218)
		cmd.Env = append(cmd.Env, "PWD="+dir)
	}
	cmd.Env = append(cmd.Env, env...)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c = &mcpClient{t: t, in: in, out: bufio.NewReader(out), pid: cmd.Process.Pid}
	// a hard deadline: a hung xo mcp (or a child it runs) fails the test
	// instead of holding the run (TestMCPSession on a Windows host,
	// 2026-11-10: a check --fix child outlived its client and the test
	// waited for good); only this test's own process tree is stopped
	deadline := time.AfterFunc(mcpDeadline, func() {
		t.Errorf("xo mcp still running after %v: stopping its process tree (pid %d)", mcpDeadline, cmd.Process.Pid)
		killTree(cmd.Process)
	})
	t.Cleanup(func() { deadline.Stop() })
	return c, func() (int, string) {
		in.Close()
		err := cmd.Wait()
		deadline.Stop()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			code = -1
		}
		return code, errOut.String()
	}
}

// mcpDeadline bounds an xo mcp session in a test.
const mcpDeadline = 5 * time.Minute

// killTree stops p and the processes it started: on Windows by its process
// id with taskkill /T (a child is not stopped with its parent there),
// elsewhere p alone (its children read EOF from the pipes and exit).
func killTree(p *os.Process) {
	if runtime.GOOS == "windows" {
		exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run()
	}
	p.Kill() // the process the test started
}

const knownErrorModule = "enum E { A }\nfn g() -> Int ! E { 1 }\nfn main(os: Os) {\n  g()\n}\n"

// mcpClient drives `xo mcp` through pipes.
type mcpClient struct {
	t   *testing.T
	in  io.WriteCloser
	out *bufio.Reader
	id  int
	pid int
}

func (c *mcpClient) send(method string, params any, notify bool) {
	c.t.Helper()
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	if !notify {
		c.id++
		msg["id"] = c.id
	}
	data, _ := json.Marshal(msg)
	if _, err := c.in.Write(append(data, '\n')); err != nil {
		c.t.Fatal(err)
	}
}

func (c *mcpClient) call(method string, params any) map[string]any {
	c.t.Helper()
	c.t.Logf("mcp call %d %s", c.id+1, method)
	c.send(method, params, false)
	line, err := c.out.ReadBytes('\n')
	if err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	var resp struct {
		ID     int            `json:"id"`
		Result map[string]any `json:"result"`
		Error  any            `json:"error"`
	}
	if err := json.Unmarshal(line, &resp); err != nil {
		c.t.Fatalf("%s: bad response %s: %v", method, line, err)
	}
	if resp.ID != c.id || resp.Error != nil {
		c.t.Fatalf("%s: response %s", method, line)
	}
	return resp.Result
}

// tool calls a tool and decodes its JSON text content.
func (c *mcpClient) tool(name string, args map[string]any) (map[string]any, bool) {
	c.t.Helper()
	r := c.call("tools/call", map[string]any{"name": name, "arguments": args})
	content := r["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if strings.Contains(text, "\n") {
		c.t.Errorf("%s: tool output is not compact JSON: %q", name, text)
	}
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		c.t.Fatalf("%s: tool text is not JSON: %v\n%s", name, err, text)
	}
	m, _ := v.(map[string]any)
	if m == nil {
		m = map[string]any{"value": v}
	}
	return m, r["isError"] == true
}

func TestMCPSession(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{"app/main.xo": knownErrorModule})
	c, wait := startMCP(t)

	init := c.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	if init["protocolVersion"] != "2025-06-18" || init["serverInfo"].(map[string]any)["name"] != "xo" {
		t.Errorf("initialize = %v", init)
	}
	c.send("notifications/initialized", nil, true)

	list := c.call("tools/list", nil)["tools"].([]any)
	names := map[string]bool{}
	for _, tl := range list {
		m := tl.(map[string]any)
		names[m["name"].(string)] = true
		if m["inputSchema"].(map[string]any)["type"] != "object" {
			t.Errorf("tool %v has no object input schema", m["name"])
		}
	}
	for _, n := range []string{"check", "query", "edit", "explain", "fmt", "test", "build", "refs", "symbols", "hover", "vet"} {
		if !names[n] {
			t.Errorf("tools/list lacks %s: %v", n, names)
		}
	}

	chk, isErr := c.tool("check", map[string]any{"dirs": []string{dir + "/..."}})
	diags, _ := chk["diagnostics"].([]any)
	if isErr || chk["ok"] != false || len(diags) != 1 {
		t.Fatalf("check = %v", chk)
	}
	d := diags[0].(map[string]any)
	if d["code"] != "XO0201" || len(d["fixes"].([]any)) == 0 {
		t.Errorf("diagnostic = %v", d)
	}

	def, isErr := c.tool("query", map[string]any{"kind": "def", "arg": "g", "dir": dir})
	if isErr || !strings.Contains(fmt.Sprint(def), "fn g() -> Int ! E") {
		t.Errorf("query def = %v", def)
	}

	// query type's FILE is relative to dir, not the server's working
	// directory (Intel field report 0.26.0)
	ty, isErr := c.tool("query", map[string]any{"kind": "type", "arg": "main.xo:4:3", "dir": filepath.Join(dir, "app")})
	if isErr || !strings.Contains(fmt.Sprint(ty), "g()") {
		t.Errorf("query type with dir = %v", ty)
	}

	// The module has an error, so the edit is rejected with it.
	ed, isErr := c.tool("edit", map[string]any{"op": "rename", "args": []string{"g", "h"}, "dir": dir, "dry_run": true})
	if isErr || ed["ok"] != false || !strings.Contains(fmt.Sprint(ed["reason"]), "before the edit") {
		t.Errorf("edit = %v", ed)
	}

	ex, isErr := c.tool("explain", map[string]any{"code": "XO0201"})
	if isErr || ex["code"] != "XO0201" {
		t.Errorf("explain = %v", ex)
	}

	f, isErr := c.tool("fmt", map[string]any{"paths": []string{dir + "/..."}})
	if isErr || f["written"] != false {
		t.Errorf("fmt = %v", f)
	}

	if bad, isErr := c.tool("query", map[string]any{"kind": "def", "arg": "nope", "dir": dir}); !isErr && bad["error"] == nil {
		t.Logf("query of a missing name = %v", bad)
	}

	// check with fix=true applies the machine fixes (decision 0096)
	fixDir := writeFiles(t, map[string]string{"app/main.xo": "fn f(n: Int) -> Int {\n  if n > 0 {\n    return 1\n  }\n  else {\n    return 2\n  }\n}\nfn main(os: Os) {\n  os.stdio.println(\"${f(1)}\")\n}\n"})
	fx, isErr := c.tool("check", map[string]any{"dirs": []string{fixDir + "/..."}, "fix": true})
	if applied, _ := fx["applied"].([]any); isErr || fx["ok"] != true || len(applied) != 1 {
		t.Errorf("check fix = %v", fx)
	}
	if _, has := chk["applied"]; has {
		t.Errorf("plain check has applied: %v", chk)
	}

	// an unknown method is a JSON-RPC error, not a crash
	c.send("no/such", nil, false)
	line, _ := c.out.ReadBytes('\n')
	if !strings.Contains(string(line), "-32601") {
		t.Errorf("unknown method = %s", line)
	}

	if code, errOut := wait(); code != 0 {
		t.Errorf("xo mcp exit %d: %s", code, errOut)
	}
}

func TestMCPTestTool(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a test binary")
	}
	dir := writeFiles(t, map[string]string{
		"m/m.xo":      "fn add(a: Int, b: Int) -> Int { a + b }\n",
		"m/m_test.xo": "test \"adds\" {\n  expect(add(1, 2)) == 3\n}\n\ntest \"wrong\" {\n  expect(add(1, 1)) == 3\n}\n",
	})
	var out, errOut bytes.Buffer
	cmd := command(t, xoBin(t), "mcp")
	// the directory as a JSON string: a Windows path's \ is an escape
	mdir, _ := json.Marshal(filepath.Join(dir, "m"))
	cmd.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"test","arguments":{"dirs":[` + string(mdir) + `]}}}` + "\n")
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("xo mcp: %v\n%s", err, errOut.String())
	}
	var resp struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil || len(resp.Result.Content) == 0 {
		t.Fatalf("bad response %s: %v", out.String(), err)
	}
	var r struct {
		OK       bool `json:"ok"`
		Passed   int  `json:"passed"`
		Failed   int  `json:"failed"`
		Failures []struct {
			Name string `json:"name"`
		} `json:"failures"`
	}
	if err := json.Unmarshal([]byte(resp.Result.Content[0].Text), &r); err != nil {
		t.Fatal(err)
	}
	if r.OK || r.Passed != 1 || r.Failed != 1 || len(r.Failures) != 1 || r.Failures[0].Name != "wrong" {
		t.Errorf("test tool = %s", resp.Result.Content[0].Text)
	}
}

func TestServe(t *testing.T) {
	t.Parallel()
	sockDir, err := os.MkdirTemp("", "xs")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(sockDir)
	sock := filepath.Join(sockDir, "s.sock")
	srv := startServe(t, sock)
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Wait() }()
	defer func() {
		if _, err := serveCall(sock, serveRequest{Op: "shutdown"}); err != nil {
			t.Errorf("shutdown: %v", err)
		}
		select {
		case err := <-stopped:
			if err != nil {
				t.Errorf("serve: %v", err)
			}
		case <-time.After(10 * time.Second):
			srv.Process.Kill() // the process this test started
			t.Error("server did not stop")
		}
	}()
	setenv(t, serveSocketEnv, sock)
	setenv(t, serveDisableEnv, "")

	dir := writeFiles(t, map[string]string{"app/main.xo": knownErrorModule})
	app := filepath.Join(dir, "app")
	checkVia := func() (string, time.Duration) {
		t.Helper()
		var out, errOut bytes.Buffer
		start := time.Now()
		run(t, []string{"check", "--json", app}, &out, &errOut)
		return out.String(), time.Since(start)
	}
	stats := func() serveStats {
		t.Helper()
		r, err := serveCall(sock, serveRequest{Op: "stats"})
		if err != nil || r.Stats == nil {
			t.Fatalf("stats: %v", err)
		}
		return *r.Stats
	}

	first, d1 := checkVia()
	if !strings.Contains(first, "XO0201") {
		t.Fatalf("first check = %s", first)
	}
	if s := stats(); s.Misses != 1 || s.Hits != 0 {
		t.Errorf("after first check: %+v (the check was not served)", s)
	}
	second, d2 := checkVia()
	if second != first {
		t.Errorf("second check differs:\n%s\n%s", first, second)
	}
	if s := stats(); s.Hits != 1 {
		t.Errorf("after second check: %+v, want a cache hit", s)
	}
	t.Logf("check: first %v, cached %v", d1, d2)

	r, err := serveCall(sock, serveRequest{Op: "run", Args: []string{"check", "--json", app}})
	if err != nil || !r.Cached || r.Code != 1 {
		t.Errorf("direct run = %+v, %v", r, err)
	}

	// edit: a second unhandled call adds a diagnostic at line 5
	src := strings.Replace(knownErrorModule, "  g()\n}", "  g()\n  g()\n}", 1)
	if err := os.WriteFile(filepath.Join(app, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	third, _ := checkVia()
	if strings.Count(third, `"XO0201"`) != 2 || !strings.Contains(third, `"line": 5`) {
		t.Errorf("after edit = %s", third)
	}
	if s := stats(); s.Misses != 2 {
		t.Errorf("after edit: %+v, want a recheck", s)
	}

	// query goes through the same cache
	var out, errOut bytes.Buffer
	if code := run(t, []string{"query", "def", "--json", "--dir=" + app, "g"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "fn g()") {
		t.Errorf("query = %d %s %s", code, out.String(), errOut.String())
	}
	if s := stats(); s.Hits < 2 {
		t.Errorf("query was not served from the cache: %+v", s)
	}
}

// TestServeImportEdit: a cached check of a directory is not answered after
// an edit to a module it imports from the same xo.mod (decision 0283 stage
// 1: the server stamps the module root, not only the checked directory;
// a check of compiler/xo kept its answer after an edit to compiler/ssa,
// 2026-11-05).
func TestServeImportEdit(t *testing.T) {
	t.Parallel()
	sockDir, err := os.MkdirTemp("", "xs")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(sockDir)
	sock := filepath.Join(sockDir, "s.sock")
	srv := startServe(t, sock)
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Wait() }()
	defer func() {
		if _, err := serveCall(sock, serveRequest{Op: "shutdown"}); err != nil {
			t.Errorf("shutdown: %v", err)
		}
		select {
		case err := <-stopped:
			if err != nil {
				t.Errorf("serve: %v", err)
			}
		case <-time.After(10 * time.Second):
			srv.Process.Kill() // the process this test started
			t.Error("server did not stop")
		}
	}()
	setenv(t, serveSocketEnv, sock)
	setenv(t, serveDisableEnv, "")

	dir := writeFiles(t, map[string]string{
		"xo.mod":      "module example.com/sv\nedition preview\n",
		"app/main.xo": "use example.com/sv/lib\n\nfn main(os: Os) {\n  os.stdio.println(\"${lib.f()}\")\n}\n",
		"lib/lib.xo":  "pub fn f() -> Int { 1 }\n",
	})
	app := filepath.Join(dir, "app")
	check := func() (int, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, []string{"check", "--json", app}, &out, &errOut)
		return code, out.String() + errOut.String()
	}
	if code, out := check(); code != 0 {
		t.Fatalf("first check = %d %s", code, out)
	}
	if code, out := check(); code != 0 {
		t.Fatalf("second check = %d %s", code, out)
	}
	r, err := serveCall(sock, serveRequest{Op: "stats"})
	if err != nil || r.Stats == nil || r.Stats.Hits != 1 {
		t.Fatalf("stats after two checks: %+v %v, want one hit", r, err)
	}
	// a lookup goes through the same cache: def of a function not
	// declared yet, twice (the second from the cache), then declared
	def := func() (int, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, []string{"def", "g", "--dir=" + dir}, &out, &errOut)
		return code, out.String() + errOut.String()
	}
	if code, out := def(); code != 1 {
		t.Fatalf("def g before it exists = %d %s", code, out)
	}
	if code, out := def(); code != 1 {
		t.Fatalf("def g again = %d %s", code, out)
	}
	r, err = serveCall(sock, serveRequest{Op: "stats"})
	if err != nil || r.Stats == nil || r.Stats.Hits != 2 {
		t.Fatalf("stats after two lookups: %+v %v, want the second served from the cache", r, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.xo"), []byte("pub fn f() -> Int { 1 }\npub fn g() -> Int { 2 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := def(); code != 0 || !strings.Contains(out, "fn g()") {
		t.Errorf("def g after declaring it = %d %s (a stale cached answer)", code, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.xo"), []byte("pub fn f() -> Int { \"x\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := check(); code == 0 {
		t.Errorf("check after an edit to the imported module passed (a stale cached answer): %s", out)
	}
}

// TestServeLongSocketPath: a socket path over the kernel's limit (103
// bytes on macOS, 107 on Linux) fails with a note naming the limit and
// the fix, not a bare "bind: invalid argument" (Intel field report
// 0.26.0).
func TestServeLongSocketPath(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), strings.Repeat("d", 60), strings.Repeat("e", 60))
	sock := filepath.Join(dir, "serve.sock")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"serve", "--socket=" + sock}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "holds at most 103 bytes") || !strings.Contains(errOut.String(), "XO_SERVE_SOCKET") {
		t.Errorf("xo serve with a %d byte socket path: exit %d\n%s", len(sock), code, errOut.String())
	}
}

// TestDocOutsideModule: `xo doc NAME` run in a directory too large to
// check (a scratch directory over the walk bound) answers a std or prelude
// name from std alone, with a note; `xo doc String` names Xo's `Str`.
func TestDocOutsideModule(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	deep := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= 6000; i++ {
		if err := os.WriteFile(filepath.Join(deep, fmt.Sprintf("f%d.xo", i)), []byte("fn f() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	chdir(t, dir)
	var out, errOut bytes.Buffer
	if code := run(t, []string{"doc", "--text", "Str"}, &out, &errOut); code != 0 {
		t.Fatalf("xo doc Str outside a module: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	for _, m := range []string{"Str.find", "Str.split", "Str.replace"} {
		if !strings.Contains(out.String(), m) {
			t.Errorf("xo doc Str lacks %s:\n%s", m, out.String())
		}
	}
	if !strings.Contains(errOut.String(), "answering from std") {
		t.Errorf("no note that the answer is std's:\n%s", errOut.String())
	}
	out.Reset()
	errOut.Reset()
	run(t, []string{"doc", "--text", "String"}, &out, &errOut)
	if !strings.Contains(out.String()+errOut.String(), "Xo's type for a string is `Str`") {
		t.Errorf("xo doc String names no Str:\n%s%s", out.String(), errOut.String())
	}
}
