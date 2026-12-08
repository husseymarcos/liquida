package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categoryrules"
	"app/handlers/plans"
	"app/handlers/reps"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	workspace := route.Prefix("/workspaces/{workspace}").Name("workspaces.")
	workspace.Resource("reps", routing.Resource{
		Index:   reps.Index,
		Create:  reps.Create,
		Store:   reps.Store,
		Edit:    reps.Edit,
		Update:  reps.Update,
		Destroy: reps.Destroy,
	})
	workspace.Resource("plans", routing.Resource{
		Index:   plans.Index,
		Create:  plans.Create,
		Store:   plans.Store,
		Edit:    plans.Edit,
		Update:  plans.Update,
		Destroy: plans.Destroy,
	})
	workspace.Resource("category-rules", routing.Resource{
		Parameter: "category_rule",
		Index:     categoryrules.Index,
		Create:    categoryrules.Create,
		Store:     categoryrules.Store,
		Edit:      categoryrules.Edit,
		Update:    categoryrules.Update,
		Destroy:   categoryrules.Destroy,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
