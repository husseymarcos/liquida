# Liquida (Laravel for Go Application)

**Liquida** is a commission close & payout statement engine for SMBs (5–50 commission-based sales reps): raw sales/transfer exports in → verified commission statements (branded PDF deck + line-by-line audit CSV + read-only rep portal) out.

## Product & Architecture Context (Read First)

- `docs/PRODUCT_SPEC.md` — Product vision, target SMBs, core MVP capabilities, explicit non-goals, and phased roadmap.
- `docs/ARCHITECTURE.md` — Data model, package layout, money/reconciliation invariants, and PR verification checklist.
- `docs/BRAND.md` — Locked visual identity v0: Spanish-first, precision-with-dolphin-joy personality, `#5BDCF0` palette, front-facing dolphin logo direction (placeholder artwork), Geist/tabular money type. Read before any UI or PDF work.
- GitHub Issues (`#1`–`#7`) — Ordered, self-contained implementation slices for Phase 1 & Phase 2.

### Domain Invariants
- Never use floating-point math for money; store and calculate in integer minor units (`int64` cents) and basis points (`int`).
- Keep all commission calculation, pacing, categorization, and reconciliation logic in pure Go (`internal/commission/`) with zero HTTP/DB dependencies and table-driven tests.
- Closed periods and their statements are immutable snapshots; editing a plan later must never mutate historical payouts.
- Every domain table is scoped by `workspace_id`.

---

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run the app while editing: `npm run dev` (Go rebuilds on save via air, Vite hot-reloads the frontend). `go run . serve` serves stale code until restarted and needs `npm run build` for frontend changes.
- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`). `.env.testing` points tests at in-memory SQLite, as in CI.
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Reviewing a change: apply `CODING_STANDARDS.md` (judgement calls the linters cannot make).
- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Pull Requests

- Always merge pull requests with squash and merge (`gh pr merge <n> --squash`, or `method: "squash"` in merge tools). Never use a merge commit or a rebase merge.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## Agent skills

### Issue tracker

Issues live in GitHub Issues for husseymarcos/liquida, via the gh CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical labels with identity names: needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one GLOSSARY.md + docs/adr/ at the repo root. See `docs/agents/domain.md`.
