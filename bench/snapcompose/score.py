# score.py DATA TOKENIZER_JSON RUN_DIR PREFIX (task #1003): the replies of one condition (RUN_DIR/PREFIX-ID.txt, each
# an engine run whose "OUT" line holds the generated token ids) against questions.jsonl: a reply passes when the
# text after its last "ANSWER:" is the answer's four digits. Prints the passes, and for each failure what was
# said. python3 -I score.py data tokenizer.json runs r
import json, os, re, sys
from tokenizers import Tokenizer
data, tokf, runs, prefix = sys.argv[1:5]
tok = Tokenizer.from_file(tokf)
ok = 0; n = 0
for l in open(os.path.join(data, "questions.jsonl")):
    q = json.loads(l); n += 1
    p = os.path.join(runs, "%s-%s.txt" % (prefix, q["id"]))
    text = ""
    if os.path.exists(p):
        for line in open(p, errors="replace"):
            if line.startswith("OUT "):
                text = tok.decode([int(x) for x in line[4:].strip().split(",")], skip_special_tokens=False)
    i = text.rfind("ANSWER:")
    got = re.sub(r"<\|[^|]*\|>", "", text[i + 7:]).strip().split("\n")[0].strip() if i >= 0 else ""
    if got == q["answer"]:
        ok += 1
    else:
        print("  %s want %s (%s) got %r%s" % (q["id"], q["answer"], q["leader"], got[:40], "" if text else " (no reply)"))
print("%s: %d of %d" % (prefix, ok, n))
