# Liquida — Architecture & Engineering Guide

Liquida is built on **Laravel for Go** (`go.laravel.com`) with an **Inertia v3 + React + TypeScript + Tailwind CSS** frontend.

> **Important for agents:** Always read `AGENTS.md` and use the bundled `.agents/skills/` (`writing-laravel-go-apps`, `database-and-models`, `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`, `testing-laravel-go-apps`, `inertia-frontend`) to match the exact installed `go.laravel.com` version instead of guessing APIs.

---

## 1. Architectural Principles

1. **Pure, deterministic money math:**
   - All commission calculations live in a pure Go package (`internal/commission/`) with **zero HTTP or DB dependencies**.
   - Represent monetary values as integer minor units (`int64` cents) and rates in basis points or explicit decimal structs—never accumulate floating-point drift across line items.
   - Reconciliation invariants (sum of lines == sum of group subtotals == statement total) are enforced inside `internal/commission/` and covered by table-driven unit tests.
2. **Immutable closed periods:**
   - Once a `Period` is closed, its generated `Statement` and `StatementLine` snapshots are frozen (including the exact plan version and rates used). Editing a plan later never mutates historical payouts.
3. **Workspace isolation everywhere:**
   - Every domain table carries `workspace_id`. All queries and authorization policies scope strictly to the active workspace.
4. **Async heavy work via Laravel Go queues:**
   - Large CSV ingestion, period calculation/reconciliation, and PDF rendering run as queued jobs (`jobs/`) so web requests stay fast and retryable.

---

## 2. Core Data Model (v1)

```text
users
workspaces (id, name, slug, currency, default_iva_rate_bps, logo_path)
workspace_members (workspace_id, user_id, role)

reps (id, workspace_id, code, name, email, active, portal_token)

commission_plans (
  id, workspace_id, rep_id (nullable = workspace default),
  name, valid_from (YYYY-MM), iva_mode (included|excluded|none),
  iva_rate_bps, split_bps, rules_json
)

category_rules (
  id, workspace_id, match_type (exact|regex|contains),
  pattern, category_name, priority
)

import_templates (
  id, workspace_id, name, source_kind (primary_sales|secondary_transfers),
  column_map_json, filter_rules_json
)

imports (
  id, workspace_id, period_id, template_id, source_kind,
  original_filename, storage_path, row_count, out_of_month_count, min_date, max_date, status, error_message
)

transactions (
  id, workspace_id, period_id, import_id, rep_id,
  occurred_on, external_ref, client_name, raw_category, resolved_category,
  payment_method, gross_cents, source_kind
)

periods (
  id, workspace_id, year_month (YYYY-MM), status (draft|review|closed),
  closed_at, warnings_json
)

statements (
  id, workspace_id, period_id, rep_id, plan_id,
  gross_volume_cents, commission_cents, adjustments_cents, net_payout_cents,
  iva_mode, summary_json, pdf_path, csv_path, status
)

statement_lines (
  id, statement_id, transaction_id, description,
  base_cents, rate_bps, split_bps, iva_adjusted, commission_cents
)

adjustments (
  id, workspace_id, period_id, rep_id, amount_cents, reason, created_by
)
```

---

## 3. Package & Route Layout

Follow standard Laravel for Go conventions:

- `internal/commission/` — Pure calculation, pacing, categorization, and reconciliation engine + unit tests.
- `internal/names/` — The one rule for when two spellings are the same rep, category or payment method.
- `actions/` — Domain operations shared by handlers and jobs. Go through these instead of repeating their rules:
  - `ChangeOpenPeriod` for every write to a period or what it contains, so the open check and the write share a transaction.
  - `StartImport` to take a file from upload to queue.
  - `ComputeGuardrails` to know whether a period is stale. It recalculates and compares, so new calculation inputs need no extra check.
- `models/` — Workspace, Rep, CommissionPlan, CategoryRule, ImportTemplate, Import, Transaction, Period, Statement, StatementLine, Adjustment.
- `handlers/` — Lean CRUD resource handlers:
  - `workspaces/`, `reps/`, `plans/`, `categoryrules/`, `importtemplates/`, `imports/`, `periods/`, `statements/`, `adjustments/`
  - `portal/` — Public read-only rep statement view (`/s/{token}`) and PDF/CSV downloads.
- `jobs/` — `ProcessImportJob`, `CalculatePeriodJob`, `RenderStatementPDFJob`.
- `resources/js/pages/` — Inertia React + TypeScript pages matching handler structure.
- `tests/feature/` — End-to-end HTTP feature tests using `tests.New(t)` and `queuetest.New`.

---

## 4. Verification Checklist for Every PR

- `go test ./...`
- `go vet ./...`
- `npm run types:check`
- `npm run check`
- For any change to `internal/commission/`, include table-driven tests verifying both exact cent totals and reconciliation invariants.
