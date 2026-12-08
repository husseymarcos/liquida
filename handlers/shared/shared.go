package shared

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// WorkspaceProp is the workspace summary every admin page receives.
type WorkspaceProp struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func Prop(workspace models.Workspace) WorkspaceProp {
	return WorkspaceProp{ID: workspace.ID, Name: workspace.Name, Slug: workspace.Slug}
}

// Workspace loads the workspace named by the {workspace} route parameter.
// A missing workspace fails with a 404.
func Workspace(r *web.Request) (models.Workspace, error) {
	return model.FromRoute[models.Workspace](r, "workspace")
}

func NotFound() *web.Response {
	return web.Abort(http.StatusNotFound)
}
