# run_openai.py URL TASKS OUT [--only KIND] [--native-tools] [--recommended MODEL --seed N] (task #1005): gives every task of TASKS to a server that speaks the
# OpenAI chat completions API at URL (llama.cpp's llama-server, or any other), with the task set's fixed settings:
# the prompt as one user turn, no system prompt, temperature 0, at most 4,096 new tokens, the model's own default
# reasoning (no reasoning flag is sent). Writes a line a task to OUT: {"id", "text", "seconds",
# "completion_tokens", "thinking_chars", "finish"}: text is the reply without the thinking (the server returns
# that apart as reasoning_content), finish the server's finish_reason ("length": cut at the limit).
# --native-tools (a second column for the tool tasks): a tool task's tools go in the API's own `tools` field (each
# a function with string parameters, all required), so the model's chat template renders them in its native
# format, and the user turn is the task's request alone; the server's parsed tool call is written as the text
# {"tool": NAME, "args": {...}} for the same scorer (no call: the reply's text as it is). python3 -I run_openai.py http://127.0.0.1:8090 tasks.jsonl replies.jsonl
import json, sys, time, urllib.request

# A tool task's prompt apart: its tools in the API's form, and its request.
def native(prompt):
    a = prompt.index("The tools:\n") + len("The tools:\n")
    b = prompt.index("\nReply with only one JSON object")
    tools = []
    for t in json.loads(prompt[a:b]):
        props = {k: {"type": "string"} for k in t["args"]}
        tools.append({"type": "function", "function": {"name": t["name"], "description": t["description"],
                      "parameters": {"type": "object", "properties": props, "required": list(t["args"])}}})
    return tools, prompt[prompt.index("Request: ") + len("Request: "):].strip()

args = [a for a in sys.argv[1:] if not a.startswith("--")]
only = sys.argv[sys.argv.index("--only") + 1] if "--only" in sys.argv else None
nat = "--native-tools" in sys.argv
dry = "--dry" in sys.argv   # (prints the request bodies and sends nothing)
# --recommended MODEL (a column beside the greedy one): the sampling each model's makers recommend in place of
# temperature 0, 8,192 new tokens at most, and --seed N (a run a seed; report the mean and the range).
# qwen: Qwen/Qwen3.8-27B's README, "Best Practices", thinking mode. inkling: generation_config.json (temperature
# 1.0) and unsloth's documentation, "Recommended Settings" (the upstream card names no sampling).
RECOMMENDED = {
    "qwen": {"temperature": 1.0, "top_p": 0.95, "top_k": 20, "min_p": 0.0, "presence_penalty": 0.0, "repeat_penalty": 1.0},
    "inkling": {"temperature": 1.0, "top_p": 1.0, "top_k": 0, "min_p": 0.0},
}
rec = sys.argv[sys.argv.index("--recommended") + 1] if "--recommended" in sys.argv else None
seed = int(sys.argv[sys.argv.index("--seed") + 1]) if "--seed" in sys.argv else None
if rec is not None and (rec not in RECOMMENDED or seed is None):
    sys.exit("--recommended takes qwen or inkling, with --seed N")
url, tasks, out = args[0].rstrip("/"), args[1], args[2]
for extra in (only, rec, str(seed) if seed is not None else None):
    if extra in args:
        args.remove(extra)
n = 0
with open(out, "w") as f:
    for line in open(tasks):
        if not line.strip():
            continue
        t = json.loads(line)
        if only and t["kind"] != only:
            continue
        req_body = {"messages": [{"role": "user", "content": t["prompt"]}], "temperature": 0, "max_tokens": 4096, "stream": False}
        if rec:
            req_body.update(RECOMMENDED[rec])
            req_body["max_tokens"] = 8192
            req_body["seed"] = seed
        if nat and t["kind"] == "tool":
            tools, request = native(t["prompt"])
            req_body["messages"] = [{"role": "user", "content": request}]
            req_body["tools"] = tools
        if dry:
            print(json.dumps(req_body)[:400])
            continue
        body = json.dumps(req_body).encode()
        req = urllib.request.Request(url + "/v1/chat/completions", data=body, headers={"Content-Type": "application/json"})
        t0 = time.time()
        try:
            with urllib.request.urlopen(req, timeout=1800) as r:
                d = json.loads(r.read())
            msg = d["choices"][0]["message"]
            text = msg.get("content") or ""
            calls = msg.get("tool_calls") or []
            if nat and calls:
                fn = calls[0].get("function", {})
                a = fn.get("arguments", {})
                text = json.dumps({"tool": fn.get("name", ""), "args": json.loads(a) if isinstance(a, str) else a})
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
