package shared

import (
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
