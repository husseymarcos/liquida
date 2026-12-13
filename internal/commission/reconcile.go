package commission

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var ErrReconciliationMismatch = errors.New("commission: reconciliation mismatch")

type WarningCode string

const (
	WarningUnclassifiedItems      WarningCode = "unclassified_items"
	WarningSecondaryDateLag       WarningCode = "secondary_date_lag"
	WarningMissingSecondary       WarningCode = "missing_secondary"
	WarningMissingPlan            WarningCode = "missing_plan"
	WarningUnassignedTransactions WarningCode = "unassigned_transactions"
)

type Warning struct {
	Code             WarningCode
	Message          string
	Count            int
	Subjects         []string
	LagDays          int
	PrimaryMaxDate   time.Time
	SecondaryMaxDate time.Time
}

type ReconciliationReport struct {
	Balanced         bool
	LineTotalCents   int64
	GroupTotalCents  int64
	CommissionCents  int64
	AdjustmentsCents int64
	NetPayoutCents   int64
	Warnings         []Warning
}

type ReconcileInput struct {
	Lines            []Line
	Groups           []GroupSubtotal
	CommissionCents  int64
	AdjustmentsCents int64
	NetPayoutCents   int64
	Transactions     []Transaction
	ExpectSecondary  bool
	MissingPlanCount int
}

func Reconcile(input ReconcileInput) (ReconciliationReport, error) {
	report := ReconciliationReport{
		CommissionCents:  input.CommissionCents,
		AdjustmentsCents: input.AdjustmentsCents,
		NetPayoutCents:   input.NetPayoutCents,
		Warnings: AnalyzePreClose(PreCloseInput{
			Transactions:     input.Transactions,
			Lines:            input.Lines,
			MissingPlanCount: input.MissingPlanCount,
			ExpectSecondary:  input.ExpectSecondary,
		}).Warnings,
	}
	for _, line := range input.Lines {
		report.LineTotalCents += line.CommissionCents
	}
	for _, group := range input.Groups {
		report.GroupTotalCents += group.CommissionCents
	}

	var mismatches []error
	if report.LineTotalCents != report.GroupTotalCents {
		mismatches = append(mismatches, fmt.Errorf("line sum %d != group subtotal sum %d", report.LineTotalCents, report.GroupTotalCents))
	}
	if report.GroupTotalCents != input.CommissionCents {
		mismatches = append(mismatches, fmt.Errorf("group subtotal sum %d != statement commission %d", report.GroupTotalCents, input.CommissionCents))
	}
	if input.NetPayoutCents != input.CommissionCents+input.AdjustmentsCents {
		mismatches = append(mismatches, fmt.Errorf("net payout %d != commission %d + adjustments %d", input.NetPayoutCents, input.CommissionCents, input.AdjustmentsCents))
	}
	report.Balanced = len(mismatches) == 0
	if !report.Balanced {
		return report, fmt.Errorf("%w: %w", ErrReconciliationMismatch, errors.Join(mismatches...))
	}
	return report, nil
}

func ReconcileStatement(stmt Statement, transactions []Transaction, expectSecondary bool) (ReconciliationReport, error) {
	return Reconcile(ReconcileInput{
		Lines:            stmt.Lines,
		Groups:           stmt.Groups,
		CommissionCents:  stmt.CommissionCents,
		AdjustmentsCents: stmt.AdjustmentsCents,
		NetPayoutCents:   stmt.NetPayoutCents,
		Transactions:     transactions,
		ExpectSecondary:  expectSecondary,
	})
}

// PreCloseInput is the period-level snapshot the pre-close analysis runs on.
// Transactions carry resolved categories; an empty RepID means no rep is
// assigned. When Lines are present (a calculated statement), unclassified
// detection reads them instead of the transactions.
type PreCloseInput struct {
	Transactions     []Transaction
	Lines            []Line
	MissingPlanCount int
	ExpectSecondary  bool
}

// UnclassifiedBucket aggregates the unclassified items sharing one subject.
// Subject is the trimmed client name and may be empty for unnamed items.
type UnclassifiedBucket struct {
	Subject          string
	TransactionCount int
	GrossCents       int64
	LastOccurredOn   time.Time
	RepIDs           []string
}

// PreCloseReport is the structured result of AnalyzePreClose: warning codes,
// counts, subjects and coverage dates without any localized copy.
type PreCloseReport struct {
	Warnings          []Warning
	Unclassified      []UnclassifiedBucket
	UnclassifiedCount int
	UnassignedCount   int
	PrimaryMaxDate    time.Time
	SecondaryMaxDate  time.Time
	HasPrimary        bool
	HasSecondary      bool
}

