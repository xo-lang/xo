# score.py TASKS RESPONSES (task #1005): scores one model's answers to the fixed task set.
# TASKS: tasks.jsonl (a task a line: id, kind, prompt and what its kind needs). RESPONSES: a JSON line an answer,
# {"id": ..., "text": ...}, made by any runtime from the task's prompt alone, with the same settings for every
# model. Kinds:
#   code  the first ```python block of the answer (or the whole answer when there is none) is run with the task's
#         tests, each test in its own process, without network and without writing files (sandbox-exec), 10 s a
#         test; the task passes when every test does
#   qa    the text after the last "ANSWER:" (or the last non-empty line), lower-cased, without trailing
#         punctuation or surrounding quotes, equals one of the task's answers
#   doc   as qa; the prompt holds the document
#   tool  the answer holds a JSON object with "tool" equal to the task's tool and, for each of the task's "args",
#         a value that matches the given regular expression
# Prints a line a kind and the total; with --detail a line a task; with --lenient the qa and doc answers also
# pass with a unit or thousands separators (see loose), a second column that is never the headline. Model code is untrusted: never run this
# outside the sandbox profile below. python3 -I score.py ...
import json, os, re, subprocess, sys, tempfile

PROFILE = '(version 1)(allow default)(deny network*)(deny file-write*)(allow file-write* (literal "/dev/null"))'

def code_ok(task, text):
    m = re.search(r"```(?:python|py)?\s*\n(.*?)```", text, re.S)
    src = m.group(1) if m else text
    for test in task["tests"]:
        prog = src + "\n\n" + test + "\n"
        with tempfile.NamedTemporaryFile("w", suffix=".py", delete=False) as f:
            f.write(prog)
            path = f.name
        try:
            r = subprocess.run(["/usr/bin/sandbox-exec", "-p", PROFILE, sys.executable, "-I", path],
                               capture_output=True, timeout=10, cwd="/", env={"PATH": "/usr/bin:/bin"})
            ok = r.returncode == 0
        except subprocess.TimeoutExpired:
            ok = False
        finally:
            os.unlink(path)
        if not ok:
            return False
    return True

def final(text):
    i = text.rfind("ANSWER:")
    s = text[i + 7:] if i >= 0 else ([l for l in text.strip().splitlines() if l.strip()] or [""])[-1]
    s = s.strip().splitlines()[0] if s.strip() else ""
    return s.strip().strip("`'\"*").rstrip(".").strip().lower()

# --lenient ("value correct", a second column beside the strict rule, never the headline): the strict form, or
# the same after removing thousands separators (a comma between digits) and one trailing unit: a degree sign
# or one word after the value ("205 minutes", "720°", "1,679,616"). Nothing else is removed.
LENIENT = False

def loose(got):
    s = re.sub(r"(?<=\d),(?=\d{3}(\D|$))", "", got)
    s = re.sub(r"\s*°$", "", s)
    m = re.fullmatch(r"(\S+)\s+[a-z]+", s)
    return m.group(1) if m else s

def qa_ok(task, text):
    got = final(text)
    if any(got == a.lower() for a in task["answers"]):
        return True
    return LENIENT and any(loose(got) == a.lower() for a in task["answers"])

def tool_ok(task, text):
    for m in re.finditer(r"\{", text):
        depth = 0
        for j in range(m.start(), len(text)):
            depth += text[j] == "{"
            depth -= text[j] == "}"
            if depth == 0:
                try:
                    obj = json.loads(text[m.start():j + 1])
                except ValueError:
                    break
                if isinstance(obj, dict) and obj.get("tool") == task["tool"]:
                    args = obj.get("args", {})
                    if isinstance(args, dict) and all(re.fullmatch(rx, str(args.get(k, "")), re.S) for k, rx in task["args"].items()):
                        return True
                break
    return False

def main():
    global LENIENT
    detail = "--detail" in sys.argv
    LENIENT = "--lenient" in sys.argv
    paths = [p for p in sys.argv[1:] if not p.startswith("--")]
    tasks = [json.loads(l) for l in open(paths[0]) if l.strip()]
    resp = {}
    cut = 0
    toks = secs = think = 0
    for l in open(paths[1]):
        if l.strip():
            r = json.loads(l)
            resp[r["id"]] = r.get("text", "")
            cut += r.get("finish") == "length"
            toks += r.get("completion_tokens", 0); secs += r.get("seconds", 0); think += r.get("thinking_chars", 0)
    by = {}
    for t in tasks:
        text = resp.get(t["id"])
        ok = False
        if text is not None:
            ok = {"code": code_ok, "qa": qa_ok, "doc": qa_ok, "tool": tool_ok}[t["kind"]](t, text)
        n, k = by.get(t["kind"], (0, 0))
        by[t["kind"]] = (n + 1, k + ok)
        if detail:
            print("%-8s %s%s" % (t["id"], "pass" if ok else "FAIL", "" if text is not None else " (no answer)"))
    tot_n = sum(n for n, _ in by.values()); tot_k = sum(k for _, k in by.values())
    for kind in sorted(by):
        print("%-5s %d of %d" % (kind, by[kind][1], by[kind][0]))
    print("total %d of %d%s" % (tot_k, tot_n, " (value correct: --lenient)" if LENIENT else ""))
    # (a reply cut at the limit scores by its text like any other, 0 without an answer, and is counted here)
    print("cost: %d completion tokens, %d characters of thinking, %d seconds; %d replies cut at the token limit" % (toks, think, secs, cut))

if __name__ == "__main__":
    main()
