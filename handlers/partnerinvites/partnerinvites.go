package partnerinvites

import (
	"go.laravel.com/web"

	"app/models"
	"app/partnerinvite"
)

func Show(r *web.Request) *web.Response {
	if err := partnerinvite.Open(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	return web.Redirect(partnerinvite.URL)
}

func Destroy(r *web.Request) *web.Response {
	if err := partnerinvite.Dismiss(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
