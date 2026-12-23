# 0785: Workstream splits into a hosted server (xws) and a client daemon (xw)

Status: Superseded by [0838](0838-xw-is-its-own-program.md).
Accepted (owner, 2026-12-04, xw decision #643; proposed by the
lead the same day from the owner's directions of 2026-12-03 and
2026-12-04). Builds on [0658](0658-agent-work-system.md) (xw),
[0734](0734-workstream-sqlite.md) (SQLite) and
[0735](0735-workstream-control-plane.md) (xw serve under launchd).

## Context

Today one binary, `xw`, is both the server (`xw serve` under launchd on
the Mac Studio, one SQLite file, ADR 0734) and the client every agent
and hook calls. Only sessions on the Mac can reach it, and each agent
reads its xw token from an env file.

The owner's directions:

- 2026-12-03: xw becomes a daemon installed on a Mac or Windows machine.
  It connects to the xw service; when a Claude session starts, the user
  tells Claude to register with it, and from then on the local hooks
  work for that session. The same for Gemini, so it is not tied to one
  agent CLI. Start simple: no autostart, a binary you install and run,
  and it updates itself when there is a new version, so new versions
  are easy to push.
- 2026-12-04: a server, `xws`, hosted off the Mac, and a client, `xw`,
  that is a daemon with commands such as `xw login`, `xw logout`,
  `xw start` and `xw stop`. `xw login` opens the Workstream website,
  where the user signs in with a username and password. Workstream may
  later let several users connect.

The host name of the Workstream site is kept out of this repository
(`~/xo-lead/xws.env`).

## Decision

### Two programs

- **xws** (server): the system of record. It owns the database, the
  API (HTTPS), the login pages and the release files for client
  updates. It is the only process that opens the database.
- **xw** (client): one binary per machine with two roles:
  - the daemon (`xw start` runs it in the foreground, `xw stop` stops
    it; no autostart in the first version). It holds the machine's
    connection to xws and listens on a local socket (macOS) or named
    pipe (Windows) for the sessions on that machine.
  - the CLI: `xw login`, `xw logout`, `xw register NAME`, `xw hook`,
    and the task and decision commands agents use today, all sent to
    the local daemon, which forwards them to xws.
- Both are written in Xo and cross compiled (darwin/arm64,
  windows/amd64 and windows/arm64 for xw; linux/arm64 for xws).

### Login

- **Browser login (default).** `xw login` opens a port on 127.0.0.1 and
  the site's login page with a one-time state value and a PKCE
  challenge. The user signs in with username and password on the site;
  the site redirects to the local port with a short lived code, which
  the CLI exchanges for a token. The password never reaches the CLI.
- **Device code (headless).** For an SSH session or a VM with no
  browser, `xw login --device` prints a short code the user enters on
  the site's device page.
- `xw logout` deletes the token locally and revokes it on xws.
- Tokens are stored in the macOS Keychain or the Windows Credential
  Manager, never in a plain file.

### Three kinds of credential

- **User token**: from `xw login`; identifies the person.
- **Machine token**: issued to the daemon at login, revocable per
  machine from the site; revoking one machine does not log the user
  out elsewhere.
- **Session token**: issued by the daemon to one registered agent
  session, scoped to that agent's name and tasks. An agent never holds
  the user's or the machine's token.

### Hooks: installed once, switched on by register

- Claude Code reads its hooks when a session starts; a settings file
  changed mid-session is not applied until reviewed or restarted. So
  registration does not write hook files.
- `xw install-hooks --cli claude|gemini` writes one thin hook per
  event that calls `xw hook`. Until the session registers, the daemon
  answers "allow, nothing to add".
