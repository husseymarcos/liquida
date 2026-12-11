package shared

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// InWorkspace loads the model named by the {param} route parameter,
// scoped to the workspace: another workspace's row is a 404, exactly
// like a missing one. Every domain table carries workspace_id.
func InWorkspace[T any](r *web.Request, workspace models.Workspace, param string) (T, error) {
	return model.Query[T]().WhereEq("workspace_id", workspace.ID).FromRoute(r, param)
}

// WorkspaceAnd loads the {workspace} route model and the {param} route
// model scoped to it. A non-nil response is the failure to return.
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

// FileStem names a rep's statement downloads, such as "ANA1-2026-10".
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
