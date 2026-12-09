<p align="center">
  <img src="resources/images/liquida-icon.webp" alt="Liquida app icon — frosted-glass dolphin" width="160" />
</p>

<h1 align="center">Liquida</h1>

<p align="center">
  <strong>Commission close &amp; payout statement engine for SMBs with 5–50 commission-based reps.</strong><br/>
  Laravel for Go + Inertia.js (React/TS) · Pure Go commission engine · Branded PDF + audit CSV + rep portal
</p>

---

## Why Liquida?

SMBs with commission-based sales teams sit in a gap between brittle spreadsheets and **$1,000+/mo enterprise tools** (QuotaPath, CaptivateIQ, Spiff). Every month-end, an owner or admin loses 1–2 days cleaning CSVs, reconciling missing transfers, applying rate changes without breaking prior months, and answering reps asking *"¿de dónde salió este número?"*.

**Liquida** turns raw sales & transfer exports into verified commission statements:
- **Saved importers**: map CSV/TSV export columns (including exports from Excel) once per workspace and reuse the template every period.
- **Effective-dated plans**: rates by method or category, splits (*reparto*), IVA mode, promos, and manual adjustments. Each month always uses the plan that was active in that month.
- **Categorization & Unclassified Inbox**: exact and pattern rules, plus an inbox where you tag any unmatched item before close.
- **Pre-close reconciliation**: date-coverage and missing-data warnings, and a hard **balance invariant**. If the numbers don't reconcile to the cent, Liquida won't publish.
- **Mid-month pacing**: compares against the same day of the previous month and projects month-end volume and payout.
- **Deliverables reps trust**: a branded PDF deck, a line-by-line audit CSV, and a read-only rep portal link (`/s/{token}`).

## Stack

| Layer | Technology | Role |
|---|---|---|
| **Backend + DB** | [Laravel for Go](https://laravel.com/go) (Postgres) | Single Go binary: ORM, migrations, auth, workspaces, queued jobs |
| **Web App** | **Inertia.js** (React/TS + Tailwind) served by Laravel for Go | Importers, plans, unclassified inbox, reconciliation, period close, Total Company view |
| **Domain Engine** | Pure Go (`internal/commission/`) | Calculation, pacing, categorization, and reconciliation with integer cents and basis points. No HTTP/DB dependencies |
| **Async Work** | Laravel for Go queues (`jobs/`) | CSV ingestion, period calculation, and PDF statement rendering |
| **Rep Experience** | Read-only portal (`/s/{token}`) | Reps view their statement and download the PDF and audit CSV without an account |

## Docs

- [`AGENTS.md`](AGENTS.md): Framework conventions, commands, domain invariants, and bundled Laravel Go skills (`.agents/skills/`).
- [`docs/PRODUCT_SPEC.md`](docs/PRODUCT_SPEC.md): Product scope, target customers, MVP capabilities, non-goals, and phased roadmap.
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md): Data model, package layout, money/reconciliation invariants, and PR verification checklist.
- [`docs/BRAND.md`](docs/BRAND.md): Spanish-first visual identity, `#5BDCF0` palette, dolphin mascot direction, and Inter/tabular money type.
- [`resources/images/liquida-icon.webp`](resources/images/liquida-icon.webp): Frosted-glass Liquida app icon.
- **GitHub Issues**: Ordered implementation slices for each roadmap phase.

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
