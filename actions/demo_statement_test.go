package actions

import "testing"

func TestDemoStatementPaysTheFixedDemoPayout(t *testing.T) {
	report, err := DemoStatementReport()
	if err != nil {
		t.Fatal(err)
	}
	if report.Statement.NetPayoutCents != DemoNetPayoutCents {
		t.Fatalf("net payout %d, want %d", report.Statement.NetPayoutCents, DemoNetPayoutCents)
	}
}
