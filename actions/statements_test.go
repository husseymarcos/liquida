package actions

import (
	"errors"
	"testing"

	"app/models"
)

func TestVerifyStatementReportAcceptsBalancedStatementWithoutFrozenGroups(t *testing.T) {
	gross := int64(10000)
	report := StatementReport{
		Statement: models.Statement{GrossVolumeCents: 10000, CommissionCents: 500, AdjustmentsCents: 100, NetPayoutCents: 600},
		Lines: []StatementLineDetail{
			{Line: models.StatementLine{CommissionCents: 500}, GrossCents: &gross},
		},
		Adjustments: []models.SnapshotAdjustment{{AmountCents: 100, Reason: "bono"}},
	}
	if err := VerifyStatementReport(report); err != nil {
		t.Fatalf("balanced statement without groups: %v", err)
	}

	report.Statement.CommissionCents = 499
	report.Statement.NetPayoutCents = 599
	if err := VerifyStatementReport(report); !errors.Is(err, ErrStatementUnbalanced) {
		t.Fatalf("lines 500 vs commission 499 without groups: err = %v, want ErrStatementUnbalanced", err)
	}
}
