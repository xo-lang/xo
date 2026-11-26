# pick_cooc.py EXPERTS SLOTS PROFILE --train LOG... --test LOG... (task #999): can the experts a later layer
# will pick be named from the same token's picks in an earlier layer, by a table of co-occurrence made from
# other pick logs (XO_G5_PICKLOG)? For a lead of K layers the table counts, over the training logs' tokens,
# how often expert d of layer L+K was picked when expert s of layer L was; a token's picks at layer L then
# score every expert of layer L+K by the sum of those shares, and the M best are named. Scored on the test
# logs against a pool of SLOTS experts under least recently used (the prompt's positions replayed first):
#   named     of the picks the pool LACKED at their layer, the share the M names held (the reads a background
#             reader could have started K layers early)
#   wasted    names a token that were neither picked at that layer nor in the pool: reads for nothing
#   static    the same two numbers for the layer's M most picked experts of the training logs (no look at
#             the token at all)
#   score >= X  in place of a fixed M: only the experts whose summed share reaches X are named (a token's
#             eight picks of the earlier layer each give a share between 0 and 1), to see whether the
#             table's confident names are right more often
# With --test omitted every log is tested with a table from the others.
import struct
import sys
from array import array
from collections import OrderedDict

LEADS = [1, 2, 4, 8]
NAMES = [8, 16, 32]
CUTS = [1.0, 1.5, 2.0, 3.0, 4.0]
args = sys.argv[1:]
E, SLOTS, PROFILE = int(args[0]), int(args[1]), args[2]
rest = args[3:]
train, test, cur = [], [], None
for a in rest:
    if a == "--train":
        cur = train
    elif a == "--test":
        cur = test
    elif cur is not None:
        cur.append(a)
    else:
        train.append(a)


def words(path):
    b = open(path, "rb").read()
    return struct.unpack("<%dI" % (len(b) // 4), b)


pw = words(PROFILE)
START = [p for _, p in sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)[:SLOTS]]


def read_log(path):
    """The log's records: (is a prompt position, {layer: [experts]} in layer order, [places])."""
    toks = []
    for v in words(path):
        if v == 0xFFFFFFFF or v == 0xFFFFFFFE:
            toks.append((v == 0xFFFFFFFE, {}, []))
        elif toks and not (v >> 30) & 1 and not (v >> 29) & 1:
            toks[-1][1].setdefault(v // E, []).append(v % E)
            toks[-1][2].append(v)
    return toks


def learn(logs):
    """co[K][L][s * E + d]: tokens where s of layer L and d of layer L + K were both picked; freq[L][d]."""
    co = {k: {} for k in LEADS}
    freq = {}
    for toks in logs:
        for _, by, _ in toks:
            for L, src in by.items():
                f = freq.get(L)
                if f is None:
                    f = freq[L] = array("I", [0]) * E
                for s in src:
                    f[s] += 1
                for k in LEADS:
                    dst = by.get(L + k)
                    if dst is None:
                        continue
                    t = co[k].get(L)
                    if t is None:
                        t = co[k][L] = array("I", [0]) * (E * E)
                    for s in src:
                        base = s * E
                        for d in dst:
                            t[base + d] += 1
    return co, freq


def top(scores, m):
    return sorted(range(E), key=lambda d: -scores[d])[:m]


def score_log(toks, co, freq):
    npr = sum(1 for pr, _, _ in toks if pr)
    ngen = len(toks) - npr
    od = OrderedDict((p, -1) for p in reversed(START))
    static = {L: top(f, max(NAMES)) for L, f in freq.items()}
    lacked = 0
    # [k][m] -> named, wasted for the table; [m] for static
    named = {k: {m: 0 for m in NAMES} for k in LEADS}
    waste = {k: {m: 0 for m in NAMES} for k in LEADS}
    snamed = {m: 0 for m in NAMES}
    swaste = {m: 0 for m in NAMES}
    cnamed = {k: {c: 0 for c in CUTS} for k in LEADS}
    cwaste = {k: {c: 0 for c in CUTS} for k in LEADS}
    for t, (pr, by, places) in enumerate(toks):
        layers = sorted(by)
        guess = {}
        conf = {}
        if not pr:
            for k in LEADS:
                for L in layers:
                    tab = co[k].get(L)
                    T = L + k
                    if tab is None or T not in by:
                        continue
                    sc = [0.0] * E
                    f = freq[L]
                    for s in by[L]:
                        n = f[s]
                        if n == 0:
                            continue
                        base = s * E
                        row = tab[base:base + E]
                        for d in range(E):
                            if row[d]:
                                sc[d] += row[d] / n
                    guess[(k, T)] = top(sc, max(NAMES))
                    conf[(k, T)] = [(d, sc[d]) for d in guess[(k, T)]]
        for T in layers:
            picks = by[T]
            if not pr:
                pset = set(picks)
                miss = [d for d in picks if T * E + d not in od]
                lacked += len(miss)
                for m in NAMES:
                    st = static.get(T, [])[:m]
                    sset = set(st)
                    snamed[m] += sum(1 for d in miss if d in sset)
                    swaste[m] += sum(1 for d in st if d not in pset and T * E + d not in od)
                    for k in LEADS:
                        g = guess.get((k, T))
                        if g is None:
                            continue
                        gs = set(g[:m])
                        named[k][m] += sum(1 for d in miss if d in gs)
                        waste[k][m] += sum(1 for d in g[:m] if d not in pset and T * E + d not in od)
            if not pr:
                for k in LEADS:
                    cf = conf.get((k, T))
                    if cf is None:
                        continue
                    for c in CUTS:
                        gs = [d for d, v in cf if v >= c]
                        gset = set(gs)
                        cnamed[k][c] += sum(1 for d in miss if d in gset)
                        cwaste[k][c] += sum(1 for d in gs if d not in pset and T * E + d not in od)
            for d in picks:
                p = T * E + d
                if p in od:
                    od.move_to_end(p)
                else:
                    if len(od) >= SLOTS:
                        for q in od:
                            if od[q] != t:
                                break
                        del od[q]
                od[p] = t
    return ngen, lacked, named, waste, snamed, swaste, cnamed, cwaste


def report(name, res):
    ngen, lacked, named, waste, snamed, swaste, cnamed, cwaste = res
    print("%s: %d tokens, %.1f picks a token lacked by the pool" % (name, ngen, lacked / ngen))
    for m in NAMES:
        line = ["  %2d names a layer: static named %.1f%% wasted %.0f a token" % (m, 100 * snamed[m] / max(1, lacked), swaste[m] / ngen)]
        for k in LEADS:
            line.append("lead %d: named %.1f%% wasted %.0f" % (k, 100 * named[k][m] / max(1, lacked), waste[k][m] / ngen))
        print("; ".join(line))
    for c in CUTS:
        line = ["  score >= %.1f:" % c]
        for k in LEADS:
            n = cnamed[k][c]
            w = cwaste[k][c]
            line.append("lead %d: named %.1f%% (%.1f a token) wasted %.1f a token, right %.0f%%" % (k, 100 * n / max(1, lacked), n / ngen, w / ngen, 100 * n / max(1, n + w)))
        print(" ".join(line))


if test:
    co, freq = learn([read_log(p) for p in train])
    for p in test:
        report(p.split("/")[-1], score_log(read_log(p), co, freq))
else:
    logs = [read_log(p) for p in train]
    for i, p in enumerate(train):
        co, freq = learn([l for j, l in enumerate(logs) if j != i])
        report(p.split("/")[-1] + " (table from the other %d logs)" % (len(logs) - 1), score_log(logs[i], co, freq))
