# ds_engram_prep.py MODEL_DIR: writes engram_token_map.json and engram_hash.json beside a DeepSeek-V4.1 model
# (what examples/llm/metal/ds41.xo reads for the n-gram lookups): the compressed id of every token id, and a
# layer's multipliers (numpy's default_rng, as the reference draws them), primes and offsets. Made with
# mlx-vlm's own NgramHashState from the model's tokenizer.json, so the hashes are the reference's.
# Run with a Python that has mlx-vlm (python -I). No weights are read.
import json, os, sys
from mlx_vlm.models.deepseek_v41.config import ModelConfig
from mlx_vlm.models.deepseek_v41.engram import EngramLayout, NgramHashState

d = sys.argv[1]
cfg = ModelConfig.from_dict(json.load(open(os.path.join(d, "config.json"))))
layout = EngramLayout.from_config(cfg)
mp = os.path.join(d, "engram_token_map.json")
if os.path.exists(mp):
    token_map = json.load(open(mp))
    hs = NgramHashState(cfg, layout, token_map=token_map)
else:
    from transformers import PreTrainedTokenizerFast
    tok = PreTrainedTokenizerFast(tokenizer_file=os.path.join(d, "tokenizer.json"))
    hs = NgramHashState(cfg, layout, tokenizer=tok)
    token_map = [int(x) for x in hs._token_map.tolist()]
    json.dump(token_map, open(mp, "w"))
json.dump({"layer_ids": list(cfg.engram_layer_ids), "pad_id": int(hs.pad_id),
           "multipliers": [[str(int(x)) for x in row] for row in hs._multipliers.tolist()],
           "primes": [[[int(p) for p in ng] for ng in layer] for layer in layout.primes],
           "offsets": [[int(x) for x in row] for row in hs._offsets.tolist()]},
          open(os.path.join(d, "engram_hash.json"), "w"), indent=1)
print("token map:", len(token_map), "ids onto", max(token_map) + 1, "| pad", int(hs.pad_id), "| layers", list(cfg.engram_layer_ids),
      "| rows a layer", [sum(p for ng in layer for p in ng) for layer in layout.primes], "(config:", list(cfg.engram_num_embeddings), ")")