- `xw register NAME`, run by the agent at the user's request, binds the
  session (Claude's hook input carries its `session_id`) to an agent
  name. From then on the same hook carries the guards, inbox delivery
  and task state, with no file change and no restart.
- The daemon keeps one internal event model (before tool, after tool,
  prompt, stop) and one small adapter per agent CLI, so Gemini CLI
  (its hooks live in `.gemini/settings.json`) and later others are an
  adapter each, not a redesign.
- When the daemon is down, safety guards fail closed and everything
  else fails open. A hook answers within a few milliseconds and has a
  short timeout to the daemon.
- Only events from known senders (the lead, xws's own job events) are
  shown to an agent: hook text enters the agent's context.

### Self-update

- Releases are signed with an ed25519 key kept offline; xw carries only
  the public key. xws hosts the files but cannot sign one, so a
  compromised server cannot push code.
- The daemon checks xws for a new version at start and hourly,
  verifies the signature and hash, swaps the binary in one step,
  restarts, and rolls back when the new version does not check in.
  On Windows the running .exe is renamed to `.old` before the new one
  is placed.
- Two channels, `canary` and `stable`; `xw sessions` shows each
  machine's version and channel.
- macOS builds are signed and notarized like xo's releases.

### Hosting

- xws runs on one always-on AWS EC2 instance (Graviton, e.g.
  t4g.small, us-east-1), with the database on an EBS gp3 volume, daily
  snapshots, Litestream to the replica bucket, Caddy for TLS, port 443
  only, and administration through SSM (no SSH port).
- Not Fargate: its task storage does not survive a restart, and SQLite
  on EFS risks locking problems and slow writes.
- Not the OCI host: it stays hosting only for the module proxy and
  checksum log, and one host down does not take both.
- Terraform in `infra/xws/`, values in an untracked tfvars file like
  the other `infra/` directories.

### Database and several users

- SQLite stays (ADR 0734). Users and daemons reach xws over HTTPS; only
  xws opens the file, so several users are still one writer process.
- Every table gets an owner (user, and an `org_id`) from the first
  version, and every API call checks it. That access control is the
  real work of several users and is the same on any database.
- The store stays behind one interface. Move to Postgres when any of
  these holds: two or more xws copies are needed (failover, deploys
  with no downtime); isolation by the database (row level security) is
  required; sustained writes near thousands a second or long reports
  delaying writes; or a managed database is wanted.
- Passwords are hashed with argon2id; logins are rate limited; TOTP
  follows soon after the first version.

### Migration

1. xws serves the current API and the login pages beside the Mac's
   `xw serve`, with a copy of the database, for a trial with ds-1 and
   ds-2.
2. The daemon and `xw login` replace the env-file tokens for those
   sessions.
3. Cutover: freeze writes, restore the latest copy on xws with the
   restore drill (`xw-replica-drill.sh --to`), check it, switch the
   clients' address, then stop the Mac's `xw serve`.

## Consequences

- Agents on any machine (the laptop, Windows boxes, the offload hosts)
  can work through xw, not only sessions on the Mac.
- No agent sees a long lived secret; tokens can be revoked per machine
  and per session.
- A new xw version reaches every machine without a manual install.
- New things to run: a public HTTPS service, TLS, the login site, the
  signing key's safekeeping, and an AWS instance.
- The hook path now depends on a local daemon; its fail-closed rule for
  guards must be tested.

## Alternatives

- **xw as an MCP server only.** Each session would start its own copy,
  so it cannot be the machine's daemon; MCP channels can still be the
  way the daemon pushes events into a session later.
- **Registration writes hook files.** Needs a session restart after
  every register in Claude Code; rejected.
- **Fargate, or the OCI host, for xws.** See Hosting.
- **Postgres now.** No current need (see the triggers above), and it
  costs the operational simplicity 0734 chose.
- **Password typed into the CLI.** Puts the password in the terminal
  and the client; rejected for the browser and device code flows.

## Owner answers (2026-12-04, xw decision #643)

1. Accounts: other users will come; the owner's account is the only one
   at first. The schema still carries users and `org_id` from the first
   version.
2. The site is public: no IP allowlist; login, rate limits and argon2id
   protect it, with TOTP soon after the first version.
3. `xw serve` is renamed `xws` with the move to AWS, not before.
4. The lead may publish new xw versions, canary and stable, without
   asking each time.
5. Host: AWS EC2 (Graviton), as above.
