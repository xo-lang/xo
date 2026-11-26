# g5iqvec.py SHARD.gguf [SHARD2.gguf ...]: for each of IQ1_S, IQ2_XXS, IQ2_XS, IQ2_S, IQ3_XXS and IQ4_XS found, two real blocks (block 0 and
# block 5000) of the first expert tensor of that type found, with their 256 values as the gguf package's own
# dequantize gives them (llama.cpp's gguf-py, a second implementation of ggml's formats): Xo lists for
# glm5_test.xo's check of the g5iqdeq kernel. Run with a Python that has the gguf package (python -I).
import sys
import numpy as np
from gguf import GGUFReader, GGMLQuantizationType as Q
from gguf.quants import dequantize
want = {Q.IQ2_XS: ("iq2xs", 74), Q.IQ3_XXS: ("iq3xxs", 98), Q.IQ4_XS: ("iq4xs", 136), Q.IQ1_S: ("iq1s", 50), Q.IQ2_XXS: ("iq2xxs", 66), Q.IQ2_S: ("iq2s", 82)}
done = {}
for path in sys.argv[1:]:
    r = GGUFReader(path)
    for t in r.tensors:
        if t.tensor_type in want and t.tensor_type not in done and "exps" in t.name:
            name, bs = want[t.tensor_type]
            raw = np.asarray(t.data).reshape(-1).view(np.uint8)
            blocks = [0, 5000]
            b = np.concatenate([raw[k * bs:(k + 1) * bs] for k in blocks])
            vals = dequantize(b.reshape(1, -1), t.tensor_type).reshape(-1).astype(np.float32)
            done[t.tensor_type] = True
            print("  // %s: %s, blocks %s of its data" % (name, t.name, blocks))
            print("  let %s_blk: List[Int] = [%s]" % (name, ", ".join(str(int(v)) for v in b)))
            print("  let %s_want: List[Float] = [%s]" % (name, ", ".join(repr(float(v)) for v in vals)))
print("// types found:", sorted(want[k][0] for k in done), file=sys.stderr)
