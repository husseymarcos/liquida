# Liquida — Product Specification

**Liquida** is a commission close & payout statement engine for SMBs (5–50 commission-based sales reps).

**Core promise:** Raw sales/transfer exports in → verified commission statements (branded PDF deck + line-by-line audit CSV + live rep portal link) out.

---

## 1. Problem & Target Customer

SMBs with commission-based sales teams sit in a gap between brittle spreadsheets and $1,000+/mo enterprise tools (QuotaPath, CaptivateIQ, Spiff).

### Initial ICPs
1. **Wholesale distributors & importers** — field reps (*vendedores con cartera*), rates by product category/margin, returns/credit notes.
2. **POS / Fintech / Telecom / Solar reseller networks** — sub-agents (*gestores*), payment-method mixes, volume/promo extras, transfer reconciliation.
3. **Insurance brokers, real estate agencies, recruiting/sales agencies** — multi-party splits (*reparto*), IVA on/off per rep, collected vs. billed payouts.

### The Pain
Every month-end, an owner or admin loses 1–2 days cleaning CSVs in Excel, reconciling missing transfers or unclassified clients, manually applying rate changes without breaking prior months, and answering WhatsApp messages from reps asking *"¿de dónde salió este número?"*.

---

## 2. Core Capabilities (MVP)

### A. Saved CSV / Excel Importers
- Upload 1 or 2 files per period (e.g., primary **Sales/Production** export + optional secondary **Transfers/Collections** export).
- Map columns once per workspace (`date`, `rep_code`, `client`, `category_or_method`, `gross_amount`, `status`) and save as a reusable `ImportTemplate`.
- Support filtering out non-commissionable rows (e.g., `DEMO`, cancelled/unconfirmed transactions).

### B. Effective-Dated Commission Plans
- Plans are versioned by `valid_from` (`YYYY-MM`). Calculating October always uses the plan active in October; November uses the newer plan automatically.
- Supported v1 rule primitives (cover ~80–90% of SMBs without building a scripting language):
  - **Rate by dimension:** percentage rate per payment method, product category, or flat default.
  - **Split (*reparto*):** percentage share allocated to the rep (optionally scoped to specific methods/categories).
  - **Tax / IVA mode:** `included` (rates include IVA, show gross), `excluded` (strip IVA, e.g., `÷ 1.21`), or `none`.
  - **Promos / Extras:** optional additive bonus rate on a specific dimension for a date range (e.g., extra credit-card bonus).
  - **Manual adjustments:** signed one-off line items (advances, clawbacks, bonuses) with a required reason note.

### C. Categorization Rules & Unclassified Inbox
- Exact match (`client_name -> category`) and ordered regex/contains rules (`pattern -> category`).
- Any unmatched client/item lands in an **Unclassified Inbox** before close so the admin can tag it once and optionally save it as a rule for future months.

### D. Pre-Close Reconciliation & Guardrails (Killer Trust Feature)
Before a period can be marked **Closed**, Liquida runs automated integrity checks and surfaces actionable warnings or hard blockers:
- **Date coverage mismatch:** flags if secondary transfers only reach an earlier day than primary sales.
- **Missing secondary data:** warns if expected transfer/collection data is absent for the period.
- **Unclassified items:** lists items still falling into "Other / Unclassified".
- **Balance invariant (hard blocker):** sum of per-line commissions === sum of category/method subtotals === statement grand total. If numbers don't reconcile to the cent, Liquida refuses to publish.

### E. Mid-Month Pacing
- When calculating an in-progress month, compare apples-to-apples against the **same day-of-month** in the previous period and project month-end volume and payout.

### F. Deliverables (Admin & Rep)
- **Admin Executive View:** cross-rep summary ("Total Company"), pacing, reconciliation status, and one-click close. Note: never blindly sum net-of-IVA and gross-of-IVA reps together without explicit labeling.
- **Branded PDF Statement / Deck:** clean multi-page or executive summary PDF per rep (with overflow/layout verification).
- **Line-by-Line Audit CSV:** every included transaction, applied rate, split, IVA treatment, and resulting commission so any rep can verify every cent.
- **Read-Only Rep Portal Link:** unguessable token URL (`/s/{token}`) where a rep views their closed (or live) statement and downloads their PDF and audit CSV without needing a full account.

---

## 3. Explicit Non-Goals (v1)

- **No accounting, payroll, or tax-authority (AFIP) invoicing.** Liquida stops at *"verified amount owed to each rep, with full audit proof."*
- **No Turing-complete formula language** in v1. Stick to structured, auditable rule primitives + manual adjustments until real customers demand more.
- **No hardcoded single-company logic.** Dogfooding with real PayPos-shaped data is the first milestone, but every concept (reps, methods, categories, IVA, templates) must be workspace-configurable.

---

## 4. Phased Roadmap

1. **Phase 1 — Core Domain & Dogfood Ready:**
   Auth & workspaces, reps, effective-dated plans, CSV import + mapping, pure Go calculation & reconciliation engine, period close flow, audit CSV export, and PayPos-shaped seed/fixture verification.
2. **Phase 2 — Rep Experience & PDF Statements:**
   Branded PDF statement generation (queued job), read-only Rep Portal (`/s/{token}`), mid-month pacing, and unclassified-item inbox.
3. **Phase 3 — Self-Serve SaaS:**
   Multi-tenant polish, workspace branding (logo/colors), billing (Stripe / MercadoPago), and onboarding for 5 design-partner SMBs.
