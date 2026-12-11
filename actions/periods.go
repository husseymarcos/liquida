// Package actions holds the period calculation and close operations
// shared by the periods handlers and the CalculatePeriodJob.
package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/internal/importcsv"
	"app/models"
)

// ErrPeriodClosed reports an attempt to mutate a closed period.
var ErrPeriodClosed = errors.New("actions: period is closed")

// ErrCloseBlocked reports that the hard pre-close checks failed. The
// wrapped Guardrails describe every blocker.
var ErrCloseBlocked = errors.New("actions: period close blocked")

// CloseBlockedError carries the human-readable blockers for a close.
type CloseBlockedError struct {
	Message string
	Report  Guardrails
}

func (e *CloseBlockedError) Error() string { return e.Message }

func (e *CloseBlockedError) Unwrap() error { return ErrCloseBlocked }

// GuardrailWarning is one pre-close finding shown on the period page and
// persisted on the period at calculate/close time.
type GuardrailWarning struct {
	Code             string   `json:"code"`
	Message          string   `json:"message"`
	Count            int      `json:"count,omitempty"`
	Subjects         []string `json:"subjects,omitempty"`
	LagDays          int      `json:"lag_days,omitempty"`
	PrimaryMaxDate   string   `json:"primary_max_date,omitempty"`
	SecondaryMaxDate string   `json:"secondary_max_date,omitempty"`
}

// UnclassifiedSubject groups unclassified transactions by client name for
// the inbox.
type UnclassifiedSubject struct {
	Subject          string  `json:"subject"`
	ClientName       string  `json:"client_name"`
	TransactionCount int     `json:"transaction_count"`
	GrossCents       int64   `json:"gross_cents"`
	LastOccurredOn   string  `json:"last_occurred_on"`
	RepIDs           []int64 `json:"rep_ids"`
}

// SummaryGroup is the persisted per-category/method subtotal stored on a
// statement's summary_json.
type SummaryGroup struct {
	Category        string `json:"category"`
	PaymentMethod   string `json:"payment_method"`
	LineCount       int    `json:"line_count"`
	GrossCents      int64  `json:"gross_cents"`
	BaseCents       int64  `json:"base_cents"`
	CommissionCents int64  `json:"commission_cents"`
}

type summaryAdjustment struct {
	AmountCents  int64  `json:"amount_cents"`
	Reason       string `json:"reason"`
	AdjustmentID int64  `json:"adjustment_id"`
}

type statementSummary struct {
	Groups            []SummaryGroup      `json:"groups"`
	BaseVolumeCents   int64               `json:"base_volume_cents"`
	LineCount         int                 `json:"line_count"`
	UnclassifiedCount int                 `json:"unclassified_count"`
	Adjustments       []summaryAdjustment `json:"adjustments"`
}

// Guardrails is the live pre-close report for a period.
type Guardrails struct {
	Balanced              bool                  `json:"balanced"`
	HasStatements         bool                  `json:"has_statements"`
	Stale                 bool                  `json:"stale"`
	LineTotalCents        int64                 `json:"line_total_cents"`
	GroupTotalCents       int64                 `json:"group_total_cents"`
	CommissionTotalCents  int64                 `json:"commission_total_cents"`
	AdjustmentsTotalCents int64                 `json:"adjustments_total_cents"`
	NetPayoutTotalCents   int64                 `json:"net_payout_total_cents"`
	UnclassifiedCount     int                   `json:"unclassified_count"`
	UnassignedCount       int                   `json:"unassigned_count"`
	MissingPlanRepIDs     []int64               `json:"missing_plan_rep_ids"`
	PrimaryMaxDate        string                `json:"primary_max_date,omitempty"`
	SecondaryMaxDate      string                `json:"secondary_max_date,omitempty"`
	HasPrimary            bool                  `json:"has_primary"`
	HasSecondary          bool                  `json:"has_secondary"`
	Warnings              []GuardrailWarning    `json:"warnings"`
	Unclassified          []UnclassifiedSubject `json:"unclassified"`
}

