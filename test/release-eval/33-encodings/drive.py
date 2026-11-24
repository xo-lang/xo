"""drive.py XO CORPUS W [CHUNK [JOBS]]: runs the Xo side on the corpus in
chunks of CHUNK cases (default 300), JOBS at a time (default 4), into
W/chunks/*.out. A chunk that faults or hangs (120 s) is rerun case by case
(20 s each), and such a case tag by tag (the tags W/go.txt has for it), so
a fault marks only its own (case, tag): W/chunks/bad gets `ID TAG HANG` or
`ID TAG CRASH rc=N first fault line`. A timed out process is killed with
SIGKILL (perl's alarm does not stop a --backend=go binary)."""
import collections
import concurrent.futures
import os
import subprocess
import sys

xo, corpus, w = sys.argv[1], sys.argv[2], sys.argv[3]
chunk = int(sys.argv[4]) if len(sys.argv) > 4 else 300
jobs = int(sys.argv[5]) if len(sys.argv) > 5 else 4
lines = sum(1 for _ in open(corpus))
tags = collections.defaultdict(list)
for line in open(w + "/go.txt", errors="replace"):
    f = line.split()
    if len(f) >= 3 and f[1].isdigit() and f[0] not in tags[f[1]]:
        tags[f[1]].append(f[0])
os.makedirs(w + "/chunks", exist_ok=True)


def run(a, b, t, timeout):
    args = [xo, "file", corpus, str(a), str(b)] + ([t] if t else [])
    p = subprocess.Popen(args, stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = p.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        os.killpg(p.pid, 9)
        p.communicate()
        return "HANG", b"", b""
    return p.returncode, out, err


def fault_line(err):
    for l in err.decode("utf-8", "replace").splitlines():
        if any(k in l.lower() for k in ("fault", "fatal", "panic", "overflow", "signal")):
            return l[:160]
    return err.decode("utf-8", "replace").strip()[:160]


def do_chunk(a):
    b = min(a + chunk - 1, lines)
    rc, out, _ = run(a, b, None, 120)
    if rc == 0:
        return out, []
    outs, bads = [], []
    for i in range(a, b + 1):
        rc, out, _ = run(i, i, None, 20)
        if rc == 0:
            outs.append(out)
            continue
        for t in tags.get(str(i), ["all"]):
            rc, out, err = run(i, i, t, 20)
            if rc == 0:
                outs.append(out)
            elif rc == "HANG":
                bads.append("%d %s HANG" % (i, t))
            else:
                bads.append("%d %s CRASH rc=%s %s" % (i, t, rc, fault_line(err)))
    return b"".join(outs), bads


with concurrent.futures.ThreadPoolExecutor(jobs) as ex:
    results = list(ex.map(do_chunk, range(1, lines + 1, chunk)))
with open(w + "/xo.txt", "wb") as f, open(w + "/chunks/bad", "w") as fb:
    for out, bads in results:
        f.write(out)
        for l in bads:
            fb.write(l + "\n")
