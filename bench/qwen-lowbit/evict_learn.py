# evict_learn.py EXPERTS SLOTS PROFILE LOG LOG... (task #999): how far can a rule that only knows the past go?
# A learned rule, tested on each log with tables made from the OTHER logs: the expert put out is the one with
# the longest expected time to its next use, given what is known of it: the tokens since its last use (its
# age) and, at that last use, how many tokens of this conversation had used it, the gap before it, its layer
# (in fifths of the model) and whether the profile's pre-fill held it. For every such cell the other logs give
# the gaps that followed (a use never followed by another inside its log counts as a long gap), and the
# expected remaining time at age a is the mean of the cell's gaps longer than a, less a. A cell with few gaps
# falls back to coarser cells. Candidates: a sample of the pool (--sample=N, default 512; 0 for all of it).
# Printed beside least recently used and the clairvoyant floor, experts read a token over the second half.
#   --obj=pN              in place of the expected time: the chance that the next use is more than N tokens away
#                         (the mean is pulled by the experts that never come back; a chance over a horizon of
#                         about the pool's turnover is nearer what a miss costs)
#   --obj=kN              the same chance from a survival curve (Kaplan-Meier): a use not followed by another
#                         inside its log is cut off at the log's end, not counted as a long gap (with pN the
#                         many experts still in use at a log's end read as experts that never come back)
#   --feat=age            the same machinery with no feature but the age (a check: about least recently used)
#   --feat=count,gap      a subset of count, gap, layer, pre
import bisect
import random
import struct
import sys
from collections import OrderedDict

SAMPLE = 512
FEAT = ["count", "gap", "layer", "pre"]
HORIZON = 0
KM = False
for a in list(sys.argv):
    if a.startswith("--obj=p"):
        HORIZON = int(a[7:]); sys.argv.remove(a)
    elif a.startswith("--obj=k"):
        HORIZON = int(a[7:]); KM = True; sys.argv.remove(a)
    elif a.startswith("--sample="):
        SAMPLE = int(a[9:]); sys.argv.remove(a)
    elif a.startswith("--feat="):
        FEAT = [] if a[7:] == "age" else a[7:].split(","); sys.argv.remove(a)
E, SLOTS = int(sys.argv[1]), int(sys.argv[2])
INF = 1 << 60
LONG = 400  # what a gap that never closed inside its log counts as, beyond the tokens that were left


