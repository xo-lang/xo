# std/sql changes

## 2026-12-16: feature: PgError.system_errno for SQLite's OS errno (task #2357, decision #931)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sqlite (go-sqlite3.Error.SystemErrno)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 sqlite3.go lastError (Error.SystemErrno)
- Change: `PgError` gains `system_errno: Int = 0`, the OS errno SQLite keeps behind an `SQLITE_IOERR` (not `SQLITE_IOERR_NOMEM`) or `SQLITE_CANTOPEN`; 0 for Postgres and the other drivers.
- Test: std/sqlite_test.xo "a read-only open of a missing file carries SQLite's OS errno (go-sqlite3's Error.SystemErrno)"
- Shipped in: not yet released

## 2026-12-16: feature: Postgres OAUTHBEARER authentication through an oauth_token provider (task #2356, decision #934)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sql (pgconn.Config.OAuthTokenProvider; decision #934)
- Go reference: github.com/jackc/pgx/v5 v5.12.0 pgconn (auth_oauth.go oauthAuth, pgconn.go AuthenticationSASL selection) and RFC 7628
- Change: `sql.open(..., oauth_token: (fn() -> Str ! Str uses sync)? = None)` (Postgres only; another driver refuses it as `Param`). When the server offers `OAUTHBEARER` and a provider is given, the driver sends RFC 7628's SASL initial response `n,,\x01auth=Bearer TOKEN\x01\x01` and expects `AuthenticationOk`; `channel_binding=require` and a `require_auth` list without `oauth` refuse before the provider is called. A provider error is `Conn("failed SASL auth: failed to obtain OAuth token: ...")`, a SASL continue JSON error reports its `status` (`OAuth authentication failed: ...`) and invalid JSON `invalid OAuth error response from server`. Without a provider SCRAM-SHA-256(-PLUS) is used as before.
- Test: std/native/llrt/pg_test.xo "a fake server: OAUTHBEARER sends the RFC 7628 bearer response; require_auth, channel_binding and provider errors" (before: OAUTHBEARER was an unsupported authentication method)
- Shipped in: not yet released

## 2026-12-16: feature: Postgres protocol 3.2 negotiation (task #2356, decision #934)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sql (pgconn.Config.MinProtocolVersion, MaxProtocolVersion; decision #934)
- Go reference: github.com/jackc/pgx/v5 v5.12.0 pgconn (config.go parseProtocolVersion, pgconn.go NegotiateProtocolVersion) and pgproto3 (ProtocolVersion32, StartupMessage)
- Change: `min_protocol_version` and `max_protocol_version` connection string keys accept `3.0`, `3.2` or `latest` (3.2), with pgconn's defaults (min 3.0; max 3.0, raised to latest when min is above 3.0) and `Param` errors for an invalid value or a max below min. The startup packet asks for `max_protocol_version`; a `NegotiateProtocolVersion` whose newest minor version is below min fails with `Conn("server protocol version too low")`; Postgres 18's 32-byte cancel key is kept as sent.
- Test: std/native/llrt/pg_test.xo "connection strings: min_protocol_version and max_protocol_version as pgconn parses them", "protocol version negotiation: 3.2 is requested, accepted, and refused below min_protocol_version" (before: max_protocol_version negotiated 3.0 only)
- Shipped in: not yet released

## 2026-12-16: feature: multi-dimensional Postgres arrays and explicit bounds keep their dimensions (task #2356, decision #934, ADR 0831)

- Kind: feature (breaking for SqlValue.Array patterns and constructors)
- Commit: this commit
- Found by: decision 931's field audit of std/sql (pgtype.Array.Dims, pgtype.ArrayDimension.LowerBound; decision #934)
- Go reference: github.com/jackc/pgx/v5 v5.12.0 pgtype (array.go parseUntypedTextArray, encodeTextArrayDimensions, Array.Dims and ArrayDimension.LowerBound)
- Change: `SqlValue.Array(items: List[SqlValue], dims: List[ArrayDimension])` keeps flat row-major items and dimensions (`ArrayDimension{length, lower_bound}`, lower bound 1 unless explicit); `sql.array(items)` is one-dimensional with lower bound 1, `sql.array_dims(items, dims)` takes explicit dimensions. The Postgres text decoder is a port of pgtype's parseUntypedTextArray (an optional `[lower:upper]...=` prefix keeps bounds, braces nest any depth, cardinality must equal the element count or the value stays Text), and the encoder writes the bounds prefix when a lower bound is not 1 and nests braces per dimension. `Row.items` returns the flat elements, `Row.dims`/`dims_opt` the dimensions, and `Row.elements` flattens multi-dimensional and bounded arrays in row-major order (pgx's FlatArray). PG_ARRAY regenerated from the reference (explicit bounds now ok, not none).
- Test: std/native/llrt/pg_test.xo "values: arrays, bytea, json, floats, timestamps", "a multi-dimensional array parameter is a Postgres literal with its dims", "a text array literal parses as pgtype does"; internal/goref/pg TestValArrays
- Shipped in: not yet released

## 2026-12-16: feature: Stmt.describe gives a prepared statement's result columns and parameter type OIDs (task #2356, decision #934)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sql (decision #934)
- Go reference: github.com/jackc/pgx/v5 v5.12.0 pgconn (StatementDescription, ParamOIDs, Fields) and PostgreSQL's ParameterDescription and RowDescription
- Change: `Stmt.describe() -> StatementDescription{fields: List[ColumnType], param_oids: List[Int]}` returns the statement's result columns and parameter type OIDs from the server's Describe before the statement runs. Postgres fills both from Describe Statement (the ParameterDescription's OIDs and the RowDescription's fields); MySQL fills `fields` from COM_STMT_PREPARE's column definitions and leaves `param_oids` empty; the in memory database and SQLite return empty lists. `DriverStmt` gains `describe(self) -> StatementDescription` (drivers written in Xo update their prepared statements).
- Test: std/native/llrt/pg_test.xo "a fake server: a named statement is parsed once, bound per run, and closed; a script's first set, and query_all's every set" (statements describe), std/native/llrt/mysql_test.xo "a fake server: a Stmt prepares once per connection, runs, and closes; query_all reads every result set" (before: Stmt had its text only)
- Shipped in: not yet released

## 2026-12-16: feature: SqlErr.Server carries Go's PgError fields in a PgError record (task #2356, decision #934)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sql (decision #934)
- Go reference: github.com/jackc/pgx/v5 v5.12.0 pgconn (PgError, ErrorResponseToPgError)
- Change: `SqlErr.Server(err: PgError)` replaces `Server(code, msg)` (breaking): the record has `code`, `msg`, `detail`, `severity`, `severity_unlocalized`, `hint`, `position`, `internal_position`, `internal_query`, `where`, `schema`, `table`, `column`, `data_type` and `constraint`, filled from the Postgres ErrorResponse's S, V, C, M, D, H, P, p, q, W, s, t, c, d and n fields. Other drivers set code, msg and detail or constraint when they have one. `display` is unchanged (MSG, the detail on the next line when present, then `(SQLSTATE CODE)`).
- Test: std/native/llrt/pg_test.xo "a Server error carries every PgError field the ErrorResponse sends" (before: no PgError record, fields dropped)
- Shipped in: not yet released

## 2026-12-16: feature: Postgres channel binding, require_auth, sslnegotiation=direct, allowed_keys and pgxpool minimums and jitter (task #2356)

