package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/workspaces"
)

// Show sends signed-in users to their workspace and everyone else to the landing page.
func Show(r *web.Request) *web.Response {
	if home := workspaces.Home(r); home != nil {
		return home
	}
	return inertia.Render("Welcome", nil)
}
