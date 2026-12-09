"""big.py XO GO W: deep and large inputs, each at two sizes (n and 4n), one
process per case for each side, timed (CPU seconds). Prints one line per
input: PASS, FAIL or KNOWN (a filed bug's slowness, counted), the CPU times
of Xo and Go at n and 4n, and the exit codes. The Xo must exit 0 (a fault or a hang is a FAIL), give Go's result
lines (as compare.py compares them), and grow no worse than about linearly:
FAIL when Xo's 4n run takes over 1 s of CPU and more than 8 times its n run
(quadratic is 16) and more than 3 times Go's growth. A case that would fail
on that growth alone is timed twice more on both sides, interleaved, and
judged on the median of 3 (#1859: on a loaded host the xml flat elements
4n run read 1.98 s of CPU against a 0.44 s median in seven clean rounds,
while its n run and Go's pair looked normal, and one such stall failed
the case)."""
import os
import resource
import subprocess
import sys
import time

xo, go, w = sys.argv[1], sys.argv[2], sys.argv[3]


def hexline(kind, data):
    if isinstance(data, str):
        data = data.encode()
    return "%s %s\n" % (kind, data.hex())


def cbor_head(major, n):
    if n < 24:
        return bytes([major << 5 | n])
    for ai, size in ((24, 1), (25, 2), (26, 4), (27, 8)):
        if n < 256 ** size:
            return bytes([major << 5 | ai]) + n.to_bytes(size, "big")


# name, kind, tags, builder(n), n
CASES = [
    ("xml nesting 2500/10000 (limit 10,000)", "xml", "XT,XP,XD", lambda n: "<a>" * n + "</a>" * n, 2500),
    ("xml nesting 10001/40004", "xml", "XT,XD", lambda n: "<a>" * n + "</a>" * n, 10001),
    ("xml flat elements", "xml", "XT,XP,XD", lambda n: "<Doc>" + "<n>1</n><title>t</title>" * n + "</Doc>", 50000),
    ("xml attributes", "xml", "XT", lambda n: "<a " + " ".join("a%d='v'" % i for i in range(n)) + "/>", 5000),
    ("xml long text with entities", "xml", "XT,XE", lambda n: "<a>" + "&amp;x&#65;" * n + "</a>", 5000),
    ("xml numeric references after non-ASCII", "xml", "XT", lambda n: "<a b='" + "é&#65;" * n + "'>" + "é&#x41;" * n + "</a>", 4000),
    ("xml long comment", "xml", "XT", lambda n: "<a><!--" + "-x" * n + "--></a>", 200000),
    ("cbor nested arrays", "cbor", "CW,CV,CG", lambda n: b"\x81" * n + b"\x01", 50000),
    ("cbor nested tags", "cbor", "CW,CV", lambda n: b"\xc6" * n + b"\x01", 50000),
    ("cbor flat array", "cbor", "CV,CE,CK", lambda n: cbor_head(4, n) + b"\x18\x64" * n, 200000),
    ("cbor map of n keys", "cbor", "CV,CK,CE", lambda n: cbor_head(5, n) + b"".join(cbor_head(0, i) + b"\x01" for i in range(n)), 50000),
    ("cbor indefinite text of chunks", "cbor", "CV,CG", lambda n: b"\x7f" + b"\x61a" * n + b"\xff", 100000),
    ("csv one long quoted field", "csvr", "CSVR.0", lambda n: '"' + "x" * n + '"\n', 4000000),
    ("csv one long line", "csv", "CSV.0", lambda n: ",".join(["ab"] * n) + "\n", 500000),
    ("csv many quotes", "csv", "CSV.2", lambda n: '"' + '""' * n + '"\n', 1000000),
    ("toml nested arrays", "toml", "TJ", lambda n: "a = " + "[" * n + "]" * n + "\n", 2000),
    ("toml nested inline tables", "toml", "TJ", lambda n: "a = " + "{b = " * n + "1" + "}" * n + "\n", 2000),
    # go-toml's decode is quadratic over many keys (42 s for 50,000)
    ("toml many keys", "toml", "TJ,TD", lambda n: "".join("k%d = %d\n" % (i, i) for i in range(n)), 5000),
    # strict decode with n unknown keys is quadratic in go-toml too (each
    # error's context scans the document): compared at a small n
    ("toml strict, n unknown keys", "toml", "TS", lambda n: "".join("k%d = %d\n" % (i, i) for i in range(n)), 500),
    # go-toml takes quadratic time over many tables (4 s for 20,000)
    ("toml many tables", "toml", "TJ", lambda n: "".join("[t%d]\nx = 1\n" % i for i in range(n)), 2000),
    ("toml long dotted key", "toml", "TJ", lambda n: ".".join(["k"] * n) + " = 1\n", 5000),
    ("multipart many parts", "mp", "MP,MPF", lambda n: b"b\x00" + "".join('--b\r\nContent-Disposition: form-data; name="f%d"\r\n\r\nv\r\n' % i for i in range(n)).encode() + b"--b--\r\n", 900),
    ("multipart long part", "mp", "MP,MPR", lambda n: b"b\x00--b\r\n\r\n" + b"x\r\n-" * n + b"\r\n--b--\r\n", 300000),
    ("base64 large", "b64", "B64.std,B64.std.strict", lambda n: "QUJD" * n, 1000000),
    ("base32 large", "b32", "B32.std", lambda n: "MFRGG===" * n, 400000),
    ("mail address list", "maddr", "MA.list", lambda n: ", ".join("u%d@example.com" % i for i in range(n)), 20000),
    ("mail nested comments", "maddr", "MA.addr", lambda n: "a@b " + "(" * n + ")" * n, 20000),
    # main.xo's dump of a Header is quadratic in its keys (Header.values
    # searches), so n stays small; read_header alone is quadratic in the
    # keys on the Go backend (bugs/b80-textproto-quadratic-go-backend)
    ("textproto long header", "tp", "TP.header", lambda n: "".join("K%d: v\r\n" % i for i in range(n)) + "\r\n", 2000),
    ("textproto continued line", "tp", "TP.header", lambda n: "K: v" + "\r\n x" * n + "\r\n\r\n", 12500),
    ("mime many parameters", "mtype", "MT", lambda n: "text/plain" + "".join("; p%d=v" % i for i in range(n)), 10000),
    ("mime RFC 2231 continuations", "mtype", "MT", lambda n: "text/plain" + "".join("; t*%d=v" % i for i in range(n)), 10000),
    ("mime many encoded words", "mword", "MW.header", lambda n: " ".join(["=?utf-8?q?a?="] * n), 20000),
    ("quoted-printable large", "qp", "QP", lambda n: "abc=3D=\r\n" * n, 300000),
]

