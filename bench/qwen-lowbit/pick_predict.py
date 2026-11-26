# pickpred996.py EXPERTS TOPK LOG... (task #996): from pick logs of the engine (XO_G5_PICKLOG: 32 bit words, a
# token begun by 0xFFFFFFFF, then the picks the pool lacked at their cut with bit 30 set, then all its picks as
# place = layer * EXPERTS + expert in layer order), how many of a token's picks a cheap predictor would have named before the layer
# ran, and how many of the picks the pool LACKED it would have named (the reads it could have done ahead):
#   prev1   the same layer's picks of the token before
#   prev2   the same layer's picks of the two tokens before
#   prev4   ... of the four tokens before
#   freq16  the 16 most picked experts of the layer so far in this run
# with what each costs: the experts it names a layer (a wrong name is a read that was not needed).
import sys, struct, collections

E, K = int(sys.argv[1]), int(sys.argv[2])
for path in sys.argv[3:]:
    w = struct.unpack("<%dI" % (len(open(path, "rb").read()) // 4), open(path, "rb").read())
    toks, cur, lackset = [], None, set()
    for v in w:
        if v == 0xFFFFFFFE:
            cur = None          # (a prompt position's picks: not scored here)
        elif v == 0xFFFFFFFF:
            cur = {}
            toks.append(cur)
        elif cur is not None:
            place = v & 0x3FFFFFFF
            if (v >> 30) & 1:
                lackset.add((len(toks), place))
            elif (v >> 29) & 1:
                pass  # (a cut's layer marker: the router's score rows of FILE.scores follow these)
            else:
                cur.setdefault(place // E, []).append((place % E, 1 if (len(toks), place) in lackset else 0))
    preds = {"prev1": 1, "prev2": 2, "prev4": 4, "freq16": 0}
    hit = collections.Counter(); hitl = collections.Counter(); named = collections.Counter()
    picks = lack = layers = 0
    freq = collections.defaultdict(collections.Counter)
    for t in range(len(toks)):
        for layer, ps in toks[t].items():
            got = {e for e, _ in ps}
            lk = {e for e, l in ps if l}
            if t >= 4:
                picks += len(got); lack += len(lk); layers += 1
                for name, n in preds.items():
                    if n:
                        guess = set()
                        for b in range(1, n + 1):
                            guess |= {e for e, _ in toks[t - b].get(layer, [])}
                    else:
                        guess = {e for e, _ in freq[layer].most_common(16)}
                    hit[name] += len(got & guess); hitl[name] += len(lk & guess); named[name] += len(guess)
            for e in got:
                freq[layer][e] += 1
    print("%s: %d tokens, %d picks scored (%.1f a layer), %d of them lacked by the pool (%.1f a token)" % (
        path.split("/")[-1], len(toks), picks, picks / max(layers, 1), lack, lack / max(len(toks) - 4, 1)))
    for name in preds:
        print("   %-7s names %.1f experts a layer: %.1f%% of the picks, %.1f%% of the lacked picks" % (
            name, named[name] / max(layers, 1), 100.0 * hit[name] / max(picks, 1), 100.0 * hitl[name] / max(lack, 1)))