// ResolveCategory resolves a transaction to a category: workspace rules
// against the client name first, then against the raw CSV category, then
// the raw category itself, else Unclassified.
func ResolveCategory(txn models.Transaction, categorizer *commission.Categorizer) string {
	if categorizer != nil {
		if category, matched := categorizer.Categorize(txn.ClientName); matched {
			return category
		}
		if txn.RawCategory != nil && strings.TrimSpace(*txn.RawCategory) != "" {
			if category, matched := categorizer.Categorize(*txn.RawCategory); matched {
				return category
			}
		}
	}
	if txn.RawCategory != nil && strings.TrimSpace(*txn.RawCategory) != "" {
		return strings.TrimSpace(*txn.RawCategory)
	}
	return commission.UnclassifiedCategory
}

func loadCategorizer(ctx context.Context, workspaceID int64) (*commission.Categorizer, error) {
	rules, err := model.Query[models.CategoryRule]().
		WhereEq("workspace_id", workspaceID).
		OrderBy("priority").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	engineRules := make([]commission.CategoryRule, len(rules))
	for i, rule := range rules {
		engineRules[i] = commission.CategoryRule{
			MatchType: commission.MatchType(rule.MatchType),
			Pattern:   rule.Pattern,
			Category:  rule.CategoryName,
			Priority:  rule.Priority,
		}
	}

	categorizer, err := commission.NewCategorizer(engineRules)
	if err != nil {
		return nil, fmt.Errorf("categorization rules: %w", err)
	}
	return categorizer, nil
}

type storedRateRule struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	RateBps       int    `json:"rate_bps"`
	SplitBps      *int   `json:"split_bps"`
}

