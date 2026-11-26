# evict_rules.py EXPERTS SLOTS PROFILE LOG... (task #999): replays pick logs of the engine (XO_G5_PICKLOG, as
# evict_sim.py reads them) against a pool of SLOTS experts under eviction rules from the cache literature, to
# see whether one comes nearer the floor than recency does. The pool starts as the profile's SLOTS most picked
# experts (the engine's pre-fill, sizes left aside). A token's picks are all needed at once: an expert picked
# by the current token is never put out. Counted: experts read a token (misses), over the whole log and over
# its second half. A log's prompt positions (when it has them) are replayed first, as the engine reads the
# prompt before it generates: their reads are not counted, the pool they leave is what generation starts with.
#
#   lru        the one used longest ago (evict_sim.py's; here as the check of this script)
#   belady     the one whose next use is furthest ahead (knows the future: the floor)
#   lru2       LRU-K with K = 2: the one whose second last use (in tokens) is oldest
#   2q         2Q: new experts in a FIFO (a quarter of the pool), a ghost list of those put out of it (half
#              the pool); one read again while a ghost goes to the main LRU list
#   arc        ARC: recency and frequency lists with their ghosts, the split adapting
#   lirs       LIRS: experts ranked by the distance between their last two uses
#   slru       segmented LRU: a probation list and a protected one (80%), a hit promotes
#   slru+g     slru whose ghosts (experts put out lately, one pool's worth) come back protected
#   hyper      hyperbolic: lowest uses / tokens since it came in
#   prior      the profile as a prior: among the experts not used for 8 tokens, the least picked in the
#              profile (the pool's pre-fill order); lru among the rest
#   prior+lru  lowest (profile rank score + recency score)
# Every rule but belady uses only the past.
import collections
import struct
import sys
from collections import OrderedDict

# --rules=NAME,NAME... (anywhere on the line) replays only those, beside lru and belady; names beyond the
# list above: slruNN (NN percent protected), lirsNN (NN percent of the pool for new experts).
ONLY = None
for a in list(sys.argv):
    if a.startswith("--rules="):
        ONLY = a[8:].split(",")
        sys.argv.remove(a)
E, SLOTS = int(sys.argv[1]), int(sys.argv[2])
INF = 1 << 60


