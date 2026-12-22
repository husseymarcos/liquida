package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/workspaces"
	"app/signuporigin"
)

func Show(r *web.Request) *web.Response {
	if home := workspaces.Home(r); home != nil {
		return home
	}
	signuporigin.Remember(r)
	return inertia.Render("Welcome", nil)
}
