package importcsv_test

import (
	"strings"
	"testing"

	"app/internal/importcsv"
)

func TestGuessMappingRecognizesCommonHeaders(t *testing.T) {
	cases := []struct {
		name    string
		headers []string
		want    importcsv.ColumnMapping
	}{
		{
			"Spanish with accents",
			[]string{"Fecha", "Vendedor", "Cliente", "Categoría", "Método de pago", "Importe", "Situación"},
			importcsv.ColumnMapping{Date: "Fecha", RepCode: "Vendedor", ClientName: "Cliente", Category: "Categoría", PaymentMethod: "Método de pago", GrossAmount: "Importe", Status: "Situación"},
		},
		{
			"prefers the more specific amount and ignores lookalikes",
			[]string{"FECHA_VENTA", "Total unidades", "Razón social", "Monto", "Reparto"},
			importcsv.ColumnMapping{Date: "FECHA_VENTA", ClientName: "Razón social", GrossAmount: "Monto"},
		},
		{"unknown headers stay unmapped", []string{"Emisión", "Quién"}, importcsv.ColumnMapping{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := importcsv.GuessMapping(tc.headers); got != tc.want {
				t.Errorf("GuessMapping(%v) = %+v, want %+v", tc.headers, got, tc.want)
			}
		})
	}
}

func TestParseReadsExcelWindows1252Exports(t *testing.T) {
	csv := "Fecha;Vendedor;Cliente;Monto\n01/11/2026;Mart\xedn G\xf3mez;Almac\xe9n;100,00\n"

	result, err := importcsv.Parse(strings.NewReader(csv), importcsv.ColumnMapping{
		Date: "Fecha", RepCode: "Vendedor", ClientName: "Cliente", GrossAmount: "Monto",
	}, importcsv.FilterRules{})
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Rows[0]; got.RepCode != "Martín Gómez" || got.ClientName != "Almacén" {
		t.Errorf("row = %+v, want decoded names", got)
	}
}
