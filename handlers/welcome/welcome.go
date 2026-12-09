package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/workspaces"
)

func Show(r *web.Request) *web.Response {
	if home := workspaces.Home(r); home != nil {
		return home
	}
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version})
}
