# run_openai.py URL TASKS OUT [--only KIND] (task #1005): gives every task of TASKS to a server that speaks the
# OpenAI chat completions API at URL (llama.cpp's llama-server, or any other), with the task set's fixed settings:
# the prompt as one user turn, no system prompt, temperature 0, at most 4,096 new tokens, the model's own default
# reasoning (no reasoning flag is sent). Writes a line a task to OUT: {"id", "text", "seconds",
# "completion_tokens", "thinking_chars", "finish"}: text is the reply without the thinking (the server returns
# that apart as reasoning_content), finish the server's finish_reason ("length": cut at the limit). python3 -I run_openai.py http://127.0.0.1:8090 tasks.jsonl replies.jsonl
import json, sys, time, urllib.request

args = [a for a in sys.argv[1:] if not a.startswith("--")]
only = sys.argv[sys.argv.index("--only") + 1] if "--only" in sys.argv else None
url, tasks, out = args[0].rstrip("/"), args[1], args[2]
if only in args:
    args.remove(only)
n = 0
with open(out, "w") as f:
    for line in open(tasks):
        if not line.strip():
            continue
        t = json.loads(line)
        if only and t["kind"] != only:
            continue
        body = json.dumps({"messages": [{"role": "user", "content": t["prompt"]}], "temperature": 0, "max_tokens": 4096,
                           "stream": False}).encode()
        req = urllib.request.Request(url + "/v1/chat/completions", data=body, headers={"Content-Type": "application/json"})
        t0 = time.time()
        try:
            with urllib.request.urlopen(req, timeout=1800) as r:
                d = json.loads(r.read())
            msg = d["choices"][0]["message"]
            text = msg.get("content") or ""
            toks = d.get("usage", {}).get("completion_tokens", 0)
            think = len(msg.get("reasoning_content") or "")
            fin = d["choices"][0].get("finish_reason", "")
        except Exception as e:
            text, toks, think, fin = "", 0, 0, "error"
            print("error", t["id"], repr(e)[:120], file=sys.stderr)
        f.write(json.dumps({"id": t["id"], "text": text, "seconds": round(time.time() - t0, 2), "completion_tokens": toks, "thinking_chars": think, "finish": fin}) + "\n")
        f.flush()
        n += 1
print("answered", n)
