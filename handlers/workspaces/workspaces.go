// Package workspaces serves the workspace home: the commission
// dashboard for one period.
package workspaces

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/models"
)

type ShowQuery struct {
	Period int64 `json:"period"`
}

func Show(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[ShowQuery]()
	if err != nil {
		return web.Fail(err)
	}

	dashboard, err := actions.LoadDashboard(r, workspace, query.Period)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/Show", inertia.Props{
		"workspace": shared.Prop(workspace),
		"dashboard": dashboard,
	})
}

// Home sends a signed-in user to their first workspace, or nil when
// they belong to none.
func Home(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return nil
	}
	membership, err := model.Query[models.WorkspaceMember]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		First(r)
	if err != nil {
		return nil
	}
	return web.RedirectRoute("workspaces.show", "workspace", membership.WorkspaceID)
}