def words(path):
    b = open(path, "rb").read()
    return struct.unpack("<%dI" % (len(b) // 4), b)


pw = words(sys.argv[3])
START = [p for _, p in sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)[:SLOTS]]
INSTART = set(START)
LAYERS = max(1, (max(START) // E + 1))


def read_log(path):
    toks = []
    for v in words(path):
        if v == 0xFFFFFFFF or v == 0xFFFFFFFE:
            toks.append((v == 0xFFFFFFFE, []))
        elif toks and not (v >> 30) & 1 and not (v >> 29) & 1:
            toks[-1][1].append(v)
    return toks


def bucket(n, edges):
    for i, e in enumerate(edges):
        if n <= e:
            return i
    return len(edges)


def cell(p, count, gap):
    """The feature cell of expert p at a use: by FEAT, coarser cells by dropping from the right."""
    f = []
    if "count" in FEAT:
        f.append(bucket(count, [1, 2, 3, 5, 9, 19]))
    if "gap" in FEAT:
        f.append(0 if gap < 0 else 1 + bucket(gap, [1, 3, 7, 15, 31, 63]))
    if "layer" in FEAT:
        f.append(min(4, 5 * (p // E) // LAYERS))
    if "pre" in FEAT:
        f.append(1 if p in INSTART else 0)
    return tuple(f)


def gaps_of(toks):
    """(cell, gap) for every use in a log: the tokens to the expert's next use, or LONG past its end."""
    n = len(toks)
    last = {}
    cnt = {}
    prev = {}
    out = []
    pend = {}
    for t, (_, ps) in enumerate(toks):
        for p in ps:
            if p in last:
                g = t - last[p]
                out.append((pend[p], g, True))
                prev[p] = g
            cnt[p] = cnt.get(p, 0) + 1
            pend[p] = cell(p, cnt[p], prev.get(p, -1))
            last[p] = t
    for p, c in pend.items():
        # cut off at the log's end: at least n - last[p] tokens (KM), or a long gap (the other objectives)
        out.append((c, n - last[p] if KM else n - last[p] + LONG, False))
    return out


class Table:
    def __init__(self, samples):
        by = {}
        ev = {}
        for c, g, seen in samples:
            for k in range(len(c), -1, -1):
                by.setdefault(c[:k], []).append(g)
                ev.setdefault(c[:k], []).append((g, seen))
        self.g = {}
        self.pre = {}
        # Kaplan-Meier: per cell the times at which a gap closed and the share still open after each
        self.kt = {}
        self.ks = {}
        if KM:
            for c, es in ev.items():
                es.sort()
                at_risk = len(es)
                surv = 1.0
                ts = []
                ss = []
                i = 0
                while i < len(es):
                    t0 = es[i][0]
                    d = 0
                    m = 0
                    while i < len(es) and es[i][0] == t0:
                        d += es[i][1]
                        m += 1
                        i += 1
                    if d and at_risk > 0:
                        surv *= 1.0 - d / at_risk
                        ts.append(t0)
                        ss.append(surv)
                    at_risk -= m
                self.kt[c] = ts
                self.ks[c] = ss
        for c, gs in by.items():
            gs.sort()
            acc = [0]
            for g in gs:
                acc.append(acc[-1] + g)
            self.g[c] = gs
            self.pre[c] = acc

    def remaining(self, c, age):
        """The expected tokens to the next use of an expert of cell c that was last used `age` tokens ago."""
        if KM:
            for k in range(len(c), -1, -1):
                ts = self.kt.get(c[:k])
                if ts is None or len(self.g[c[:k]]) < 40:
                    continue
                ss = self.ks[c[:k]]
                i = bisect.bisect_right(ts, age)
                s0 = ss[i - 1] if i > 0 else 1.0
                if s0 <= 1e-9:
                    continue
                j = bisect.bisect_right(ts, age + HORIZON)
                s1 = ss[j - 1] if j > 0 else 1.0
                return s1 / s0 + age * 1e-7
            return 1.0 + age * 1e-7
        for k in range(len(c), -1, -1):
            gs = self.g.get(c[:k])
            if gs is None or len(gs) < 40:
                continue
            i = bisect.bisect_right(gs, age)
            m = len(gs) - i
            if m < 8:
                continue
            if HORIZON > 0:
                # the chance of no use within HORIZON more tokens; the age breaks ties
                return (len(gs) - bisect.bisect_right(gs, age + HORIZON)) / m + age * 1e-7
            acc = self.pre[c[:k]]
            return (acc[-1] - acc[i]) / m - age
        return 1.0 + age * 1e-7 if HORIZON > 0 else float(age)


def replay(toks, table, lo, ngen):
    rng = random.Random(1)
    last = {p: -1 for p in START}
    cellof = {p: cell(p, 0, -1) for p in START}
    cnt = {}
    prev = {}
    pool = list(START)
    where = {p: i for i, p in enumerate(pool)}
    miss = 0
    for t, (_, ps) in enumerate(toks):
        for p in ps:
            if p not in where:
                if t >= lo:
                    miss += 1
                if len(pool) >= SLOTS:
                    cands = pool if SAMPLE == 0 or SAMPLE >= len(pool) else [pool[rng.randrange(len(pool))] for _ in range(SAMPLE)]
                    best = None
                    bv = -1.0
                    for q in cands:
                        lq = last[q]
                        if lq == t:
                            continue
                        v = table.remaining(cellof[q], t - lq)
                        if v > bv:
                            bv = v
                            best = q
                    if best is None:
                        best = next(q for q in pool if last[q] != t)
                    i = where.pop(best)
                    tail = pool.pop()
                    if tail != best:
                        pool[i] = tail
                        where[tail] = i
                    del last[best]
                    del cellof[best]
                where[p] = len(pool)
                pool.append(p)
            if p in last and last[p] >= 0 and last[p] != t:
                prev[p] = t - last[p]
            cnt[p] = cnt.get(p, 0) + 1
            last[p] = t
            cellof[p] = cell(p, cnt[p], prev.get(p, -1))
    return miss / (ngen - ngen // 2)


def lru(toks, lo, ngen):
    od = OrderedDict((p, -1) for p in reversed(START))
    miss = 0
    for t, (_, ps) in enumerate(toks):
        for p in ps:
            if p in od:
                od.move_to_end(p)
            else:
                if t >= lo:
                    miss += 1
                if len(od) >= SLOTS:
                    for q in od:
                        if od[q] != t:
                            break
                    del od[q]
            od[p] = t
    return miss / (ngen - ngen // 2)


paths = sys.argv[4:]
logs = [read_log(p) for p in paths]
samples = [gaps_of(t) for t in logs]
tot = []
for k, path in enumerate(paths):
    toks = logs[k]
    npr = sum(1 for pr, _ in toks if pr)
    ngen = len(toks) - npr
    lo = npr + ngen // 2
    table = Table([s for j, ss in enumerate(samples) if j != k for s in ss])
    a = lru(toks, lo, ngen)
    b = replay(toks, table, lo, ngen)
    tot.append((a, b))
    print("%s: lru %.1f; learned (%s; tables from the other %d logs, %d cells) %.1f" % (path.split("/")[-1], a, "+".join(["age"] + FEAT), len(paths) - 1, len(table.g), b))
print("mean: lru %.1f; learned %.1f" % (sum(a for a, _ in tot) / len(tot), sum(b for _, b in tot) / len(tot)))
