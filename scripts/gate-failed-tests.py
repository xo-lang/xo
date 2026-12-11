"""Print each failing test's own output from gate.sh's step logs.

Usage: python3 scripts/gate-failed-tests.py LOGS_DIR

gate.sh keeps each go test step's `go test -json` stream as LOGS_DIR/NAME.json
(NAME.txt is the same output flattened). Public CI's gate job log showed only
the `--- FAIL` headers of a failed step (task #1813: run 48169838193's targetbr
failed TestWasmNativeOnlyGuarded and TestTargetBranchesExercised in 0.00s, and
the reason was in a file the runner did not keep). For every test whose final
action is fail, this prints "== STEP: TEST" and the lines that test printed, so
the reason lands in the job log and gate.log. A step that failed with no failing
test (a build error) gets the tail of its NAME.err. Exits 0; prints nothing when
nothing failed.
"""
import glob
import json
import os
import sys

MAX_LINES = 60


def main(logs):
    for path in sorted(glob.glob(os.path.join(logs, "*.json"))):
        step = os.path.basename(path)[: -len(".json")]
        out, last, pkg_fail = {}, {}, False
        with open(path, errors="replace") as f:
            for line in f:
                try:
                    e = json.loads(line)
                except ValueError:
                    continue
                # a JSON line that is no go test event (a string, a list:
                # public gate run 48770162770's stdfast step log)
                if not isinstance(e, dict):
                    continue
                test = e.get("Test")
                if not test:
                    if e.get("Action") == "fail":
                        pkg_fail = True
                    continue
                if e.get("Action") == "output":
                    out.setdefault(test, []).append(e.get("Output", ""))
                elif e.get("Action") in ("pass", "fail", "skip"):
                    last[test] = e["Action"]
        failed = [t for t, a in last.items() if a == "fail"]
        # a parent fails with its subtest: print the deepest ones only
        deepest = [t for t in failed if not any(o != t and o.startswith(t + "/") for o in failed)]
        for t in deepest:
            lines = [l for l in "".join(out.get(t, [])).splitlines() if not l.startswith("=== ")]
            print("== %s: %s" % (step, t))
            for l in lines[-MAX_LINES:]:
                print(l)
        if pkg_fail and not failed:
            err = os.path.join(logs, step + ".err")
            print("== %s: the package failed with no failing test" % step)
            if os.path.exists(err):
                with open(err, errors="replace") as f:
                    for l in f.read().splitlines()[-MAX_LINES:]:
                        print(l)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: gate-failed-tests.py LOGS_DIR")
    main(sys.argv[1])
