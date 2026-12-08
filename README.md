# Liquida

**Liquida** is a commission close & payout statement engine for SMBs (5–50 commission-based reps), built with [Laravel for Go](https://laravel.com/go) + Inertia + React + TypeScript + Tailwind CSS.

> **Core promise:** Raw sales & transfer exports in → verified commission statements (branded PDF deck + line-by-line audit CSV + read-only rep portal link) out.

## Docs for Humans & Agents

- [`AGENTS.md`](./AGENTS.md) — Framework conventions, commands, domain invariants, and bundled Laravel Go skills (`.agents/skills/`).
- [`docs/PRODUCT_SPEC.md`](./docs/PRODUCT_SPEC.md) — Product scope, target customers, MVP features, non-goals, and roadmap.
- [`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) — Core data model, package layout, and engineering principles.

## Local Setup

```sh
# Copy environment file if not present
cp -n .env.example .env

# Run migrations
laravel migrate

# Start web server, queue worker, and Vite dev server
npm run dev
```

## Verification Commands

```sh
go test ./...
go vet ./...
npm run types:check
npm run check
```
