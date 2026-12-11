package shared

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type WorkspaceProp struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func Prop(workspace models.Workspace) WorkspaceProp {
	return WorkspaceProp{ID: workspace.ID, Name: workspace.Name, Slug: workspace.Slug}
}

func Workspace(r *web.Request) (models.Workspace, error) {
	return model.FromRoute[models.Workspace](r, "workspace")
}
