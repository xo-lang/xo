# evict996.py EXPERTS SLOTS PROFILE LOG... (task #996): from a pick log (XO_G5_PICKLOG), how many experts a token
# a pool of SLOTS experts must read under three rules for the expert put out, all starting from the profile's
# SLOTS most picked experts (as the engine's pre-fill does, sizes left aside):
#   lru     the one used longest ago
#   lfu     the one with the lowest decayed count (a pick adds 16; every 128 tokens the counts halve: the
#           engine's rule, without its sampling of 24 candidates)
#   belady  the one whose next use lies furthest ahead (knows the future: the floor no rule can beat)
# A token's picks are all needed at once per layer; misses are counted a pick.
import sys, struct, collections

E, SLOTS = int(sys.argv[1]), int(sys.argv[2])
pw = struct.unpack("<%dI" % (len(open(sys.argv[3], "rb").read()) // 4), open(sys.argv[3], "rb").read())
prof = sorted(((pw[2 * i + 1], pw[2 * i]) for i in range(len(pw) // 2)), reverse=True)
start = [p for _, p in prof[:SLOTS]]
for path in sys.argv[4:]:
    w = struct.unpack("<%dI" % (len(open(path, "rb").read()) // 4), open(path, "rb").read())
    toks = []
    cuts = []
    inprompt = False
    for v in w:
        if v == 0xFFFFFFFE:
            inprompt = True     # (a prompt position's picks: not replayed here)
        elif v == 0xFFFFFFFF:
            inprompt = False
            toks.append([])
        elif inprompt:
            pass
        elif toks and (v >> 29) & 1 and not (v >> 30) & 1:
            cuts.append((len(toks) - 1, v & 0xFFFFF))
        elif toks and not (v >> 30) & 1:
            toks[-1].append(v)
    seq = [(t, p) for t, ps in enumerate(toks) for p in ps]
    nxt = [0] * len(seq)
    last = {}
    for i in range(len(seq) - 1, -1, -1):
        nxt[i] = last.get(seq[i][1], 1 << 60)
        last[seq[i][1]] = i
    first = {}
    for i, (_, p) in enumerate(seq):
        first.setdefault(p, i)
    out = []
    # (router scores, when LOG.scores is there: a token's layers in order, E floats a layer; a score is taken
    # relative to the layer's 8th best of that token, so 1.0 is "just picked")
    import os, array
    sc = None
    if os.path.exists(path + ".scores"):
        raw = array.array("f"); raw.frombytes(open(path + ".scores", "rb").read())
        if len(raw) // E >= len(cuts) and cuts:
            # (the score rows follow the cut markers of the tokens logged; rows before the first marker are
            # the prompt's)
            off = len(raw) // E - len(cuts)
            by_tok = collections.defaultdict(list)
            for k, (t, L) in enumerate(cuts):
                by_tok[t].append((L, (off + k) * E))
            sc = (raw, by_tok)
    def rel_scores(t):
        raw, by_tok = sc
        out = {}
        for L, base in by_tok.get(t, []):
            row = raw[base:base + E]
            th = sorted(row, reverse=True)[7]
            th = th if th > 0 else 1e-9
            for e in range(E):
                out[L * E + e] = row[e] / th
        return out
    rules = ["lru", "lfu", "belady"] + (["score-last", "score-ema", "score-max4", "ema+recent"] if sc else [])
    for rule in rules:
        ema = collections.defaultdict(float); hist = collections.defaultdict(list); lastsc = {}
        curt = -1
        pool = set(start)
        used = {p: -1 for p in pool}
        cnt = collections.Counter()
        nx = {p: first.get(p, 1 << 60) for p in pool}
        miss = 0
        half = 0
        for i, (t, p) in enumerate(seq):
            if sc and t != curt and rule.startswith(("score", "ema")):
                curt = t
                lastsc = rel_scores(t)
                for q, v in lastsc.items():
                    ema[q] = 0.7 * ema[q] + 0.3 * v
                    h = hist[q]; h.append(v)
                    if len(h) > 4: h.pop(0)
            if rule == "lfu" and i and seq[i - 1][0] != t and t % 128 == 0:
                for k in cnt:
                    cnt[k] //= 2
            if p not in pool:
                miss += 1
                if t >= len(toks) // 2:
                    half += 1
                if len(pool) >= SLOTS:
                    # (an expert picked by this token is never put out: the engine holds a token's picks)
                    cands = [q for q in pool if used[q] != t]
                    if rule == "lru":
                        v = min(cands, key=lambda q: used[q])
                    elif rule == "lfu":
                        v = min(cands, key=lambda q: (cnt[q], used[q]))
                    elif rule == "score-last":
                        v = min(cands, key=lambda q: lastsc.get(q, 0.0))
                    elif rule == "score-ema":
                        v = min(cands, key=lambda q: ema[q])
                    elif rule == "score-max4":
                        v = min(cands, key=lambda q: max(hist[q]) if hist[q] else 0.0)
                    elif rule == "ema+recent":
                        v = min(cands, key=lambda q: ema[q] + (0.5 if t - used[q] < 8 else 0.0))
                    else:
                        v = max(cands, key=lambda q: nx[q])
                    pool.discard(v)
                pool.add(p)
            used[p] = t
            cnt[p] += 16
            nx[p] = nxt[i]
        out.append("%s %.1f (second half %.1f)" % (rule, miss / len(toks), half / (len(toks) - len(toks) // 2)))
    print("%s: %d tokens, %d slots: experts read a token: %s" % (path.split("/")[-1], len(toks), SLOTS, "; ".join(out)))
