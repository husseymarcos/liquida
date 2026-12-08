package commission

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ErrReconciliationMismatch is the hard pre-close blocker: the sum of
// line commissions, the sum of group subtotals and the claimed statement
// total disagree, or the net payout does not equal commission plus
// adjustments.
var ErrReconciliationMismatch = errors.New("commission: reconciliation mismatch")

// WarningCode identifies a pre-close warning. Warnings never block a
// close on their own; the balance invariant does.
type WarningCode string

const (
	// WarningUnclassifiedItems: lines still fall into "Unclassified".
	WarningUnclassifiedItems WarningCode = "unclassified_items"
	// WarningSecondaryDateLag: secondary transfers end on an earlier
	// day than primary sales, so collections may be missing.
	WarningSecondaryDateLag WarningCode = "secondary_date_lag"
	// WarningMissingSecondary: secondary transfer data was expected
	// for the period but no secondary rows were supplied.
	WarningMissingSecondary WarningCode = "missing_secondary"
)

// Warning is one actionable pre-close finding.
type Warning struct {
	Code    WarningCode
	Message string
	// Count is the number of offending lines (unclassified warnings).
	Count int
	// Subjects holds the distinct unclassified client names, sorted.
	Subjects []string
	// LagDays is how many days the secondary coverage trails the
	// primary coverage (date-lag warnings only).
	LagDays int
	// PrimaryMaxDate and SecondaryMaxDate are the coverage endpoints
	// (date-lag warnings only).
	PrimaryMaxDate   time.Time
	SecondaryMaxDate time.Time
}

// ReconciliationReport is the outcome of a pre-close check. Balanced is
// true only when every hard invariant held; Warnings may still be
// present.
type ReconciliationReport struct {
	Balanced         bool
	LineTotalCents   int64
	GroupTotalCents  int64
	CommissionCents  int64
	AdjustmentsCents int64
	NetPayoutCents   int64
	Warnings         []Warning
}

// ReconcileInput carries the figures under check plus the rows needed
// for warnings. CommissionCents, AdjustmentsCents and NetPayoutCents are
// the *claimed* statement figures; the line and group sums are recomputed
// from the supplied lines and groups, so tampering with any one of the
// three disagreeing sums is detected.
type ReconcileInput struct {
	Lines            []Line
	Groups           []GroupSubtotal
	CommissionCents  int64
	AdjustmentsCents int64
	NetPayoutCents   int64
	Transactions     []Transaction
	// ExpectSecondary requires secondary transfer rows for the period.
	ExpectSecondary bool
}

// Reconcile enforces the hard invariant
//
//	sum(line commissions) == sum(group subtotals) == statement commission
//	statement net payout == commission + adjustments
//
// and collects warnings for unclassified items, secondary date lag and
// missing secondary data. On a hard mismatch it returns the report (with
// the recomputed sums) together with an error wrapping
// ErrReconciliationMismatch; the report is still usable to show both
// sides of the discrepancy.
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

// ReconcileStatement checks a calculated Statement against itself and
// the transactions it was calculated from.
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

	// Unclassified items: from the lines when supplied, otherwise from
	// transactions carrying a pre-resolved category.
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

	// Secondary coverage: the latest secondary date must reach the
	// latest primary date, and secondary data must exist at all when
	// expected. An empty SourceKind counts as primary sales.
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
