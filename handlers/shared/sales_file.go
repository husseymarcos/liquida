package shared

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func SalesFileRules() []validation.Rule {
	return []validation.Rule{
		rule.Bail,
		rule.Required.Message("Elegí el archivo con las ventas."),
		rule.Extensions("csv", "tsv", "txt").Message("Todavía no leemos ese formato. Copiá las celdas en Excel y pegalas acá, o guardá el archivo como CSV."),
		rule.Max(16384).Message("El archivo supera los 16 MB."),
	}
}
