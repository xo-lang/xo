#!/usr/bin/env python3
"""Smoke test of the xo-lsp plugin's launcher (editors/claude-code/README.md).

Starts xo-lsp/launch/xo-lsp the way Claude Code does (CLAUDE_PROJECT_DIR set,
LSP over stdio), opens a small program with one type error, and checks
that the server answers initialize, publishes the error as a diagnostic,
and answers definition and hover; that every byte on stdout is an LSP
frame; and that it shuts down. Prints one line per check; exit 1 on any
failure.

usage: python3 editors/claude-code/smoke.py [PROJECT_DIR]
(PROJECT_DIR defaults to the repository root, whose bin/xo it uses)
"""
import json, os, subprocess, sys, tempfile, threading, time

here = os.path.dirname(os.path.abspath(__file__))
root = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else os.path.join(here, "..", ".."))
launcher = os.path.join(here, "xo-lsp", "launch", "xo-lsp")

SRC = """fn twice(n: Int) -> Int {
  n * 2
}

fn main(os: Os) {
  let x = twice(4)
  let s: Str = x
  os.stdio.println(s)
}
"""

fails = 0


def check(name, ok, got=""):
    global fails
    print(("PASS " if ok else "FAIL ") + name + ("" if ok else f": {got}"))
    if not ok:
        fails += 1


tmp = tempfile.mkdtemp(prefix="xo-lsp-smoke-")
src_path = os.path.join(tmp, "main.xo")
with open(src_path, "w") as f:
    f.write(SRC)
uri = "file://" + src_path

env = dict(os.environ, CLAUDE_PROJECT_DIR=root)
p = subprocess.Popen([launcher], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                     stderr=subprocess.PIPE, env=env, cwd=tmp)

msgs = []
bad_stdout = []
lock = threading.Condition()


def reader():
    out = p.stdout
    while True:
        line = out.readline()
        if not line:
            return
        if not line.lower().startswith(b"content-length:"):
            if line.strip():
                bad_stdout.append(line)
            continue
        n = int(line.split(b":")[1])
        while True:
            h = out.readline()
            if h in (b"\r\n", b"\n", b""):
                break
        body = out.read(n)
        with lock:
            msgs.append(json.loads(body))
            lock.notify_all()


threading.Thread(target=reader, daemon=True).start()


def send(obj):
    b = json.dumps(obj).encode()
    p.stdin.write(b"Content-Length: %d\r\n\r\n" % len(b) + b)
    p.stdin.flush()


def wait(pred, timeout=60):
    end = time.time() + timeout
    with lock:
        while True:
            for m in msgs:
                if pred(m):
                    return m
            left = end - time.time()
            if left <= 0:
                return None
            lock.wait(left)


def request(i, method, params):
    send({"jsonrpc": "2.0", "id": i, "method": method, "params": params})
    return wait(lambda m: m.get("id") == i and ("result" in m or "error" in m))


t0 = time.time()
r = request(1, "initialize", {"processId": os.getpid(), "rootUri": "file://" + tmp,
                              "capabilities": {}, "workspaceFolders": [{"uri": "file://" + tmp, "name": "smoke"}]})
check("initialize answers", r is not None and "result" in r, r)
caps = (r or {}).get("result", {}).get("capabilities", {})
check("server offers definition, references, hover, symbols",
      all(caps.get(k) for k in ("definitionProvider", "referencesProvider", "hoverProvider", "documentSymbolProvider")),
      sorted(caps))
print(f"note initialize took {time.time() - t0:.2f}s")
send({"jsonrpc": "2.0", "method": "initialized", "params": {}})
send({"jsonrpc": "2.0", "method": "textDocument/didOpen",
      "params": {"textDocument": {"uri": uri, "languageId": "xo", "version": 1, "text": SRC}}})
d = wait(lambda m: m.get("method") == "textDocument/publishDiagnostics"
         and m["params"]["uri"] == uri and m["params"]["diagnostics"])
diags = (d or {}).get("params", {}).get("diagnostics", [])
check("the type error is a diagnostic on line 7", any(x["range"]["start"]["line"] == 6 for x in diags),
      [(x["range"]["start"], x.get("code"), x["message"][:60]) for x in diags])
# definition of `twice` at its call on line 6 (0-based 5), column of "twice"
r = request(2, "textDocument/definition", {"textDocument": {"uri": uri}, "position": {"line": 5, "character": 11}})
res = (r or {}).get("result")
locs = res if isinstance(res, list) else ([res] if res else [])
check("definition of twice is line 1", any(l.get("range", l.get("targetRange", {})).get("start", {}).get("line") == 0 for l in locs), res)
r = request(3, "textDocument/hover", {"textDocument": {"uri": uri}, "position": {"line": 5, "character": 6}})
hv = json.dumps((r or {}).get("result"))
check("hover on x names Int", "Int" in hv, hv[:120])
r = request(4, "shutdown", None)
check("shutdown answers", r is not None, r)
send({"jsonrpc": "2.0", "method": "exit"})
try:
    p.wait(timeout=10)
except subprocess.TimeoutExpired:
    p.kill()
check("stdout holds LSP frames only", not bad_stdout, bad_stdout[:3])
sys.exit(1 if fails else 0)