# known slow cases: name -> the bug's slug (counted, not failed, while slow)
KNOWN_SLOW = {
    # see bugs/b79-xml-char-ref-quadratic (native backends)
    "xml long text with entities": "xml-char-ref-quadratic",
    "xml numeric references after non-ASCII": "xml-char-ref-quadratic",
    # see bugs/b80-textproto-quadratic-go-backend (--backend=go)
    "textproto continued line": "textproto-quadratic-go-backend",
    # see bugs/b82-toml-strict-unknown-keys-slow
    "toml strict, n unknown keys": "toml-strict-unknown-keys-slow",
    # see bugs/b81-mime-format-many-params-slow
    "mime many parameters": "mime-format-many-params-slow",
}

os.makedirs(w + "/big", exist_ok=True)


def run(prog, path, tags):
    # CPU time (user + system) of the child: the machine may be busy
    env = dict(os.environ, TZ="UTC")
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    p = subprocess.Popen([prog, "file", path, "1", "1", tags], stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, start_new_session=True)
    try:
        out, err = p.communicate(timeout=60)
    except subprocess.TimeoutExpired:
        os.killpg(p.pid, 9)
        p.communicate()
        return "HANG", b"", 60.0
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return p.returncode, out, (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime)


sys.argv = ["compare.py", w + "/big"]
src = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "compare.py")).read().split("for key in sorted(set(go) | set(xo)")[0]


def median(xs):
    s = sorted(xs)
    return s[len(s) // 2]


fails = 0
for name, kind, tags, build, n in CASES:
    res = {}
    paths = {}
    for k, size in (("n", n), ("4n", 4 * n)):
        path = "%s/big/%s.txt" % (w, k)
        with open(path, "w") as f:
            f.write(hexline(kind, build(size)))
        paths[k] = path
        res[k] = (run(xo, path, tags), run(go, path, tags))
    (xrc, xout, xs), (grc, gout, gs) = res["n"]
    (xrc4, xout4, xs4), (grc4, gout4, gs4) = res["4n"]
    # compare as compare.py does (normalizations, known differences)
    same = True
    detail = ""
    for xo_out, go_out, size in ((xout, gout, n), (xout4, gout4, 4 * n)):
        with open(w + "/big/go.txt", "wb") as f:
            f.write(go_out)
        with open(w + "/big/xo.txt", "wb") as f:
            f.write(xo_out)
        with open(w + "/big/corpus.txt", "w") as f:
            f.write(hexline(kind, build(size)))
        g = {}
        exec(src, g)
        for key in set(g["go"]) | set(g["xo"]):
            if g["classify"](key) not in ("same", "skip", None) and not g["classify"](key).startswith(("cbor-", "toml-", "xml-")):
                same = False
                detail = "%s: go %s xo %s" % (key[0], (g["text"](g["go"].get(key)) or "-")[:80], (g["text"](g["xo"].get(key)) or "-")[:80])
    growth = xs4 / max(xs, 0.001)
    ggrowth = gs4 / max(gs, 0.001)
    slow = xs4 > 1.0 and growth > 8 and growth > 3 * ggrowth
    confirmed = ""
    if slow and same and xrc == 0 and xrc4 == 0:
        # #1859: one 4n sample on a loaded host read 4.5x its clean median
        # while the n sample and Go's pair looked normal; time both sides
        # twice more, interleaved, and judge the median of 3, so one stall
        # is not a failure and a real quadratic (16x) still fails.
        xt = {"n": [xs], "4n": [xs4]}
        gt = {"n": [gs], "4n": [gs4]}
        for _ in range(2):
            for k in ("n", "4n"):
                xt[k].append(run(xo, paths[k], tags)[2])
                gt[k].append(run(go, paths[k], tags)[2])
        xs, xs4 = median(xt["n"]), median(xt["4n"])
        gs, gs4 = median(gt["n"]), median(gt["4n"])
        growth = xs4 / max(xs, 0.001)
        ggrowth = gs4 / max(gs, 0.001)
        slow = xs4 > 1.0 and growth > 8 and growth > 3 * ggrowth
        confirmed = ", median of 3"
    ok = xrc == 0 and xrc4 == 0 and same and not slow
    verdict = "PASS" if ok else "FAIL"
    if not ok and same and name in KNOWN_SLOW and (slow or "HANG" in (xrc, xrc4)):
        verdict = "KNOWN"
        name += " [known: %s]" % KNOWN_SLOW[name]
    elif not ok:
        fails += 1
    print("%s  %s (n=%d): Xo %.2fs/%.2fs, Go %.2fs/%.2fs, rc %s/%s%s%s%s" % (
        verdict, name, n, xs, xs4, gs, gs4, xrc, xrc4,
        confirmed,
        "" if same else ", differs: " + detail, ", superlinear" if slow else ""))
sys.exit(fails)
