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
	WarningUnclassifiedItems WarningCode = "unclassified_items"
	WarningSecondaryDateLag  WarningCode = "secondary_date_lag"
	WarningMissingSecondary  WarningCode = "missing_secondary"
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
}

func Reconcile(input ReconcileInput) (ReconciliationReport, error) {
	report := ReconciliationReport{
		CommissionCents:  input.CommissionCents,
		AdjustmentsCents: input.AdjustmentsCents,
		NetPayoutCents:   input.NetPayoutCents,
		Warnings:         preCloseWarnings(input),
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

func preCloseWarnings(input ReconcileInput) []Warning {
	var warnings []Warning

	unclassified := 0
	subjects := map[string]bool{}
	countUnclassified := func(client string) {
		unclassified++
		if strings.TrimSpace(client) != "" {
			subjects[client] = true
		}
	}
	if len(input.Lines) > 0 {
		for _, line := range input.Lines {
			if line.Unclassified {
				countUnclassified(line.ClientName)
			}
		}
	} else {
		for _, tx := range input.Transactions {
			if strings.EqualFold(strings.TrimSpace(tx.Category), UnclassifiedCategory) {
				countUnclassified(tx.ClientName)
			}
		}
	}
	if unclassified > 0 {
		names := make([]string, 0, len(subjects))
		for name := range subjects {
			names = append(names, name)
		}
		sort.Strings(names)
		warnings = append(warnings, Warning{
			Code:     WarningUnclassifiedItems,
			Message:  fmt.Sprintf("%d item(s) are still Unclassified and need tagging before close", unclassified),
			Count:    unclassified,
			Subjects: names,
		})
	}

	var primaryMax, secondaryMax time.Time
	hasPrimary, hasSecondary := false, false
	for _, tx := range input.Transactions {
		txDate := time.Date(tx.OccurredOn.Year(), tx.OccurredOn.Month(), tx.OccurredOn.Day(), 0, 0, 0, 0, tx.OccurredOn.Location())
		if tx.SourceKind == SourceSecondaryTransfers {
			hasSecondary = true
			if secondaryMax.IsZero() || txDate.After(secondaryMax) {
				secondaryMax = txDate
			}
		} else {
			hasPrimary = true
			if primaryMax.IsZero() || txDate.After(primaryMax) {
				primaryMax = txDate
			}
		}
	}
	if input.ExpectSecondary && !hasSecondary {
		warnings = append(warnings, Warning{
			Code:    WarningMissingSecondary,
			Message: "expected secondary transfer/collection data is missing for this period",
		})
	} else if hasPrimary && hasSecondary && secondaryMax.Before(primaryMax) {
		lag := int(primaryMax.Sub(secondaryMax).Hours() / 24)
		warnings = append(warnings, Warning{
			Code:             WarningSecondaryDateLag,
			Message:          fmt.Sprintf("secondary transfers only reach %s while primary sales reach %s (%d day(s) behind)", secondaryMax.Format("2006-01-02"), primaryMax.Format("2006-01-02"), lag),
			LagDays:          lag,
			PrimaryMaxDate:   primaryMax,
			SecondaryMaxDate: secondaryMax,
		})
	}
	return warnings
}