type storedPromo struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	ExtraBps      int    `json:"extra_bps"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

type storedPlanRules struct {
	DefaultRateBps int              `json:"default_rate_bps"`
	RateRules      []storedRateRule `json:"rate_rules"`
	Promos         []storedPromo    `json:"promos"`
}

func planRulesFromJSON(stored db.JSON[map[string]any]) storedPlanRules {
	raw, err := json.Marshal(stored.V)
	if err != nil {
		return storedPlanRules{}
	}
	var rules storedPlanRules
	if err := json.Unmarshal(raw, &rules); err != nil {
		return storedPlanRules{}
	}
	if rules.RateRules == nil {
		rules.RateRules = []storedRateRule{}
	}
	if rules.Promos == nil {
		rules.Promos = []storedPromo{}
	}
	return rules
}

func toEnginePlan(plan models.CommissionPlan) commission.Plan {
	rules := planRulesFromJSON(plan.RulesJSON)

	engine := commission.Plan{
		ID:             strconv.FormatInt(plan.ID, 10),
		ValidFrom:      plan.ValidFrom,
		IVAMode:        commission.IVAMode(plan.IvaMode),
		IVARateBps:     plan.IvaRateBps,
		DefaultRateBps: rules.DefaultRateBps,
	}
	split := plan.SplitBps
	engine.SplitBps = &split
	if plan.RepID != nil {
		engine.RepID = strconv.FormatInt(*plan.RepID, 10)
	}
	for _, rule := range rules.RateRules {
		engine.RateRules = append(engine.RateRules, commission.RateRule{
			PaymentMethod: rule.PaymentMethod,
			Category:      rule.Category,
			RateBps:       rule.RateBps,
			SplitBps:      rule.SplitBps,
		})
	}
	for _, promo := range rules.Promos {
		engine.Promos = append(engine.Promos, commission.Promo{
			PaymentMethod: promo.PaymentMethod,
			Category:      promo.Category,
			ExtraBps:      promo.ExtraBps,
			StartDate:     promo.StartDate,
			EndDate:       promo.EndDate,
		})
	}
	return engine
}

func loadEnginePlans(ctx context.Context, workspaceID int64) ([]commission.Plan, error) {
	plans, err := model.Query[models.CommissionPlan]().
		WhereEq("workspace_id", workspaceID).
		OrderBy("valid_from").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	enginePlans := make([]commission.Plan, len(plans))
	for i, plan := range plans {
		enginePlans[i] = toEnginePlan(plan)
	}
	return enginePlans, nil
}

// GroupsFromSummary extracts the persisted group subtotals from a
// statement summary.
func GroupsFromSummary(stored db.JSON[map[string]any]) []SummaryGroup {
	return parseSummary(stored).Groups
}

// SnapshotAdjustment is one manual adjustment frozen into a statement
// summary at calculation time.
type SnapshotAdjustment struct {
	AmountCents  int64  `json:"amount_cents"`
	Reason       string `json:"reason"`
	AdjustmentID int64  `json:"adjustment_id"`
}

// AdjustmentsFromSummary extracts the adjustments frozen into a
// statement summary at calculation time. These are the amounts the
// statement totals were built from, so exports read them instead of
// the live adjustments table.
func AdjustmentsFromSummary(stored db.JSON[map[string]any]) []SnapshotAdjustment {
	raw := parseSummary(stored).Adjustments
	out := make([]SnapshotAdjustment, len(raw))
	for i, adj := range raw {
		out[i] = SnapshotAdjustment{
			AmountCents:  adj.AmountCents,
			Reason:       adj.Reason,
			AdjustmentID: adj.AdjustmentID,
		}
	}
	return out
}

// BaseVolumeFromSummary extracts the rate-base volume frozen into a
// statement summary (net of IVA under the excluded mode).
func BaseVolumeFromSummary(stored db.JSON[map[string]any]) int64 {
	return parseSummary(stored).BaseVolumeCents
}

func parseSummary(stored db.JSON[map[string]any]) statementSummary {
	raw, err := json.Marshal(stored.V)
	if err != nil {
		return statementSummary{Groups: []SummaryGroup{}, Adjustments: []summaryAdjustment{}}
	}
	var summary statementSummary
	if err := json.Unmarshal(raw, &summary); err != nil {
		return statementSummary{Groups: []SummaryGroup{}, Adjustments: []summaryAdjustment{}}
	}
	if summary.Groups == nil {
		summary.Groups = []SummaryGroup{}
	}
	if summary.Adjustments == nil {
		summary.Adjustments = []summaryAdjustment{}
	}
	return summary
}

// transactionAnalysis is what a period's transactions say before any
// statement exists: each transaction's resolved category, the
// unclassified inbox, coverage of the primary and secondary exports, and
// how many rows have no rep.
type transactionAnalysis struct {
	categories        map[int64]string
	inbox             []UnclassifiedSubject
	unclassifiedCount int
	coverage          []GuardrailWarning
	primaryMax        string
	secondaryMax      string
	hasPrimary        bool
	hasSecondary      bool
	unassigned        int
}

func analyzeTransactions(txns []models.Transaction, categorizer *commission.Categorizer) transactionAnalysis {
	a := transactionAnalysis{categories: make(map[int64]string, len(txns))}
	type bucket struct {
		subject string
		count   int
		gross   int64
		last    string
		repIDs  map[int64]bool
	}
	buckets := map[string]*bucket{}
	var primaryDate, secondaryDate *date.Date

	for _, txn := range txns {
		category := ResolveCategory(txn, categorizer)
		a.categories[txn.ID] = category

		if txn.RepID == nil {
			a.unassigned++
		}
		d := txn.OccurredOn
		if txn.SourceKind == models.SourceSecondaryTransfers {
			a.hasSecondary = true
			if secondaryDate == nil || d.After(*secondaryDate) {
				secondaryDate = &d
			}
		} else {
			a.hasPrimary = true
			if primaryDate == nil || d.After(*primaryDate) {
				primaryDate = &d
			}
		}

		if strings.EqualFold(category, commission.UnclassifiedCategory) {
			subject := strings.TrimSpace(txn.ClientName)
			if subject == "" && txn.RawCategory != nil {
				subject = strings.TrimSpace(*txn.RawCategory)
			}
			if subject == "" {
				subject = "(sin cliente)"
			}
			b, ok := buckets[subject]
			if !ok {
				b = &bucket{subject: subject, repIDs: map[int64]bool{}}
				buckets[subject] = b
			}
			b.count++
			b.gross += txn.GrossCents
			if txn.OccurredOn.String() > b.last {
				b.last = txn.OccurredOn.String()
			}
			if txn.RepID != nil {
				b.repIDs[*txn.RepID] = true
			}
		}
	}

	a.inbox = []UnclassifiedSubject{}
	for _, b := range buckets {
		repIDs := make([]int64, 0, len(b.repIDs))
		for id := range b.repIDs {
			repIDs = append(repIDs, id)
		}
		sort.Slice(repIDs, func(i, j int) bool { return repIDs[i] < repIDs[j] })
		a.inbox = append(a.inbox, UnclassifiedSubject{
			Subject:          b.subject,
			ClientName:       b.subject,
			TransactionCount: b.count,
			GrossCents:       b.gross,
			LastOccurredOn:   b.last,
			RepIDs:           repIDs,
		})
		a.unclassifiedCount += b.count
	}
	sort.Slice(a.inbox, func(i, j int) bool {
		if a.inbox[i].TransactionCount != a.inbox[j].TransactionCount {
			return a.inbox[i].TransactionCount > a.inbox[j].TransactionCount
		}
		return a.inbox[i].Subject < a.inbox[j].Subject
	})

	if primaryDate != nil {
		a.primaryMax = primaryDate.String()
	}
	if secondaryDate != nil {
		a.secondaryMax = secondaryDate.String()
	}
	if a.hasPrimary && !a.hasSecondary {
		a.coverage = append(a.coverage, GuardrailWarning{
			Code:    string(commission.WarningMissingSecondary),
			Message: "Faltan los datos secundarios (transferencias/cobranzas) de este período.",
		})
	} else if a.hasPrimary && a.hasSecondary && secondaryDate.Before(*primaryDate) {
		lag := secondaryDate.DaysUntil(*primaryDate)
		a.coverage = append(a.coverage, GuardrailWarning{
			Code:             string(commission.WarningSecondaryDateLag),
			Message:          fmt.Sprintf("Las transferencias llegan hasta el %s, %d día(s) antes que las ventas (%s).", a.secondaryMax, lag, a.primaryMax),
			LagDays:          lag,
			PrimaryMaxDate:   a.primaryMax,
			SecondaryMaxDate: a.secondaryMax,
		})
	}
	return a
}

// periodWarnings is the one ordered list of pre-close warnings, shown
// live on the period page and persisted at calculate and close time:
// unclassified items, reps without a plan, rows without a rep, then
// export coverage.
func periodWarnings(a transactionAnalysis, missingPlanCount int) []GuardrailWarning {
	warnings := []GuardrailWarning{}
	if a.unclassifiedCount > 0 {
		subjects := make([]string, len(a.inbox))
		for i, item := range a.inbox {
			subjects[i] = item.Subject
		}
		sort.Strings(subjects)
		warnings = append(warnings, GuardrailWarning{
			Code:     string(commission.WarningUnclassifiedItems),
			Message:  fmt.Sprintf("%d movimiento(s) siguen sin clasificar y necesitan una etiqueta antes del cierre.", a.unclassifiedCount),
			Count:    a.unclassifiedCount,
			Subjects: subjects,
		})
	}
	if missingPlanCount > 0 {
		warnings = append(warnings, GuardrailWarning{
			Code:    "missing_plan",
			Message: "Hay vendedores con movimientos sin un plan de comisión vigente para este mes.",
			Count:   missingPlanCount,
		})
	}
	if a.unassigned > 0 {
		warnings = append(warnings, GuardrailWarning{
			Code:    "unassigned_transactions",
			Message: fmt.Sprintf("%d movimiento(s) no tienen vendedor asignado y no entran en ninguna liquidación.", a.unassigned),
			Count:   a.unassigned,
		})
	}
	return append(warnings, a.coverage...)
}

func warningsForJSON(warnings []GuardrailWarning) db.JSON[[]models.PeriodWarning] {
	persisted := make([]models.PeriodWarning, len(warnings))
	for i, w := range warnings {
		persisted[i] = models.PeriodWarning{Code: w.Code, Message: w.Message}
	}
	return db.NewJSON(persisted)
}

func truncateDescription(s string) string {
	return importcsv.TruncateRunes(s, 255)
}

func lineDescription(txn models.Transaction, category string) string {
	method := ""
	if txn.PaymentMethod != nil {
		method = strings.TrimSpace(*txn.PaymentMethod)
	}
	desc := txn.ClientName + " — " + category
	if method != "" {
		desc += " · " + method
	}
	desc += " · " + txn.OccurredOn.String()
	if txn.ExternalRef != nil && strings.TrimSpace(*txn.ExternalRef) != "" {
		desc += " · Ref " + strings.TrimSpace(*txn.ExternalRef)
	}
	return truncateDescription(desc)
}
