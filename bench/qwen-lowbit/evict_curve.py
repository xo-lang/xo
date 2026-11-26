# evict_curve.py EXPERTS PROFILE LOG... (task #999): experts read a token by pool size, for least recently used
# (every size in one pass, by each pick's stack distance: the distinct experts used since its last use) and for
# the clairvoyant rule at a few sizes. The pool starts as the profile's most picked experts, the prompt's
# positions are replayed first, and the counts are over the second half of the generation. It answers how many
# slots a rule would have to be worth: least recently used at N slots reads what the floor reads at M.
import struct
import sys

E = int(sys.argv[1])
INF = 1 << 60
SIZES = [3000, 4000, 5000, 6000, 6494, 7000, 8000, 9000, 10000, 11000, 12000]
BELADY = [5000, 6494, 8000]


def words(path):
    b = open(path, "rb").read()
    return struct.unpack("<%dI" % (len(b) // 4), b)


pw = words(sys.argv[2])
prof = [p for _, p in sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)]


class Fenwick:
    def __init__(self, n):
        self.n = n
        self.a = [0] * (n + 1)

    def add(self, i, v):
        i += 1
        while i <= self.n:
            self.a[i] += v
            i += i & -i

    def sum(self, i):
        """The sum of positions 0..i-1."""
        s = 0
        while i > 0:
            s += self.a[i]
            i -= i & -i
        return s


def belady(seq, start, slots, lo):
    nxt = [0] * len(seq)
    last = {}
    for i in range(len(seq) - 1, -1, -1):
        nxt[i] = last.get(seq[i][1], INF)
        last[seq[i][1]] = i
    first = {}
    for i, (_, p) in enumerate(seq):
        first.setdefault(p, i)
    nx = {p: first.get(p, INF) for p in start[:slots]}
    used = {}
    miss = 0
    for i, (t, p) in enumerate(seq):
        if p not in nx:
            if t >= lo:
                miss += 1
            if len(nx) >= slots:
                v = max((q for q in nx if used.get(q, -1) != t), key=lambda q: nx[q])
                del nx[v]
        nx[p] = nxt[i]
        used[p] = t
    return miss


for path in sys.argv[3:]:
    toks = []
    for v in words(path):
        if v == 0xFFFFFFFF or v == 0xFFFFFFFE:
            toks.append((v == 0xFFFFFFFE, []))
        elif toks and not (v >> 30) & 1 and not (v >> 29) & 1:
            toks[-1][1].append(v)
    npr = sum(1 for pr, _ in toks if pr)
    ngen = len(toks) - npr
    lo = npr + ngen // 2
    seq = [(t, p) for t, (_, ps) in enumerate(toks) for p in ps]
    # Least recently used at every size: a pick misses at size N when its stack distance is N or more. The
    # stack starts as the profile in order (the most picked on top), so a pre-filled expert's first use has
    # the distance of its rank plus what was used since. Positions on a time line: the profile's experts take
    # the first len(prof) positions (the least picked earliest), each pick a later one.
    n = len(prof) + len(seq) + 1
    fw = Fenwick(n)
    pos = {}
    for k, p in enumerate(reversed(prof)):
        pos[p] = k
        fw.add(k, 1)
    live = len(prof)
    hist = {}
    cold = 0
    at = len(prof)
    for t, p in seq:
        if p in pos:
            # distinct experts used after p's last use = live marks at later positions
            d = live - fw.sum(pos[p] + 1)
            fw.add(pos[p], -1)
            if t >= lo:
                hist[d] = hist.get(d, 0) + 1
        else:
            live += 1
            if t >= lo:
                cold += 1
        pos[p] = at
        fw.add(at, 1)
        at += 1
    half = ngen - ngen // 2
    out = []
    for s in SIZES:
        m = cold + sum(c for d, c in hist.items() if d >= s)
        out.append("%d: %.1f" % (s, m / half))
    bel = ["%d: %.1f" % (s, belady(seq, prof, s, lo) / half) for s in BELADY]
    print("%s (%d tokens, second half): lru by slots %s | floor %s" % (path.split("/")[-1], ngen, "; ".join(out), "; ".join(bel)))
