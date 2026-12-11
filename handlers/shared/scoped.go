package shared

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func InWorkspace[T any](r *web.Request, workspace models.Workspace, param string) (T, error) {
	return model.Query[T]().WhereEq("workspace_id", workspace.ID).FromRoute(r, param)
}

func WorkspaceAnd[T any](r *web.Request, param string) (models.Workspace, T, *web.Response) {
	var found T
	workspace, err := Workspace(r)
	if err != nil {
		return workspace, found, web.Fail(err)
	}
	found, err = InWorkspace[T](r, workspace, param)
	if err != nil {
		return workspace, found, web.Fail(err)
	}
	return workspace, found, nil
}

func FileStem(repCode, yearMonth string) string {
	var out strings.Builder
	for _, r := range repCode {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
		default:
			out.WriteByte('-')
		}
	}
	stem := strings.Trim(out.String(), "-")
	if stem == "" {
		stem = "vendedor"
	}
	return stem + "-" + yearMonth
}
