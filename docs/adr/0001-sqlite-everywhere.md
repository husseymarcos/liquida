# 0001 — SQLite everywhere

Status: accepted (2026-12-08)

## Decision

Liquida uses SQLite in every environment: local development, tests, CI and production. The
app registers only `sqlite.Driver`; `DATABASE_URL` points at a file (`sqlite:storage/database.sqlite`
by default). There is no Postgres server to run or operate.

## Why

- Target customers are SMBs with 5–50 reps: data volume is a few thousand transactions per month per
  workspace, far inside what a single SQLite file handles.
- One fewer moving part on the owned VPS (no database accessory, no network hop, no second backup
  tool), and the same engine in tests and production, so a passing test suite means the same SQL runs
  in production.
- The installed `go.laravel.com` SQLite driver already opens connections in WAL mode with a busy
  timeout and immediate write transactions, so the web process and the queue worker can share the file.

## Consequences

- Web and worker must run on the same host and mount the same `storage/` volume. SQLite must never sit
  on a network filesystem.
- Writes are serialized. Fine for this workload; revisit if a single workspace needs sustained
  concurrent writes or the app must run on more than one host.
- Backups copy the database file safely (`sqlite3 .backup` on a schedule, or Litestream streaming to
  object storage), never a raw `cp` of a live WAL database.
- Moving to Postgres later is a driver swap plus a data migration; keep SQL portable and use the query
  builder rather than SQLite-only features.
