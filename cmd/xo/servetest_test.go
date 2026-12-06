package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestServeTestWorker (decision 0283 prototype, task #739): `xo test`
// sent to a server started with XO_SERVE_INPROC=1 runs in its kept
// worker (`xo dev test-each`). A passing run answers as a one-shot run
// does; a run whose build fails ends the worker (the build exits the
// process) and is answered with the worker's own output and status
// (testeach.xo ExitProc wrote them before the exit); the next run starts
// a new worker; an edited test is seen; a process a test starts and the
// C a `use c` binding builds run in the request's directory, not the
// server's (the worker's own directory is the server's); and a client
// with XO_SERVE_TEST=1 forwards `xo test` to the server.
func TestServeTestWorker(t *testing.T) {
	t.Parallel()
	sockDir, err := os.MkdirTemp("", "xst")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(sockDir)
	sock := filepath.Join(sockDir, "s.sock")
	setenv(t, "XO_CACHE_HOME", t.TempDir())
	setenv(t, "XO_SERVE_INPROC", "1")
	srv := startServe(t, sock)
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Wait() }()
	defer func() {
		if _, err := serveCall(sock, serveRequest{Op: "shutdown"}); err != nil {
			t.Errorf("shutdown: %v", err)
		}
		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			srv.Process.Kill() // the process this test started
			t.Error("server did not stop")
		}
	}()
	good := writeFiles(t, map[string]string{
		"xo.mod":       "module good\n",
		"main.xo":      "fn twice(n: Int) -> Int { n * 2 }\n\nfn main(os: Os) {\n  os.stdio.println(\"${twice(2)}\")\n}\n",
		"main_test.xo": "test \"twice\" {\n  expect(twice(4)) == 8\n}\n",
	})
	bad := writeFiles(t, map[string]string{
		"xo.mod":       "module bad\n",
		"main.xo":      knownErrorModule,
		"main_test.xo": "test \"nothing\" {\n  expect(1) == 1\n}\n",
	})
	served := func(stage, dir string) *serveResponse {
		t.Helper()
		r, err := serveCall(sock, serveRequest{Op: "run", Args: []string{"test", dir}, Cwd: dir})
		if err != nil || r.Error != "" {
			t.Fatalf("%s: served xo test: %v %+v", stage, err, r)
		}
		return r
	}
	oneShot := func(dir string) (int, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, []string{"test", dir}, &out, &errOut)
		return code, out.String() + errOut.String()
	}

	r := served("first", good)
	if code, want := oneShot(good); r.Code != 0 || code != 0 || !strings.Contains(r.Stdout+r.Stderr, "ok: 1 passed") || !strings.Contains(want, "ok: 1 passed") {
		t.Fatalf("first: served exit %d\n%s%s\none-shot exit %d\n%s", r.Code, r.Stdout, r.Stderr, code, want)
	}
	// a build failure: the worker exits; its output and status answer
	r = served("build failure", bad)
	if code, want := oneShot(bad); r.Code == 0 || r.Code != code || !strings.Contains(r.Stdout+r.Stderr, "XO0201") {
		t.Fatalf("build failure: served exit %d\n%s%s\none-shot exit %d\n%s", r.Code, r.Stdout, r.Stderr, code, want)
	}
	// a new worker for the next run
	if r = served("after the failure", good); r.Code != 0 || !strings.Contains(r.Stdout+r.Stderr, "ok: 1 passed") {
		t.Fatalf("after the failure: served exit %d\n%s%s", r.Code, r.Stdout, r.Stderr)
	}
	// an edit the kept worker must see
	if err := os.WriteFile(filepath.Join(good, "main_test.xo"), []byte("test \"twice\" {\n  expect(twice(4)) == 9\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r = served("edited", good); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "1 failed") {
		t.Fatalf("edited test: served exit %d\n%s%s", r.Code, r.Stdout, r.Stderr)
	}
	// a child process starts in the request's directory (`xo test --real`
	// runs pwd), and a binding's C builds from the module's relative files
	pd := writeFiles(t, map[string]string{
		"pw/xo.mod":       "module pw\n",
		"pw/main.xo":      "fn main(os: Os) {\n}\n",
		"pw/main_test.xo": "test \"cwd\" uses proc {\n  match os.proc.run(\"pwd\", []) {\n    Ok(o) => expect((o.stdout.to_str() ?? \"\").trim().ends_with(\"/pw\")) == true\n    Err(_) => expect(false) == true\n  }\n}\n",
	})
	pw := filepath.Join(pd, "pw")
	if r, err := serveCall(sock, serveRequest{Op: "run", Args: []string{"test", "--real", pw}, Cwd: pw}); err != nil || r.Code != 0 || !strings.Contains(r.Stdout+r.Stderr, "ok: 1 passed") {
		t.Fatalf("pwd in a served test: %v %+v", err, r)
	}
	if _, err := exec.LookPath("clang"); err == nil || os.Getenv("XO_CLANG") != "" {
		cm := writeFiles(t, map[string]string{
			"xo.mod":       "module cm\n",
			"a.h":          "int add2(int a, int b);\n",
			"a.c":          "#include \"a.h\"\nint add2(int a, int b) { return a + b; }\n",
			"main.xo":      "use c \"a.h\" link \"a.c\"\n\nfn sum() -> Int { Int(a.add2(2, 3)) }\n\nfn main(os: Os) {\n  os.stdio.println(\"${sum()}\")\n}\n",
			"main_test.xo": "test \"sum\" {\n  expect(sum()) == 5\n}\n",
		})
		if r = served("use c", cm); r.Code != 0 || !strings.Contains(r.Stdout+r.Stderr, "ok: 1 passed") {
			t.Fatalf("use c: served exit %d\n%s%s", r.Code, r.Stdout, r.Stderr)
		}
	}
	// a client forwards `xo test` only with XO_SERVE_TEST=1
	setenv(t, serveSocketEnv, sock)
	setenv(t, serveDisableEnv, "")
	setenv(t, "XO_SERVE_TEST", "1")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"test", good}, &out, &errOut); code == 0 || !strings.Contains(out.String()+errOut.String(), "1 failed") {
		t.Fatalf("forwarded xo test: exit %d\n%s%s", code, out.String(), errOut.String())
	}
}
