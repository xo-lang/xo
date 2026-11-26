# evict_parts.py EXPERTS SLOTS PROFILE LOG... (task #999): what the reads of a pick log (XO_G5_PICKLOG) are made
# of when the pool is replayed with least recently used from the profile's pre-fill, by quarter of the
# generation: first uses of experts that are not in the pool when generation starts (compulsory: no rule for
# the expert put out avoids them; this is what the clairvoyant rule reads), reloads of experts the rule had put
# out, and among those the pre-filled experts put out before their first use. A log's prompt positions are
# replayed first (the engine reads the prompt before it generates); their reads are counted apart. Also: how
# many distinct experts the generation uses, how many of them the pre-fill and the prompt hold.
import struct, sys
from collections import OrderedDict
E, SLOTS = int(sys.argv[1]), int(sys.argv[2])
def words(path):
    b = open(path, "rb").read(); return struct.unpack("<%dI" % (len(b) // 4), b)
pw = words(sys.argv[3])
prof = sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)
START = [p for _, p in prof[:SLOTS]]
S = set(START)
for path in sys.argv[4:]:
    toks = []
    for v in words(path):
        if v == 0xFFFFFFFF or v == 0xFFFFFFFE: toks.append((v == 0xFFFFFFFE, []))
        elif toks and not (v >> 30) & 1 and not (v >> 29) & 1: toks[-1][1].append(v)
    npr = sum(1 for pr, _ in toks if pr); n = len(toks) - npr
    prompt = set(p for pr, ps in toks if pr for p in ps)
    gen = set(p for pr, ps in toks if not pr for p in ps)
    od = OrderedDict((p, -1) for p in reversed(START)); used = {}; gone = set()
    q4 = lambda g: min(3, 4 * g // n)
    miss = [0] * 4; first_out = [0] * 4; re = [0] * 4; pre_lost = [0] * 4; seen = set(); pmiss = 0
    start_pool = None
    for t, (pr, ps) in enumerate(toks):
        if not pr and start_pool is None:
            start_pool = set(od)
        for p in ps:
            if p in od: od.move_to_end(p)
            else:
                if pr: pmiss += 1
                else:
                    k = q4(t - npr); miss[k] += 1
                    if p in gone:
                        re[k] += 1
                        if p in S and p not in used: pre_lost[k] += 1
                    elif p not in start_pool: first_out[k] += 1
                if len(od) >= SLOTS:
                    for q in od:
                        if used.get(q, -1) != t: break
                    del od[q]; gone.add(q)
                od[p] = t
            used[p] = t
    per = [n // 4 + (1 if i < n % 4 else 0) for i in range(4)]
    f = lambda a: " ".join("%.1f" % (a[i] / (n / 4)) for i in range(4))
    print("%s: %d prompt positions (%d distinct experts, %d of them outside the pre-fill; %d reads), %d tokens using %d distinct experts: %d in the pre-fill, %d more in the prompt's picks, %d in neither" % (path.split("/")[-1], npr, len(prompt), len(prompt - S), pmiss, n, len(gen), len(gen & S), len((gen - S) & prompt), len(gen - S - prompt)))
    print("   lru, experts read a token by quarter: all %s | not in the pool at the start %s | put out before %s (pre-filled, not yet used: %s)" % (f(miss), f(first_out), f(re), f(pre_lost)))
