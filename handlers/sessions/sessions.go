// Package sessions serves the minimal login/logout pages.
//
// New applications leave authentication routes to the app; Liquida
// needs the login page so the authenticated import screens are
// reachable in a browser. Registration and password resets are a
// separate slice.
package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// LoginForm is the sign-in form.
type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos. Esperá un minuto y probá de nuevo."))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	// Deep links win; otherwise land on the first workspace's imports.
	if intended, _ := r.Session().Get("url.intended").(string); strings.TrimSpace(intended) != "" {
		return auth.RedirectIntended("/")
	}
	user := r.User[models.User]()
	if user != nil {
		membership, err := model.Query[models.WorkspaceMember]().
			WhereEq("user_id", user.ID).
			OrderBy("id").
			First(r)
		if err == nil {
			return web.RedirectRoute("workspaces.import-templates.index", "workspace", membership.WorkspaceID)
		}
	}

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.Redirect("/")
}
