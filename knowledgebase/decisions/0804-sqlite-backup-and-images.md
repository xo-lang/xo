# 0804: std/sqlite online backup, serialize and from_image

Status: Accepted 2026-12-08 (owner, xw ask #793, decision #795; task #1750).
Supersedes the 2026-11-16 choice (lead, recorded in std/sqlite.xo's module
comment) that VACUUM INTO was std/sqlite's only snapshot.

## Context

mattn/go-sqlite3 gives SQLite's online backup (`SQLiteConn.Backup`, then
`Step`, `Remaining`, `PageCount`, `Finish`) and `Serialize`/`Deserialize`.
std/sqlite left them out on 2026-11-16: `VACUUM INTO 'path'` through
`Db.exec` took a one shot snapshot, and an image could be written to a
file and opened. ds-1's gap list (#1745) named both as missing, and #1750
asked for them. std/sql's `Db` hands out no driver connection, so mattn's
shape, a method on a raw connection, has no Xo counterpart.

## Decision

std/sqlite opens the connections itself, through the Fs, as its driver
does (`config` reads the DSNs):

- `backup(fs, dest_dsn, src_dsn, name = "main") -> Backup`; `step(pages)`
  (-1: the rest; true when done; a busy or locked source copies nothing
  and is no error, as mattn's Step), `remaining()`, `page_count()`,
  `finish()` (closes both connections).
- `serialize(fs, dsn, name = "main") -> Bytes`: sqlite3_serialize.
- `from_image(fs, image) -> sql.Driver[fs]`: a driver whose connections
  share one in-memory database (SQLite's memdb VFS, a name unique in the
  process) loaded from image. sqlite3_deserialize gives its connection a
  private database, so the image is deserialized into a scratch
  connection and copied into the shared one with the backup API; the
  driver keeps one connection open so the database lives as long as it.

## Consequences

- An incremental, live copy of a database is possible (VACUUM INTO stays
  for a one shot snapshot to a file).
- Tests: mattn's TestBackupStepByStep, TestBackupAllRemainingPages,
  TestBackupError and TestSerializeDeserialize, ported in
  std/sqlite_test.xo; a golden calls each new function.
- from_image's holding connection is never closed (a Driver has no
  close); a program that makes many image drivers keeps each database.

## Alternatives

- A `Db.raw(fn(DriverConn))` hook in std/sql to reach a connection of the
  pool: a std/sql API change for one driver, refused.
- Deserialize only into a file through the Fs (the old workaround):
  the owner chose from_image.
