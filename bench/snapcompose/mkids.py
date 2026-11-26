# mkids.py DATA TOKENIZER_JSON HEADER_IDS OUT_DIR (task #1003): the prompts of the test as token ids for the Xo
# Inkling engine. HEADER_IDS: a file with the chat template's ids up to the user message's text (the system
# message and "<|message_user|><|content_text|>": 14 ids). Each part is tokenized by itself and the ids joined,
# so a document's tokens are the same in every prompt. Writes: ab-ID.ids (header, A, B, question), c-ID.ids
# (header, A, question: B then comes from its snapshot, or not at all), b.ids (header, B, a question: to write
# B's snapshot), and k.txt (the positions after header + A, header + B, header + A + B).
# python3 -I mkids.py data tokenizer.json header.ids out
import json, os, sys
from tokenizers import Tokenizer
data, tokf, headf, out = sys.argv[1:5]
os.makedirs(out, exist_ok=True)
tok = Tokenizer.from_file(tokf)
enc = lambda s: tok.encode(s, add_special_tokens=False).ids
head = [int(x) for x in open(headf).read().strip().split(",")]
END = 200010
a = enc("Document 1:\n" + open(os.path.join(data, "doc-a.txt")).read())
b = enc("\nDocument 2:\n" + open(os.path.join(data, "doc-b.txt")).read())
w = lambda name, ids: open(os.path.join(out, name), "w").write(",".join(map(str, ids)))
qs = [json.loads(l) for l in open(os.path.join(data, "questions.jsonl"))]
for q in qs:
    t = enc("\nQuestion: " + q["question"])
    w("ab-%s.ids" % q["id"], head + a + b + t + [END])
    w("c-%s.ids" % q["id"], head + a + t + [END])
w("b.ids", head + b + enc("\nQuestion: " + qs[0]["question"]) + [END])
open(os.path.join(out, "k.txt"), "w").write("%d %d %d\n" % (len(head) + len(a), len(head) + len(b), len(head) + len(a) + len(b)))
print("header", len(head), "A", len(a), "B", len(b), "questions", len(qs))
