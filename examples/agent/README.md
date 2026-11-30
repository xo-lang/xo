# `examples/agent` — Native Xo Agent Harness Daemon

An Antigravity-style background agent daemon and CLI written in pure Xo 0.56, designed to carry local 27B models (such as `Qwen3.8-27B` on `examples/llm/metal` `serve`) cleanly across long multi-file coding sessions and multi-agent orchestration while logging clean trajectories for SFT and GRPO training.

## Architecture

- **Concurrent Daemon + Control Plane (`daemon.xo`, `main.xo`):** Runs in the background with a 4-worker concurrent pool over HTTP + Server-Sent Events (`std/sse`), so a CLI, Web UI, or desktop UI can attach, detach, stream live turn/tool/approval/inbox events, and cancel runs without slowing down the agent loop.
- **Model-Agnostic KV-Cache-Friendly LLM Client (`llm.xo`):** Talks to any Anthropic `/v1/messages` server (`metal-v3 serve` by default). Keeps `system` + `tools` + earlier turns 100% byte-identical across turns and injects dynamic working state (`[PINNED SCRATCHPAD]`, `[CHECKLIST]`, `<recalled_memories>`, `<agent_inbox>`) into the latest user turn for 95%+ KV-cache prefix reuse.
- **27B-Optimized Long-Session Harness (`memory.xo`, `loop.xo`, `tools.xo`, `skills.xo`, `mcp.xo`, `policy.xo`, `checkpoints.xo`, `orch.xo`):**
  - **14 Built-In Workspace-Confined Tools:** `Read`, `Grep`, `Glob`, `Edit` (auto-checkpoint + auto `xo check .`), `Write` (auto-checkpoint + auto `xo check .`), `Bash`, `Scratchpad`, `Skill`, `Memory`, `Checkpoint`, `Todo`, `SpawnAgent`, `SendMessage`, `ListAgents`.
  - **Persistent Cross-Session Memory (`Memory` tool + SQLite `memories` table):** Scoped `workspace` and `global` memories with auto-recall on session start and `/memories` HTTP API.
  - **File Checkpoints & Rollback (`Checkpoint` tool + SQLite `checkpoints` table):** Automatically snapshots files before `Edit`/`Write` so agents or users can cleanly revert failed edits.
  - **Multi-Agent Orchestration & In-Session Messaging (`orch.xo`, `agent_messages` table):** Spawn parallel child subagents (`SpawnAgent` with `role` and optional `read_only=true` confinement), send live messages between parent/child/peer agents (`SendMessage` with SQLite inbox delivery + automatic wake-on-message for idle agents), and automatically deliver child completion reports back to the parent's inbox.
  - **Permission Policy, Interactive Approval Gate & Hooks (`policy.xo`):** Configurable `policy.json` (`auto`/`ask`/`deny` per tool, destructive `Bash` guardrails, interactive UI approval via `POST /sessions/{id}/approve`, and optional `post_edit_cmd` hook).
  - **Agent Skills (`SKILL.md`) & Project Rules (`XO_AGENT.md` / `AGENTS.md`):** Discovers `SKILL.md` skills from `<state_dir>/skills/`, `--skills-dir`, and `<workspace>/.xo-agent/skills/` (workspace overrides global).
  - **MCP Client (`mcp.json`):** Full JSON-RPC 2.0 Model Context Protocol client over both **stdio** child processes (e.g., `xo mcp`) and **HTTP** endpoints (`mcp__<server>__<tool>`).
  - **Two-Stage Compaction & Loop Breaker:** Compacts stale bulky tool outputs (`compact_messages`), rolls 18+ message histories into `[SESSION HANDOFF SUMMARY]` (`roll_compact_history`), and intercepts repeated identical tool calls (`LoopGuard`).
- **SQLite WAL Datastore + Trajectory Export (`db.xo`, `store.xo`):** Uses Xo's native `std/sql` + `std/sqlite` in WAL mode (`<state_dir>/agent.db`) to persist sessions, messages, scratchpads, checklists, live events, memories, checkpoints, inter-agent inbox messages, and SFT/GRPO trajectories with automatic restart recovery.

## Daemon HTTP + SSE API

- `GET /health` — daemon status, active sessions, and connected MCP server/tool counts
- `GET /skills?workspace=.` — list discovered `SKILL.md` skills
- `GET /mcp` — list connected MCP servers and their discovered tools
- `GET /memories?workspace=.&q=` / `POST /memories` — search or save cross-session SQLite memories
- `GET /sessions` / `POST /sessions` — list or create sessions (supports `parent_id`, `role`, `read_only`)
- `GET /sessions/{id}` — session summary, scratchpad, todos, and recorded events
- `POST /sessions/{id}/messages` — enqueue an async prompt (`202 Accepted`)
- `GET /sessions/{id}/inbox` / `POST /sessions/{id}/inbox` — inspect or deliver inter-agent / orchestrator messages (wakes idle agents)
- `GET /sessions/{id}/agents` — list session and its spawned child subagents
- `GET /sessions/{id}/checkpoints` / `POST /sessions/{id}/checkpoints/{cid}/restore` — inspect and restore file checkpoints
- `POST /sessions/{id}/approve` — approve or deny a pending policy approval (`{"id": "apr-1", "allow": true}`)
- `GET /sessions/{id}/events?after=N` — live SSE event stream (`turn_start`, `thinking`, `text`, `tool_start`, `tool_done`, `todos_updated`, `inbox_delivered`, `agent_message`, `subagent_spawned`, `approval_required`, `compacted`, `rolled_history`, `loop_warning`, `turn_done`, `done`, `error`)
- `POST /sessions/{id}/cancel` — cancel an in-flight turn
- `GET /sessions/{id}/trajectory` / `GET /trajectories?min_reward=0.5` — export OpenAI/Qwen training JSONL

## Quick Start

```sh
# 1. Start the native Xo LLM server (e.g. Qwen3.8-27B-4bit + MTP)
metal-v3 serve /path/to/qwen38-27b-xo-4bit 127.0.0.1:18789 fast 2

# 2. (Optional) Configure MCP servers in .xo-agent/mcp.json (e.g. Xo's own `xo mcp`)
# {"mcpServers": {"xo": {"command": "xo", "args": ["mcp"]}}}

# 3. Start the Xo agent daemon (4 concurrent workers for subagent orchestration)
xo run . -- daemon --addr 127.0.0.1:7780 --llm http://127.0.0.1:18789/v1 --model qwen3

# 4. Talk to the daemon from any terminal (or future UI)
xo run . -- ask --workspace /path/to/repo "Inspect failing tests and fix the root cause."

# 5. Or benchmark directly on Xo SWE-bench commits and export passing trajectories
xo run . -- bench-swe --data xo_swebench_eval.jsonl --out results.json --traj pass_trajs.jsonl
```
