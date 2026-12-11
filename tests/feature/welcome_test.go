package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestTheDemoStatementDownloads(t *testing.T) {
	client := tests.New(t)

	client.Get("/demo/liquidacion.pdf").AssertOK().AssertHeader("Content-Type", "application/pdf")
	client.Get("/demo/auditoria.csv").AssertOK()
}
