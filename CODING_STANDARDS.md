# Coding standards

Read during review. Mechanical rules live in the linters (`npm run check`, `go vet`); these are the judgement calls they cannot make.

## UI

- **Design system first.** Every new piece of UI is built from `resources/js/components/system.tsx` (Badge, Gem, Count, Chip, Sticker, Card, Money, `buttonClass`, …) and the tokens in `resources/css/app.css` / `system.css`. A new visual treatment (a pill, a highlight, a chart colour) that the system lacks belongs in `system.tsx` + the `/design-system` catalogue first, then in the page. The `design-system/no-raw-styles` lint rule catches raw colours and shadows; this rule covers look-alikes built from allowed utilities.
- **One label per state.** User-facing labels for a domain state (statement status, period status) come from one place, the Go model (e.g. `StatementStatus.Label()`), and reach the page as a prop. Pages do not spell their own copy of a state label.

## Money

- **Effective vs. base rate.** `models.StatementLine.EffectiveRateBps` already includes the promo; `commission.Line.RateBps` does not. Anything that shows or recomputes a persisted rate uses the effective one and never adds `PromoBps` again.
