# 0838: xw is its own program, built of plugins

Status: Accepted 2026-12-23 (owner). Supersedes
[0658](0658-agent-work-system.md) and
[0785](0785-xws-server-and-xw-client.md), and the batch plans of
[0733](0733-workstream-planner.md).

## Context

The first xw (repository xo-lang/workstream) grew with this repository's
builds and hosts: its core knew about gates, tiers and lanes, so no other
project could use it, and a change to one part touched the others.

## Decision

- xw is a new program in its own repository, xo-lang/xw, built on the
  Ambient framework. Every part (tasks, messages, decisions, jobs, schedule,
  alerts, holds, claims, policy) is a plugin.
- What only this team needs stays outside it: scripts on the team's machine
  report jobs and raise alerts through its commands.
- Data moved over part by part while both ran. The first one was stopped on
  2026-12-23; its database is kept and its repository archived.

## Consequences

- heavy.sh, pushq.sh, offload.sh and the other scripts did not change: a
  script in front of xw keeps the command forms they use.
- Gone, since nothing used them: batch plans (`xw plan`; `TIER_XW_PLAN`
  stays off), timing windows, release steps, host installs, run records,
  the digest and the web pages. `rule-gap` and `schedule-missed` alerts are
  gone too, so [agent-rules.md](../infrastructure/agent-rules.md) is no
  longer checked against live alerts.
- Commands: [tools/xw.md](../infrastructure/tools/xw.md).

## Alternatives

- Plugins inside Hxo: other tools could not use xw without Hxo. Hxo has a
  Work panel that talks to it instead.
- Splitting the first one in place: its core was the part to replace.
