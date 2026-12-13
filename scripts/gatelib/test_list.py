"""test_list.py JSON NAMED OUT STEP: gate.sh's per-test list of a step
(task #2132). JSON is the step's go test -json output, NAMED an
alternation of test names the caller asked for (may be empty), OUT the
file for the whole list (STATUS, TEST, and a skip's reason, tab
separated). Prints the counts, each skipped top-level test with its
t.Skip reason (at most 20), and each NAMED test that never started.
"""
import json
import re
import sys

MAX_SKIPS = 20


def main(src, named, out, step):
    res, why, seen = {}, {}, set()
    for line in open(src, errors="replace"):
        try:
            e = json.loads(line)
        except ValueError:
            continue
        t, a = e.get("Test"), e.get("Action")
        if not t or "/" in t:
            continue
        seen.add(t)
        if a in ("pass", "fail", "skip"):
            res[t] = a
        elif a == "output":
            m = re.match(r"^\s+\S+\.go:\d+: (.*)", e.get("Output", ""))
            if m:
                why[t] = m.group(1).strip()
    with open(out, "w") as f:
        for t in sorted(res):
            row = f"{res[t]}\t{t}"
            if res[t] == "skip":
                row += f"\t{why.get(t, '')}"
            f.write(row + "\n")
    c = {k: sum(1 for v in res.values() if v == k) for k in ("pass", "fail", "skip")}
    print(f"{step} tests: {c['pass']} passed, {c['fail']} failed, {c['skip']} skipped ({out})")
    sk = sorted(t for t in res if res[t] == "skip")
    for t in sk[:MAX_SKIPS]:
        print(f"{step} skipped: {t}: {why.get(t, '(no reason printed)')}")
    if len(sk) > MAX_SKIPS:
        print(f"{step} skipped: {len(sk) - MAX_SKIPS} more in {out}")
    for t in [x for x in named.split("|") if x]:
        if t not in seen:
            print(f"{step} named but not run: {t} (selected out by -run or -skip, or no such test)")


if __name__ == "__main__":
    main(*sys.argv[1:5])
