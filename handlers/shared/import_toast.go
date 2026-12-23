package shared

import (
	"app/models"
)

func ImportToast(imp models.Import) string {
	if imp.Status == models.ImportFailed {
		return "No pudimos poner en cola " + imp.OriginalFilename + ". Volvé a subirlo con la misma plantilla."
	}
	return "Importación en cola: " + imp.OriginalFilename
}