- Kind: feature
- Commit: this commit
- Found by: decision 931's field audit of std/sql (27 gap rows; gap-rows-2343.tsv)
- Go reference: github.com/jackc/pgx/v5 v5.12.0 pgconn (auth_scram.go, require_auth.go, config.go, config_allowedkeys_test.go) and pgxpool (pool.go, pool_test.go)
- Added: `channel_binding` `require` and `prefer` over TLS use SCRAM-SHA-256-PLUS with the RFC 5929 `tls-server-end-point` certificate hash (SHA-256, SHA-384 or SHA-512 from the leaf certificate's signature algorithm, SHA-256 for MD5/SHA-1); `require` refuses plaintext, other methods and certificates with no hash. `require_auth` parses libpq's list (including `!` negations, `none`, trimming, and the duplicate/mixed/invalid errors) and refuses disallowed methods before credentials or an authentication-less AuthOk. `sslnegotiation=direct` starts TLS at once with ALPN `postgresql` and no SSLRequest, and `sslmode=prefer` behaves as `require` with it. `sql.open(..., allowed_keys: Some([...]))` refuses any connection string key outside the list before any setting is used, with pgconn's `dbname`/`database` and `ssl`/`sslmode` alias rules and the implied multi-host port exemption. `sql.open`/`open_driver` take `max_lifetime_jitter` (a random duration up to it added to each connection's lifetime), `min_conns` and `min_idle_conns` (opened at start, pgxpool's MinConns and MinIdleConns).
- Test: std/native/llrt/pg_test.xo "require_auth parses...", "require_auth refuses...", "require_auth=none...", "channel_binding: ... parse", "channel_binding=require over a plain connection...", "channel_binding: TLS require/prefer use SCRAM-SHA-256-PLUS..." (real TLS loopback, --real), "allowed_keys rejects...", "pgxpool MinConns and MinIdleConns..." (before: require_auth unknown key, channel binding require a Param error, allowed_keys/min_conns/... no such argument)
- Timing: none
- Shipped in: not yet released
## 2026-12-11: fix: a Postgres timestamp with a comma before its fraction reads as text, as pgtype refuses it (task #2044)

- Kind: fix
- Commit: this commit
- Found by: task #2017 (batch 13 fuzz of std/sql: the drawn-result property, seed 252)
- Go reference: github.com/jackc/pgx/v5 v5.11.0 pgtype (Timestamp and Timestamptz text scan)
- Fixed: a timestamp or timestamptz value with a comma before its fraction of a second ("2024-01-02 03:04:05,123456") read as a time, as Go's time.Parse took it (task #152); pgtype refuses it ("invalid PostgreSQL date/time value"), so it is now Text. Timestamp ranges read their bounds the same way.
- Test: std/native/llrt/pg_test.xo "values: arrays, bytea, json, floats, timestamps" (before: At for "2024-01-02 03:04:05,123456")
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: a ragged Postgres array literal reads as text, as pgtype refuses it (task #2040)

- Kind: fix
- Commit: this commit
- Found by: task #2017 (batch 13 fuzz of std/sql: the drawn-result property, seed 227)
- Go reference: github.com/jackc/pgx/v5 v5.11.0 pgtype (parseUntypedTextArray, Map.Scan of an array's text)
- Fixed: an array literal that is not rectangular ({{1},{3,4}}, {{1,2},3}) read as nested Arrays; pgtype refuses it ("array dimensions describe 2 elements but 3 were parsed"), so it is now the literal's Text, as other literals pgtype refuses are.
- Test: std/native/llrt/pg_test.xo "values: arrays, bytea, json, floats, timestamps" (before: nested Arrays for "{{1-2},{3,4}}")
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: Postgres timestamptz text follows pgtype's grammar both ways (task #2017)

- Kind: fix
- Commit: this commit
- Found by: task #2017 (batch 13 fuzz of std/sql: the drawn-result property, seeds 202 and 203, once its Go reference read times through pgtype's Scan)
- Go reference: github.com/jackc/pgx/v5 v5.11.0 pgtype (Timestamptz text scan and encode, parseOffset)
- Fixed: a timestamptz value with a T between date and time, or a lower case z, read as a time; pgtype refuses both, so it is now Text, as for timestamp. A timestamptz parameter is sent as pgtype writes it, "2026-10-20 01:03:03.5Z" (a space, truncated to microseconds), not RFC 3339 with a T. Offsets with seconds and past 24 hours read as before (pgtype's parseOffset).
- Test: std/native/llrt/pg_test.xo "values: arrays, bytea, json, floats, timestamps" (before: At for "2024-01-02T03:04:05Z"; the parameter "2026-10-20T01:03:03.500000999Z"); internal/goref/pg TestValArrays and TestValTimestamptzSecondsOffset (the reference read {{1,2},{3,4}}, +00:00:12 and -48 as Text)
- Timing: none
- Shipped in: not yet released

## 2026-12-08: feature: a destroyed not-idle connection's Release trace says why and which statement left it (task #1847)

- Added: when the pool gives a connection back and destroys it because it is not idle (a transaction begun on the Conn still open, or a cursor's rows unread), the `Release` record now carries the last statement that finished on it in `query` and `sql.SqlErr.Driver("not idle")` in `err` (owner decision xw #815 C, part 1). A plain release is unchanged (`query` "", `err` None). The pool tracks the last successful statement of a taken connection (`Taken.last`, set by `Tx.query`, `Tx.exec` and `Tx.rows`, which every `Conn` call goes through); a connection that broke on a failed statement has no last statement and keeps the plain record.
- Test: fake-server rows for Postgres (`fk_tx_server`) and MySQL (`fk_tx_answer`, reporting `SERVER_STATUS_IN_TRANS`), and a sqlite file row: a Conn opened, `begin`, an `INSERT`, then `close`; the last record is a Release with the INSERT in `query` and `not idle` in `err`, and `stats().open` is 0.
- Held: std/native/sql.xo changes wait for the 0.60.0 seed.


## 2026-12-08: test: NUL bytes and channel_binding outcomes as running rows (task #1719)

- Ported pgconn's TestConnectRejectsNulByteInRuntimeParam (a raw NUL and a %00 in a URI query parameter are both refused before the startup packet) and the parseable half of TestParseConfigChannelBinding (default and explicit prefer, disable), with the documented divergence for require (SCRAM-SHA-256-PLUS is not implemented, so std/sql fails closed; pgconn accepts it) and the invalid value. Both were citations over no running check before.

## 2026-12-08: fix: the Postgres driver honors connect_timeout (task #1719)

- Found while porting pgconn's TestConnectTimeout: `connect_timeout` was in the driver's key list, so it was kept out of the startup parameters, and then never applied; the dial had no timeout. std.md 10.9 already documented it (seconds, 0 for none).
- Fixed: `pg.config` parses it as pgconn's parseConnectTimeoutSetting does (a non-negative whole number of seconds, 0 for none, other text or negative `Param`), and `connect_link` dials through `net.dial_timeout` with it.
- Test: the generated TestParseConfig table now compares `Config.connect_timeout` (its two connect_timeout=5 rows), and a hand test cites TestConnectTimeout for 5, 0, "x" and -1. The dial half cannot be staged: std's Net has no injectable dialer.

## 2026-12-08: feature: max_idle_time, an idle connection is closed instead of reused (task #1825)

- Kind: feature (std/sql, std/native/sql.xo)
- Found by: task #1825 (the port of Go's database/sql idle-time tests, and pgxpool's MaxConnIdleTime note in the pgxpool parity table: std/sql had no idle-time option)
- Added: `open` and `open_driver` take `max_idle_time: Duration = 0s` after `max_lifetime`, as Go's `DB.SetMaxIdleTime`: a connection idle longer than it (measured from when it went idle, on the pool's monotonic clock) is closed at its next take instead of reused, and counted in the new `PoolStats.max_idle_time_closed` (Go's `MaxIdleTimeClosed`). 0 keeps today's behavior
- Test: std/sqlite_test.xo "an idle connection past max_idle_time is closed and replaced, as Go's SetMaxIdleTime" (cites db.TestPoolAcquireDestroysExpiredIdleConn, replacing the note that said std/sql had no idle time; runs with --real for its clock sleep)
- Shipped in: not yet released

## 2026-12-08: test: the pgconn exported-API tests ds-2's branch does not name are cited (task #1829)

- Kind: test
- Commit: this commit
- Why: the lead split pgconn's remaining tests; ds-2's ds-2-pgconfig branch owns
  the 77 its std/native/llrt/pg_test.xo names, and this task names the rest.
  94 exported-API tests are cited in
  internal/stdtest/testdata/corpus/pgconnrest/pgconnrest_test.xo, grouped by
  the API that differs: pgconn's conn-level Pipeline (std/sql's Db.pipeline
  takes the whole pipeline), CopyFrom/CopyTo stream internals, the connect
  hooks and TLS modes (AfterConnect/ValidateConnect/OAuth/SSLCertMode),
  ParseURLSettings settings outside std's key set, the exported SCRAM client,
  and Exec/ResultReader handles. pgconn's internal tests are left out, as
  gotestparity skips them.
- Result: std/sql 882 of 914 named, 32 missing (ds-2's share and the
  pre-existing non-pgconn misses).
- Tool: none, citations only

## 2026-12-08: bug: a Conn closed with a busy cursor or an open transaction is destroyed, not returned (task #1806)

- Kind: bug (task #1806)
- Found by: ds-1's pgxpool interop diff (#1801): pgxpool's Conn.Release destroys a connection that is busy or not in an idle transaction; std/sql's Conn.close rolled a transaction back and gave the connection to the pool idle
- Fixed: Conn.close no longer rolls back and reuses; the driver now reports a connection that is not idle (a cursor's rows unread, or a transaction open) as is_broken, and the pool closes it, as pgxpool's Conn.Release does. The pg driver tracks its open cursors and the last ReadyForQuery status; MySQL's driver reports SERVER_STATUS_IN_TRANS; SQLite's reports a transaction not in autocommit
- Test: std/native/llrt/pg_test.xo's TestConnReleaseClosesBusyConn (the next acquirer read a stale DataRow at the base), TestConnReleaseClosesConnInTransaction (the uncommitted transaction was reused at the base), TestConnReleaseClosesConnInFailedTransaction (a failed transaction was reused) and TestConnReleaseDestroysClosedConn (the pool reconnects after a peer's close) pass with the fix; the sql corpus's SessConn models the driver's transaction state
- Shipped in: not yet released

## 2026-12-08: fix: quote_ident drops U+0000 (task #1816)

- Kind: fix (std/sql, std/native/sql.xo)
- Bug: quote_ident kept a NUL byte in an identifier, a byte Postgres rejects; pgx's Identifier.Sanitize drops U+0000 before quoting.
- Changed: std/native/sql.xo's quote_ident removes U+0000 before doubling quotes; copy_from quotes its table and columns through it. The corpus row in internal/stdtest/testdata/corpus/pgxgotests cites TestIdentifierSanitize and fails at the base on its NUL row.
- Tool: std/native/sql.xo

## 2026-12-08: test: pg-diff runs prepared statements and COPY FROM (task #1819)

- Kind: test (task #1819)
- Changed: scripts/pgdiff's PREPARED prefix prepares a statement and runs it with arguments (pgx's Prepare/ExecPrepared, std/sql's Stmt.rows/exec); COPYFROM encodes its rows as COPY text for pgconn's CopyFrom and hands std/sql's copy_from the same rows. cases.txt adds a no-rows SELECT, UPDATE and DELETE command tags, a savepoint block (SAVEPOINT, ROLLBACK TO, RELEASE), three prepared lines and two COPY FROM lines with NULL, NaN and escaping.
- Verified: scripts/pg-diff.sh against postgres:17-alpine and postgres:14-alpine, 154 statements each, no diff
- Shipped in: not yet released
- Shipped in: not yet released

## 2026-12-08: test: pgx v5's tests, 48 live and the rest cited (task #1816)

- Kind: test (task #1816)
- Found: gotestparity -module sql: 216 tests of github.com/jackc/pgx/v5 were missing (pgconn stays task #1719's, pgtype #1721's)
- Live: 48 tests name the exact scripts/pgdiff/cases.txt line that compares the same answer through pgx and std/sql (the BATCH lines, BEGIN/COMMIT/ROLLBACK, the SELECT type lines, typed args, command tags, the unique, syntax and cast error lines, the STRUCTARGS named-args lines); scripts/pg-diff.sh passes them on postgres 17 and 14
- Cited: the other 168, with reasons in internal/stdtest/testdata/corpus/pgxgotests/pgxrest_test.xo: CopyFrom's source callbacks and type conversion (pg-diff's COPYFROM lines, task #1819), Tx options and BeginFunc, BatchResults callbacks, statement cache, query rewriter, simple protocol, ParseConfig, the type map and database/sql adapter, tracers, error types, row helper families, an empty query line none has, and pgtype's malformed-array decoder. One local row checks named args beside a dollar-quoted string.
- Before/after: std/sql named 570 to 788, missing 343 to 126 (pgconn only); pgx/v5 216 to 0
- Test: go run ./scripts/gotestparity -module sql
- Note: the x/net/http2 transport citations this task first carried were dropped; std/http's share is tasks #1798, #1799 and #1800
- Shipped in: not yet released
- Shipped in: not yet released

## 2026-12-08: fix: pgconn's 65535-parameter limit enforced before a Bind is sent (task #1824)

- Kind: fix (task #1824)
- Found by: pgconn v5.12.0's TestConnExecParamsTooManyParams and TestConnExecPreparedTooManyParams, while scoping pgconn's remaining tests; pgwire.bind writes the Bind's parameter count with be16 (pgwire.xo:27, 105-124), so more than 65535 parameters were sent as a truncated count and the server answered a protocol error ("bind message supplies 0 parameters, but prepared statement requires 65536")
- Fixed: a client-side refusal with pgconn's text, `Driver("extended protocol limited to 65535 parameters")`, in every parameter path (query, exec, a statement's query and exec, and a pipeline before its first window is sent); the check runs before the placeholder-count comparison, as pgconn's, so a prepared call with too many arguments reports the limit; nothing is sent and the connection stays usable; pgwire.bind documents the 16-bit limit
- Test: std/native/llrt/pg_test.xo's 65536-placeholder fake-server test (db.exec, db.query, a prepared exec and query), fails at the base (db.exec returned Ok) and passes
- Shipped in: not yet released

## 2026-12-08: test: go-sql-driver/mysql v1.10.1's remaining tests cited (task #1814, the share ds-2's mysql-cites does not touch)

- Kind: test (task #1814)
- Found by: gotestparity -module sql's mysql missing list: 31 tests after ds-2's 26 citations; this batch the 12 the mysql fake-server share does not cover
- Go reference: go-sql-driver/mysql v1.10.1 (go1.26.11)
- Ported: TestConnectorTimeoutsDuringOpen (the DSN's readTimeout against a listening socket that never speaks; open fails with "connection: i/o timeout" in 50 ms). TestScanNullTime runs in the live diff: scripts/mysqldiff/cases.txt now selects NULL DATETIME, DATE and TIMESTAMP columns through std/sql's mysql driver and go-sql-driver, which scripts/mysql-diff.sh compares (Row.time_opt reads none; map.txt:917, 4127)
- Citations (scripts/stdaudit/map.txt and spec/std.md verified): no BeforeConnect, Config.Clone, SetLogger or dial hooks (TestBeforeConnect, TestCloneConfig, TestErrorsSetLogger, TestDialUnknownError; map.txt 4096, 4100, 4133, 4108-4111); server_pub_key is a Bytes argument, not a DSN string to escape (TestDSNServerPubKeyQueryEscape; 4116); no NamedValue check or driver.Valuer interface, named() takes SqlValue and a Valuer is SqlRow (TestCheckNamedValue, TestValuerWithValueReceiverGivenNilValue; map.txt 266); no shared driver.Value slice or connection atomic last error (TestColumnsReusesSlice, TestAtomicError); multi-statement execs run (multiStatements, query_all, scripts/mysqldiff/multi.txt) but ExecResult holds the last statement's counts, with no per-statement list (TestExecMultipleResults)
- Test: internal/stdtest/testdata/corpus/mysqlrest, 1 row, and the new cases.txt select against a live server
- Parity after this batch: 551 of 913 named across the sql module; the 19 mysql tests still missing are ds-2's mysql-cites
- Shipped in: not yet released

## 2026-12-08: test: pgxpool's nested transactions ported, the absent-API tests cited (task #1801)

- Kind: test (task #1801)
- Found by: pgxpool v5.12.0's pool tests the pool shares with std/sql: TestTxBeginFuncNestedTransactionCommit and TestTxBeginFuncNestedTransactionRollback
- Go reference: pgx.BeginFunc's nested begin is Tx.Begin's savepoint; pgxpool's commit and rollback outcomes
- Test: std/sqlite_test.xo runs both over the sqlite driver in memory (commit keeps both rows, a nested rollback keeps only the outer row), TestConnPoolQueryConcurrentLoad (32 tasks over a file database, at most 4 connections), TestPoolSendBatch (two selects, values 1 and 2), and TestConnCopyFrom/TestPoolCopyFrom/TestTxCopyFrom (two rows, one all NULL, through a Conn, the pool and a Tx); arm64 pass
- Citations: no Config/ParseConfig (TestConfigCopy*, TestConnect*, TestParseConfigExtractsPoolArguments, TestConstructorIgnoresContext), no pool hooks (TestPoolBefore*/TestPoolAfter*/TestPoolAcquireChecksIdleConnsWithShouldPing/TestPoolInitialConnectionError), no hijack/acquire-func/reset (TestPoolAcquireAndConnHijack/TestPoolAcquireFunc*/TestPoolReset), no background maintenance or min_conns (TestPoolBackgroundChecks*), no cancelable acquire or ping timeout (TestPoolAcquireCanceledDuring*/TestPoolAcquirePingTimeout), no recoverable panic (TestPoolQueryRowScanPanicReleasesConnection), no separate physical close on a Conn (TestConnReleaseDestroysClosedConn), no invalid isolation (TestConnReleaseWhenBeginFail), no begin query (TestConnDestroyedWhenBeginFailsFatally), no idle-time option (TestPoolAcquireDestroysExpiredIdleConn), no BatchResults handle for a batch that begins a transaction or closes twice (TestPoolSendBatchBeginTx*, TestConnSendBatchBeginTx, TestPoolSendBatchTxIsNilWithoutBeginTx, TestPoolSendBatchBatchCloseTwice), and no backend-termination/acquire check (TestPoolAcquireChecksIdleConns); all verified by grep in std/sql.xo and spec/std.md
- The acquire scenarios run through scripts/pgpool-diff.sh's pool.txt: max_conns at max int32 and max_lifetime 0 never expiring, with gopool and xopool extended (OPEN lifetime=ms, WAIT, HELDROWS). Three measured divergences are cited, not ported: Conn.close with an unread cursor or inside a transaction returns the connection idle where pgxpool destroys it (filed as ds-2's #1806; the diff is ~/xo-lead/notes/ds-1/1801-pool-release-diff.txt), and a lifetime-expired connection is destroyed at release by std and kept by pgxpool's counters (by design per #1806)
- Parity: pgxpool's share has no missing test (TestTxSendBatch is the only one skipped, an internal), and mattn/go-sqlite3 is 42 of 42 named
- Shipped in: not yet released


## 2026-12-08: security: channel_binding=require is refused, not ignored (task #1794)

- Kind: security (task #1794)
- Found by: porting pgconn's TestParseConfigChannelBinding (the gap note in std/native/llrt/pg_test.xo said the key was accepted and ignored)
- Fixed: `channel_binding=require` in a Postgres connection string now fails at config with a clear error instead of silently connecting without channel binding; SCRAM-SHA-256-PLUS is not implemented, and a DSN that requires it must not degrade. `disable` and `prefer` still parse (prefer is satisfied without binding), and any other value is refused as invalid, as pgconn refuses it
- Test: std/native/llrt/pg_test.xo's channel_binding test fails at the base (require parsed) and passes with the check; disable and prefer parse, require names SCRAM-SHA-256-PLUS, an unknown value is refused
- Shipped in: not yet released


## 2026-12-08: security: a malformed connection string no longer prints its password (task #1719)

- Kind: security (task #1719)
- Found by: pgx v5.11.0's TestParseConfigErrorsRedactQueryCredentials, ported into std/native/llrt/pg_test.xo
- Fixed: a refused URI whose '@' splits the userinfo (`postgres://a@user:secret@host/db`) left the secret in the port text, and config's "invalid port" error printed it; a password or sslpassword query parameter's value could reach the message the same way. config's parse and port errors now redact them as pgconn's ParseConfigError does: the userinfo password, and a password or sslpassword query value, each in the spelling the user wrote, with percent-decoded keys recognized (`pgwire.uri_decode` is public for that). The keyword/value form is redacted too (`password=...`, quoted or not), though its parser's own errors name only keys today
- Test: the 12 strings of pgconn's redaction corpus plus two keyword/value cases assert the displayed error holds neither `supersecret` nor `secretpart`
- Note: a malformed URI and a failed connect's error in a log, not a query result; the 0.60.0 seed is not held for it (lead decision)
- Shipped in: not yet released


## 2026-12-08: security: a refused MySQL DSN no longer prints a parameter value (task #1719)

- Kind: security (task #1719)
- Found by: go-sql-driver v1.10.1's TestDSNParserInvalid (its invalid-DSN corpus), checked after the Postgres redaction fix
- Fixed: mysql config's unescape failure named the key and echoed the raw value, so a parameter whose value holds a secret (a custom attribute, a TLS value) would print in the error. The error now names the key only and says to escape the value, as go-sql-driver's "invalid DSN: did you forget to escape a param value?" never echoes it
- Test: std/native/llrt/mysql_test.xo's invalid-DSN test asserts the bad escape's error holds neither secret
- Shipped in: not yet released


## 2026-12-08: test: the mysql-diff server behaviors go-sql-driver's tests check (task #1719)

- Kind: test (task #1719)
- Found by: go-sql-driver v1.10.1's TestCharset, TestFailingCharset, TestColumnsWithAlias, TestEmptyQuery, TestRawBytesResultExceedsBuffer, TestMultiQuery and TestErrorInMultiResult
- Go reference: scripts/mysql-diff.sh now compares, after the tls modes, the server behaviors those tests check, each the same on both sides: the connection charset a DSN's `charset=` picks (`ascii`, `none,utf8mb4`, `ascii,utf8mb4`, `utf8mb4,ascii`) and a charset that none has (`charset=none`, the connect fails), `columnsWithAlias=true`'s names for `SELECT 1 AS A` and a derived table aliased A, and a comment-only query (`--`, no rows). scripts/mysqldiff/gomysql and its Xo side gained the `charset`, `alias` and `empty` probes. scripts/mysqldiff/cases.txt gained `SELECT REPEAT('abc', 4096)` (a result past go-sql-driver's buffer) and a stored procedure whose `CALL` returns two result sets then SIGNALs: both drivers print the same error, and the reference's packet warnings on stderr are filtered. mysql-diff on mysql:8.4 and 8.0: 496 statements in 13 passes, 10 tls outcomes, 7 behavior outcomes, every line equal
- Skipped: TestExecMultipleResults (go-sql-driver's driver.Execer result of AllRowsAffected and AllLastInsertIds; std/sql's exec returns the last result), TestScanNullTime (Go's NullTime type; std reads zero dates through date_opt and time_opt, whose cases are in this file), the context-cancel family beyond TestContextCancelQuery (no exec, prepare, stmt or begin cancellation step in the fake server test), TestPingMarkBadConnection and TestPingErrInvalidConn (no bad-connection marking exposed), TestCheckNamedValue and the Valuer and Scanner tests (no Valuer, Scanner or driver.NamedValue types), TestCloneConfig, TestConnectorTimeoutsDuringOpen, TestDSNServerPubKeyQueryEscape, TestErrorsSetLogger and TestAtomicError (Go config, connector and logging plumbing std does not have)
- The citations for these tests in std/native/llrt/mysql_test.xo are held on a branch until the 0.60.0 seed is cut (the release window bars std/native pushes)
- Shipped in: not yet released


## 2026-12-08: feature: multi-dimensional Postgres arrays (task #1776)

- Kind: feature
- Commit: this push
- Found by: task #1776 (ds-2's #1719: pgtype's multi-dimensional array tests cite-only)
- Go reference: jackc/pgx v5.11.0 pgtype array.go (parseUntypedTextArray, the array text encoder) and array_test.go TestParseUntypedTextArray
- Behavior: a multi-dimensional array column ({{1,2},{3,4}}) read as Text; it now reads as nested Arrays, one per sub-array, and an Array of Arrays parameter is written as the multi-dimensional literal. A literal with explicit bounds still reads as Text; the custom element delimiter (only Postgres's box type) is recorded as not supported
- Test: std/native/llrt/pg_test.xo: the generated TestParseUntypedTextArray table (scripts/pgarraytests) now asserts pgx's elements for the three multi-dimensional literals, flattened in order, and new rows for nested decode, encode and round trip; native/llrt/pg 26 of 26, native/sql 29 of 29
- Timing: none
- Shipped in: not yet released

## 2026-12-08: test: pgxpool's pool against a real Postgres and over the sqlite driver (task #1719)

- Kind: test (task #1719)
- Found by: pgx v5.11.0's pgxpool tests whose behavior the pool shares with std/sql: TestPoolAcquireAndConnRelease, TestPoolAcquireAllIdle, TestConnExec, TestConnQuery, TestConnQueryRow, TestPoolExec, TestPoolQuery, TestPoolQueryRow, TestPoolQueryRowErrNoRows, TestIdempotentPoolClose, TestTraceAcquire and TestTraceRelease
- Go reference: scripts/pgpool-diff.sh runs scripts/pgdiff/pool.txt through pgxpool (scripts/pgdiff/gopool, the reference) and std/sql's pool (scripts/pgdiff/xopool) against postgres:17-alpine in Docker: the acquire and release of a held connection, the counts Pool.Stat and PoolStats share, a held connection's exec and the pool's query, query_one with no row, a ping, the Acquire and Release traces, and closing twice, every line equal. The reference pings at open, as std/sql's open does (pgxpool.New is lazy), and prints EmptyAcquireCount minus NewConnsCount where std/sql prints wait_count: pgxpool counts an acquire that constructed a connection as empty, std/sql's wait_count counts only acquires that waited for a permit. std/evidence/sql/interop/run.sh now runs this pass beside pg-diff and mysql-diff
- Test: std/sqlite_test.xo's "pgxpool's pool: acquire, a held connection's exec and query, every count, Acquire and Release traces, no row and close twice" runs the same pool mechanics over the sqlite driver in memory: open's ping leaves one idle connection (acquire_count 1, new_conns 1), two acquires reach max_open 2, a held connection's exec and query read what the pool wrote, closing both leaves 2 idle, query_one answers NoRows, and close twice is a no-op; arm64 pass
- Skips: the tests that need a MinConns, pool_* connection-string arguments, a PoolConfig copy, or a background health check (std/sql takes pool settings as open arguments, has no min conns and no config struct): TestConnectEagerlyReachesMinPoolSize, TestPoolBackgroundChecksMinConns, TestPoolBackgroundChecksMaxConnIdleTime, TestPoolBackgroundChecksMaxConnLifetime, TestParseConfigExtractsPoolArguments, TestConfigCopyReturnsEqualConfig, TestConfigCopyCanBeUsedToConnect; TestPoolAcquireFunc (there is no acquire-func; Db.conn and Conn.close are the pair); CopyFrom, Tx and batch pool tests (their statements and transactions are compared by pg-diff and the Tx tests, which have no pool-specific step here)
- gotestparity: std/sql goes from 190 of 900 named to 202 of 900
- Fixed: PoolStats.wait_count's comment no longer maps it to pgxpool's EmptyAcquireCount without qualification; pgxpool counts an acquire that constructed a connection as empty too, and scripts/pgpool-diff.sh prints EmptyAcquireCount minus NewConnsCount to compare the waits alone (spec/std.md already said only Go's WaitCount)
- Shipped in: not yet released


## 2026-12-08: test: pgconn's codecs and connection-string tables, and mysql's multiple results and cancel (task #1719)

- Kind: test (task #1719)
- Found by: pgx v5.11.0's pgtype codec tests and pgconn's parse_url_test.go and parse_keyword_value_test.go; go-sql-driver v1.10.1's TestMultiResultSet, TestMultiResultSetNoSelect, TestQueryMultipleResults and TestContextCancelQuery
- Go reference: the pg-diff harness (scripts/pgdiff/cases.txt) gains bool, bytea, int2/4/8, float4/8, jsonb and timestamp rows, timestamp infinities, and text and bool arrays with NULL; pg-diff passes on postgres:17, postgres:14 and over verify-full TLS. scripts/pgconfigtests asks internal/goref/pg through pgconn.ParseConfig: 51 rows, every string from pgconn's own corpora, with an explicit user and sslmode made disable; the cases with an empty host are left out (pgconn names the socket directory, std/sql localhost), and the reject rows are not compared (std/sql wraps the parser's text). A fixed: a connection string with no database now gives an empty Config.database and the startup packet omits the database, as pgconn does; before, std named the empty database
- Test: std/native/llrt/pg_test.xo's "a text-format result decodes as pgtype's codec" rows cite TestBoolCodec through TestArrayCodec; its "a connection string ..." block runs the 51 parseURLSettingsCorpus, multi-host and keyword-value rows; native/llrt/mysql_test.xo's query_all and KILL QUERY tests cite TestMultiResultSet, TestMultiResultSetNoSelect, TestQueryMultipleResults and TestContextCancelQuery
- Skips: the pgconn tests that need its mock server or internals (auth, SCRAM, copy, exec batches, deadlines, badConn retry, pool Stats, context deadlines); the keyword reject rows; the URI cases with empty hosts, repeated ssl and NUL bytes; Null* types for TestScanNullTime; the driver hooks (BeforeConnect, CheckNamedValue, CloneConfig, logger)
- gotestparity: std/sql goes from 139 of 899 named to 158 of 899
- Shipped in: not yet released


## 2026-12-06: test: mattn's nil, empty and NUL storage classes (task #1668)

- Kind: test (task #1668)
- Found by: mattn/go-sqlite3 v1.14.53's TestNull, TestStringContainingZero, TestNilAndEmptyBytes and TestInsertNilByteSlice
- Go reference: internal/goref/sqlite kind types, now one row more: a third insert binds a NULL blob, a text with a NUL byte, and NULLs; three queries read the nil blob as null, the NUL text back, and an empty blob (SELECT x'')
- Test: std/sqlite_test.xo's "values scan as mattn's storage classes", which runs the same procedure through std/sql's sqlite driver (--real), arm64 and LLVM; corrupting the expected NUL text fails it
- Note: the ranked batch below named mattn tests TestString, TestBlob, TestInt, TestNil and TestNullTime, which v1.14.53 does not have; these are the real conversion tests, and TestNull's SELECT 3.141592 was already a row
- Shipped in: not yet released


## 2026-12-06: test: pgtype's text array literals (task #1668)

- Kind: test (task #1668)
- Found by: pgtype v5.11.0's array_test.go, TestParseUntypedTextArray's table
- Go reference: internal/goref/pg kind parray reads each literal with pgtype's public Map.Scan (text[] OID, text format); scripts/pgarraytests writes the rows, each citing the Go test
- Test: std/native/llrt/pg_test.xo's "a text array literal parses as pgtype does" runs each literal through the driver's decode_text (the array path); one-dimensional literals answer pgtype's elements (hex joined); the several-dimension and bounded literals read as Text ("none"), std/sql's documented one-dimensional shape, with pgx's flat answer in the row's comment; arm64 and LLVM pass, and a corrupted expected value fails
- Skips: the custom-delimiter table (std/sql's decoder has the comma), the composite scanner's tests (composite types, not arrays), and the encode tests (std's array_elem, not the decode path)
- Shipped in: not yet released


## 2026-12-06: test: pgtype's date/time text tables, and the offset and rounding they exposed (task #1668)

- Kind: test (task #1668)
- Commit: this push
- Found by: pgtype's datetime_text.go, timestamp_test.go and timestamptz_test.go tables had no counterpart in std/sql's tests
- Go reference: pgx v5.12.0 pgtype through internal/goref/pg kind text (DecodeValue for OIDs 1114 and 1184); the rows are the Go tests' own inputs, cited // go:
- Test: std/native/llrt/pg_test.xo "text-format results decode as pgx's pgtype codecs" (53 timestamp rows added, 138 in all) and "text-format results pgtype refuses stay their text" (85 rows); arm64 and LLVM pass; a corrupted expected value and a corrupted fallback expectation both fail
- Fixed: std/native/llrt/pg.xo's timestamp decoding now follows pgtype's grammar: PostgreSQL's extended offsets (two digits at least for the hour, then any width bounded by the server's int32 seconds; two digits each for minute and second, 59 at most), Z for timestamptz, the zone form each OID requires (timestamptz an offset or Z; timestamp none, and a space between date and time), and PostgreSQL's rounding of the fractional second to microseconds, half to even, carrying into the seconds
- Skips: BC dates (before Time's range) and years wider than RFC 3339's four digits (their text stays); the date OIDs (std declares no DATE codec); rows pgtype refuses are asserted to keep their text
- gotestparity: std/sql goes from 41 of 890 named to 46 of 890
- Shipped in: not yet released


## 2026-12-06: test: part 1 closes at 41 of 890 named, and the next ranked batch

- Kind: test (task #1645)
- Commit: this push
- Findings: the table-driven exported surface std declares is ported: go-sql-driver's DSN (20 rows; the escaped database name and the full collation table fixed from the gaps the first table named) and interpolation (36), pgconn's connection strings (25), pgtype's text decoders (31), mattn's storage classes (7) and TestTimestamp (16). gotestparity's std/sql row goes from 18 of 873 named to 41 of 890 (the universe grew with pgx v5.12.0)
- Go reference: go-sql-driver/mysql v1.10.1, pgx v5.12.0, mattn/go-sqlite3 v1.14.53 and database/sql (go1.26.11), each through internal/goref
- Test: every listed table passes on arm64 and LLVM (--real where it dials); each has a failing negative control
- Skips: convertAssign and the Null* types (unexported; std declares neither), driver.DefaultParameterConverter and IsValue (std has no parameter-converter API), pgtype's binary codecs and live-server round trips (std sends text parameters and reads text results; binary COPY is not implemented), and unexported driver internals
- Next ranked batch: (1) pgtype's text date/time parse tables (ParseTextDateTime 26, RoundFraction 12, Errors 32, YearWidth 3, DateCodecDecodeText 7+10) through kind text, the decoder std already runs; (2) pgtype's text array tables (ParseUntypedTextArray 12 and custom delimiter 2, CompositeTextScanner 4, ArrayCodecEncodeText 4) over SqlValue.Array; (3) mattn's remaining storage-class tests (TestNull, TestStringContainingZero, TestNilAndEmptyBytes, TestInsertNilByteSlice) as sqlite rows; (4) database/sql's conversion tests stay skipped
- Shipped in: not yet released

## 2026-12-08: test: pgconn's connection-string refusals and parse-only rows (task #1719)

- Kind: test
- Commit: this commit
- Found by: task #1719 (gotestparity -module sql: 539 of 913 named on this branch)
- Go reference: github.com/jackc/pgx/v5 v5.11.0 pgconn's config_test.go
- Test: scripts/pgconfigtests now also emits PG_CONFIG_ERR (the refusals of TestParseConfigHostPortCountMismatch, TestParseConfigURLErrors, TestParseConfigKVLeadingEqual, TestParseConfigKVQuotedTrailingBackslashDoesNotPanic and TestParseConfigKVRejectsNulByte; only the refusal is compared, not the text) and PG_CONFIG_OK (TestParseConfigKVTrailingWhitespace, TestParseConfigKVTrailingBackslash and TestParseConfigKVWithTrailingEmptyEqualDoesNotPanic; each keyword/value row takes user=jack because std/sql reads no environment)
- Skipped: the all-empty keyword row and the fields of the accepted-only rows (the user comes from the OS user, an empty host from the socket directory), and the upstream rows whose user is defaulted
- Shipped in: not yet released

## 2026-12-08: test: pgtype's codec round trips through pg-diff (task #1719)

- Kind: test
- Commit: this push
- Found by: task #1719 (part 3, the pgtype/pgconn interop batch)
- Go reference: pgx v5.11.0 pgtype's codec tests (live round trips)
- Test: scripts/pg-diff.sh with scripts/pgdiff/cases.txt: 132 statements, ok on postgres:17-alpine, postgres:14-alpine and over verify-full TLS
- Timing: none
- Shipped in: not yet released

pgtype's codec tests are round trips through a real server, so the batch
adds their value classes to the pg-diff cases: bool in both spellings and
NULL, bytea empty and raw bytes, int2/int4/int8 limits, float4 and float8
NaN and both infinities and -0, jsonb with unicode, timestamp and
timestamptz with fractional seconds and offsets, timestamp infinities, and
text and bool arrays holding NULL. scripts/pg-diff.sh compares each with
pgx's output and passes on both images and over TLS. std/native/llrt/pg_test.xo
cites the codec tests that these cases exercise. (The first run differed
on a bool array case of mine: A: in the harness binds ints only, so the
case was wrong, not the driver; the case is now a literal.)

The block also takes pgconn's keyword-value parser edge cases
(backslashes, quotes, whitespace around '='), with an explicit user and
the prefer-mode host doubling collapsed to one entry; the rejected cases
(an unterminated quoted string, a space inside a keyword) are not
compared, since std/sql wraps the parser's error text.

The connection-string block also takes pgconn's libpq URI corpus
(parseURLSettingsCorpus and parseURLSettingsMultiHostCorpus) success cases
with an explicit user, sslmode made disable (pgconn lists a host twice for
prefer); the cases with an empty host are left out (pgconn names the
socket directory there, std/sql localhost). One found a bug: a URI
with an empty path ("postgresql://u@host/") had std/sql's Config.database
fall back to the user, where pgconn leaves it empty. Config.database is
now empty when the string names none, and the startup packet omits the
database parameter (a named empty one would name no database); the server
then uses the user's name, as with pgconn.

Next: pgconn's tests (error fields, batch, copy, notification and cancel
paths) through the same harness, then go-sql-driver's remaining 37.

## 2026-12-08: test: database/sql's own 80 tests cited (task #1719)

- Kind: test
- Commit: this push
- Found by: task #1719 (part 3 of the std/sql Go test parity)
- Go reference: Go 1.26.11 database/sql, as scripts/gotestparity -module sql ranks it
- Test: two new running tests, "Db.ping and a closed database" and "a Conn runs a query, a transaction and a ping of its own" (std/native/sql_test.xo); the module's tests pass
- Timing: none
- Shipped in: not yet released

The 80 database/sql tests gotestparity listed as missing are now cited:
13 against the tests already run here (named arguments, ErrTxDone, a
prepared statement after close, query_one, Row accessors, query order,
exec errors, a transaction's snapshot) and the two new tests above; the
other 67 each name the piece database/sql has that std/sql does not: the
Null* types and Scan destinations (a null is SqlValue.Null, readers return
Option), the driver registry (open_driver takes a Driver), database/sql's
internal machinery, context deadlines (task cancellation and driver
deadlines instead), driver.ErrBadConn retry (a driver marks a connection
broken), pool Stats and Conn.Raw, the dependency-ordered close, the per-Tx
statement cache, Rows.NextResultSet and Row.Err.

Next ranked batches: pgtype v5.11.0's text codec tables beyond the date,
time and array rows already ported (bool, int, float, bytea, interval,
timetz), then go-sql-driver's remaining 37 tests.

## 2026-12-06: test: pgconn connection strings, mattn's storage classes, and database/sql's conversion skip list (task #1645)

- Kind: test (task #1645)
- Commit: this push
- Found by: pgx's TestParseConfig, mattn's TestBooleanRoundtrip/TestBoolean/TestFloat32/TestNull and database/sql's conversion tests had no counterpart in std/sql's tests
- Go reference: pgx v5.11.0 pgconn (internal/goref/pg kind config) and mattn/go-sqlite3 v1.14.53 (internal/goref/sqlite kind types)
- Test: std/native/llrt/pg_test.xo "connection strings parse as pgconn's TestParseConfig" (25 rows, scripts/pgconfigtests) and std/sqlite_test.xo "values scan as mattn's storage classes" (7 queries, scripts/sqlitetypestests, run with --real); both pass on arm64 and LLVM, and a corrupted expected value fails each
- Skips: the sql corpus header lists database/sql's and driver's conversion tests with one reason line each (unexported convertAssign, no Null* types, unexported test types, allocation internals, no decimal type)
- Shipped in: not yet released

The connection-string rows cover URL and keyword forms, quoting and
backslash escapes, multiple and IPv6 hosts, and runtime parameters; the
rows whose outcome depends on the OS user or platform socket directory,
file keys, TLS-only assertions, fallback duplication of hosts for the
default/allow/prefer modes, and protocol-version fields std does not
declare are skipped with reasons in the generated block header. The
sqlite rows cover INTEGER, BOOLEAN, TEXT, REAL, BLOB and untyped columns
plus literal selects, each value compared as its storage class.


## 2026-12-06: test: sqlite's timestamp columns as mattn's TestTimestamp (task #1645)

- Kind: test (task #1645)
- Commit: this push
- Found by: mattn/go-sqlite3's TestTimestamp had no counterpart in std/sqlite's tests
- Go reference: mattn/go-sqlite3 v1.14.53 through internal/goref/sqlite's kind time, which runs TestTimestamp's procedure (insert into TIMESTAMP and DATETIME columns of an in-memory database, read back by the driver)
- Test: std/sqlite_test.xo "TIMESTAMP and DATETIME columns read as mattn does" (16 rows, generated by scripts/sqlitetimetests), run with xo test --real, arm64 and LLVM; a corrupted expected instant fails it
- Shipped in: not yet released

The table binds Time values (with offsets), Unix seconds and
milliseconds, and mattn's text layouts (`YYYY-MM-DD[ HH:MM[:SS[.f]]][Z]`,
`T` or space) into both columns and compares the instants read back,
in UTC (a Time is an instant with no zone). Skipped with reasons:
"nonsense" and "0000-00-00 00:00:00" (mattn scans the zero time,
Row.time refuses non-time text, documented) and time.Time{}.Unix()
(a year 1 instant is past Time's nanosecond range: std/sqlite reports
Mismatch where mattn wraps, b94).


## 2026-12-06: test: pgtype's text decoders as a parity table (task #1645, part 2)

- Kind: test (task #1645)
- Commit: this push
- Found by: pgx pgtype's per-type codecs had no counterpart in std/sql's tests
- Go reference: pgx v5.11.0 pgtype through internal/goref/pg kind text; the rows are the text forms PostgreSQL's own output functions emit for each OID
- Test: std/native/llrt/pg_test.xo "text-format results decode as pgx's pgtype codecs" (31 rows, generated by scripts/pgtypetests), arm64 and LLVM; a corrupted expected value fails the test
- Shipped in: not yet released

The table compares std/native/llrt/pg.xo's decode_text with each OID's
pgtype codec (DecodeValue, text format): booleans, the integer OIDs
including xid8's full unsigned range, float4/8 (including NaN, -0,
Infinity, 1e300), bytea's \x forms, text, json/jsonb (canonical compact
rows: pgtype re-encodes), timestamp and timestamptz, and int4/bool/text
arrays with NULLs. pgtype's own tests are live-server round trips, not
tables, so each answer is pgtype's decoder; rows where std/sql's
documented fallback differs (unparseable values stay Text, pgtype errors)
are not generated, and OIDs std/sql declares no codec for (numeric, uuid,
inet, ranges) are skipped.


## 2026-12-06: test: go-sql-driver's interpolated statements, and its collations (task #1645)

- Kind: test, with two driver fixes (task #1645)
- Commit: this push
- Found by: go-sql-driver/mysql v1.10.1's interpolation tests and collations table had no counterpart in std/sql
- Go reference: go-sql-driver/mysql v1.10.1 connection_test.go (TestInterpolateParams, TestInterpolateParamsWithComments) and collations.go; internal/goref/mysql kind interp captures what the driver actually sends for InterpolateParams through a fake server
- Test: std/native/llrt/mysql_test.xo "go-sql-driver's interpolated statements agree" (36 rows, generated by scripts/mysqlinterptests) and "a DSN's collation is go-sql-driver's and unsafe ones refuse interpolation", arm64 and LLVM
- Shipped in: not yet released

The interpolation table covers quoted strings, backtick names, both
comment forms, an escaped-quote string, every value kind interpolate
writes (including `_binary` blobs and the `\Z` escape), and
NO_BACKSLASH_ESCAPES rows from the server status. Two gaps the DSN table
found earlier are fixed with tests that failed before: a DSN's database
name is %XX-unescaped as go-sql-driver's url.PathUnescape does
("/db%2Fname" was kept escaped), and collation_id is go-sql-driver's full
table (143 names, so gbk_chinese_ci, ascii_bin, latin1_german1_ci and
the rest parse), with its unsafe multibyte collations refused when
interpolateParams is on, as the driver refuses them. The generated DSN
table now includes the %2F and collation rows it had skipped (20 rows).
The empty DSN and networks other than tcp/unix stay documented
differences.


## 2026-12-06: test: go-sql-driver/mysql's DSN tables as a parity table (task #1645)

- Kind: test (task #1645)
- Commit: this push
- Found by: go-sql-driver/mysql v1.10.1's dsn_test.go had no counterpart in std/sql's tests
- Go reference: go-sql-driver/mysql v1.10.1 dsn_test.go's testDSNs, TestDSNParserInvalid and TestDSNUnsafeCollation (internal/goref/mysql kind dsn)
- Test: std/native/llrt/mysql_test.xo "go-sql-driver's DSN tables answer as its config does", generated by scripts/mysqldsntests; 12 rows pass on arm64 and LLVM
- Shipped in: not yet released

The reference renders ParseDSN's configuration as the fields both drivers
declare (not tls, charset or collation, which std/sql differs on or
go-sql-driver does not export; not compress or timeTruncate, unexported
on its Config), and the test compares the MySQL driver's config from the
same DSNs. Rows std/sql's documented format differs on are skipped with
their reasons in the generated block: loc=Local, allowOldPasswords,
allowAllFiles, checkConnLiveness, allowFallbackToPlaintext, networks
other than tcp and unix, the empty DSN, a %2F-escaped database name, and
the gbk_chinese_ci, ascii_bin and latin1_german1_ci collations. The last
four are gaps in std/sql (a database name stays escaped, an empty DSN is
refused, its collation table is partial, and only tcp/unix are dialed),
named for the next batch. gotestparity's std/sql row gains the three
cited tests (20 to 23 named).

## 2026-12-05: test: the MySQL and Postgres drivers' clients against Go's, as properties

- Kind: test (decision 0764 stage F, tasks #1519 and #1594)
- Commit: this push
- Found by: the client-differential harnesses TestMysqlFuzz and TestPgFuzz (decision 0764 item 9's peer references)
- Go reference: go-sql-driver/mysql v1.10.1 (internal/goref/mysql) and pgx v5.11.0's pgconn (internal/goref/pg), the drivers scripts/mysqldiff and scripts/pgdiff compare
- Test: std/native/llrt/mysql_test.xo "a drawn MySQL result set reads as go-sql-driver's" and std/native/llrt/pg_test.xo "a drawn Postgres result reads as pgconn's", with the changed packets drawn (tasks #1519 and #1594); 5000 cases on each of seeds 1 to 4 pass on host 2 with --fuzz --ref
- Shipped in: not yet released

The MySQL property draws a result set (1 to 4 columns of the harness's
types and edge values, 0 to 4 rows with NULLs, an error one in eight),
serves its packets over a loopback peer to std/sql's driver, and has the
reference put the same packets to go-sql-driver; each client's decision
0648 item 8/9 text is compared. Two times in three the case is changed as
TestMysqlFuzz changed it. The changes whose answers the two drivers agree
on (a NULL in a NOT NULL column, a number that is text) are compared; the
ten where go-sql-driver panics or ends the rows where Xo refuses (a cut, a
byte, a short or long row, a column count above the definitions, a bad
length prefix, a hostile count or length, a hostile definition, the
packets stopped) and the three value differences (a collation above 255,
an UNSIGNED DECIMAL, a date outside Xo Time's range) are drawn and run
Xo's client, and their pair is named on MpCase.tolerant and not sent to
the reference: each reason is on the field's doc (task #1594). The
Postgres property draws a RowDescription, DataRows with NULLs, notices and
the server's ErrorResponses, and changes a third of the cases as TestPgFuzz
changed them; a changed case Xo refuses where pgconn reads on is the
harness's one tolerated pair and is named in the property (not sent to the
reference), and every other changed case is compared exactly.

TestMysqlFuzz, TestPgFuzz and their stdproven lines are removed.

## 2026-12-04: test: Go database/sql's conversion, NULL, cursor, Tx and Stmt rows

- Kind: test
- Commit: this push
- Found by: task #1360 (test gaps): convert.go, convert_test.go and sql_test.go rows the typed Row model has a form for
- Go reference: database/sql convert.go and sql.go (go1.26.11, The Go Authors, BSD license): convertAssign, the Null* types, Rows.Close, the Tx done CAS (ErrTxDone) and ErrStmtClosed
- Test: std/native/sql_test.xo "Row accessors read their column's type" (each accessor on its type, an Integer widening to a Float, Mismatch naming the column for a wrong type or a NULL, NoColumn), "a bound NULL reaches the column as NULL" (the Null* Value and Scan rows), "a Rows cursor gives None past its last row, and close is idempotent", "a transaction committed or rolled back twice is TxDone" and "a prepared statement runs many times, and a closed one is Closed"
- Shipped in: not yet released
- Timing: none

Go's text to number conversions (convert_test.go's "1" into an int, or a []byte into a float) have no Xo form: a Row accessor of the wrong type is Mismatch. A second `rollback` and a `rollback` after `commit` assert Ok: spec/std.md 10's Tx says "`rollback` on a finished `Tx` does nothing and succeeds", where Go's sql.go rollback CAS returns ErrTxDone, so the `defer { tx.rollback() }` cleanup pattern is safe. Cancellation and named parameters are already covered by internal/stdtest/testdata/corpus/sql and the existing `named` tests.

## 2026-11-24: fix: a numeric past Postgres's 147,455 digits is refused before its digits are read

- Kind: fix, security
- Commit: this commit
- Found by: decision 0769's scaling evidence (task #874): parse_numeric of 1,000,000 digits did not finish
- Go reference: none (pgx's pgtype.Numeric reads any length through math/big's SetString, n^2 in the digits); the bound is Postgres's numeric (131,072 digits before the point, 16,383 after)
- Test: native/sql module test "scaling guard: parse_numeric refuses more digits than Postgres's numeric holds", failing before
- Shipped in: not yet released

parse_numeric, and a numeric or numeric range column read from a
server, counted no digits, and math/big's read of n digits costs n^2,
so a value of 10 million digits held a client for minutes. A text of
more than 147,455 digits (Postgres's most) is now a Syntax error,
"numeric text of N digits is past Postgres's 147455", found in one
linear pass. Every value Postgres can send still reads, the longest in
well under a second.

## 2026-11-24: fix: a MySQL DATE, DATETIME or TIMESTAMP column's kind is At with parseTime (b96)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b96 (task #871)
- Go reference: none (spec 10.7: `kind` is the SqlValue variant the column decodes to)
- Test: native/llrt/mysql module test "a DATE, DATETIME or TIMESTAMP column's kind is At with parseTime, as it decodes (b96)", failing before
- Shipped in: not yet released

With `parseTime=true` such a column decodes to `At` but its
`ColumnType.kind` said "Text"; it says "At" now ("Text" without
parseTime, as before).

## 2026-11-24: fix: a MySQL FLOAT column reads as its float32 widened (b95)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b95 (task #871)
- Go reference: go-sql-driver/mysql v1.10.1 packets.go readRow (float32(ParseFloat(s, 32))) and binaryRows (math.Float32frombits)
- Test: native/llrt/mysql module test "a FLOAT reads as its float32 widened, as go-sql-driver, by text and binary rows (b95)", failing before
- Shipped in: not yet released

A FLOAT column read as the Float nearest the float32's shortest text
(0.1 as 0.1), where go-sql-driver and spec 10.10 widen the float32
(0.1 as 0.100000001490116...). Text and binary rows now both give the
widened float32.

## 2026-11-24: fix: Row.time of an integer past Time's range is Mismatch

- Kind: fix
- Commit: this push
- Found by: task #867, the owner's v0.55.1 evaluation (decision #380)
- Go reference: github.com/mattn/go-sqlite3 v1.14.32 (sqlite3.go, DATE/DATETIME/TIMESTAMP integers as Unix seconds or milliseconds)
- Test: std/sqlite_test.xo ("Row.time of an integer past Time's range is Mismatch, not a fault", --real): five DATETIME integers; it faulted before the fix
- Shipped in: not yet released

`row.time("c")` of a DATE, DATETIME or TIMESTAMP integer whose seconds or milliseconds pass Time's Int nanoseconds overflowed (repro b94). It is `Mismatch` (mattn wraps into a wrong time); an integer within the range reads as before.

## 2026-11-24: fix: MySQL interpolate_params sends bytes as they are and a Real as Go writes it

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, b93 (task #868): with interpolate_params a Blob that was not UTF-8 reached the server changed, since the query was built as a Str, and a Real was written in another form than go-sql-driver/mysql's
- Go reference: go-sql-driver/mysql connection.go interpolateParams (strconv.AppendFloat 'g', -1; _binary'...' with escaped bytes)
- Change: native/llrt/mysql builds the interpolated query, and copy_from's batches, as Bytes (interpolate_bytes, run_bytes) and writes a Real with Float.to_general(-1)
- Test: std/native/llrt/mysql_test.xo "literals and interpolation" (interpolate_bytes of a Blob with 0x00, 0xff and 0x80, and -0.0, 2.5, 1e21 and 1e-7)
- Affected: queries with Blob or Real arguments under interpolate_params
- Shipped in: not yet released

## 2026-11-19: fix: the Go backend's mixed aggregate error matches native

- Kind: fix
- Commit: this push
- Found by: main red after 164195274 (task #433)
- Go reference: none (SQLite's own text differs; Xo's message)
- Test: golden native_sql (LLVM, Go backend parity, split)
- Timing: none

An aggregate mixed with other columns is "an aggregate cannot be mixed
with other columns" on the Go backend too (it said "COUNT(*) cannot be
mixed with other columns"), and RETURNING with an aggregate is "RETURNING cannot use an
aggregate" (it said "RETURNING cannot use COUNT(*)"; golden sql_decode).

## 2026-11-19: fix: Postgres reads a timestamp with a comma before its fraction as a time

- Kind: fix
- Commit: this commit
- Found by: TestPgFuzz seed 127 case 3956 (sql fuzz evidence, task #152; arm64 and LLVM alike)
- Go reference: pgx v5 pgtype Timestamp and Timestamptz parse text with Go's time.Parse, which takes a comma or a period before the fraction of a second
- Test: TestPgFracComma (internal/stdtest; fails before)
- Timing: none

A timestamp or timestamptz column (and a time range's bounds) whose text has a comma before the
fraction of a second (`2024-01-02 03:04:05,123456`) is an At, as pgx reads it; it was Text. A comma
with no digit after it is still Text. Postgres itself writes a period.

## 2026-11-19: feature: Row.civil reads a timestamp of any year

- Kind: feature
- Commit: this commit
- Found by: TestPgFuzz seed 43 case 472 (sql fuzz evidence, 2026-11-18; TestPgTimePastTime), the stdaudit gap sql.behavior.timestamp_wide
- Go reference: database/sql scans a timestamp into time.Time for any year (pgx's Timestamp and Timestamptz, go-sql-driver's parseDateTime); Xo's Time ends at 1677 and 2262, so a Civil (decision 0614 (b))
- Test: golden sql_pg_types (civil lines; Go, arm64, LLVM)
- Timing: none

Row.civil, civil_opt, civil_bound and civil_bound_opt read a timestamp, timestamptz or MySQL DATETIME
column as a UTC time.Civil: a Time as its civil in UTC, and the text a driver keeps past Time's range
(`294276-12-31 23:59:59.999999+00`, `0044-03-15 12:00:00 BC`, `9999-12-31 23:59:59`) parsed and
moved to UTC by its offset (no offset is UTC). infinity and -infinity are Mismatch in civil and
Bound variants in civil_bound; MySQL's zero date and malformed text are Mismatch.

## 2026-11-19: feature: the in memory database's count, sum, avg, min and max

- Kind: feature
- Commit: this commit
- Found by: writing std/testing evidence (2026-11-19): `SELECT sum(n) FROM t` on testing.fake_db was "syntax error: expected FROM, found ("
- Go reference: none (SQLite's aggregate functions, lang_aggfunc.html; the in memory database is Xo's)
- Test: std/native/sql_test.xo "count, sum, avg, min and max over the selected rows, as SQLite's (task #397)" (fails before: syntax error)
- Timing: none

sql.memory (and testing.fake_db) takes count, sum, avg, min and max of an expression in the select
list, as SQLite's: NULLs skipped; sum an Integer while every value is one (overflow is an error) and
a Real once one is Real; avg a Real; min and max by the engine's order; NULL over no rows except
count's 0. An aggregate cannot be mixed with a plain column, in WHERE, or in RETURNING.

## 2026-11-19: fix: the in memory database's LIMIT and OFFSET apply to an aggregate's row

- Kind: fix
- Commit: this commit
- Found by: the aggregate test above (task #397)
- Go reference: none (SQLite applies LIMIT and OFFSET to the result rows)
- Test: the same test's `SELECT count(*) AS k FROM t LIMIT 1` (1 before, 4 after)
- Affected: Xo 0.54.0 and earlier
- Timing: none

`SELECT count(*) FROM t LIMIT 1` cut the rows to one before counting them and answered 1; LIMIT and
OFFSET now apply to the aggregate's one result row, as SQLite's.

## 2026-11-18: fix: MySQL names a VECTOR column VECTOR

- Kind: fix
- Commit: this commit
- Found by: TestMysqlFuzz seed 46 case 1519 (sql fuzz evidence, task #90, linux/arm64 host 3)
- Go reference: go-sql-driver/mysql v1.10.1 fields.go typeDatabaseName (fieldTypeVector, 0xf2; MPL-2.0)
- Test: native/llrt/mysql's "column type names are go-sql-driver's DatabaseTypeName" on arm64; TestMysqlFuzz seed 46

A column of MySQL 9's VECTOR type (0xf2) had an empty type name; it is "VECTOR", as go-sql-driver's
DatabaseTypeName. Its values were already go-sql-driver's.

## 2026-11-18: fix: Postgres checks the copy, function call and bodiless messages as pgproto3

- Kind: fix
- Commit: this commit
- Found by: TestPgFuzz seed 28 case 1674 (task #152, linux/arm64 host 2)
- Go reference: pgx v5 pgproto3 FunctionCallResponse.Decode (the result size is -1 or the rest of the body), CopyInResponse, CopyOutResponse and CopyBothResponse.Decode (2 bytes a column), NegotiateProtocolVersion.Decode, and the invalidMessageLenErr of CopyDone, ParseComplete, BindComplete, CloseComplete, EmptyQueryResponse, NoData, PortalSuspended, ReadyForQuery (1 byte) and BackendKeyData (at least 8)
- Test: native/llrt/pgwire's "decode checks the copy, function call, NegotiateProtocolVersion and bodiless messages as pgproto3's Decode" on arm64; TestPgFuzz seed 28

Xo kept these messages whatever their bodies held: the fuzz case, a RowDescription whose type byte became
V, was skipped as a function call result and the query ended with no columns, where pgconn closes the
connection on the malformed message. Each is now a malformed message error, as pgconn's.

## 2026-11-18: fix: a MySQL length near Int's largest is a short packet, not a fault

- Kind: fix
- Commit: this commit
- Found by: review after the hostile dictionary's HTTP Content-Length fault (task #352): the packet reader checked `at + n > len`, which overflows for an 8 byte length encoded n near 2^63
- Go reference: go-sql-driver/mysql packets.go (a length past the packet is ErrMalformPkt)
- Test: std/native/llrt/mysqlwire_test.xo "a length of Int's largest past the start is a short packet, not an overflow (task #352)"
- Shipped in: not yet released

## 2026-11-18: docs: a timestamp outside Time is Text

- Kind: docs
- Commit: this push
- Found by: stdproven fuzz sql, TestPgFuzz seed 43 case 472 (a byte changed 2024 to 2824), task #90
- Go reference: database/sql and jackc/pgx v5.11.0 read any year into a time.Time
- Test: internal/stdtest TestPgTimePastTime
- Timing: none

A Postgres `timestamp` or `timestamptz` value outside a `Time` (about
1677-09-21 to 2262-04-11; decision 0614) comes back as `Text`, the server's
text, and `Row.time` refuses it; Go gives a `time.Time`. spec/std.md 10.9
says so. A `Civil` reader for these columns (decision 0614 (b)) is still to
come.

## 2026-11-18: fix: Postgres refuses a second RowDescription before the statement's CommandComplete

- Kind: fix
- Commit: this push
- Found by: stdproven fuzz sql (task #152), TestPgFuzz seed 10 case 3488 on host 2
- Go reference: jackc/pgx v5.11.0 (pgconn ResultReader takes the last RowDescription)
- Test: internal/stdtest TestPgRowShape "second RowDescription"
- Timing: none

A RowDescription that comes before the statement's CommandComplete, after
another one, is an error on a broken connection, "a second RowDescription
before the statement's CommandComplete". It started a second result set
(Db.query's rows, a script's), or was skipped by a cursor, whose rows after
it were decoded by the first one's types. pgconn decodes them by the new
columns; a cursor has already handed out its columns, so Xo refuses (only a
broken or hostile server sends it).

## 2026-11-18: fix: Postgres refuses a CommandComplete with bytes after its tag

- Kind: fix
- Commit: this push
- Found by: stdproven fuzz sql (task #152), TestPgFuzz seed 9 case 1119 on host 3
- Go reference: jackc/pgx v5.11.0 (pgproto3/command_complete.go Decode)
- Test: std/native/llrt/pgwire_test.xo "decode refuses a CommandComplete with bytes after its tag's NUL ..."
- Timing: none

A CommandComplete whose tag's NUL is not the body's last byte (`SELECT\x003\x00`) is an error, "CommandComplete
body is invalid string terminated too early", as pgproto3's; it gave the tag before the NUL and went on.

## 2026-11-17: feature: MySQL's compressed protocol (compress=true)

- Kind: feature
- Commit: this push
- Found by: the MySQL driver row's symbol audit (decision 0655, task #260): go-sql-driver's EnableCompression
- Go reference: go-sql-driver/mysql v1.10.1 (compress.go compIO, connector.go, packets.go)
- Test: std/native/llrt/mysql_test.xo "a fake server: compress=true, ..." (a server speaking the compressed protocol after authentication; a long query sent zlib compressed, a short one and a ping stored; a long row read back); scripts/mysql-diff.sh's compress passes against MySQL 8.4
- Timing: none

With `compress=true` and a server that offers CLIENT_COMPRESS, packets travel in compressed packets after
authentication: a 7 byte header with its own sequence id, a payload of 150 bytes or more zlib compressed when that
makes it smaller, as go-sql-driver; the packets' own sequence ids go unchecked inside, as MySQL's clients.

## 2026-11-17: feature: MySQL's timeTruncate DSN parameter

- Kind: feature
- Commit: this push
- Found by: the MySQL driver row's symbol audit (decision 0655, task #260): go-sql-driver's TimeTruncate option
- Go reference: go-sql-driver/mysql v1.10.1 (dsn.go timeTruncate, utils.go appendDateTime)
- Test: std/native/llrt/mysql_test.xo "timeTruncate: ..." (Go 1.26's Time.Truncate results for 24 times and durations, a 7 minute one counting from year 1; the DSN parameter; the literal an interpolated statement sends)
- Timing: none

`timeTruncate=1s` (Go's duration syntax) truncates every `At` argument before it is sent, in the binary protocol,
in interpolated text and in copy_from's INSERTs, as go-sql-driver truncates a time.Time argument.

## 2026-11-17: fix: a Postgres column name that is not UTF-8 keeps its bytes

- Kind: fix
- Commit: this push
- Found by: `stdproven fuzz sql` (TestPgFuzz seed 3: 1 of 5000 cases differed from pgconn on arm64)
- Go reference: github.com/jackc/pgx/v5 pgproto3 (a RowDescription name and every other message string
  is the server's bytes as Go's string)
- Test: std/native/llrt/pgwire_test.xo "decode b_rowdesc: a column name that is not UTF-8 keeps its bytes
  with U+FFFD" (failed before: the name was empty)
- Shipped in: not yet released

A string in a backend message (a column name, an error or notice field, a parameter status) that is not
valid UTF-8 is read with each invalid byte as U+FFFD; it read as an empty string before.

## 2026-11-17: fix: a Postgres stream out of step is a Conn error, not rows

- Kind: fix
- Commit: this push
- Found by: task #219, `stdproven fuzz sql` (TestPgFuzz seed 2, N 5000: 5 cases differed from pgconn on arm64)
- Go reference: github.com/jackc/pgx/v5 pgproto3 Frontend.Receive ("unknown message type") and pgconn
  ResultReader (it ends a statement's rows only at CommandComplete, EmptyQueryResponse or ErrorResponse)
- Test: std/native/llrt/pgwire_test.xo "decode refuses an unknown message type", std/native/llrt/pg_test.xo
  "a fake server out of step" (both failed before: the message was skipped and the rows returned)
- Shipped in: not yet released

A backend message of a type pgproto3 does not know is refused ("malformed message: unknown message type:
B") and breaks the connection; it was skipped. A ReadyForQuery that ends a statement's rows with no
CommandComplete or error is refused the same way; the rows were returned as complete.

## 2026-11-17: fix: a Postgres text value that is not UTF-8 keeps its bytes

- Kind: fix
- Commit: this push
- Found by: task #219, `stdproven fuzz sql` (TestPgFuzz seed 2: 10 cases differed from pgconn on arm64)
- Go reference: github.com/jackc/pgx/v5 pgconn (a DataRow value is the server's bytes, text as Go's string)
- Test: std/native/llrt/pg_test.xo "a text value that is not UTF-8 keeps its valid bytes, U+FFFD for the
  rest" (failed before: every value was an empty Text)
- Shipped in: not yet released

A DataRow value that is not valid UTF-8 (a SQL_ASCII database, a bytea cast to text) is decoded with each
invalid byte as U+FFFD, then by its column type as before; the whole value read as an empty Text before.

## 2026-11-16: fix: Row.time reads SQLite's date and time text and Unix integers

- Kind: fix
- Commit: this push
- Found by: task #109, the std/sqlite audit against mattn/go-sqlite3 (its DATE, DATETIME and TIMESTAMP
  column reading)
- Go reference: github.com/mattn/go-sqlite3 v1.14.53 (MIT) SQLiteTimestampFormats and SQLiteRows.Next
- Test: std/native/sqlite_test.xo "Row.time reads SQLite's date and time text and a DATETIME column's
  Unix integer, as mattn does" (failed before: `2026-11-16 12:34:56` was a mismatch)
- Shipped in: not yet released

`Row.time` and `Row.time_opt` read text as `YYYY-MM-DD`, then a space or `T`, `HH:MM`, optional seconds and
fraction and an optional offset or `Z` (no offset is UTC), as mattn parses SQLite's `datetime()` and
`CURRENT_TIMESTAMP` text; only `YYYY-MM-DD` read before. An integer in a column declared DATE, DATETIME or
TIMESTAMP is Unix seconds, or milliseconds past 1e12.

## 2026-11-16: feature: named_args, derive SqlRow's encode half (decision 0682)

- Kind: feature
- Commit: this push
- Found by: task #123 (decision 0682, pgx's StructArgs; std half #124)
- Go reference: pgx v5.12.0 named_args.go (StructArgs), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_named_args (arm64 TestGoldenRun, llvm TestGolden, wasm TestSelfhostWasm, the Go backend TestGoldenGoParity): each type's SqlValue, a wire name, `-` left out, and a row inserted through `named` and decoded back equal to the value
- Shipped in: not yet released

`sql.named_args[T: SqlRow](v: T) -> Map[Str, SqlValue]`: each field but `-` under the column name `Row.decode` reads; Int `Integer`, Float `Real`, Str `Text`, Bool `Flag`, Time `At`, Bytes `Blob`, an Option `Null` or its value, List[Int] and List[Str] an `Array`. The compiler builds it per type (native/rtsql sql_encode, an SSA intrinsic; the Go backend's generated XoSqlRowEnc). Minimal for now: pgx's StrictStructArgs is `named(..., strict: true)`; #124 (Xo Lang 3) adds pgx parity tests and pg-diff runs.

## 2026-11-16: feature: Numeric implements Json (decision 0681)

- Kind: feature
- Commit: this push
- Found by: task #113 (pgx pgtype.Numeric.MarshalJSON and UnmarshalJSON); the lead's decision 2026-11-16
- Go reference: pgx v5.12.0 pgtype/numeric.go (MarshalJSON, UnmarshalJSON), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: std/native/sql_test.xo ("Numeric's JSON"): a 40 digit value with its scale, 1e+21, NaN and the infinities as null, null as None, a string refused; the same program on the Go backend and arm64 gave the same output
- Shipped in: not yet released

`derive Json(via: json.Number)`: finite values travel as bare numbers of any length with their scale. Differs from pgx: NaN, Infinity and -Infinity encode as null rather than strings (Xo's encode cannot fail, json.Number writes a non number as null), and decoding a string is json's `expected number` error.

## 2026-11-16: feature: Row.elements for typed arrays (decision 0679)

- Kind: feature
- Commit: this push
- Found by: task #113 (the pgtype ArrayOID rows)
- Go reference: pgx v5.12.0 pgtype/array.go (parseUntypedTextArray, one dimension) and ArrayCodec's element scans, Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (uuid, numeric, range and text arrays from text, a driver Array, empty, several dimensions, NULL, element mismatch; Go, arm64, LLVM); scripts/pg-diff.sh `TYPED arr:KIND` for uuid, numeric, date, time, interval, inet and cidr, int4 and int8 ranges, date and numeric ranges, and a composite, equal to pgx on postgres:17-alpine and postgres:14-alpine (110 statements)
- Shipped in: not yet released

`Row.elements(name)` gives an array's elements as one column Rows, read with any reader.

## 2026-11-16: feature: COPY TO STDOUT (decision 0679)

- Kind: feature (breaking for drivers written in Xo and exhaustive TraceOp matches)
- Commit: this push
- Found by: task #113
- Go reference: pgx v5.12.0 pgconn/pgconn.go (PgConn.CopyTo), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (the data in order, an error from out after one call, a server error, in a transaction, the in memory database's Driver error; Go, arm64, LLVM); scripts/pg-diff.sh `COPYTO` cases equal to pgconn on postgres:17-alpine and postgres:14-alpine (text with NULL and escapes, CSV with a header, no rows, rows before a division by zero, a missing table; 100 statements)
- Shipped in: not yet released

`Db.copy_to(q, out)` (and Conn, Tx) runs a COPY TO STDOUT and gives each CopyData to `out`. `DriverConn` gains `copy_to` and `TraceOp` gains `CopyTo`.

## 2026-11-16: feature: large objects (decision 0679)

- Kind: feature
- Commit: this push
- Found by: task #113
- Go reference: pgx v5.12.0 large_objects.go (LargeObjects.Create, Open, Unlink; LargeObject.Write, Read, Seek, Tell, Truncate, Close), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (the SQL each call sends, short write, over-long read, failed unlink; Go, arm64, LLVM); scripts/pg-diff.sh `LO` cases equal to pgx on postgres:17-alpine and postgres:14-alpine (95 statements)
- Shipped in: not yet released

`Tx.lo_*` creates, opens, writes, reads, seeks, truncates, closes and unlinks Postgres large objects through the server's lo_* functions, with pgx's chunking and checks.

## 2026-11-16: feature: numeric as sql.Numeric, numeric ranges (decision 0681)

- Kind: feature
- Commit: this push
- Found by: task #113 (#110's backlog: exact numeric)
- Go reference: pgx v5.12.0 pgtype/numeric.go (parseNumericString, parseScientificNumericString, numberTextBytes, encodeNumericText, toBigInt, Float64Value, Int64Value) and numeric_test.go, Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: std/native/sql_test.xo (pgx's ScanScientific precision and error cases, Float64Value, Int64Value, TestNumericCodec's text values as display round trips, to_rat; arm64 and LLVM); std/rt/sqlnumeric_test.go (the same on the Go backend); golden sql_pg_types; scripts/pg-diff.sh TYPED numeric, numrange, nummulti and a parameter case, equal to pgx's coefficient and exponent on postgres:17-alpine and postgres:14-alpine (93 statements)
- Shipped in: not yet released

`Row.numeric` reads a numeric column as `sql.Numeric` with pgx's coefficient and exponent, so the scale survives (`1.50` displays as `1.50`); `to_rat` is exact, `to_float` and `to_int` follow pgx's Float64Value and Int64Value. `sql.parse_numeric` also takes the `1e-3` form. Numeric ranges use `Range[Numeric]`.

## 2026-11-16: feature: composite and record columns (decision 0679)

- Kind: feature
- Commit: this push
- Found by: task #113 (#110's backlog: composite and record types)
- Go reference: pgx v5.12.0 pgtype/composite.go (CompositeTextScanner, CompositeTextBuilder, quoteCompositeFieldIfNeeded), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (go, arm64, LLVM: NULL and empty fields, doubled quotes, backslashes, a nested record, malformed text, the parameter's quoting); scripts/pg-diff.sh TYPED fields (a table row type, a nested record, NULL) and a parameter case, equal to pgx's CompositeTextScanner on postgres:17-alpine and postgres:14-alpine (88 statements)
- Shipped in: not yet released

`Row.fields` splits a composite or record column into its fields' texts as pgx's CompositeTextScanner does; `sql.parse_composite` does the same for a nested field, and `sql.composite` builds the text with pgx's quoting. pgx's binary composite scanner and builder are not planned (decision 0278's text results); `Conn.LoadType` is a later item.

## 2026-11-16: feature: ranges and multiranges (decision 0679)

- Kind: feature
- Commit: this push
- Found by: task #113 (#110's backlog: ranges and multiranges)
- Go reference: pgx v5.12.0 pgtype/range.go (parseUntypedTextRange, rangeParseValue, rangeParseQuotedValue, Range, BoundType) and pgtype/multirange.go (parseUntypedTextMultirange, parseRange, Multirange), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (go, arm64, LLVM: bounds, empty, quoted and escaped bounds, offsets, malformed text); scripts/pg-diff.sh TYPED intrange, daterange, timerange, intmulti, datemulti, timemulti cases and a parameter case, equal to pgx on postgres:17-alpine and postgres:14-alpine (85 statements)
- Shipped in: not yet released

`sql.Range[T]` and `sql.Edge[T]` read int4range, int8range, daterange, tsrange and tstzrange columns (`Row.range_int`, `range_date`, `range_time`) and their multiranges (`Row.multirange_*`, a `List[Range[T]]`), parsed as pgx parses the text form; `sql.range_*` and `sql.multirange_*` write them. An infinite bound is a Mismatch; numeric ranges wait for the numeric type.

## 2026-11-16: feature: named arguments, sql.named (decision 0679)

- Kind: feature
- Commit: this push
- Found by: task #113 (#110's backlog: named arguments)
- Go reference: pgx v5.12.0 named_args.go (NamedArgs, StrictNamedArgs, RewriteQuery and its lexer) and named_args_test.go, Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: std/native/sql_test.xo (pgx's TestNamedArgsRewriteQuery, TestNamedArgsDollarQuotedStrings and TestStrictNamedArgsRewriteQuery cases, arm64 and LLVM, plus a run on the memory driver); std/rt/sqlnamed_test.go (the same cases on the Go backend)
- Shipped in: not yet released

`sql.named(q, args, strict = false)` rewrites each `@name` to `$n` in first use order and returns the arguments in that order; quoted strings, quoted identifiers, dollar quoted strings and comments are skipped as pgx skips them. A missing name reads as NULL; with strict, a missing or unused argument is a Param error. pgx's invalid UTF-8 case has no Str to hold it.

## 2026-11-16: feature: infinite dates and timestamps, macaddr, hstore; xid, cid and xid8 as Integer (decision 0679)

- Kind: feature and behavior
- Commit: this push
- Found by: task #113 (#110's backlog: infinite dates, macaddr, hstore, the Uint32 and Uint64 rows)
- Go reference: pgx v5.11.0 pgtype (Date and Timestamptz InfinityModifier, MacaddrCodec into net.HardwareAddr, Hstore, Uint32Codec and Uint64Codec), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (go, arm64, LLVM); scripts/pg-diff.sh TYPED datebound, timebound, mac and hstore cases and the xid case, equal to pgx on postgres:17-alpine and postgres:14-alpine (78 statements)
- Shipped in: not yet released

`Row.date_bound` and `time_bound` read `infinity` and `-infinity` as `sql.Bound`; `Row.mac` reads macaddr and macaddr8 as their bytes; `Row.hstore` reads an hstore as `Map[Str, Str?]`. An `xid`, `cid` or `xid8` column is now `Integer` (pgx's Uint32 and Uint64), Text before; an `xid8` past Int's range stays Text.

## 2026-11-16: feature: typed readers for uuid, date, time, interval, inet and cidr (decision 0679)

- Kind: feature
- Commit: this push
- Found by: task #110's triage of the open pgtype rows (task #113, the owner's order: Postgres types first)
- Go reference: pgx v5.11.0 pgtype (UUID, Date, Time, Interval, InetCodec into netip.Prefix: their DecodeText), Copyright (c) 2013-2021 Jack Christensen, MIT License
- Test: golden sql_pg_types (go, arm64, LLVM: every case and the Mismatch ones through a driver returning Postgres text); scripts/pg-diff.sh TYPED cases against pgx on postgres:17-alpine and postgres:14-alpine (72 statements, no difference)
- Shipped in: not yet released

`Row.uuid`, `date`, `time_of_day`, `interval` and `prefix` (with `_opt`) parse a column's Postgres text into `uuid.Uuid`, `time.Date`, `time.ClockTime`, `sql.Interval` and `netip.Prefix`; `sql.uuid`, `date`, `time_of_day`, `interval` and `prefix` make the parameters. Before, these columns could only be read as `Row.str` text.

## 2026-11-15: feature: pool statistics and tracing; fix: a cancelled task lost a pool permit

- Kind: feature and fix
- Commit: this commit
- Found by: decision 0648 item 16 (the stdaudit gaps of pgx v5.12.0: no pool statistics, no tracing hooks; Go's DB.Stats); the permit loss was found by the new cancelled waiter test
- Go reference: Go 1.26 database/sql (DB.Stats, DBStats); pgx v5.12.0 (QueryTracer, BatchTracer, CopyFromTracer, PrepareTracer, ConnectTracer and their data structs; pgxpool's Pool.Stat, Stat, AcquireTracer, ReleaseTracer)
- Test: corpus sql (arm64, llvm, go); pg_test.xo on a fake server (arm64, llvm); nine mutants killed
- Shipped in: not yet released

`db.stats()` gives the pool's counts (`sql.PoolStats`: open, in use, idle, connecting, acquires and their time, waits and their time, cancelled waits, new connections, closes by max_idle and max_lifetime). `sql.open(..., on_trace: Some(h))` calls `h` with a `sql.TraceRecord` (op, query, args, rows_affected, err, start_ns, elapsed) as each Connect, Acquire, Release, Query, Exec, Prepare, BatchQuery, Batch and CopyFrom ends. A task cancelled while it gave a connection back to the pool lost the pool's permit (its `send` unwound), so later calls waited forever; the permit goes back with `try_send` now.

## 2026-11-15: feature (breaking for drivers): batches and pipelines

- Kind: feature
- Commit: this commit
- Found by: decision 0648 item 15 (std/sql batch S2; the stdaudit gaps of pgx v5.12.0: no batches or pipelining)
- Go reference: pgx v5.12.0 (Batch, Batch.Queue, QueuedQuery, Conn.SendBatch, BatchResults, pgxpool's Pool, Conn and Tx SendBatch; pgconn's Pipeline with SendQueryParams, Flush and Sync, CommandTag.RowsAffected)
- Test: corpus sql (arm64, llvm, go: the in memory Db's batches, atomic per batch, pipelines, Tx.batch with read only, a driver in Xo for in_tx and on_notice, a driver without batches); pg_test.xo (native and llvm, fake servers: pgx TestConnSendBatch's messages, pgconn's Pipeline with an error skipped to Sync and an error at Sync, windows with Flush and unsent queries after an error; four mutants killed); scripts/pg-diff.sh BATCH lines equal to pgconn's ExecBatch on PostgreSQL 17 and 14 and over TLS (20 cases: atomic rollback, errors inside later windows of 401 queries, a deferred constraint at the Sync, a failed transaction); mysql_test.xo (START TRANSACTION, COMMIT and ROLLBACK per batch); sqlite_test.xo
- Shipped in: not yet released

`db.batch([sql.BatchQuery{query: q, args: [...]}, ...])?` sends the queries at once on one connection and returns a `ResultSet` per query with its rows and `rows_affected()`; a batch is atomic outside a transaction (Postgres's implicit transaction, BEGIN and COMMIT on MySQL and SQLite, a copy of the tables on the in memory database). `db.pipeline([batch1, batch2])?` sends several batches at once, each atomic, with a result per batch. `Conn.batch`, `Conn.pipeline` and `Tx.batch` as well (spec/std.md 10.13). Postgres gets one round trip per 32 KiB window. A driver written in Xo must add `fn pipeline(self, batches: List[List[sql.BatchQuery]], in_tx: Bool) -> List[Result[List[sql.DriverResult], sql.SqlErr]] ! sql.SqlErr { Err(sql.SqlErr.Driver(msg: "no batches")) }` (or run each batch one query at a time, spec/std.md 10.7).

## 2026-11-15: feature (breaking for drivers): Db.conn, LISTEN/NOTIFY, notices, savepoints and DEFERRABLE

- Kind: feature
- Commit: this commit
- Found by: decision 0648 item 14 (std/sql batch S1; the stdaudit gaps of pgx v5.12.0 and database/sql: no connection held across calls, no LISTEN/NOTIFY, no notice handler, no savepoints, no DEFERRABLE)
- Go reference: Go 1.26 database/sql (DB.Conn, Conn, ErrConnDone); pgx v5.12.0 (pgxpool Acquire and Release, Conn.WaitForNotification, pgconn Notice and OnNotice, Tx.Begin's `savepoint sp_N`, `release savepoint`, `rollback to savepoint`, TxOptions.DeferrableMode)
- Test: corpus sql (arm64, llvm, go: a driver in Xo for Conn, savepoints, LISTEN/UNLISTEN quoting, notifications and on_notice; pgx tx_test.go TestTxNestedTransactionCommit and Rollback on a driver and the in memory Db; DEFERRABLE's SET TRANSACTION); pg_test.xo (native and llvm, fake servers: pgx TestListenNotify, TestListenNotifySelfNotification, pgconn TestConnOnNotice and TestConnWaitForNotificationTimeout)
- Shipped in: not yet released

`db.conn()?` holds one pool connection until `close()`, so session state (SET, temporary tables, LISTEN) stays across calls; `c.listen(channel)` and `c.wait_notification()` receive Postgres notifications (one read during an earlier call first; a cancelled wait leaves the connection usable); `open(..., on_notice: Some(f))` and `open_driver` give each server notice to `f`; `tx.begin()` is a savepoint; `begin(deferrable: true)` adds DEFERRABLE (spec/std.md 10.5, 10.7, 10.12). A closed Conn returns `Closed`. A driver written in Xo must add `fn wait_notification(self) -> sql.Notification ! sql.SqlErr { Err(sql.SqlErr.Driver(msg: "LISTEN/NOTIFY is Postgres only")) }` and `fn notices(self) -> List[sql.Notice] { [] }` to its connection.

## 2026-11-15: feature: Postgres CancelRequest on cancellation

- Kind: feature
- Commit: this commit
- Found by: decision 0278 item 7 (CancelRequest, listed as a later step in spec/std.md 10.8)
- Go reference: pgx v5.11.0 pgconn (PgConn.CancelRequest: a new connection, the CancelRequest packet, a wait for the server to close it)
- Test: pg_test.xo (native and llvm: a fake server that never answers, cancelled: a CancelRequest with BackendKeyData pid 77 and secret 1234 on a second connection)
- Shipped in: not yet released

A cancelled wait for a Postgres server now sends a CancelRequest on a second connection before dropping the connection, so the server stops the statement instead of running it to its end; the call still returns `Canceled` (spec/std.md 10.8).

## 2026-11-15: feature: MySQL KILL QUERY on cancellation, and the DSN timeouts

- Kind: feature
- Commit: this commit
- Found by: decision 0648 (item 10's later step; item 2's timeouts, accepted and not applied until now)
- Go reference: go-sql-driver/mysql v1.10.1 (Config.Timeout, ReadTimeout, WriteTimeout as the dial's and each packet's deadlines; a cancelled context closes the connection without KILL); MySQL's own client (KILL QUERY on interrupt)
- Test: mysql_test.xo (native and llvm: the DSN durations and a bad one; a fake server that never answers, cancelled: KILL QUERY 7 on a second connection, the handshake's id; readTimeout=50ms: `Conn` "i/o timeout", then a new connection works)
- Shipped in: not yet released

A cancelled wait for a MySQL server now also runs `KILL QUERY <id>` on a second connection, so the server stops the statement instead of running it to its end; the call still returns `Canceled` and drops the connection (spec/std.md 10.10). The DSN's `timeout` limits the dial, and `readTimeout` and `writeTimeout` each packet's read and write (`Conn` "i/o timeout"); a DSN that has them, ignored before, now has them applied, and one with a value that is not a Go duration is a `Param` error.

## 2026-11-15: feature (breaking for drivers): prepared statements and query_all

- Kind: feature
- Commit: this commit
- Found by: decision 0648 (stage D, items 6 and 7)
- Go reference: Go 1.26 database/sql (DB.Prepare, Tx.Prepare, Stmt per connection, Rows.NextResultSet); go-sql-driver/mysql v1.10.1 (mysqlStmt, NextResultSet skipping results without columns); pgx v5 (Prepare: Parse and Describe of a named statement)
- Test: golden sql_prepare (native, llvm, split, Go parity and wasip1: the in memory database, and a driver in Xo with and without server statements, per connection preparation, close on idle and returned connections, a Tx's statement ending with it, query_all over DriverRows.more); mysql_test.xo and pg_test.xo (fake servers: one prepare and an execute per run, a count mismatch refused before sending, close, a script's first set and every set)
- Shipped in: not yet released

`db.prepare(q)?` returns a `Stmt` to run with `query(args)`, `exec(args)` and the rest, and `db.query_all(script)?` returns each result set (spec/std.md 10.3, 10.7). A driver written in Xo must add `fn prepare(self, q: Str) -> sql.DriverStmt? ! sql.SqlErr { None }` to its connection (and rename a method of its own named `prepare`; std/sqlite's became `prepare_at`); to use server statements it returns a `DriverStmt`. Postgres's `query` of a `;` separated script gave the script's last result set and now gives the first, as pgx and go-sql-driver do. A closed `Stmt` returns `Closed` ("database is closed"): a new SqlErr variant would break exhaustive matches.

## 2026-11-15: feature: MySQL RSA authentication and sql.open's `server_pub_key`

- Kind: feature
- Commit: this commit
- Found by: decision 0648 (stage B)
- Go reference: go-sql-driver/mysql v1.10.1 (RegisterServerPubKey, serverPubKey; caching_sha2_password and sha256_password full authentication); Go 1.26 rsa.EncryptOAEP with SHA-1
- Test: mysqlauth_test.xo (an openssl key as SPKI and PKCS #1 PEM; the ciphertext equals Go's EncryptOAEP with the same seed, and openssl decrypts it); mysql_test.xo (a fake server with an in-test key decrypting the password: fetched, pinned, wrong key, serverPubKey without a key); golden sql_open_mysql_args (other drivers refuse a key, native, llvm, Go parity); scripts/mysql-diff.sh's five RSA passes over tls=false (caching_sha2 and a sha256_password user, key fetched and pinned), equal to go-sql-driver on 8.4 and 8.0
- Shipped in: not yet released

Full authentication over plain TCP encrypts the password under the server's RSA key: `sql.open(..., server_pub_key: pem)`, or the server's own with `allowPublicKeyRetrieval=true`. Differs from go-sql-driver on purpose: go-sql-driver always fetches the key, which a man in the middle can supply.

## 2026-11-15: feature: sql.open's `loc`, MySQL's zone

- Kind: feature
- Commit: this commit
- Found by: decision 0648 (stage B; the lead approved the argument)
- Go reference: go-sql-driver/mysql v1.10.1 Config.Loc (parseDateTime's time.Date, appendDateTime's t.In(Loc)); Go 1.26 time.Date for gaps and overlaps
- Test: golden sql_open_loc (native, llvm and Go backends: a zone other than UTC is refused for postgres and any other driver); mysql_test.xo (wall_in against Go's time.Date vectors for New York and Berlin gaps and overlaps, binds in a zone, a DSN loc that names another zone refused); scripts/mysql-diff.sh's two loc=America/New_York passes, equal to go-sql-driver on 8.4 and 8.0
- Shipped in: not yet released

`sql.open(..., loc: time.zone("America/New_York")?)` reads MySQL's DATE, DATETIME and TIMESTAMP as wall times in that zone and writes `At` arguments as its wall clock; the DSN's `loc` must name the same zone. A value, not a DSN lookup: a run time `time.zone(name)` embeds the 398 KB zone database in every std/sql program (measured: 5,666,225 bytes with no zone, 5,715,409 with one constant zone, 6,112,129 with a run time lookup). Every other driver refuses a zone other than UTC.

## 2026-11-15: feature: the MySQL driver (stage A, and stage B's prepared statements)

- Kind: feature
- Commit: this commit
- Found by: decision 0648
- Go reference: github.com/go-sql-driver/mysql v1.10.1 (its DSN, behaviour and error text; the code is written from MySQL's protocol documentation, not from go-sql-driver's, decision 0648 item 11)
- Test: std/native/llrt/mysqlwire_test.xo, mysqlauth_test.xo and mysql_test.xo (packets, scrambles against Python hashlib vectors, DSNs, values, escaping, errors, and fake servers for each auth path; native and llvm); scripts/mysql-diff.sh (go-sql-driver against the Xo driver on mysql:8.4 and mysql:8.0: 182 statements over verified TLS, interpolated, prepared over the binary protocol, prepared with parseTime and clientFoundRows, with multiStatements, and 10 tls mode outcomes, equal)
- Shipped in: not yet released

`sql.open(net, "mysql", dsn)` opens MySQL (spec/std.md 10.10). Two choices differ from go-sql-driver on purpose: `tls` defaults to `true` (verified), and an error in a later result set of a multi statement query is the query's error. A zero date reads as `Text` with `parseTime=true` (go-sql-driver gives Go's zero time, which is outside `Time`'s range).

## 2026-11-12: behavior (breaking): `sql "-"` or `as "-"` leaves a field out of derive SqlRow

- Kind: behavior
- Commit: this commit
- Found by: decision 0622
- Go reference: none (database/sql has no struct scanning; the rule follows encoding/json's `-`)
- Test: golden derive_skip
- Shipped in: not yet released

A `derive SqlRow` field whose sql (else shared) wire string is exactly `-` has no column: a row read fills its default, else its zero, and its type need not be a column type. It was the column `-`; write `as "-,"` for that column.

## 2026-11-11: feature: Rows.column_types and Row.column_types, Go's ColumnTypes

- Kind: feature
- Commit: this push
- Found by: the std audit of 2026-11-11 (gap 25), decision 0609
- Go reference: database/sql ColumnType; pgx v5 stdlib Rows.ColumnType* (v5.12.0's type map); mattn/go-sqlite3 ColumnTypeDatabaseTypeName
- Test: scripts/pg-diff.sh prints each SELECT's types from pgx stdlib's rules and from std/sql (postgres:17, 46 statements, equal); golden sql_column_types (memory database: arm64, llvm, Go parity); pg_test.xo (OIDs and modifiers); sqlite_test.xo (declared types)
- Timing: none (a table lookup per column when a result's description arrives)
- Shipped in: not yet released

ColumnType (name, database_type, length, precision, scale, nullable, kind) from a new defaulted DriverRows.column_types, so existing drivers still compile and give ColumnType{name} per column. Postgres, sqlite and the in memory database fill it on both backends; spec/std.md (std/sql).

## 2026-11-11: docs: the header says what the module is for

- Kind: docs
- Commit: this commit
- Found by: pkg.xolang.org and xolang.dev showed `xo doc std`'s summary of std/sql as a spec reference or a note about the file (the Xo Lead, 2026-11-11)
- Go reference: none
- Test: cmd/xo TestDocStdSummaries
- Shipped in: not yet released

The header comment of std/sql.xo opens with a sentence that says what the module is for, which `xo doc std` lists as its summary. No declaration changed.

## 2026-11-06: perf: the memory driver builds a statement's row environment once

- Kind: perf
- Commit: this push
- Found by: the sat64 profile of stability/notes on the sql store (2026-11-06: dropping the `Table?` of the per row EvalEnv was 4.2% of CPU)
- Go reference: none (database/sql has no engine)
- Test: std/native/sql_test.xo (10 tests), the sql goldens (native_sql, native_sql_index, sql_conv, sql_driver, sql_json_tagged, sql_tx_driver_err, sql_values, sql_wire_names)
- Timing: host 1 (linux/arm64), 2026-11-06, stability/notes harness load sat64, 3 rounds, against its parent (the CREATE INDEX change): xo 36.2 cpu us/req (36.2 to 36.7) against 38.3 (37.4 to 39.0), better; 54.1k req/s (53.9k to 55.1k) against 50.3k (50.1k to 52.1k)
- Shipped in: not yet released

A SELECT's WHERE and ORDER BY, the select list, and an UPDATE's or DELETE's WHERE evaluate every row in one environment that holds the table, instead of wrapping the table anew for each row, which retained and released it per row. Results and errors are unchanged.

## 2026-11-06: feature: the memory driver takes CREATE INDEX and DROP INDEX

- Kind: feature, perf
- Commit: this push
- Found by: the sat64 profile of stability/notes on the sql store (2026-11-06: mem_select 23% of CPU, GET /notes' `WHERE owner = $1` scanned every note under the Db lock; owner is not UNIQUE, so decision 0528's index did not apply)
- Go reference: none (database/sql has no engine; PostgreSQL's CREATE INDEX syntax, SQLite's non unique index as the model)
- Test: std/native/sql_test.xo (an index's rows and order against a scan through inserts, updates to and from NULL, deletes and compaction; IF NOT EXISTS, unnamed, DROP INDEX and each error); golden native_sql_index (the same texts on the Go backend)
- Timing: host 1 (linux/arm64), 2026-11-06, against the parent f04a8b4ca. stability/notes harness load sat64, 3 rounds: xo 38.3 cpu us/req (37.4 to 39.0) against 36.6 (36.2 to 37.8), ranges overlap; 50.3k req/s against 31.8k (29.5k to 50.9k, a noisy parent). bench/perf/sqlmem none 200000 (the insert path, with the UNIQUE index kept apart from the CREATE INDEX lists and an ASCII scan of names in lex): wall 1.000 (0.985 to 1.011, n=5). bench/perf/sqlmem owner_idx against owner (20,000 rows, 100 owners): 275 against 4358 ms median, 15.8x (bench/results/sqlmem-create-index-2026-11-06.md)
- Shipped in: not yet released

`CREATE INDEX [IF NOT EXISTS] [name] ON table (column)` gives one column an equality index; a `WHERE column = value` (or an AND with one) on an INT or TEXT column then visits only the rows holding the value, in the scan's order, and gives the scan's rows and errors. A UNIQUE column's one row index is still preferred. Unnamed, the index is `table_column_idx`, as in PostgreSQL. `DROP INDEX [IF EXISTS] name` removes it. `CREATE UNIQUE INDEX` and an index on several columns are refused with a syntax error. The Go backend's driver accepts the same statements with the same errors and scans. A value held by more than a quarter of the rows is scanned instead. stability/notes does not index `notes.owner`: its load has one owner, so the index selects every row (harness load sat64 on host 1, 2026-11-06: 36.8k against 44.6k req/s without it, peak RSS 43 against 31 MB).

## 2026-11-06: feature: drivers carry their effects (Driver[fx], Db[fx])

- Kind: feature (API change)
- Commit: this push
- Found by: decision 0534's condition that std/sqlite perform fs, not net.dial
- Go reference: none (database/sql has no effects; its drivers open files freely)
- Test: std/native/sqlite_test.xo (a Driver[fs] through open_driver), std/native/sql_test.xo, golden native_sqlite and sql_driver
- Timing: none (types only; no code path changed)
- Shipped in: not yet released
- Migration: `sql.Db` without an argument still checks as an implicit effect variable; a function that captures a Db in a closure whose type fixes its effects (a handler returned as `fn(...) uses net.dial`) writes `sql.Db[()]` for Postgres and the in memory driver, and so do the functions that pass that Db along (stability/notes and examples/notes-service: 3 signatures each, auth and the two on the path from the Db's creation to it). A driver written in Xo declares `Driver[fx]` and its methods `uses (net.dial, fx)`.

## 2026-11-05: perf: the memory driver looks up UNIQUE columns by index and writes in place

- Kind: perf
- Commit: this push
- Found by: harness load of stability/notes against its Go twin (bench/results/stability-load-2026-11-05.md; note 2026-11-06: the Go twin's GET /notes walked every id issued so far under its lock (O(creates) per list) before 472c82653, so Go relative rows measured before it are inflated (gotchas/twin-cost-grows-with-history.md; rerun in stability-load-2026-11-05.md's 2026-11-06 addendum); the 1.47x below is one of those rows: xo's p50 at 4000/s 1.47x Go's, std/sql about 25% of the CPU profile: full scans and a copy of the table per write under the Db lock)
- Go reference: none (database/sql has no engine; SQLite's rowid and unique indexes are the model)
- Test: std/native/sql_test.xo (8 tests: key lookups on 10,000 rows against the scan's rows, UNIQUE on insert and update, failing statements change nothing, insertion order across compaction, a WHERE the index cannot answer, a transaction's snapshot, CREATE and DROP with trailing text, writes on a growing table); the sql goldens
- Timing: bench/perf/sqlmem (bench/results/sqlmem-0528-2026-11-06.md)
- Shipped in: not yet released

Decision 0528. Each UNIQUE INT or TEXT column (SERIAL columns included) has an equality index, so a WHERE of `col = value` (or an AND with one) on it visits one row and the UNIQUE check is one lookup; other WHEREs scan as before and give the same rows and errors. A write checks everything first and then changes the table in place instead of copying it; a DELETE leaves empty slots, compacted when they pass half the table. A CREATE or DROP with text after the statement still fails and changes nothing.

## 2026-11-05: perf: PostgreSQL COPY batches in a 64 KiB block, not a 128 KiB one

- Kind: perf
- Commit: this push
- Found by: decision 0506 (bench/results/size-class-waste-2026-11-04.md: a Bytes of n bytes takes n + 24 of a block, so a power of two buffer fell into the class twice its size)
- Go reference: none (Go's size classes are about four per doubling, so its 16 and 32 KiB buffers waste about 1%)
- Test: none of its own (a capacity and a send threshold: 65,504 and 64,480 bytes)
- Timing: none (memory: half the block per COPY batch)
- Shipped in: not yet released

A COPY FROM batch is built in a 65,504 byte builder (the 64 KiB class) and sent at 64,480 bytes, so a row of up to 1 KiB more still fits; 65,536 + 1,024 took the 128 KiB class.

## 2026-11-04: perf: the connection URL parser checks a character without slicing

- Kind: perf
- Commit: this push
- Found by: cmd/xo TestVetCostStd on cb9df459a (XO0913 at pgwire.xo:594: `p[0..1] is ":" | "/" | "?" | ","` made a one character Str slice in the host loop only to compare it)
- Go reference: none (pgconn's ParseConfig reads the same characters)
- Test: go test ./cmd/xo -run TestVetCostStd; the pgwire URL tests (std/native/pgwire_test.xo)
- Shipped in: not yet released

The check after a bracketed IPv6 host is four `starts_with` calls now.


## 2026-11-04: fix: pg copy_from stops calling rows once the server refuses the COPY

- Kind: fix
- Commit: this push
- Found by: the owner's v0.38.1 evaluation: after a refusal the callback kept running for all 100k rows, and never returned with an endless source
- Go reference: pgx CopyFrom (reads the server's messages while it sends)
- Test: llrt/pg_test.xo "copy_from stops calling rows once the server refuses the COPY" (arm64, LLVM)
- Shipped in: not yet released

The Postgres driver reads the server's messages in a task while the rows are sent. An error the server raises mid COPY (a bad row, a constraint) stops the calls to `rows`; the driver sends CopyDone, collects the server's answer and returns its error. An error from `rows` still sends CopyFail and wins.

## 2026-11-03: feature: copy_from (COPY FROM STDIN) and quote_ident

- Kind: feature (a new required method on DriverConn: breaking for driver authors)
- Commit: this commit
- Found by: the 2026-10-30 backend survey (rank 9): bulk loads were an `exec` per row
- Go reference: pgx Conn.CopyFrom (text format)
- Decision: 0479 (Accepted, owner, 2026-11-03)
- Test: the sql corpus (arm64, LLVM, Go backend); against Postgres 17: special characters (tab, newline, backslash, CR, NULL, bytea, arrays, jsonb) read back exactly, an error from `rows` rolls the COPY back and leaves the connection usable, scripts/pg-diff.sh
- Timing: Mac, Postgres 17 in Docker: 100,000 rows 0.15 s and 1,000,000 rows 3.4 s at 3.8 MB max RSS; the pgx CopyFrom twin and the `exec` per row and multi-VALUES rows on host 1 follow

`Db.copy_from` and `Tx.copy_from` take a row callback, so the rows are never all in memory; the Postgres driver sends them as CopyData messages of about 64 KiB. `DriverConn` gains `copy_from`: a driver without COPY returns `Driver`. `sql.quote_ident` quotes an identifier.

## 2026-11-03: feature: Rows, a row cursor (Db.rows, Tx.rows, next, next_as, close, each)

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 backend survey (rank 9): `Db.query` read every row before it returned, where Go's database/sql streams
- Go reference: database/sql Rows (Next, Scan, Close), pgx
- Decision: 0479 (Accepted, owner, 2026-11-03)
- Test: the sql corpus (arm64, LLVM, Go backend), scripts/pg-diff.sh (45 statements through the new query path), Mac memory run below
- Timing: Mac, Postgres 17 in Docker, 1,000,000 rows of about 100 bytes: `query` max RSS 320 MB, `rows` 3.9 MB (100,000 rows: 34 MB and 3.8 MB); wall time and the Go (pgx) twin row follow on host 1

`Db.rows` and `Tx.rows` return a `Rows` read with `next` or `next_as[T]`, closed with `close`, or walked with `Db.each`. The Postgres driver reads DataRows off the socket as `next` asks; a driver may return a few rows and a `DriverCursor` for the rest (`DriverRows.cursor`, default None, so existing drivers are unchanged), and `query` reads the cursor to the end. The in memory database and the Go backend read the result whole.

## 2026-11-03: feature: begin takes an isolation level and read_only (Go's TxOptions)

- Kind: feature
- Commit: this commit
- Found by: the backend survey of 2026-10-30, rank 13 (std-coverage.md: ledger)
- Go reference: database/sql DB.BeginTx with sql.TxOptions; pgx's stdlib begin modes
- Test: internal/stdtest corpus sql (a recording driver sees SET TRANSACTION per level and read_only, a refused mode rolls back and frees the connection; the in memory Db refuses writes with 25006), native and Go backends
- Shipped in: not yet released

`db.begin(isolation: sql.Isolation.Serializable, read_only: true)`; both
default to what `begin()` did. A driver gets `SET TRANSACTION ISOLATION
LEVEL ..., READ ONLY` right after BEGIN (the DriverConn interface is
unchanged); the in memory Db is serializable at every level and refuses a
write in a read only transaction with Postgres's 25006.

## 2026-10-23: behavior: SqlErr prints plain messages (decision 0358)

- Kind: behavior
- Commit: this commit
- Found by: the Intel field report on 0.26.0 (error texts nested Debug output)
- Go reference: database/sql and pgconn error texts
- Test: goldens sql_driver, sql_values, sql_tx_driver_err, sql_wire_names, native_sql, net_only, std_error_display (arm64, LLVM, Go parity), gen sql_tx, sql_decode, sql_wire_names

`Display` of `SqlErr` (`${e}`, an uncaught error's report) printed the
Debug form, `Conn(msg: "Io(msg: \"tls: ...\")")`. It prints a plain
sentence now: `syntax error: MSG`, MSG for `Constraint`, `Param` and
`Driver`, `no such table: NAME`, `no rows in result set`, `no such column:
NAME`, `column COL: MSG`, `connection: MSG`, `MSG (SQLSTATE CODE)` for
`Server`, `transaction already committed or rolled back`, `database is
closed`, `canceled`. A TLS or network failure under the Postgres driver
reads `connection: tls: handshake failure`, one level. `Debug` and value
comparison are unchanged.

## 2026-10-23: fix: the Postgres driver's denied dial reads as std.md 10.9 says

- Kind: fix
- Commit: this commit
- Found by: the Intel field report on 0.26.0 (Net.only text)
- Go reference: none (the driver dials through Net)
- Test: std/native/llrt/pg_test.xo "an attenuated Net"

`sql.open` over `os.net.only(...)` with an address outside the list
answered `Conn("Denied(addr: db.test:5432)")`; it is now
`Conn("dial db.test:5432: denied by Net.only")`, the text 10.9 gives.

## 2026-10-23: fix: Postgres numeric, json and date columns read as the spec says; a wrong parameter count is Param

- Kind: fix
- Commit: this commit
- Found by: the Intel field report on 0.26.0 (b10, b11)
- Go reference: pgx's Rows.Values and pgconn's PgError (08P01)
- Test: internal/llvm/testdata/golden/sql_conv (arm64, LLVM, Go parity), pg_test "server errors: a wrong parameter count"

`row.float` and `float_opt` read a Text that parses as a Float (a
`numeric` column), `row.str` and `str_opt` read `JsonText` (json and
jsonb), and `row.time` and `time_opt` read a date's Text (`2026-10-20`) as
its midnight in UTC, as 10.9 promises; each returned `Mismatch` before, on
the native backends and on the Go backend. A Postgres statement given the
wrong number of arguments answered `Conn("bind message supplies ...")`,
which reads like a lost connection: the server's 08P01 bind error is now
`Param("statement has N placeholders but M arguments were given")`, the
text the in memory driver gives, `42P02` (no parameter $1, a statement with
placeholders and no arguments) is `Param`, and any other 08P01 is `Server`
(`Conn` stays for the connection exceptions that lose the connection).

## 2026-10-21: fix: a driver transaction stays done when its commit or rollback fails

- Kind: fix
- Commit: 26fb491f
- Found by: Xo Lang 3's Mutex.with rule (core 5.4: an Err out of the closure undoes its writes)
- Go reference: database/sql Tx.Commit and Rollback (done set before the driver call)
- Test: internal/llvm/testdata/golden/sql_tx_driver_err

`Tx.commit` and `rollback` of a driver's transaction set `done` and called
the driver inside the `Mutex.with` closure, so a driver error undid `done`
while the connection was already back in the pool: a second commit ran the
driver on a pooled connection (the test program deadlocked there). They now
mark `done` in a section of its own and call the driver after it, so the
transaction stays done, the connection is given back once, and a second
commit or rollback reports TxDone (or Ok for rollback) without touching it.

## 2026-10-20: feature: Postgres over TLS

- Kind: feature
- Commit: c6acafc2
- Found by: survey
- Go reference: github.com/jackc/pgx/v5 pgconn (configTLS, SSLRequest)
- Test: scripts/pg-diff.sh (PostgreSQL 17 with ssl=on: 45 statements over verify-full and 9 sslmode outcomes, the same as pgx); std/native/llrt/pg_test.xo

The driver sends SSLRequest and upgrades the connection with std/tls's
`tls.client` (decision 0281) for `prefer`, `require`, `verify-ca`, and
`verify-full` (the default), and tries TLS after a refused plain
connection for `allow`; `require` with `roots` checks the chain, as libpq.

## 2026-10-20: feature: Row.value

- Kind: feature
- Commit: 0b8d412f
- Found by: test
- Go reference: github.com/jackc/pgx/v5 Rows.Values
- Test: scripts/pg-diff.sh (each row printed through value)

`row.value(name)` is a column's SqlValue as the driver read it, on every
backend. The Postgres differential test needed it: a native Row's Debug
text is `<row>`, as for every opaque std type.

## 2026-10-20: feature: a Postgres driver written in Xo

- Kind: port
- Commit: 944a4fee
- Found by: survey
- Go reference: github.com/jackc/pgx/v5 v5.11.0 pgproto3 and pgconn (outside Go's std)
- Test: std/native/llrt/pgwire_test.xo (pgx's message vectors and connection string corpora, RFC 7677); std/native/llrt/pg_test.xo (fake servers on FakeNet, decision 0292; was golden pg_fake); scripts/pg-diff.sh against PostgreSQL 17 and 14 in Docker, the same output as pgx

`sql.open(net, "postgres", dsn)` opens PostgreSQL natively: protocol 3,
SCRAM-SHA-256, MD5, and cleartext authentication, keyword and URL
connection strings, simple and extended queries, and text results decoded
by type. TLS (`sslmode` `require` and stronger) waits for decision 0281.

## 2026-10-20: feature: drivers written in Xo, opened with open_driver

- Kind: feature
- Commit: 17d32a65
- Found by: survey
- Go reference: none
- Test: internal/llvm/testdata/golden/sql_driver

A driver implements `sql.Driver` and `sql.DriverConn` in Xo and is opened
with `sql.open_driver(net, driver, dsn)`, which gives it std/sql's pool
(`max_open`, `max_idle`, `max_lifetime`), transactions on one connection,
and cancellation.

## 2026-10-20: feature: bytes, JSON, and array values, and SQLSTATE codes

- Kind: feature
- Commit: a7566d52
- Found by: survey
- Go reference: none
- Test: internal/llvm/testdata/golden/sql_values; internal/llvm/testdata/golden/native_sql

`SqlValue` gains `Blob`, `JsonText`, and `Array` (with `sql.bytes`,
`sql.json`, `sql.array`, and the Row accessors `bytes`, `json`, `ints`,
`strs`, `items`), `derive SqlRow` reads `Bytes` and list fields, and the in
memory driver has `BYTEA`, `JSON`, and `TYPE[]` columns.

## 2026-10-20: behavior: Constraint carries the SQLSTATE and the constraint's name

- Kind: behavior
- Commit: a7566d52
- Found by: survey
- Go reference: none
- Test: internal/llvm/testdata/golden/native_sql; internal/gen/testdata/golden/sql_tx

`SqlErr.Constraint(msg)` is now `Constraint(msg, code, name)` (unique
`23505`, not null `23502`, a value of another type `42804`), and the new
`Server(code, msg)` carries other server errors. A pattern
`Constraint(m)` becomes `Constraint(m, _, _)`.

## 2026-11-07: perf: ORDER BY skips rows already in order and sorts with two buffers

- Kind: perf
- Commit: this commit
- Found by: the Xo-vs-Go survey (bench/results/xo-vs-go-survey-2026-11-07.md, sqlrow/scan 1.40x Go; host 1 profile: the memory driver's sort_idx 38% cumulative)
- Go reference: none (database/sql has no engine; the twin's stub driver serves rows in order); sort.Stable's contract
- Test: the sql corpus on go, arm64 and llvm; the sql goldens on arm64, LLVM and Go parity; xo test --std-module=native/sql; a probe of 8 ORDER BY queries over 777 shuffled rows (several keys, DESC, NULLs, ties, WHERE, LIMIT and OFFSET) identical to main's and the Go backend's
- Timing: bench/perf/sqlrow scan on linux/arm64 host 1, --ab against main (7 rounds, n=6): 0.574 (0.568 to 0.585; 81.0 to 46.5 ms; the survey's Go 60.8 ms), max RSS 0.949; the same bench ordered by `n DESC, id DESC` (every query sorts): 0.895 (0.876 to 0.918, n=7)

The memory driver's ORDER BY checks whether the rows are already in key order (n - 1 compares) and keeps
them as they are when they are, since a stable sort would not move any; otherwise its merge sort runs bottom
up between two index buffers, where the recursive form sliced the index list and built a new one per call.
Results unchanged.

## 2026-11-15: fix: MySQL text values convert as go-sql-driver's, and Row.values

- Kind: fix (and a feature: `Row.values`)
- Commit: this commit
- Found by: internal/stdtest TestMysqlFuzz (new): 300 generated result sets over a fake server, 55 differed from go-sql-driver v1.10.1
- Go reference: go-sql-driver/mysql v1.10.1 textRows.readRow (strconv.ParseInt, ParseUint for BIGINT UNSIGNED, ParseFloat 32 and 64) and parseDateTime; database/sql Rows.Scan into []any
- Test: native/llrt/mysql's "text values convert as go-sql-driver's" on arm64 and llvm (fails before: the conversions returned Text); the sql corpus's Row.values test on go, arm64 and llvm; TestMysqlFuzz with 3000 cases on arm64 and llvm

A text-protocol integer, FLOAT or DOUBLE whose text did not parse came back as a Text value; go-sql-driver fails
the query with strconv's error, and now Xo does too (`SqlErr.Driver(msg)`, read after the rest of the rows so the
connection stays usable). A FLOAT is a float32 as go-sql-driver reads it, a DATETIME with parseTime follows
parseDateTime (fixed places, digits, then time.Date's normalization), and bytes after a row's last value are not
read. Where go-sql-driver ends the rows early at a length past the packet, or panics on a malformed column
definition, Xo refuses with an error (counted by the fuzz test, not a difference).

`Row.values()` returns the values in column order; `value(name)` and the other accessors read the first of two
columns with one name, so `SELECT a.id, b.id` needs it.

## 2026-11-15: fix: the pool drops an idle MySQL connection the server closed

- Kind: fix
- Commit: this commit
- Found by: internal/stdtest TestMysqlFuzz: with one pool for every case, each case after one where the fake server closed its connection failed in Xo and passed in go-sql-driver
- Go reference: go-sql-driver/mysql v1.10.1 conncheck.go (a non-blocking read of the idle socket before reuse, ErrBadConn when it finds bytes or the end) and database/sql's retry of ErrBadConn on another connection
- Test: native/llrt/mysql's "a fake server: an idle connection the server closed is not reused" on arm64 and llvm (fails before: `Conn(msg: "write tcp: connection reset by peer")`)

`Pool.take` asks an idle connection's `is_broken` before it reuses it, and the MySQL driver's `is_broken` now
also checks that nothing waits on its socket (a MSG_PEEK recv that would block; the test world's pipe and wasm's
non-blocking read alike). Postgres is unchanged: a server may send notices and notifications to an idle connection.

## 2026-11-15: break: std/sql's callback types perform sync (decision 0662)

- Kind: breaking (typing only)
- Commit: this commit
- Found by: the sql corpus on main after decision 0662 landed (XO0701: closures that capture an Atomic or a Mutex passed to `each`, `copy_from`, `on_notice` and `on_trace`)
- Go reference: none (Go's callbacks have no effects)
- Test: the sql corpus on go, arm64 and llvm

`each`'s row function, `copy_from`'s row source, and `open` and `open_driver`'s `on_notice` and `on_trace` take
`uses sync` function types, as decision 0662 has std callbacks that share state on purpose say so. A pure
function still passes; a closure that counts rows in an Atomic or collects notices in a Mutex now does too.

## 2026-11-15: fix: MySQL refuses bytes after a text row's last value again

- Kind: fix
- Commit: this commit
- Found by: reading go-sql-driver master while reporting TestMysqlFuzz's findings upstream (the lead: follow master, the safer behavior and their next release)
- Go reference: go-sql-driver/mysql master 96884ae (#1816, 2026-10-06; in no release yet): textRows.readRow returns ErrMalformPkt when bytes follow the last value
- Test: native/llrt/mysqlwire's "column definitions and text rows" and native/llrt/mysql's "text values convert as go-sql-driver's" on arm64 and llvm; TestMysqlFuzz (its reference, v1.10.1, takes such rows; Xo's refusal there is counted as a changed case Xo refuses)

The 2026-11-15 parity change made Xo ignore them as v1.10.1 does; they are a malformed row again, a `Conn`
error that drops the connection.

## 2026-11-18: fix: a Postgres ParameterDescription's types come from its length

- Kind: fix
- Commit: this commit
- Found by: TestPgFuzz seed 38 case 2618 (task #90, linux/arm64 host 2)
- Go reference: pgx v5 pgproto3 ParameterDescription.Decode skips the 2 byte count (wrong past 65535 parameters) and reads the rest of the body as 4 byte OIDs
- Test: native/llrt/pgwire's "decode takes a ParameterDescription's OIDs from its length, as pgproto3" on arm64; internal/stdtest TestPgSelectNoColumns

Xo read as many OIDs as the count said, so a count past the body was a malformed message and a short one
left bytes unread. The fuzz case itself (a SELECT answered with a ParameterDescription and no
RowDescription) is a result of no columns in both clients now: the reference printed "affected 0" and the
Xo client an empty types line, so scripts/pgdiff's reference prints a SELECT's columns even when there are none.

## 2026-11-18: fix: Postgres reads message counts and column numbers unsigned

- Kind: fix
- Commit: this commit
- Found by: TestPgFuzz seed 37 case 3906 (task #90, linux/arm64 host 2)
- Go reference: pgx v5 pgproto3 RowDescription.Decode, DataRow.Decode and ParameterDescription.Decode read the count with binary.BigEndian.Uint16, and FieldDescription.TableAttributeNumber is a uint16
- Test: native/llrt/pgwire's "decode reads counts and a column number unsigned, as pgproto3's Uint16" on arm64; TestPgFuzz seed 37

Xo read them as signed int16: a RowDescription of 0x8001 fields was a description of no columns, and a
column number of 32768 or more was negative. Such a count now reads past the message and is a malformed
message error, as pgconn's.

## 2026-11-18: fix: Postgres refuses a NoticeResponse or ErrorResponse cut before its last zero

- Kind: fix
- Commit: this commit
- Found by: TestPgFuzz seed 15 case 4133 (task #90, linux/arm64 host 3)
- Go reference: pgx v5 pgproto3 ErrorResponse.Decode (NoticeResponse shares it) reads field codes until a zero byte and returns io.EOF when the body ends first
- Test: native/llrt/pgwire's "decode refuses a NoticeResponse or ErrorResponse without the zero ending its fields" on arm64; TestPgFuzz seed 15

Xo took the end of the body as the end of the fields and kept the notice; such a message is now a malformed
message error, as pgconn's.

## 2026-11-18: fix: MySQL reads an ENUM or SET in the binary character set as Text

- Kind: fix
- Commit: this commit
- Found by: TestMysqlFuzz seed 42 case 2920 (task #90, linux/arm64 host 3)
- Go reference: go-sql-driver v1.10.1 fields.go scanType and typeDatabaseName (MPL-2.0): ENUM and SET (and a CHAR with the ENUM or SET flag) scan as strings whatever the column's character set
- Test: native/llrt/mysql's "text values convert as go-sql-driver's" on arm64; TestMysqlFuzz seed 42

Xo gave a `Blob` for an ENUM or SET column whose character set is binary (63), against spec/std.md 10.9's
table and the column's `ENUM` or `SET` type name; it is now `Text`.

## 2026-12-01: fix: Row.time reads SQLite text as Go's time.Parse reads mattn's layouts

- Kind: fix
- Commit: this commit
- Found by: task #115's sqlite fuzz (branch sqlitefz, an unpublished commit, unlanded until task #964): a DATE, DATETIME or TIMESTAMP column's text read back by `Row.time` against mattn/go-sqlite3's Next
- Go reference: mattn/go-sqlite3 v1.14 rows.Next (text is the first of SQLiteTimestampFormats that time.ParseInLocation reads, one `Z` trimmed)
- Test: native/sqlite_test.xo "Row.time reads text as Go's time.Parse reads mattn's layouts (task #115's sqlite fuzz, landed by #964)", failing before ("column d: expected a time, found text")
- Shipped in: not yet released

Text Go reads that the hand rules refused now reads as Go does: a one digit hour, a run of spaces before
it, a fraction after `,` and past 9 digits (the first 9 kept), an offset to `+24:60` (32 of 3000 fuzz
cases on 2026-11-16, each one Go reads and the hand rules refused). A day past its month's end, and text
past a Time's range, is still Mismatch. (The integer half of that branch, a value past a Time's range,
landed with task #867 in b9d5b90ad2.)
