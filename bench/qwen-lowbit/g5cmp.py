# g5cmp.py REFERENCE.json RUN_OUTPUT: the Xo run's TRACE lines beside the reference's float32 trace
import json, re, sys
ref = json.load(open(sys.argv[1]))
txt = open(sys.argv[2]).read()
r32 = ref["float32"]
def nums(s): return [float(x) for x in re.findall(r'-?\d+\.?\d*(?:[eE][-+]?\d+)?', s)]
worst = 0.0
for m in re.finditer(r'TRACE layer (\d+) stream0 \[(.*?)\] rms \[(.*?)\]', txt):
    li = int(m.group(1)); a = nums(m.group(2)); rm = nums(m.group(3))
    b = r32["layers"][li]["stream0_first8"]; rr = r32["layers"][li]["rms_of_streams"]
    d = max(abs(x - y) for x, y in zip(a, b)); dr = max(abs(x - y) for x, y in zip(rm, rr))
    worst = max(worst, d)
    print("layer %d: max |diff| of stream 0's first 8: %.5f (values about %.3f); streams' rms ours %s ref %s" % (li, d, max(abs(y) for y in b), [round(x, 4) for x in rm], [round(x, 4) for x in rr]))
m = re.search(r'TRACE logits \[(.*?)\] argmax (\d+)', txt)
if m:
    a = nums(m.group(1)); b = r32["logits_first8"]
    print("logits first 8: max |diff| %.5f; argmax ours %s, float32 reference %d (bf16 reference %d); reference top 5 %s" % (max(abs(x - y) for x, y in zip(a, b)), m.group(2), r32["argmax"], ref["bf16"]["argmax"], r32["top5"]))
o = re.search(r'^OUT \[(.*?)\]', txt, re.M)
if o:
    ours = [int(x) for x in o.group(1).split(",")]
    r = ref["out_batch_float32"]; k = 0
    while k < min(len(ours), len(r)) and ours[k] == r[k]: k += 1
    print("picks the same as the float32 reference's: %d of %d" % (k, min(len(ours), len(r))))
print("worst layer difference %.5f" % worst)
