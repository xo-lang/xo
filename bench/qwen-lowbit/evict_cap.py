# evict_cap.py EXPERTS SLOTS A,A,... PROFILE LOG... (task #999; a rule that lost, kept for the record).
# Recency capped by the profile's rank: an expert's age is the tokens since its last use, but never
# more than A * rank (rank 0 the profile's most picked, 1 its SLOTS-th; an expert outside the pre-fill has no
# cap). The oldest is put out. A = infinity is plain LRU.
import struct, sys
E, SLOTS = int(sys.argv[1]), int(sys.argv[2])
AS = [float(a) for a in sys.argv[3].split(",")]
def words(path):
    b = open(path, "rb").read(); return struct.unpack("<%dI" % (len(b) // 4), b)
pw = words(sys.argv[4])
prof = sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)
START = [p for _, p in prof[:SLOTS]]
for path in sys.argv[5:]:
    toks = []
    for v in words(path):
        if v == 0xFFFFFFFF: toks.append([])
        elif toks and not (v >> 30) & 1 and not (v >> 29) & 1: toks[-1].append(v)
    n = len(toks); half = n // 2; out = []
    for A in AS:
        cap = {p: A * i / SLOTS for i, p in enumerate(START)}
        last = {p: -1 - i / SLOTS for i, p in enumerate(START)}
        miss = h = 0
        for t, ps in enumerate(toks):
            for p in ps:
                if p not in last:
                    miss += 1; h += t >= half
                    if len(last) >= SLOTS:
                        best = None; ba = -1.0
                        for q, lq in last.items():
                            if lq == t: continue
                            a = t - lq
                            c = cap.get(q)
                            if c is not None and c < a: a = c
                            if a > ba: ba = a; best = q
                        del last[best]
                last[p] = t
        out.append("A=%g %.1f (second half %.1f)" % (A, miss / n, h / (n - half)))
    print("%s: %s" % (path.split("/")[-1], "; ".join(out)))
