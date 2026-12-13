package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/internal/importcsv"
	"app/models"
)

var ErrPeriodClosed = errors.New("actions: period is closed")

const PeriodClosedMessage = "Este período ya está cerrado y no se puede modificar."

func RequireOpenPeriod(period models.Period) error {
	if period.Status == models.PeriodClosed {
		return ErrPeriodClosed
	}
	return nil
}

var ErrCloseBlocked = errors.New("actions: period close blocked")

type CloseBlockedError struct {
	Message string
	Report  Guardrails
}

func (e *CloseBlockedError) Error() string { return e.Message }

func (e *CloseBlockedError) Unwrap() error { return ErrCloseBlocked }

type GuardrailWarning struct {
	Code             string   `json:"code"`
	Message          string   `json:"message"`
	Count            int      `json:"count,omitempty"`
	Subjects         []string `json:"subjects,omitempty"`
	LagDays          int      `json:"lag_days,omitempty"`
	PrimaryMaxDate   string   `json:"primary_max_date,omitempty"`
	SecondaryMaxDate string   `json:"secondary_max_date,omitempty"`
}

type UnclassifiedSubject struct {
	Subject          string  `json:"subject"`
	ClientName       string  `json:"client_name"`
	TransactionCount int     `json:"transaction_count"`
	GrossCents       int64   `json:"gross_cents"`
	LastOccurredOn   string  `json:"last_occurred_on"`
	RepIDs           []int64 `json:"rep_ids"`
}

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
		enginePlans[i] = EnginePlan(plan)
	}
	return enginePlans, nil
}

type transactionAnalysis struct {
	categories        map[int64]string
	inbox             []UnclassifiedSubject
	unclassifiedCount int
	warnings          []GuardrailWarning
	primaryMax        string
	secondaryMax      string
	hasPrimary        bool
	hasSecondary      bool
	unassigned        int
}

// analyzeTransactions resolves each transaction's category and delegates
// pre-close detection (unclassified items, unassigned items, secondary
// coverage) to commission.AnalyzePreClose. This package only localizes the
// structured warnings into Spanish copy and shapes the unclassified inbox.
func analyzeTransactions(txns []models.Transaction, categorizer *commission.Categorizer, missingPlanCount int) transactionAnalysis {
	a := transactionAnalysis{
		categories: make(map[int64]string, len(txns)),
		inbox:      []UnclassifiedSubject{},
		warnings:   []GuardrailWarning{},
	}
	engineTxns := make([]commission.Transaction, len(txns))
	for i, txn := range txns {
		raw := ""
		if txn.RawCategory != nil {
			raw = *txn.RawCategory
		}
		category := categorizer.Resolve(txn.ClientName, raw)
		a.categories[txn.ID] = category
		engineTxns[i] = engineTransaction(txn, category)
	}

	report := commission.AnalyzePreClose(commission.PreCloseInput{
		Transactions:     engineTxns,
		MissingPlanCount: missingPlanCount,
	})
	a.unclassifiedCount = report.UnclassifiedCount
	a.unassigned = report.UnassignedCount
	a.hasPrimary = report.HasPrimary
	a.hasSecondary = report.HasSecondary
	if !report.PrimaryMaxDate.IsZero() {
		a.primaryMax = report.PrimaryMaxDate.Format("2006-01-02")
	}
	if !report.SecondaryMaxDate.IsZero() {
		a.secondaryMax = report.SecondaryMaxDate.Format("2006-01-02")
	}
	for _, b := range report.Unclassified {
		subject := displayUnclassifiedSubject(b.Subject)
		repIDs := make([]int64, 0, len(b.RepIDs))
		for _, id := range b.RepIDs {
			if n, err := strconv.ParseInt(id, 10, 64); err == nil {
				repIDs = append(repIDs, n)
			}
		}
		a.inbox = append(a.inbox, UnclassifiedSubject{
			Subject:          subject,
			ClientName:       subject,
			TransactionCount: b.TransactionCount,
			GrossCents:       b.GrossCents,
			LastOccurredOn:   b.LastOccurredOn.Format("2006-01-02"),
			RepIDs:           repIDs,
		})
	}
	sort.Slice(a.inbox, func(i, j int) bool {
		if a.inbox[i].TransactionCount != a.inbox[j].TransactionCount {
			return a.inbox[i].TransactionCount > a.inbox[j].TransactionCount
		}
		return a.inbox[i].Subject < a.inbox[j].Subject
	})
	a.warnings = localizeWarnings(report.Warnings)
	return a
}

const unnamedUnclassifiedSubject = "(sin cliente)"

func displayUnclassifiedSubject(subject string) string {
	if subject == "" {
		return unnamedUnclassifiedSubject
	}
	return subject
}

func localizeWarnings(warnings []commission.Warning) []GuardrailWarning {
	localized := make([]GuardrailWarning, 0, len(warnings))
	for _, w := range warnings {
		gw := GuardrailWarning{
			Code:    string(w.Code),
			Count:   w.Count,
			LagDays: w.LagDays,
		}
		switch w.Code {
		case commission.WarningUnclassifiedItems:
			gw.Message = fmt.Sprintf("%d movimiento(s) siguen sin clasificar y necesitan una etiqueta antes del cierre.", w.Count)
			gw.Subjects = make([]string, len(w.Subjects))
			for i, subject := range w.Subjects {
				gw.Subjects[i] = displayUnclassifiedSubject(subject)
			}
			sort.Strings(gw.Subjects)
		case commission.WarningMissingPlan:
			gw.Message = "Hay vendedores con movimientos sin un plan de comisión vigente para este mes."
		case commission.WarningUnassignedTransactions:
			gw.Message = fmt.Sprintf("%d movimiento(s) no tienen vendedor asignado y no entran en ninguna liquidación.", w.Count)
		case commission.WarningMissingSecondary:
			gw.Message = "Faltan los datos secundarios (transferencias/cobranzas) de este período."
		case commission.WarningSecondaryDateLag:
			gw.PrimaryMaxDate = w.PrimaryMaxDate.Format("2006-01-02")
			gw.SecondaryMaxDate = w.SecondaryMaxDate.Format("2006-01-02")
			gw.Message = fmt.Sprintf("Las transferencias llegan hasta el %s, %d día(s) antes que las ventas (%s).", gw.SecondaryMaxDate, w.LagDays, gw.PrimaryMaxDate)
		default:
			gw.Message = w.Message
		}
		localized = append(localized, gw)
	}
	return localized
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
