# std/migrate changes

## 2026-12-08: test: TestFindMissingMigrations as a row, 12 tests cited (task #1771)

- Kind: test
- Commit: this commit
- Found by: task #1771 (gotestparity: 7 of 20 named, 13 missing)
- Go reference: pressly/goose v3.27.3 up_test.go TestFindMissingMigrations; the expose-only tests (sortAndConnectMigrations, collectMigrationsFS, versionFilter), the Provider family, and the Go-file registry/panic/unwrap tests
- Test: std/migrate_test.xo's "versions below the newest applied are missing" row (up_versions gives MigrateErr.Missing([2,6], newest 7)); the // go: block at the end of the file with 12 reasons; gotestparity reports 20 of 20 named
- Shipped in: not yet released

## 2026-12-05: the corpus fuzz retired: the Go reference property covers it (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the corpus fuzz harness retired)
- Go reference: pressly/goose v3.27.3's sqlparser (internal/goref/migrate), unchanged
- Test: std/migrate_test.xo's #1441 properties, unchanged
- Timing: none
- Shipped in: not yet released

They already draw the corpus generator's files and line level changes. TestMigrateFuzz and its stdproven line are removed; the committed corpus stays.

## 2026-12-04: test: goose's sqlparser as a Go-reference property

- Kind: test
- Commit: this commit
- Found by: task #1441 (the corpus fuzz became a property test)
- Go reference: pressly/goose v3.27.3 internal/sqlparser and NumericComponent (copied, MIT), in internal/goref/migrate
- Test: std/migrate_test.xo "std/migrate.parse agrees with goose's sqlparser on generated files" and "std/migrate.version_of agrees with goose's NumericComponent on generated names" (`xo test --fuzz --ref`, 5000 cases on seeds 1 to 4)
- Shipped in: not yet released

The generated migration files (Up and Down sections, StatementBegin blocks,
NO TRANSACTION, ENVSUB, semicolons in strings and comments, line-level
changes) and names are parsed on both sides and their statements,
transaction mode, version and errors compared.

## 2026-11-24: fix: up with a target checks has_pending first, as goose's UpTo (b97)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b97 (task #871)
- Go reference: goose v3.27.3 Provider.UpTo (provider.go:291), which calls HasPending before up
- Test: std/migrate module test "up with a target asks has_pending over every version first, as goose's UpTo (b97)", failing before
- Shipped in: not yet released

`up` and `up_list` with `to` resolved the pending versions with `to`
alone: with nothing pending `to: 0` was `BadVersion` (goose: `[]`), and a
version missing above `to` was not reported (goose: the missing error).
They now ask `has_pending` over every version first, as goose does; the
missing error then names no target.

## 2026-11-24: fix: status refuses two migrations of one version (b98)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b98 (task #871)
- Go reference: goose v3.27.3 NewProvider ("found duplicate migration version")
- Test: std/migrate module test "status_list refuses two migrations of one version, as goose's NewProvider and up_list (b98)", failing before
- Shipped in: not yet released

`status` and `status_list` listed both migrations of a repeated version;
they give `Duplicate(version, first, second)` now, as `up_list`,
`has_pending_list` and goose do.

