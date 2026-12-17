#!/bin/bash
# checkall-diff.sh BASE HEAD NEW REWORDED: compares two scripts/checkall.sh
# OUTs (FILE<TAB>CODE<TAB>MESSAGE, sorted; the merge base's xo and the
# change's) for gate.sh prove_checkall. An error is keyed by FILE and
# CODE (checkall.sh writes no line, so an edit above an error does not
# make it new), counted: NEW gets the HEAD rows of each key HEAD reports
# more often than BASE (the rows whose text BASE lacks, as many as the
# count grew), and the gate fails on them. REWORDED gets each key both
# report equally often whose messages differ, as "FILE<TAB>CODE<TAB>OLD
# -> NEW"; the gate prints it as information (task #2383: #2377's
# citation fix 'core 15 operators' -> 'core 3 operators' in two habit
# programs failed the step with no error added).
set -u
base=${1:?usage: checkall-diff.sh BASE HEAD NEW REWORDED} head=${2:?} new=${3:?} reworded=${4:?}
python3 - "$base" "$head" "$new" "$reworded" <<'EOF'
import sys
from collections import Counter, defaultdict
base_p, head_p, new_p, rew_p = sys.argv[1:5]
def rows(p):
    out = defaultdict(list)
    with open(p, encoding="utf-8", errors="replace") as f:
        for line in f:
            line = line.rstrip("\n")
            if not line:
                continue
            parts = line.split("\t", 2)
            while len(parts) < 3:
                parts.append("")
            out[(parts[0], parts[1])].append(parts[2])
    return out
b, h = rows(base_p), rows(head_p)
new, rew = [], []
for key in sorted(h):
    hm, bm = h[key], b.get(key, [])
    if len(hm) > len(bm):
        # the rows BASE lacks, as many as the count grew
        left = Counter(bm)
        extra = []
        for m in hm:
            if left[m] > 0:
                left[m] -= 1
            else:
                extra.append(m)
        for m in extra[: len(hm) - len(bm)]:
            new.append("%s\t%s\t%s" % (key[0], key[1], m))
    elif len(hm) == len(bm) and sorted(hm) != sorted(bm):
        old = sorted((Counter(bm) - Counter(hm)).elements())
        now = sorted((Counter(hm) - Counter(bm)).elements())
        for o, n in zip(old, now):
            rew.append("%s\t%s\t%s -> %s" % (key[0], key[1], o, n))
with open(new_p, "w") as f:
    f.write("".join(r + "\n" for r in sorted(new)))
with open(rew_p, "w") as f:
    f.write("".join(r + "\n" for r in sorted(rew)))
EOF
