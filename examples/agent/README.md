# `examples/agent` — Native Xo Agent Harness Daemon

An Antigravity-style background agent daemon and CLI written in pure Xo 0.56, designed to carry local 27B models (such as `Qwen3.8-27B` on `examples/llm/metal` `serve`) cleanly across long multi-file coding sessions while logging clean trajectories for SFT and GRPO training.

## Architecture

- **Daemon + Control Plane (`daemon.xo`, `main.xo`):** Runs in the background over HTTP + Server-Sent Events (`std/sse`), so a CLI, Web UI, or desktop UI can attach, detach, stream live turn/tool events, and cancel runs without slowing down the agent loop.
- **Model-Agnostic LLM Client (`llm.xo`):** Talks to any Anthropic `/v1/messages` server (`metal-v3 serve` by default — swappable across `Qwen3.8-27B` fast/thinking, Inkling 2 Mini, or cloud endpoints).
- **27B-Optimized Long-Session Harness (`memory.xo`, `loop.xo`, `tools.xo`):**
  - **7 Workspace-Confined Tools:** `Read` (line-numbered, 200-line cap), `Grep` (regex/text), `Glob`, `Edit` (auto-runs `xo check .`), `Write` (auto-runs `xo check .`), `Bash`, and `Scratchpad`.
  - **Pinned Scratchpad:** Externalized working memory (`plan`, `hypothesis`, `checked`, `next_step`) injected into every turn so hybrid DeltaNet models never lose track over 20–40+ turns.
  - **Smart Context Compaction:** Automatically compacts older bulky tool outputs into compact tombstones while keeping the task, pinned scratchpad, and recent tool results verbatim.
  - **Duplicate-Call Loop Breaker:** Detects repeated identical `Read`/`Grep`/`Bash` calls and escalates warnings into explicit strategy-reset interventions.
- **SQLite WAL Datastore + Training Trajectory Export (`db.xo`, `store.xo`):** Uses Xo's native `std/sql` + `std/sqlite` in WAL mode (`<state_dir>/agent.db`) to persist sessions, messages, scratchpads, live events, and training trajectories with automatic restart recovery, plus `GET /trajectories?min_reward=0.5` to export filtered OpenAI/Qwen chat JSONL directly for SFT and GRPO.

## Daemon HTTP + SSE API

- `GET /health` — daemon status and active session count
- `GET /sessions` — list sessions
- `POST /sessions` — create session (`{"workspace": ".", "model": "qwen3", "effort": "high", "max_turns": 24}`)
- `GET /sessions/{id}` — session summary, pinned scratchpad, and recorded events
- `POST /sessions/{id}/messages` — enqueue an async prompt (`202 Accepted`)
- `GET /sessions/{id}/events?after=N` — live SSE event stream (`turn_start`, `thinking`, `text`, `tool_start`, `tool_done`, `compacted`, `loop_warning`, `turn_done`, `done`, `error`)
- `POST /sessions/{id}/cancel` — cancel an in-flight turn
- `GET /sessions/{id}/trajectory` — download OpenAI/Qwen training JSONL for one session
- `GET /trajectories?min_reward=0.5` — download all stored SQLite trajectories above a reward threshold as JSONL

## Quick Start

```sh
# 1. Start the native Xo LLM server (e.g. Qwen3.8-27B-4bit + MTP)
metal-v3 serve /path/to/qwen38-27b-xo-4bit 127.0.0.1:18789 fast 2

# 2. Start the Xo agent daemon
xo run . -- daemon --addr 127.0.0.1:7780 --llm http://127.0.0.1:18789/v1 --model qwen3

# 3. Talk to the daemon from any terminal (or future UI)
xo run . -- ask --workspace /path/to/repo "Inspect failing tests and fix the root cause."

# 4. Or benchmark directly on Xo SWE-bench commits and export passing trajectories
xo run . -- bench-swe --data xo_swebench_eval.jsonl --out results.json --traj pass_trajs.jsonl
```
