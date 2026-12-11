package actions

import "testing"

func TestDemoStatementMatchesTheLandingPage(t *testing.T) {
	report, err := DemoStatementReport()
	if err != nil {
		t.Fatal(err)
	}
	if report.Statement.NetPayoutCents != DemoNetPayoutCents {
		t.Fatalf("net payout %d, landing shows %d", report.Statement.NetPayoutCents, DemoNetPayoutCents)
	}
}