def words(path):
    b = open(path, "rb").read()
    return struct.unpack("<%dI" % (len(b) // 4), b)


pw = words(sys.argv[3])
prof = sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)
START = [p for _, p in prof[:SLOTS]]
PCOUNT = {p: c for c, p in prof}


def read_log(path):
    """The log's records in order: (is a prompt position, its picks). 0xFFFFFFFE begins a prompt position's
    record (logs since 2026-11-26 12:40), 0xFFFFFFFF a generated token's; bit 30 marks a pick the pool lacked
    at its cut and bit 29 a layer marker, both skipped."""
    toks = []
    for v in words(path):
        if v == 0xFFFFFFFF or v == 0xFFFFFFFE:
            toks.append((v == 0xFFFFFFFE, []))
        elif toks and not (v >> 30) & 1 and not (v >> 29) & 1:
            toks[-1][1].append(v)
    return toks


class Rule:
    """A pool of SLOTS experts. touch(p, t) is one pick at token t: False when it is a miss."""

    def __init__(self):
        self.used = {}

    def busy(self, q, t):
        return self.used.get(q, -1) == t

    def first_free(self, od, t):
        """The oldest key of ordered dict od not picked by token t, or None."""
        for q in od:
            if not self.busy(q, t):
                return q
        return None


class Lru(Rule):
    def __init__(self):
        super().__init__()
        self.od = OrderedDict((p, None) for p in reversed(START))

    def touch(self, p, t):
        hit = p in self.od
        if hit:
            self.od.move_to_end(p)
        else:
            if len(self.od) >= SLOTS:
                del self.od[self.first_free(self.od, t)]
            self.od[p] = None
        self.used[p] = t
        return hit


class Belady(Rule):
    def __init__(self, seq):
        super().__init__()
        self.nxt = [0] * len(seq)
        last = {}
        for i in range(len(seq) - 1, -1, -1):
            self.nxt[i] = last.get(seq[i][1], INF)
            last[seq[i][1]] = i
        first = {}
        for i, (_, p) in enumerate(seq):
            first.setdefault(p, i)
        self.nx = {p: first.get(p, INF) for p in START}
        self.i = 0

    def touch(self, p, t):
        hit = p in self.nx
        if not hit and len(self.nx) >= SLOTS:
            v = max((q for q in self.nx if not self.busy(q, t)), key=lambda q: self.nx[q])
            del self.nx[v]
        self.nx[p] = self.nxt[self.i]
        self.i += 1
        self.used[p] = t
        return hit


class Lru2(Rule):
    def __init__(self):
        super().__init__()
        # (last use, the use before it), in tokens; a pre-filled expert has neither
        self.h = {p: (-1, -INF) for p in START}

    def touch(self, p, t):
        hit = p in self.h
        if hit:
            a, b = self.h[p]
            if a != t:
                self.h[p] = (t, a)
        else:
            if len(self.h) >= SLOTS:
                v = min((q for q in self.h if not self.busy(q, t)), key=lambda q: (self.h[q][1], self.h[q][0]))
                del self.h[v]
            self.h[p] = (t, -INF)
        self.used[p] = t
        return hit


class TwoQ(Rule):
    def __init__(self):
        super().__init__()
        self.kin = SLOTS // 4
        self.kout = SLOTS // 2
        self.a1 = OrderedDict()
        self.ghost = OrderedDict()
        self.am = OrderedDict((p, None) for p in reversed(START))

    def room(self, t):
        if len(self.a1) + len(self.am) < SLOTS:
            return
        v = None
        if len(self.a1) > self.kin:
            v = self.first_free(self.a1, t)
            if v is not None:
                del self.a1[v]
                self.ghost[v] = None
                if len(self.ghost) > self.kout:
                    self.ghost.popitem(last=False)
                return
        v = self.first_free(self.am, t)
        if v is not None:
            del self.am[v]
            return
        v = self.first_free(self.a1, t)
        del self.a1[v]
        self.ghost[v] = None

    def touch(self, p, t):
        self.used[p] = t
        if p in self.am:
            self.am.move_to_end(p)
            return True
        if p in self.a1:
            return True
        self.room(t)
        if p in self.ghost:
            del self.ghost[p]
            self.am[p] = None
        else:
            self.a1[p] = None
        return False


class Arc(Rule):
    def __init__(self):
        super().__init__()
        self.p = 0
        self.t1 = OrderedDict()
        self.t2 = OrderedDict((p, None) for p in reversed(START))
        self.b1 = OrderedDict()
        self.b2 = OrderedDict()

    def replace(self, in_b2, t):
        take1 = self.t1 and (len(self.t1) > self.p or (in_b2 and len(self.t1) == self.p))
        order = [(self.t1, self.b1), (self.t2, self.b2)] if take1 else [(self.t2, self.b2), (self.t1, self.b1)]
        for lst, gh in order:
            v = self.first_free(lst, t)
            if v is not None:
                del lst[v]
                gh[v] = None
                return

    def touch(self, x, t):
        self.used[x] = t
        if x in self.t1:
            del self.t1[x]
            self.t2[x] = None
            return True
        if x in self.t2:
            self.t2.move_to_end(x)
            return True
        c = SLOTS
        if x in self.b1:
            self.p = min(c, self.p + max(1, len(self.b2) // max(1, len(self.b1))))
            self.replace(False, t)
            del self.b1[x]
            self.t2[x] = None
            return False
        if x in self.b2:
            self.p = max(0, self.p - max(1, len(self.b1) // max(1, len(self.b2))))
            self.replace(True, t)
            del self.b2[x]
            self.t2[x] = None
            return False
        if len(self.t1) + len(self.b1) >= c:
            if len(self.t1) < c:
                if self.b1:
                    self.b1.popitem(last=False)
                self.replace(False, t)
            else:
                v = self.first_free(self.t1, t)
                if v is None:
                    self.replace(False, t)
                else:
                    del self.t1[v]
        else:
            total = len(self.t1) + len(self.t2) + len(self.b1) + len(self.b2)
            if total >= c:
                if total >= 2 * c and self.b2:
                    self.b2.popitem(last=False)
                if len(self.t1) + len(self.t2) >= c:
                    self.replace(False, t)
        self.t1[x] = None
        return False


class Lirs(Rule):
    def __init__(self, hir_share=0.05):
        super().__init__()
        self.lhirs = max(8, int(SLOTS * hir_share))
        self.llirs = SLOTS - self.lhirs
        # S: recency stack, bottom first; value True for an expert in the pool. Q: the pool's HIR experts.
        self.s = OrderedDict()
        self.q = OrderedDict()
        self.lir = set()
        for p in reversed(START):
            self.s[p] = True
        for p in START[:self.llirs]:
            self.lir.add(p)
        for p in reversed(START[self.llirs:]):
            self.q[p] = None
        self.smax = 3 * SLOTS

    def prune(self):
        while self.s:
            b = next(iter(self.s))
            if b in self.lir:
                return
            del self.s[b]

    def demote_bottom(self):
        b = next(iter(self.s))
        self.lir.discard(b)
        del self.s[b]
        self.q[b] = None
        self.prune()

    def evict(self, t):
        v = self.first_free(self.q, t)
        if v is None:
            # every HIR expert of the pool was picked by this token: the oldest LIR one that was not goes
            for b in self.s:
                if b in self.lir and not self.busy(b, t):
                    v = b
                    break
            self.lir.discard(v)
            del self.s[v]
            self.prune()
            return
        del self.q[v]
        if v in self.s:
            self.s[v] = False

    def touch(self, x, t):
        self.used[x] = t
        if x in self.lir:
            self.s.move_to_end(x)
            self.prune()
            return True
        if x in self.q:
            if x in self.s:
                del self.q[x]
                self.lir.add(x)
                self.s.move_to_end(x)
                self.s[x] = True
                if len(self.lir) > self.llirs:
                    self.demote_bottom()
            else:
                self.q.move_to_end(x)
                self.s[x] = True
            return True
        if len(self.lir) + len(self.q) >= SLOTS:
            self.evict(t)
        if x in self.s:
            self.lir.add(x)
            self.s.move_to_end(x)
            self.s[x] = True
            if len(self.lir) > self.llirs:
                self.demote_bottom()
        else:
            self.s[x] = True
            self.q[x] = None
            if len(self.s) > self.smax:
                for b in list(self.s)[:len(self.s) - self.smax]:
                    if b not in self.lir and b not in self.q:
                        del self.s[b]
        return False


class Slru(Rule):
    def __init__(self, ghosts=False, share=0.8):
        super().__init__()
        self.cap2 = int(SLOTS * share)
        self.prob = OrderedDict()
        self.prot = OrderedDict()
        for p in reversed(START):
            (self.prot if len(self.prot) < self.cap2 else self.prob)[p] = None
        self.ghosts = ghosts
        self.gh = OrderedDict()

    def promote(self, x):
        self.prot[x] = None
        if len(self.prot) > self.cap2:
            b, _ = self.prot.popitem(last=False)
            self.prob[b] = None

    def touch(self, x, t):
        self.used[x] = t
        if x in self.prot:
            self.prot.move_to_end(x)
            return True
        if x in self.prob:
            del self.prob[x]
            self.promote(x)
            return True
        if len(self.prob) + len(self.prot) >= SLOTS:
            v = self.first_free(self.prob, t)
            if v is not None:
                del self.prob[v]
            else:
                v = self.first_free(self.prot, t)
                del self.prot[v]
            if self.ghosts:
                self.gh[v] = None
                if len(self.gh) > SLOTS:
                    self.gh.popitem(last=False)
        if self.ghosts and x in self.gh:
            del self.gh[x]
            self.promote(x)
        else:
            self.prob[x] = None
        return False


class Hyper(Rule):
    def __init__(self):
        super().__init__()
        # uses and the token it came in at; a pre-filled expert came in at -1 with its profile count as a start
        top = max(PCOUNT.values()) if PCOUNT else 1
        self.n = {p: 1 + 3 * PCOUNT.get(p, 0) / top for p in START}
        self.t0 = {p: -1 for p in START}

    def touch(self, x, t):
        hit = x in self.n
        if hit:
            if self.used.get(x) != t:
                self.n[x] += 1
        else:
            if len(self.n) >= SLOTS:
                v = min((q for q in self.n if not self.busy(q, t)), key=lambda q: self.n[q] / (t - self.t0[q] + 1))
                del self.n[v]
                del self.t0[v]
            self.n[x] = 1
            self.t0[x] = t
        self.used[x] = t
        return hit


class Prior(Rule):
    def __init__(self, mix=False, window=8):
        super().__init__()
        self.pool = set(START)
        self.last = {p: -1 for p in START}
        self.mix = mix
        self.window = window
        top = max(PCOUNT.values()) if PCOUNT else 1
        self.pr = collections.defaultdict(float, {p: c / top for p, c in PCOUNT.items()})

    def touch(self, x, t):
        hit = x in self.pool
        if not hit:
            if len(self.pool) >= SLOTS:
                c = [q for q in self.pool if not self.busy(q, t)]
                if self.mix:
                    v = min(c, key=lambda q: self.pr[q] + 1.0 / (1 + t - self.last[q]))
                else:
                    old = [q for q in c if t - self.last[q] > self.window]
                    v = min(old, key=lambda q: (self.pr[q], self.last[q])) if old else min(c, key=lambda q: self.last[q])
                self.pool.discard(v)
            self.pool.add(x)
        self.last[x] = t
        self.used[x] = t
        return hit


for path in sys.argv[4:]:
    toks = read_log(path)
    seq = [(t, p) for t, (_, ps) in enumerate(toks) for p in ps]
    npr = sum(1 for pr, _ in toks if pr)
    ngen = len(toks) - npr
    rules = [("lru", Lru()), ("belady", Belady(seq)), ("lru2", Lru2()), ("2q", TwoQ()), ("arc", Arc()), ("lirs", Lirs()),
             ("slru", Slru()), ("slru+g", Slru(ghosts=True)), ("hyper", Hyper()), ("prior", Prior()), ("prior+lru", Prior(mix=True))]
    if ONLY is not None:
        rules = rules[:2]
        for nm in ONLY:
            if nm.startswith("slru") and nm[4:].isdigit():
                rules.append((nm, Slru(share=int(nm[4:]) / 100)))
            elif nm.startswith("lirs") and nm[4:].isdigit():
                rules.append((nm, Lirs(hir_share=int(nm[4:]) / 100)))
            else:
                made = {"lru2": Lru2, "2q": TwoQ, "arc": Arc, "lirs": Lirs, "slru": Slru, "hyper": Hyper}
                rules.append((nm, made[nm]()))
    out = []
    # generated token g is record npr + g (the prompt's records come first)
    half0 = npr + ngen // 2
    for name, r in rules:
        miss = half = 0
        for t, p in seq:
            if not r.touch(p, t) and t >= npr:
                miss += 1
                if t >= half0:
                    half += 1
        out.append("%s %.1f (second half %.1f)" % (name, miss / ngen, half / (ngen - ngen // 2)))
    print("%s: %d prompt positions, %d tokens, %d slots: experts read a token: %s" % (path.split("/")[-1], npr, ngen, SLOTS, "; ".join(out)))
