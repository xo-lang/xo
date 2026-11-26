# dscmp.py REFERENCE.json RUN_OUTPUT [bf16|f32]: the engine's XO_DS_TRACE lines (the mean of the four streams
# before every layer at the prompt's last position) and its tokens against the reference's.
import json, re, sys
ref = json.load(open(sys.argv[1]))[sys.argv[3] if len(sys.argv) > 3 else "f32"]
text = open(sys.argv[2]).read()
rows = {}
for m in re.finditer(r"TRACE before (\d+) norm ([-0-9.e+naif]+) head \[([^\]]*)\]", text):
    rows[int(m.group(1))] = (float(m.group(2)), [float(x) for x in m.group(3).split(",")])
worst = 0.0
line = []
for li, norm in enumerate(ref["hidden_norm"]):
    if li not in rows:
        line.append("L%d none" % li)
        continue
    n, head = rows[li]
    rn = abs(n - norm) / max(norm, 1e-9)
    rh = max(abs(a - b) for a, b in zip(head, ref["hidden_head"][li])) / max(max(abs(b) for b in ref["hidden_head"][li]), 1e-9)
    worst = max(worst, rn, rh)
    line.append("L%d %.0e/%.0e" % (li, rn, rh))
print("before each layer, norm / first 8 values against the reference (relative):", " ".join(line))
out = None
for l in text.splitlines():
    if l.startswith("OUT"):
        out = eval(l[4:])
k = 0
toks = ref["tokens"]
if out:
    while k < min(len(out), len(toks)) and out[k] == toks[k]:
        k += 1
m = re.search(r"TRACE logits .* argmax (\d+) top ([-0-9.e+]+)", text)
print("worst %.1e | first pick %s (reference %d, logit %.3f; mine %s) | tokens agreeing from the start: %d of %d | %s" % (
    worst, out[0] if out else None, ref["top5"][0], ref["top5_logits"][0], m.group(2) if m else "?", k, len(toks),
    " ".join(l for l in text.splitlines() if l.startswith(("forced", "ds41:")))))
