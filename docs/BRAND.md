# Liquida — Brand Brief (v0, locked 2026-12-08)

Status: direction locked "for now" by owner. Logo artwork is a placeholder that needs professional refinement before launch. Open items are listed at the end; everything else here is settled.

## Settled decisions

- **Market and language:** Spanish-first (es-AR). UI, rep portal, and PDF/audit copy are in Spanish from day one. English is for code and internal docs only. Fonts must support full Latin accents (á, é, í, ó, ú, ñ, ¿, ¡).
- **Name:** Liquida. Domain and trademark checks are pending (see Deployment, todo 4).
- **Personality:** Trust and precision at the core ("verified to the cent" is the product wedge), wrapped in dolphin joy. Money-critical states stay calm and exact: reconciliation blockers, errors, and close confirmations never look playful. Brand moments (portal greeting, empty states, loading, success) carry the 🐬 energy.
- **Vibe reference:** Dolphin emoji 🐬. Layout reference: the Medlio-style dashboard the owner supplied (cyan sidebar, white rounded content panel, stat-card row, pill bar chart, pacing area chart, guardrail lists, status-pill data table). Structure follows that reference; content is Liquida's close flow in Spanish.
- **Theme base:** Light everywhere (admin, portal, PDF print parity) on white cards. No dark mode in v0.

## Palette

Base color is the owner's pick: **`#5BDCF0`**. White text is unreadable on it, so deeper shades of the same family carry white-text surfaces. Do not introduce hues outside this family except the status colors below.

| Token | Hex | Role |
| --- | --- | --- |
| Cyan base | `#5BDCF0` | Sidebar top, chart fills, brand moments |
| Cyan mid | `#14A3D4` / `#2FB9E6` | Sidebar gradient mid, chart peak gradient top |
| Cyan deep | `#0B7DB8` / `#0E8FC9` | Primary buttons, filled stat card, avatar, links on white |
| Ink | `#0B3B4D` | Headings and money numbers |
| Ink on cyan | `#07384D` | Sidebar text on the cyan gradient |
| Tint | `#D9F4FB` / `#E4F6FD` | Icon chips, badges, avatar backgrounds |
| Chart light | `#A8DCF2` | Non-peak bars |
| Dolphin steel | `#5E97C9` → `#8FBFE4` | Dolphin artwork body (emoji-tone steel blue) |
| Dolphin belly | `#DCECF7` | Dolphin artwork muzzle/belly |

Status colors (always paired with text, never color alone — Spanish labels):

- OK: `#2E7D6B` on `#E1F0E8` (e.g. "Verificado", "Cuadra al centavo")
- Warning: `#9A6B14` on `#FBF0DC` (e.g. "En revisión")
- Alert: `#D9534F` dot/label (e.g. unclassified items)

## Logo

Direction approved for now; artwork is placeholder-grade and must be redrawn professionally before public launch (owner note: "you are not good at creating logos, but I like the vibe").

- **Mark:** front-facing dolphin head inside a squircle app icon, like the owner's duck-icon reference but a dolphin. Steel-blue head (`#8FBFE4` → `#5E97C9`) cropped by the icon's bottom edge, glossy oval eyes with white highlights, lighter bottlenose muzzle (`#DCECF7`) with center-line mouth, small dorsal fin tuft on top, side flippers peeking at the bottom corners. Icon background: vertical gradient `#5BDCF0` → `#14A3D4`.
- **Wordmark:** `liquida.` lowercase, extrabold, tight tracking, ink on light surfaces, white on deep cyan. The dot is part of the wordmark.
- **Usage in product:** sidebar brand row (icon + wordmark), large icon in the sidebar footer card. The side-profile dolphin from earlier explorations is retired; do not resurrect it without a new decision.
- **Legal watch-outs:** generic dolphin drawing is fine; avoid pro-sports team colors/likeness (no aqua-and-orange team pairing). Run an INPI (Argentina) trademark search before investing in final artwork — see Open items.

## Typography

- **Inter** for product UI and PDF data: tabular figures for money columns, full Latin-extended Spanish support. Working assumption from the approved mockups; still open to a deliberate change.
- Money always uses tabular numerals and LATAM formatting (`$ 1.234.567,89`: dot thousands, comma decimals). Never floating-point rendering of stored cents.

## Layout rules (from the approved mockup)

- Cyan gradient sidebar (`#5BDCF0` → `#14A3D4`) with ink text and a white active pill; white main panel; stat row with the first card filled deep cyan.
- Pill-shaped bar chart for daily commissions with a dark tooltip on the peak day; pacing area chart with previous period dashed.
- Guardrail/activity list card; data table with text status pills and ghost action buttons; exact cents shown in the table even when stat cards abbreviate (`$ 8,43 M`).
- Responsive: the reference three-column middle row is exact on wide screens; under ~900px the chart spans full width and pacing/guardrails stack below. Nothing clips at 728px.
- Portal and PDF use the same system: Liquida shell + workspace name/logo slot (`logo_path` exists in the schema). Full tenant color theming stays Phase 3.

## Copy tone

- Admin: exact and formal around money ("Conciliación", "Cuadra al centavo").
- Reps (portal/PDF): warm plain Spanish, payout as hero number, no accounting jargon ("¡Hola, Martín!", "Tu liquidación de noviembre").

## Open items

1. **Tagline:** undecided. Working placeholder in mockups: "Cada centavo, comprobado."
2. **Logo refinement:** commission/redraw the front-facing dolphin professionally; run INPI trademark search first.
3. **Typeface confirmation:** Inter is assumed; confirm or pick an alternative with tabular figures.
4. **PDF cover:** layout follows the dashboard system; detailed cover composition not yet designed (issue #6).
5. **Motion:** dolphin leap/branding motion not yet specified beyond "joyful in brand moments, calm around money."
