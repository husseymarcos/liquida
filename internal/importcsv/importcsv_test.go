package importcsv_test

import (
	"strings"
	"testing"

	"go.laravel.com/date"

	"app/internal/importcsv"
)

func TestParseAmountCentsHandlesLATAMAndUSFormats(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  int64
	}{
		{"LATAM thousands and decimals", "1.234,56", 123456},
		{"US thousands and decimals", "1,234.56", 123456},
		{"LATAM millions", "1.234.567,89", 123456789},
		{"US millions", "1,234,567.89", 123456789},
		{"LATAM plain decimals", "1234,56", 123456},
		{"US plain decimals", "1234.56", 123456},
		{"LATAM cents only", "0,50", 50},
		{"US cents only", "0.50", 50},
		{"single digit decimal LATAM", "12,3", 1230},
		{"integer LATAM thousands", "1.234", 123400},
		{"integer US thousands", "1,234", 123400},
		{"integer repeated LATAM", "1.234.567", 123456700},
		{"integer repeated US", "1,234,567", 123456700},
		{"plain integer", "1234", 123400},
		{"zero", "0,00", 0},
		{"negative LATAM", "-1.234,56", -123456},
		{"negative US credit note", "-1,234.56", -123456},
		{"accounting parentheses", "(1.234,56)", -123456},
		{"currency symbol and spaces", "$ 1.234,56", 123456},
		{"trailing decimal comma", "1234,", 123400},
		{"leading decimal comma", ",50", 50},
		{"rounds half up beyond cents", "1,234.567", 123457},
		{"rounds down beyond cents", "1.234,564", 123456},
		{"three-decimal zero integer is decimal", "0.500", 50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := importcsv.ParseAmountCents(tc.input)
			if err != nil {
				t.Fatalf("ParseAmountCents(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("ParseAmountCents(%q) = %d cents, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseAmountCentsRejectsGarbage(t *testing.T) {
	for _, input := range []string{"", "abc", "1.2.3,4.5", "$", "12a34", "--5"} {
		if _, err := importcsv.ParseAmountCents(input); err == nil {
			t.Errorf("ParseAmountCents(%q) succeeded, want error", input)
		}
	}
}

func TestParseDateFormats(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  date.Date
	}{
		{"ISO", "2026-10-05", date.Date{Year: 2026, Month: 10, Day: 5}},
		{"ISO with time", "2026-10-05 13:22:10", date.Date{Year: 2026, Month: 10, Day: 5}},
		{"LATAM day first unambiguous", "25/10/2026", date.Date{Year: 2026, Month: 10, Day: 25}},
		{"US month first unambiguous", "10/25/2026", date.Date{Year: 2026, Month: 10, Day: 25}},
		{"ambiguous reads day first LATAM", "05/10/2026", date.Date{Year: 2026, Month: 10, Day: 5}},
		{"dashes day first", "05-10-2026", date.Date{Year: 2026, Month: 10, Day: 5}},
		{"dots day first", "05.10.2026", date.Date{Year: 2026, Month: 10, Day: 5}},
		{"two digit year", "05/10/26", date.Date{Year: 2026, Month: 10, Day: 5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := importcsv.ParseDateDayFirst(tc.input)
			if err != nil {
				t.Fatalf("ParseDateDayFirst(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("ParseDateDayFirst(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
	for _, input := range []string{"", "ayer", "2026-13-01", "31/02/2026", "13/13/2026"} {
		if _, err := importcsv.ParseDateDayFirst(input); err == nil {
			t.Errorf("ParseDateDayFirst(%q) succeeded, want error", input)
		}
	}
}

var latamMapping = importcsv.ColumnMapping{
	Date: "Fecha", RepCode: "Vendedor", ClientName: "Cliente",
	Category: "Categoría", PaymentMethod: "Método", GrossAmount: "Monto",
	Status: "Estado", ExternalRef: "Ref",
}

const latamCSV = "Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n" +
	"05/10/2026;ANDI;Distribuidora Sur;Bebidas;Tarjeta;1.234,56;confirmada;F-1\n" +
	"06/10/2026;ANDI;Cliente Demo;Bebidas;Efectivo;100,00;DEMO;F-2\n" +
	"07/10/2026;mroi;Quiosco Norte;Snacks;Transferencia;2.500,00;pendiente;F-3\n"

func TestParseAppliesExclusionFilters(t *testing.T) {
	filters := importcsv.FilterRules{Exclude: []importcsv.ExclusionRule{
		{Field: "status", Operator: "eq", Value: "DEMO"},
		{Field: "status", Operator: "neq", Value: "confirmada"},
	}}

	result, err := importcsv.Parse(strings.NewReader(latamCSV), latamMapping, filters)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if result.TotalRows != 3 || result.ExcludedRows != 2 || len(result.Rows) != 1 {
		t.Fatalf("total=%d excluded=%d rows=%d, want 3/2/1", result.TotalRows, result.ExcludedRows, len(result.Rows))
	}
	row := result.Rows[0]
	if row.GrossCents != 123456 || row.ClientName != "Distribuidora Sur" || row.RepCode != "ANDI" {
		t.Errorf("row = %+v, want ANDI 123456 Distribuidora Sur", row)
	}
	if row.RawCategory == nil || *row.RawCategory != "Bebidas" || row.PaymentMethod == nil || *row.PaymentMethod != "Tarjeta" {
		t.Errorf("category/method = %v/%v, want Bebidas/Tarjeta", row.RawCategory, row.PaymentMethod)
	}
}

func TestParseReportsMalformedRowsWithLineNumbers(t *testing.T) {
	csvText := "Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n" +
		"05/10/2026;ANDI;Cliente OK;Bebidas;Tarjeta;1.234,56;confirmada;F-1\n" +
		"no-es-fecha;ANDI;Cliente Malo;Bebidas;Tarjeta;100,00;confirmada;F-2\n" +
		"07/10/2026;ANDI;Cliente Malo 2;Bebidas;Tarjeta;abc;confirmada;F-3\n"

	_, err := importcsv.Parse(strings.NewReader(csvText), latamMapping, importcsv.FilterRules{})
	if err == nil {
		t.Fatal("Parse succeeded, want ParseError")
	}
	for _, want := range []string{"fila 3", "fecha inválida", "fila 4", "monto inválido"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q falta %q", err.Error(), want)
		}
	}
}

func TestParseUSFormatAndMissingMappedColumn(t *testing.T) {
	mapping := latamMapping
	mapping.Date, mapping.RepCode, mapping.ClientName = "Date", "Rep", "Client"
	mapping.Category, mapping.PaymentMethod, mapping.GrossAmount = "Category", "Method", "Amount"
	mapping.Status, mapping.ExternalRef = "Status", "Ref"
	usCSV := "Date,Rep,Client,Category,Method,Amount,Status,Ref\n" +
		"2026-10-05,ANDI,\"Doe, Jane\",Bebidas,Card,\"1,234.56\",confirmed,F-1\n"

	result, err := importcsv.Parse(strings.NewReader(usCSV), mapping, importcsv.FilterRules{})
	if err != nil {
		t.Fatalf("Parse US: %v", err)
	}
	if len(result.Rows) != 1 || result.Rows[0].GrossCents != 123456 || result.Rows[0].ClientName != "Doe, Jane" {
		t.Fatalf("rows = %+v, want one Doe, Jane row at 123456 cents", result.Rows)
	}

	bad := mapping
	bad.GrossAmount = "Monto inexistente"
	if _, err := importcsv.Parse(strings.NewReader(usCSV), bad, importcsv.FilterRules{}); err == nil ||
		!strings.Contains(err.Error(), "gross_amount") {
		t.Errorf("missing mapped column error = %v, want gross_amount named", err)
	}
}

func TestPreviewReturnsHeaderAndFirstRows(t *testing.T) {
	headers, rows, err := importcsv.Preview(strings.NewReader(latamCSV), 2)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if len(headers) != 8 || headers[0] != "Fecha" || headers[5] != "Monto" {
		t.Errorf("headers = %v", headers)
	}
	if len(rows) != 2 || rows[0][2] != "Distribuidora Sur" {
		t.Errorf("rows = %v, want first 2 data rows", rows)
	}
}
