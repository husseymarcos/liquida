package workspaces

import (
	"strings"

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

	if dashboard.Period == nil {
		canSetUp, err := auth.Can(r, models.CreatePeriod(workspace.ID))
		if err != nil {
			return web.Fail(err)
		}
		awaits, err := actions.AwaitsOnboarding(r, workspace.ID)
		if err != nil {
			return web.Fail(err)
		}
		if canSetUp && awaits {
			return web.RedirectRoute("workspaces.onboarding.create", "workspace", workspace.ID)
		}
	}

	return inertia.Render("Workspaces/Show", inertia.Props{
		"workspace": shared.Prop(workspace),
		"dashboard": dashboard,
	})
}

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

func Landing(r *web.Request) *web.Response {
	if intended, _ := r.Session().Get("url.intended").(string); strings.TrimSpace(intended) != "" {
		return auth.RedirectIntended("/")
	}
	if home := Home(r); home != nil {
		return home
	}
	return web.Redirect("/")
}
