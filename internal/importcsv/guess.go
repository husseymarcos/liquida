package importcsv

import (
	"strings"
	"unicode"

	"app/internal/names"
)

var headerKeywords = []struct {
	field    LogicalField
	keywords []string
}{
	{FieldDate, []string{"fecha", "date", "dia"}},
	{FieldRepCode, []string{"vendedor", "gestor", "representante", "seller"}},
	{FieldClientName, []string{"cliente", "client", "razon", "comprador"}},
	{FieldCategory, []string{"rubro", "categoria", "category", "producto"}},
	{FieldPaymentMethod, []string{"metodo", "medio", "pago", "payment", "method"}},
	{FieldGrossAmount, []string{"importe", "monto", "amount", "total", "valor", "gross"}},
	{FieldStatus, []string{"estado", "status", "situacion"}},
	{FieldExternalRef, []string{"referencia", "comprobante", "factura"}},
}

func GuessMapping(headers []string) ColumnMapping {
	guesses := make(map[LogicalField]string, len(headerKeywords))
	used := make([]bool, len(headers))
	for _, candidate := range headerKeywords {
		if i := findHeader(headers, used, candidate.keywords); i >= 0 {
			guesses[candidate.field] = headers[i]
			used[i] = true
		}
	}
	return ColumnMapping{
		Date:          guesses[FieldDate],
		RepCode:       guesses[FieldRepCode],
		ClientName:    guesses[FieldClientName],
		Category:      guesses[FieldCategory],
		PaymentMethod: guesses[FieldPaymentMethod],
		GrossAmount:   guesses[FieldGrossAmount],
		Status:        guesses[FieldStatus],
		ExternalRef:   guesses[FieldExternalRef],
	}
}

func findHeader(headers []string, used []bool, keywords []string) int {
	for _, keyword := range keywords {
		for i, header := range headers {
			if used[i] {
				continue
			}
			for _, word := range strings.FieldsFunc(names.Fold(header), func(r rune) bool { return !unicode.IsLetter(r) }) {
				if strings.HasPrefix(word, keyword) {
					return i
				}
			}
		}
	}
	return -1
}