// AnalyzePreClose is the single source of truth for pre-close warning
// detection. Warning order is stable: unclassified items, missing plan,
// unassigned transactions, then secondary coverage. Missing secondary data
// fires when secondary data is expected or when primary sales exist without
// any secondary data.
func AnalyzePreClose(input PreCloseInput) PreCloseReport {
	report := PreCloseReport{Unclassified: []UnclassifiedBucket{}}

	type bucket struct {
		subject string
		count   int
		gross   int64
		last    time.Time
		repIDs  map[string]bool
	}
	buckets := map[string]*bucket{}
	addUnclassified := func(subject string, gross int64, occurredOn time.Time, repID string) {
		subject = strings.TrimSpace(subject)
		b, ok := buckets[subject]
		if !ok {
			b = &bucket{subject: subject, repIDs: map[string]bool{}}
			buckets[subject] = b
		}
		b.count++
		b.gross += gross
		d := dateOnly(occurredOn)
		if b.last.IsZero() || d.After(b.last) {
			b.last = d
		}
		if strings.TrimSpace(repID) != "" {
			b.repIDs[repID] = true
		}
		report.UnclassifiedCount++
	}
	if len(input.Lines) > 0 {
		for _, line := range input.Lines {
			if line.Unclassified {
				addUnclassified(line.ClientName, line.GrossCents, line.OccurredOn, line.RepID)
			}
		}
	} else {
		for _, tx := range input.Transactions {
			if strings.EqualFold(strings.TrimSpace(tx.Category), UnclassifiedCategory) {
				addUnclassified(tx.ClientName, tx.GrossCents, tx.OccurredOn, tx.RepID)
			}
		}
	}
	subjects := make([]string, 0, len(buckets))
	for subject := range buckets {
		subjects = append(subjects, subject)
	}
	sort.Strings(subjects)
	for _, subject := range subjects {
		b := buckets[subject]
		repIDs := make([]string, 0, len(b.repIDs))
		for id := range b.repIDs {
			repIDs = append(repIDs, id)
		}
		sort.Strings(repIDs)
		report.Unclassified = append(report.Unclassified, UnclassifiedBucket{
			Subject:          b.subject,
			TransactionCount: b.count,
			GrossCents:       b.gross,
			LastOccurredOn:   b.last,
			RepIDs:           repIDs,
		})
	}

	for _, tx := range input.Transactions {
		if strings.TrimSpace(tx.RepID) == "" {
			report.UnassignedCount++
		}
		d := dateOnly(tx.OccurredOn)
		if tx.SourceKind == SourceSecondaryTransfers {
			report.HasSecondary = true
			if report.SecondaryMaxDate.IsZero() || d.After(report.SecondaryMaxDate) {
				report.SecondaryMaxDate = d
			}
		} else {
			report.HasPrimary = true
			if report.PrimaryMaxDate.IsZero() || d.After(report.PrimaryMaxDate) {
				report.PrimaryMaxDate = d
			}
		}
	}

	if report.UnclassifiedCount > 0 {
		report.Warnings = append(report.Warnings, Warning{
			Code:     WarningUnclassifiedItems,
			Message:  fmt.Sprintf("%d item(s) are still Unclassified and need tagging before close", report.UnclassifiedCount),
			Count:    report.UnclassifiedCount,
			Subjects: subjects,
		})
	}
	if input.MissingPlanCount > 0 {
		report.Warnings = append(report.Warnings, Warning{
			Code:    WarningMissingPlan,
			Message: fmt.Sprintf("%d rep(s) have transactions but no active commission plan for this period", input.MissingPlanCount),
			Count:   input.MissingPlanCount,
		})
	}
	if report.UnassignedCount > 0 {
		report.Warnings = append(report.Warnings, Warning{
			Code:    WarningUnassignedTransactions,
			Message: fmt.Sprintf("%d item(s) have no rep assigned and belong to no statement", report.UnassignedCount),
			Count:   report.UnassignedCount,
		})
	}
	if !report.HasSecondary && (input.ExpectSecondary || report.HasPrimary) {
		report.Warnings = append(report.Warnings, Warning{
			Code:    WarningMissingSecondary,
			Message: "expected secondary transfer/collection data is missing for this period",
		})
	} else if report.HasPrimary && report.HasSecondary && report.SecondaryMaxDate.Before(report.PrimaryMaxDate) {
		lag := int(report.PrimaryMaxDate.Sub(report.SecondaryMaxDate).Hours() / 24)
		report.Warnings = append(report.Warnings, Warning{
			Code:             WarningSecondaryDateLag,
			Message:          fmt.Sprintf("secondary transfers only reach %s while primary sales reach %s (%d day(s) behind)", report.SecondaryMaxDate.Format("2006-01-02"), report.PrimaryMaxDate.Format("2006-01-02"), lag),
			LagDays:          lag,
			PrimaryMaxDate:   report.PrimaryMaxDate,
			SecondaryMaxDate: report.SecondaryMaxDate,
		})
	}
	if report.Warnings == nil {
		report.Warnings = []Warning{}
	}
	return report
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