## 2026-11-17: feature: goose's verbose records at Debug (SetVerbose, WithVerbose)

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (provider_run.go runMigrations and runSQL logf; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: the records of a tx, a NO TRANSACTION and an empty migration and a second run, in goose's order and fields; none at the default Info level; a code migration as type go
- Shipped in: not yet released

The functions that run migrations (`up`, `up_results`, `up_code`, `up_by_one`, `up_code_by_one`, `apply_version`, `up_unversioned` and their `_list` forms) now perform `log` and write goose Provider's verbose records (as with `WithVerbose` and `WithSlog`, `"logger": "goose"`) at `Debug`: "executing statement", "migration completed", then "successfully migrated database" or "no migrations to run". They cost nothing unless the level is `Debug`; `log.configure(out, level: log.Level.Debug)` is goose's `SetVerbose(true)`.

## 2026-11-17: feature: TiDB, Redshift, Aurora DSQL and Turso dialects

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (internal/dialects tidb.go, redshift.go, dsql.go, turso.go; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: goose's CREATE TABLE for each, Aurora DSQL's id as the highest id plus 1, and Redshift, Dsql and Turso run with no lock statement
- Shipped in: not yet released

`Dialect.Tidb` (mysql driver, GET_LOCK), `Dialect.Redshift` and `Dialect.Dsql` (postgres driver, no advisory lock) and `Dialect.Turso` (SQLite statements, no lock). With `Layout.Goose` each makes goose's table for that database; Aurora DSQL's rows get id = MAX(id) + 1 as goose writes them. Turso over HTTP still has no std/sql driver.

## 2026-11-17: feature: goose's version table (Layout.Goose)

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (internal/dialects; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: a goose-made table continues (db_version, has_pending, up, status), the table made with its version 0 row, and a version whose newest row is not applied is pending
- Shipped in: not yet released

Every function with a `dialect` takes `layout: Layout`; `Layout.Goose` reads and writes goose's goose_db_version (id, version_id, is_applied, tstamp), made as goose makes it for the dialect, so a database goose migrated is continued.

## 2026-11-17: feature: ENVSUB ON and OFF (goose environment substitution)

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (internal/sqlparser/parser.go; Copyright (c) 2012 Liam Staskawicz, MIT license), mfridman/interpolate v0.0.2 (Copyright (c) 2014 Buildkite, MIT license)
- Test: std/migrate_test.xo: goose's TestEnvsub testdata (test01, test02, test03) and TestEnvsubError, collect passing env, and interpolate's grammar (defaults, substrings, `?` errors, escapes, parse errors)
- Shipped in: not yet released

`parse` and `collect` take `env: Map[Str, Str]`; lines after `-- +goose ENVSUB ON` are substituted from it instead of being refused. `Env.vars()` gives goose's behavior.

## 2026-11-17: feature: code migrations (goose Go migrations, WithGoMigrations)

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (migration.go GoFunc, NewGoMigration; provider_options.go WithGoMigrations; provider_run.go runGo; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: provider_run_test's TestGoOnly with a transaction and without one, SQL and code migrations in one order with status, a version both SQL and code refused, a failed step rolled back
- Shipped in: not yet released

New `CodeStep` (`Tx` or `NoTx`) and `CodeMigration` make an Xo function a migration step; new `up_code` and `up_code_by_one` apply SQL and code migrations together in version order. goose's global registry (AddMigration and its variants) is not planned: the code migrations are passed as a value.

## 2026-11-17: feature: exclusions, isolated DDL, no versioning (goose WithExcludeNames, WithExcludeVersions, WithIsolateDDL, WithDisableVersioning)

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (provider_options.go WithExcludeNames, WithExcludeVersions, WithIsolateDDL, WithDisableVersioning; provider_collect.go; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: provider_collect_test's excludes case by name and by version, an excluded duplicate, version 0 refused; the isolate DDL run; the no versioning seed run applied twice with no version table
- Shipped in: not yet released

`collect` takes `exclude_names` and `exclude_versions`; new `isolate_ddl` runs every migration outside a transaction; new `up_unversioned` applies every migration each call without a version table or lock, for seed data.

## 2026-11-17: feature: create and fix (goose create, goose fix)

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (create.go Create, CreateWithTemplate and SetSequential; fix.go Fix; helpers.go camelCase, snakeCase; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: TestCamelSnake's cases, TestSequential (four sequential creates), TestFix (four timestamped files, then two more), the template's fields, a second create in the same second, the timestamp check
- Shipped in: not yet released

New `create` writes a migration file named by the clock's UTC time or, with `sequential`, the next sequential version, from `SQL_TEMPLATE` or a given template; new `fix` renames timestamped files to sequential versions. MigrateErr gains `File(err: FsErr)`.

## 2026-11-16: behavior: no migrations is an error; up_results

- Kind: behavior
- Commit: this push
- Found by: decision 0655 audit (task #190); gotchas/migrate-embed-sub.md (xw's first migrate applied 0 from a nested embed)
- Go reference: pressly/goose v3.27.3 (ErrNoMigrations, ErrNoMigrationFiles, MigrationResult and its String, truncateDuration; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: TestProvider's empty case and its nested map without fs.Sub, assertResult's fields over up_results, MigrationResult.String's examples
- Shipped in: not yet released

`up`, `status`, `has_pending` and their `_list` forms answer `MigrateErr.NoMigrations` when given no migration (an empty directory, or an `embed("dir")` passed without `.sub("dir")`), where they answered `[]`. New `up_results` answers a `MigrationResult` per migration applied, displayed as goose's log line.

## 2026-11-16: feature: up to a version, up by one, apply one version, current version, pending check

- Kind: feature
- Commit: this push
- Found by: decision 0655 audit (scripts/stdaudit/map.txt gap rows, task #190)
- Go reference: pressly/goose v3.27.3 (internal/gooseutil UpVersions, Provider.UpTo, UpByOne, ApplyVersion, GetDBVersion, HasPending, ErrNoNextVersion, ErrVersionNotFound, ErrAlreadyApplied; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: resolve_test.go's UpVersions cases with and without allow_missing, up to a target, a target of 0, up_by_one to NoNext, apply_version (unknown, each, again), has_pending with and without allow_missing
- Shipped in: not yet released

`up` and `up_list` take `to`; new `up_by_one`, `apply_version`, `db_version`, `has_pending`, `up_versions`, and MigrateErr's `NoNext`, `NotFound`, `AlreadyApplied` and `BadVersion`. Breaking: `MigrateErr.Missing` carries `newest` and `to`, and its text is goose's ("detected N missing (out-of-order) migration...").

## 2026-11-15: feature: std/migrate, schema migrations

- Kind: feature
- Commit: this push
- Found by: decision 0658 item 8 (xw, the agent work system, needs schema changes); std-coverage.md listed migrations as planned
- Go reference: pressly/goose v3.27.3 (internal/sqlparser, NumericComponent, the Provider's partial error and out-of-order rule; Copyright (c) 2012 Liam Staskawicz, MIT license)
- Test: std/migrate_test.xo: goose's parser_test.go and parse_test.go with its testdata (9 valid-up goldens, 4 invalid files, NO TRANSACTION), TestCollectFileSources cases, tx_partial_errors and TestPending on sql.memory
- Shipped in: not yet released

New module: goose's `.sql` file format, `up` applying pending migrations in version order (each in a transaction unless NO TRANSACTION) under a Postgres advisory lock or MySQL GET_LOCK held on one connection, a version table, `status`, forward only.

## 2026-12-05: perf: parse is linear in the length of a statement (task #874)

- Kind: perf
- Commit: this push
- Found by: task #874's scaling evidence (decision 0769): one StatementBegin block of 8 MB took 68 s on the Mac
- Go reference: goose's sqlparser (a bytes.Buffer per statement)
- Test: std/migrate_test.xo "a StatementBegin block of 4 MB parses in linear time (scaling guard: block, task #874)" fails before the fix and passes
- Timing: the scaling program on the Mac, block: 1 MB 970 ms, 2 MB 5.4 s, 4 MB 16.6 s before; 1.1 ms, 3.1 ms, 4.2 ms after
- Shipped in: not yet released

A statement was built by copying it and the next line into a new Str
for each line, so a statement of n lines cost n squared; it is now built
with a StrBuilder.
