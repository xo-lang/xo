# g5kqvec.py SHARD.gguf [SHARD2.gguf ...]: for each of Q4_K, Q5_K, Q6_K and Q8_0 found, two real runs of 256 values
# (the first, and the one 500 on) of the first matrix of that type found, with their values as the gguf
# package's own dequantize gives them (llama.cpp's gguf-py): Xo lists for glm5_test.xo's check of the g5gqdeq
# kernel (task #971: a GGUF's dense matrices). Run with a Python that has the gguf package (python -I).
import sys
import numpy as np
from gguf import GGUFReader, GGMLQuantizationType as Q
from gguf.quants import dequantize
# (the bytes of 256 values: a Q8_0 block is 32 values in 34 bytes)
want = {Q.Q4_K: ("q4k", 144), Q.Q5_K: ("q5k", 176), Q.Q6_K: ("q6k", 210), Q.Q8_0: ("q80", 272)}
done = {}
for path in sys.argv[1:]:
    r = GGUFReader(path)
    for t in r.tensors:
        if t.tensor_type in want and t.tensor_type not in done and len(t.shape) == 2 and int(t.shape[0]) % 256 == 0:
            name, bs = want[t.tensor_type]
            raw = np.asarray(t.data).reshape(-1).view(np.uint8)
            blocks = [0, 500]
            b = np.concatenate([raw[k * bs:(k + 1) * bs] for k in blocks])
            vals = dequantize(b.reshape(1, -1), t.tensor_type).reshape(-1).astype(np.float32)
            done[t.tensor_type] = True
            print("  // %s: %s, the runs of 256 values %s of its data" % (name, t.name, blocks))
            print("  let %s_blk: List[Int] = [%s]" % (name, ", ".join(str(int(v)) for v in b)))
            print("  let %s_want: List[Float] = [%s]" % (name, ", ".join(repr(float(v)) for v in vals)))
print("// types found:", sorted(want[k][0] for k in done), file=sys.stderr)
