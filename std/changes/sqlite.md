# std/sqlite changes

## 2026-12-16: breaking: follows std/sql SqlErr.Server and SqlValue.Array (task #2356, decision 934)

- Kind: breaking
- Commit: this commit
- Found by: task #2356 (decision #934 owner: SqlErr.Server carries PgError fields and SqlValue.Array carries dims)
- Go reference: none (no sqlite user visible API change; the driver wraps its errors and arrays in std/sql's types)
- Test: std/sqlite_test.xo, std/native/sqlite_test.xo (existing tests updated to PgError and array dims)
- Timing: none
- Shipped in: not yet released

The driver's errors and arrays now construct `sql.SqlErr.Server(err: sql.PgError{...})`
and `sql.SqlValue.Array(items: ..., dims: ...)`; `sqlite`'s own API and
error display are unchanged. Users matching `SqlErr.Server(code, msg)` update
to `SqlErr.Server(err)` and read `err.code` and `err.msg`.

## 2026-12-16: feature: SQLite's system errno fills PgError.system_errno (task #2357, decision #931)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sqlite (one gap row: go-sqlite3.Error.SystemErrno)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 sqlite3.go lastError and error_test.go TestError_SystemErrno
- Change: `sqlite3_system_errno` is declared to the C bindings; `SqlErr.Server(err).system_errno` carries the OS errno behind `SQLITE_CANTOPEN` or `SQLITE_IOERR` except `SQLITE_IOERR_NOMEM` (the rule in mattn's lastError), 0 otherwise. An open that fails with `SQLITE_CANTOPEN` or `SQLITE_IOERR` now returns `Server` with that errno instead of `Conn` (mattn's TestError_SystemErrno opens a missing database read-only and checks os.IsNotExist on the error); other open failures stay `Conn`. Backup step errors fill it from the destination connection.
- Test: std/sqlite_test.xo "a read-only open of a missing file carries SQLite's OS errno (go-sqlite3's Error.SystemErrno)" (before: Server had no system_errno field and the open failed with Conn)
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: on Windows _loc takes a zone name (task #2041)

- Kind: fix
- Commit: this commit
- Found by: task #2041 (windows.yml run 48926269115 on windows-2025: `_loc=America/New_York` was refused)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (time.LoadLocation, which reads Go's own zoneinfo on Windows)
- Test: std/sqlite_test.xo "config reads keys as mattn's Open" (before: on Windows the America/New_York row failed, the host has no zone database)
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: a DSN that is not a file: URI opens its path alone (task #2017)

- Kind: fix
- Commit: this commit
- Found by: task #2017 (batch 13 fuzz, seed 402: `:memory:?cache`)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (Open drops the query of a DSN without the file: prefix)
- Test: std/sqlite_test.xo "a DSN that is not a file: URI opens its path alone, as mattn's Open" (before: SQLite refused `file::memory:?cache`, no such cache mode)
- Timing: none
- Shipped in: not yet released

## 2026-12-08: feature: online backup, serialize and from_image (decision 0804, task #1750)

- Kind: feature
- Commit: this commit
- Found by: task #1750 (ds-1's #1745 gap list)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (SQLiteBackup, Serialize, Deserialize)
- Test: std/sqlite_test.xo (mattn's TestBackupStepByStep and TestBackupAllRemainingPages, TestBackupError, TestSerializeDeserialize); golden internal/llvm/testdata/golden/sqlite_backup
- Timing: none
- Shipped in: not yet released

## 2026-12-08: fix: a canceled task's busy wait ends with Canceled (task #1750)

- Kind: fix
- Commit: this commit
- Found by: task #1750 (checking whether cancellation reaches SQLite)
- Go reference: none (std/sql's Driver contract: a DriverConn's waits are cancellation points that return Canceled)
- Test: std/sqlite_test.xo "a canceled task's busy wait ends with Canceled" (before: Server(code: "SQLITE_BUSY", msg: "database is locked"))
- Timing: none
- Shipped in: not yet released

## 2026-12-08: feature: a canceled task's running statement stops (sqlite3_interrupt, task #1750)

- Kind: feature
- Commit: this commit
- Found by: task #1750 (ds-1's #1745 gap list: sqlite3_interrupt)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (sqlite3_interrupt when a query's context is done)
- Test: std/sqlite_test.xo "a canceled task's running query stops with Canceled" (before: a recursive CTE of 10^9 rows ran past the test's 1 minute limit); a progress handler asks the task's cancellation every 1000 VM steps
- Timing: none
## 2026-12-08: fix: a connection closed with a transaction open is destroyed (task #1806)

- Kind: fix
- Commit: this commit
- Found by: task #1806 (ds-1's pgxpool interop, #1801): pgxpool's Conn.Release destroys a connection that is not in an idle transaction
- Fixed: `SqliteConn.is_broken` reports a database not in autocommit (with a transaction still open) as not idle, so std/sql's pool destroys the connection when a Conn closes inside a transaction instead of handing it to another task; the driver's close marks the connection broken before sqlite3_close_v2
- Test: std/native/llrt/pg_test.xo covers the pool behavior over the Postgres driver; std/sqlite_test.xo's pool test covers the sqlite driver's counts
- Shipped in: not yet released

## 2026-12-08: fix: a connection closed with a transaction open is destroyed (task #1806)

- Kind: fix
- Commit: this commit
- Found by: task #1806 (ds-1's pgxpool interop, #1801): pgxpool's Conn.Release destroys a connection that is not in an idle transaction
- Fixed: `SqliteConn.is_broken` reports a database not in autocommit (with a transaction still open) as not idle, so std/sql's pool destroys the connection when a Conn closes inside a transaction instead of handing it to another task; the driver's close marks the connection broken before sqlite3_close_v2
- Test: std/native/llrt/pg_test.xo covers the pool behavior over the Postgres driver; std/sqlite_test.xo's pool test covers the sqlite driver's counts
- Shipped in: not yet released

## 2026-12-08: test: go-sqlite3's unit tests run through std/sqlite (task #1745)

- Kind: test
- Commit: this commit
- Found by: task #1745 (gotestparity -module sqlite: 11 of 42 named before)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53
- Test: internal/stdtest/testdata/corpus/sqlitegotests (13 cases; llvm, arm64), generated by scripts/sqlitegotests: TestOpen's _txlock values, TestOpenWithVFS, TestVersion, TestExtendedErrorCodes_Unique, _ForeignKey and _NotNull, TestNotEnoughArgsErrorMessage, TestExecWithoutArgsStopsAtMissingArgs and TestQueryCommentOnly. The other 22 tests are cited with the API std/sqlite does not have: backup, Deserialize, sqlite3_interrupt, extension, VTab and CreateModule, Stmt.Readonly, NamedValue binding, conn after close, and the file-backed open rows (a corpus Fs is the sandbox's; std/sqlite_test.xo covers those under --real)
- Timing: none
- Shipped in: not yet released

## 2026-12-08: fix: a failed COMMIT drops the connection (GitHub #1)

- Kind: fix (GitHub #1, an outside user's report)
- Commit: this push
- Found by: GitHub xo-lang/xo#1
- Test: std/sqlite_test.xo "a failed COMMIT leaves no transaction on the pooled connection (GitHub #1)": fails before the fix with "next begin: cannot start a transaction within a transaction"; the module's 19 tests pass with --real after
- Timing: none
- Shipped in: not yet released

SQLite checks a DEFERRABLE INITIALLY DEFERRED foreign key at COMMIT; when
that check fails the transaction stays open. The driver returned the
connection to the pool anyway, and the Tx was already marked done, so a
following rollback was a no-op: with max_idle: 1 the next begin reused the
connection inside the old transaction. The driver now marks the connection
broken on a failed COMMIT (and a failed ROLLBACK), so the pool closes it,
which is what database/sql does with a connection whose Commit returned an
error.

## 2026-12-05: test: statements in a Go reference property (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the sqlite corpus fuzz retired)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 through database/sql (internal/goref/sqlite's new case kind, sqliteoracle's runner)
- Test: std/sqlite_test.xo "statements give mattn/go-sqlite3's rows, counts and errors (task #1539)": 3000 cases on each of seeds 1 to 4 pass; REAL columns read as their absolute value fails on seed 1
- Timing: none
- Shipped in: not yet released

The property draws sqliteoracle's random cases: a table of two columns of
random declared types, one to four rows of mixed values, and a select of
two expressions or two aggregates, or the insert itself with bound
arguments; the rows with their storage classes, the counts and the errors
must match. TestSqliteFuzz and its stdproven line are removed.

## 2026-12-04: fix: a DSN is read as mattn/go-sqlite3's Open reads it

- Kind: fix
- Commit: this commit
- Found by: task #1366's property test against mattn/go-sqlite3 (internal/goref/sqlite), findings SQ_X1 to SQ_X8
- Go reference: mattn/go-sqlite3 v1.14.53 SQLiteDriver.Open (url.ParseQuery, url.Values.Get, its alias checks and PRAGMA order) over SQLite's PRAGMA busy_timeout
- Test: std/sqlite module test "an in memory DSN sets the PRAGMAs and begin statement mattn/go-sqlite3 sets, and fails where it fails (task #1366)" with SQ_X1 to SQ_X8 on, failing before (2000 cases pass after), and "config reads keys as mattn's Open"
- Shipped in: not yet released

`config` and the open now read a DSN's query as mattn does:

- with no `_synchronous` key the connection runs `PRAGMA synchronous =
  NORMAL` (it was SQLite's FULL), and `locking_mode` is always set;
- the query is url decoded (`+` a space, `%XX` a byte); a bad escape, a
  `;` or more than 10000 keys is Param;
- a key given twice counts its first value, and an alias (`_sync`,
  `_timeout`, ...) wins over its key when both are given (each was
  applied in turn);
- an empty value or a bare key is unset (it was Param);
- a negative `_busy_timeout`, or one past SQLite's 32-bit int, is no
  wait (negative was Param, and a large one waited that long);
- the PRAGMAs run in mattn's order whatever the DSN's, so
  `_query_only=1&_auto_vacuum=1` opens and `_defer_foreign_keys` is off
  after the open's later PRAGMAs, as in mattn;
- `_loc` must be `auto`, `UTC`, `Local` or a zone in the host's database
  (any text was accepted).

An unknown `_` key stays Param (mattn ignores it).

## 2026-12-01: fix: Row.time reads date and time text as mattn does through Go's time.Parse

- Kind: fix
- Commit: this commit
- Found by: task #115's sqlite fuzz (branch sqlitefz, landed by task #964)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (MIT), sqlite3.go's Next (text by SQLiteTimestampFormats through time.ParseInLocation)
- Test: std/native/sqlite_test.xo "Row.time reads text as Go's time.Parse reads mattn's layouts (task #115's sqlite fuzz, landed by #964)", failing before
- Shipped in: not yet released

The fix is std/sql's Row.time (std/changes/sql.md has the detail): a one digit hour, a run of spaces, a
`,` fraction and an offset to `+24:60` read as mattn reads them, where they were Mismatch.

## 2026-11-23: feature: wasip1/wasm

- Kind: feature
- Commit: this push
- Found by: task #724, decision 0759 step 3
- Go reference: none (mattn/go-sqlite3 needs cgo, which has no wasm target)
- Test: internal/selfhost TestWasmSqliteGoldens (native_sqlite, native_sqlite_math and
  native_sqlite_file under wasmtime, and a warm-cache rebuild); compiler/wasm obj_test.xo's
  link-order test, which failed before the linker fix
- Shipped in: not yet released

std/sqlite builds for wasip1/wasm. The amalgamation is compiled with `SQLITE_OS_OTHER` and a VFS
over WASI's files, with no threads, no WAL (`journal_mode=wal` answers `delete`) and temp tables in
memory. Modules are about 2.2 to 2.5 MB.

## 2026-11-21: fix: the math functions on windows, which links no C runtime

- Kind: fix
- Commit: this push
- Found by: task #621, the 0.56.0 recut of the prebuilt objects: scripts/sqlite-prebuilt.sh's
  windows-amd64 symbol check failed with "object needs symbols nothing defines: acos acosh asin
  asinh atan atan2 atanh ceil cos cosh exp floor log log10 log2 pow sin sinh sqrt tan tanh trunc"
- Go reference: Go's math (std/native/llrt/gomath.xo), which mattn/go-sqlite3 does not use (it
  links the C library's)
- Test: internal/repotest TestSqliteMathFunctionsDefinedOnWindows (failed before with 19 of the
  table's functions missing, passes after); golden native_sqlite_math on darwin/arm64,
  linux/arm64, linux/amd64, windows/amd64 and windows/arm64 with the recut prebuilt objects
- Shipped in: not yet released

A windows program links no C runtime, so the C math functions SQLITE_ENABLE_MATH_FUNCTIONS calls
(acos through trunc) had no definition there. Xo's runtime now defines them
(std/native/llrt/cabi_winmath.xo, exported only in a windows build with a `use c` binding),
computed by Go's math algorithms; sqlite's `sqrt`, `pow`, `ln`, `acos` and the rest give the
same results as on the other targets.

## 2026-11-21: fix: an INTEGER in a BOOLEAN column reads as a Boolean, as mattn does

- Kind: fix
- Commit: this push
- Found by: xw-1's SQLite port of xw (decision 0734): `Row.bool` on a `BOOLEAN NOT NULL` column
  failed with "expected a boolean, found an integer"
- Go reference: github.com/mattn/go-sqlite3 sqlite3.go rows.Next, `case "boolean": dest[i] = val > 0`
- Test: std/native/sqlite_test.xo "an INTEGER in a BOOLEAN column reads as a Boolean, as mattn's
  rows.Next returns val > 0 for decltype boolean" (failed before, passes after)
- Shipped in: not yet released

SQLite stores a Boolean as an INTEGER. A column whose declared type is BOOLEAN (any case) now reads
as a Boolean, true when the value is above 0, so `Row.bool` and `Row.bool_opt` read it. Other
INTEGER columns and expressions stay integers, as in mattn.

## 2026-11-21: feature: FTS5, the percentile aggregates and the math functions

- Kind: feature
- Commit: this commit
- Found by: xw decision 251 (Xo Lead, 2026-11-21), for Workstream's SQLite store (decision 0734)
- Go reference: none; mattn/go-sqlite3 enables these with its sqlite_fts5 and sqlite_math_functions build tags
- Test: std/sqlite_test.xo "the amalgamation has FTS5, the percentile aggregates and the math functions"
- Timing: none (compile options only)

The amalgamation is compiled with SQLITE_ENABLE_FTS5, SQLITE_ENABLE_PERCENTILE and
SQLITE_ENABLE_MATH_FUNCTIONS on every target (compiler/xo cffi.xo sqlite_feature_defines, and
scripts/sqlite-prebuilt.sh's objects, whose key is now v2 and names the defines): `CREATE VIRTUAL TABLE
... USING fts5`, `bm25()`, `median`, `percentile`, `percentile_cont`, `percentile_disc`, `floor`, `ceil`,
`pow`, `ln` and the rest of SQLite's math functions work.

## 2026-11-18: fix: a transaction's first write beside busy writers gets its turn

- Kind: fix
- Commit: this push
- Found by: task #324 (the std/sql stress on host 4: a deferred transaction's first INSERT failed
  with SQLITE_BUSY at its busy timeout beside busy writers)
- Go reference: github.com/mattn/go-sqlite3 has no write gate (see the 2026-11-18 entry below)
- Test: std/sqlite_test.xo "a transaction's first write beside busy writers gets its turn before
  its busy timeout" (failed before 3 of 4 runs; with a 1000 ms busy timeout, 9 of 40 such writes
  got SQLITE_BUSY before and none after)
- Shipped in: not yet released

The write gate covered only writes outside a transaction, so after a deferred BEGIN the first
INSERT polled for the lock on its own and lost nearly every turn to the gated writers. A statement
in a transaction that holds no lock yet (sqlite3_txn_state is SQLITE_TXN_NONE) now goes through the
gate too. A transaction that has already read or written still steps outside it: its locks may be
what the queue's head waits for.

## 2026-11-18: behavior: --race leaves the SQLite amalgamation uninstrumented

- Kind: behavior
- Commit: this push
- Found by: task #152 (xw-1's std/sqlite race evidence on linux/arm64 host 3): ThreadSanitizer
  reported SQLite's own WAL index read marks (walRestartHdr against walTryBeginRead), a benign
  race by SQLite's design
- Go reference: Go's race detector does not instrument cgo's C (mattn/go-sqlite3 the same)
- Test: compiler/xo/cffi_test.xo "--race compiles vendored third-party C without
  ThreadSanitizer, Xo's own C with it (decision 0715)"
- Shipped in: not yet released

A `--race` build compiles sqlite3.c without ThreadSanitizer (decision 0715); std/sqlite's Xo
code and its C adapter xo_sqlite.c stay instrumented.

## 2026-11-18: fix: a writer beside busy writers gets its turn before its busy timeout

- Kind: fix
- Commit: this push
- Found by: task #229 (xw-1 #152's std/sql stress evidence): a cold writer beside 8 hot ones on one
  WAL file failed at its 2 s busy timeout in 9 of 10 runs on the Mac
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 fails the same program in 4 of 20 runs (its
  busy handler sleeps in C); Xo now fails none
- Test: std/sqlite_test.xo "a writer beside busy writers gets its turn before its busy timeout"
  (failed before 3 of 3: SQLITE_BUSY "database is locked")
- Shipped in: not yet released

A writer that got SQLITE_BUSY napped and tried again, while one that had just finished a statement
stepped again at once and won nearly every release. A write outside a transaction now goes
through a write gate per database file in the process: a writer that got SQLITE_BUSY joins a
queue, and once the oldest waiter has waited 50 ms (and 50 ms have passed since the last such
turn) the next turn is its own. Between those turns writers step as before, so throughput is
unchanged (69,000 to 129,000 inserts in the same program, as before). Statements inside a
transaction, reads, and connections in other processes are not gated.

## 2026-11-17: fix: a statement's prepare waits out the busy timeout

- Kind: fix
- Commit: this push
- Found by: task #195: the std/sql stress evidence (xw-1 #152, host 3) failed with
  "INSERT 48000000: SQLITE_BUSY: database is locked" on a client's first statement
- Go reference: github.com/mattn/go-sqlite3 v1.14.53, whose sqlite3_busy_timeout handler also
  covers sqlite3_prepare_v2
- Test: std/sqlite_test.xo "a prepare waits out the busy timeout as a step does" (failed before:
  SQLITE_BUSY at once)
- Shipped in: not yet released

A new connection's first statement reads the schema while it is prepared, and gets SQLITE_BUSY
while another connection holds a write lock. Only sqlite3_step was retried, so the statement failed
at once whatever `_busy_timeout` said. The prepare is now retried as a step is: parked between tries
(1 ms growing to 16 ms) until the busy timeout has passed.

## 2026-11-16: feature: mattn's other DSN keys, named extended result codes, and the audit

- Kind: feature, fix
- Commit: this push
- Found by: task #109 (features to Proven): the decision 0655 symbol audit of mattn/go-sqlite3 v1.14.53
  (scripts/stdaudit/outside.txt, map.txt: 138 symbols and a behavior checklist)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (MIT), sqlite3.go's DSN keys and error.go's codes
- Test: std/native/sqlite_test.xo "config reads mattn's other pragma keys and _txlock", "_txlock=exclusive
  begins transactions with BEGIN EXCLUSIVE...", "Server errors name the extended result code as
  sqlite3.h does" (failed before: SQLITE_1811)
- Shipped in: not yet released

The DSN takes mattn's `_txlock` (deferred, immediate, exclusive: the BEGIN a transaction starts with),
`_auto_vacuum` (`_vacuum`), `_cache_size`, `_case_sensitive_like` (`_cslike`), `_defer_foreign_keys`
(`_defer_fk`), `_ignore_check_constraints`, `_locking_mode` (`_locking`), `_query_only`,
`_recursive_triggers` (`_rt`), `_secure_delete` and `_writable_schema`, and accepts `_loc` (a Time has
no zone, and mattn's `_loc` only labels the same instant); they were Param errors. Fix: a Server error's
code names every extended result code mattn names (`SQLITE_CONSTRAINT_TRIGGER`, `SQLITE_IOERR_READ`), not
`SQLITE_1811`.
Departures from mattn, in the module doc and map.txt: no online backup (`VACUUM INTO` is a one shot snapshot,
not an incremental copy) and no Deserialize into memory (through a file).

## 2026-11-16: test: a differential corpus against mattn/go-sqlite3, and the timing row

- Kind: test
- Commit: this push
- Found by: task #109 (features to Proven), the SQLite driver row's remaining items
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (MIT), the same SQLite 3.54.1 amalgamation
- Test: internal/stdtest/testdata/corpus/sqlite (scripts/stdcorpus/sqliteoracle: 180 cases, 30 for the
  spec's mappings and 150 seeded tables of mixed storage classes and declared affinities, each run by
  mattn through database/sql on an in-memory database: rows with their storage classes and float bits,
  exec counts and last insert ids, and errors as std/sql's variants); TestStdCorpora sqlite on arm64 and
  LLVM (the Go backend refuses `use c`, XO1201); every case matched on the first run
- Timing: std/evidence/sqlite/perf.md, linux/arm64 host 1, 9 rounds: insert 0.869, point 0.801, scan 0.694
  of mattn's time
- Shipped in: not yet released

## 2026-11-10: feature: freebsd/arm64 and freebsd/amd64

- Kind: feature
- Commit: this push
- Found by: decision 0573 `use c` stage 4
- Go reference: none
- Test: internal/llvm goldens native_sqlite and native_sqlite_file (a database file in WAL and rollback journal modes, reopened, integrity_check) in the FreeBSD 14.5 VMs, arm64 and amd64
- Timing: none
- Shipped in: not yet released

std/sqlite builds and runs for FreeBSD, which links no C library: the C names sqlite's unix VFS calls come from Xo's runtime (std/native/llrt/cabi_cbind.xo: __error, getenv, access, fchmod, fchown, fstat, lstat, fsync, ftruncate, lseek, geteuid, gettimeofday, nanosleep, utimes) and from the C the build adds beside a binding (compiler/xo/fbsdstdio.xo: pthread's mutexes on _umtx_op, fabs, sysconf, localtime and the dl functions). SQLite's `localtime` modifier is UTC there (no time zone data), and extensions cannot be loaded (a static program).

## 2026-11-07: feature: windows/amd64 and prebuilt objects

- Kind: feature
- Commit: this commit
- Found by: decision 0534 stage 2 (owner-accepted addendum)
- Go reference: none
- Test: cmd/xo TestStdSQLiteCrossBuilds (windows/amd64 with no clang or sysroot from a prebuilt object);
  the native_sqlite golden built and run natively on Windows
- Timing: unchanged (same amalgamation and flags; the object is prebuilt instead of compiled per build)

std/sqlite builds for windows/amd64 with xo's own PE linker: SQLite's few C library calls go to the
no-CRT shim (strcmp, memchr, malloc, free, abort, _localtime64_s, ...). A release ships the SQLite object
compiled ahead of time for each platform, used when its key matches the sources, so a program using
std/sqlite builds without a C compiler, and the std binding's symbols no longer depend on where the
toolchain is installed.

## 2026-11-06: feature: std/sqlite, a SQLite driver for sql.open_driver

- Kind: feature
- Commit: this commit
- Found by: owner-approved roadmap item (Xo Lead, 2026-11-06), decision 0534
- Go reference: none in Go's standard library; github.com/mattn/go-sqlite3 (MIT) for the DSN, the type
  mapping and the differential corpus
- Test: std/native/sqlite_test.xo (DSN keys, an unknown key, a memory database's binds, blob round trip,
  constraint and missing table errors, transactions)
- Timing: pending (bench/perf/sqlite against mattn and modernc on linux/arm64)

New module over the vendored SQLite 3.54.1 amalgamation (std/native/sqlite, public domain, SHA3-256 of the
release zip in its VERSION) through `use c`. Native backends only.
