package feature_test

import (
	"strings"
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestTheDemoStatementDownloads(t *testing.T) {
	client := tests.New(t)

	pdf := client.Get("/demo/liquidacion.pdf").AssertOK().AssertHeader("Content-Type", "application/pdf")
	client.Get("/demo/auditoria.csv").AssertOK()

	// The promo sale shows its effective rate (4 % + 1 % promo), never the base rate.
	if !strings.Contains(pdf.Body, "(5 %*)") {
		t.Error("demo PDF does not show the promo sale's effective rate 5 %*")
	}
}
