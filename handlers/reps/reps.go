package reps

import (
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/shared"
	"app/internal/names"
	"app/models"
)

type repProp struct {
	ID        int64   `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Email     *string `json:"email"`
	Active    bool    `json:"active"`
	PortalURL string  `json:"portal_url"`
}

func toProp(rep models.Rep) repProp {
	return repProp{
		ID:        rep.ID,
		Code:      rep.Code,
		Name:      rep.Name,
		Email:     rep.Email,
		Active:    rep.Active,
		PortalURL: "/s/" + rep.PortalToken,
	}
}

func Index(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	reps, err := model.Query[models.Rep]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canWrite, err := auth.Can(r, models.CreateRep(workspace.ID))
	if err != nil {
		return web.Fail(err)
	}

	props := make([]repProp, len(reps))
	for i, rep := range reps {
		props[i] = toProp(rep)
	}

	return inertia.Render("Reps/Index", inertia.Props{
		"workspace": shared.Prop(workspace),
		"reps":      props,
		"canWrite":  canWrite,
	})
}

func Create(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateRep(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reps/Create", inertia.Props{
		"workspace": shared.Prop(workspace),
	})
}

type StoreRep struct {
	Code   string  `json:"code" transform:"uppercase"`
	Name   string  `json:"name"`
	Email  *string `json:"email" transform:"lowercase"`
	Active bool    `json:"active"`
}

func (StoreRep) Authorize(r *web.Request) error {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.CreateRep(workspace.ID))
}

func (f *StoreRep) Rules(r *web.Request) (validation.Rules, error) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Code,
			rule.Bail,
			rule.Required,
			rule.Max(255),
			model.Unique[models.Rep]().Where("workspace_id", workspace.ID),
			distinctCode(workspace.ID, models.Rep{}),
		).Label("código"),
		rule.Field(&f.Name, rule.Required, rule.Max(255)).Label("nombre"),
		rule.Field(&f.Email, rule.Email, rule.Max(255)).Label("correo"),
	), nil
}

// distinctCode rejects a code that imports couldn't tell apart from another rep's.
func distinctCode(workspaceID int64, current models.Rep) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		if field.String() == current.Code {
			return nil
		}
		reps, err := model.Query[models.Rep]().
			WhereEq("workspace_id", workspaceID).
			WhereNe("id", current.ID).
			Get(ctx)
		if err != nil {
			return err
		}
		for _, rep := range reps {
			if names.Same(rep.Code, field.String()) {
				return field.Fail("Ese código se confunde con el de " + rep.Name + " (" + rep.Code + ").")
			}
		}
		return nil
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRep]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.GeneratePortalToken()
	if err != nil {
		return web.Fail(err)
	}

	rep := models.Rep{
		WorkspaceID: workspace.ID,
		Code:        form.Code,
		Name:        form.Name,
		Email:       form.Email,
		Active:      form.Active,
		PortalToken: token,
	}
	if err := model.Create(r, &rep); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Vendedor creado.")
	return web.RedirectRoute("workspaces.reps.index", "workspace", workspace.ID)
}

func Edit(r *web.Request) *web.Response {
	workspace, rep, resp := shared.WorkspaceAnd[models.Rep](r, "rep")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdateRep(&rep)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reps/Edit", inertia.Props{
		"workspace": shared.Prop(workspace),
		"rep":       toProp(rep),
	})
}

type UpdateRep struct {
	Code   validation.Sometimes[string]  `json:"code" transform:"uppercase"`
	Name   validation.Sometimes[string]  `json:"name"`
	Email  validation.Sometimes[*string] `json:"email" transform:"lowercase"`
	Active validation.Sometimes[bool]    `json:"active"`
}

func (UpdateRep) Authorize(r *web.Request) error {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return err
	}

	rep, err := shared.InWorkspace[models.Rep](r, workspace, "rep")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateRep(&rep))
}

func (f *UpdateRep) Rules(r *web.Request) (validation.Rules, error) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return validation.Rules{}, err
	}

	rep, err := model.FromRoute[models.Rep](r, "rep")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Code,
			rule.Bail,
			rule.Required,
			rule.Max(255),
			model.Unique[models.Rep]().Where("workspace_id", workspace.ID).Ignore(rep),
			distinctCode(workspace.ID, rep),
		).Label("código"),
		rule.Field(&f.Name, rule.Required, rule.Max(255)).Label("nombre"),
		rule.Field(&f.Email, rule.Email, rule.Max(255)).Label("correo"),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateRep]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, rep, resp := shared.WorkspaceAnd[models.Rep](r, "rep")
	if resp != nil {
		return resp
	}

	if err := model.Update(r, &rep, db.Values{
		"code":   form.Code,
		"name":   form.Name,
		"email":  form.Email,
		"active": form.Active,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Vendedor actualizado.")
	return web.RedirectRoute("workspaces.reps.index", "workspace", workspace.ID)
}

func RotatePortalToken(r *web.Request) *web.Response {
	workspace, rep, resp := shared.WorkspaceAnd[models.Rep](r, "rep")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdateRep(&rep)); err != nil {
		return web.Fail(err)
	}

	token, err := models.GeneratePortalToken()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &rep, db.Values{"portal_token": token}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Enlace del portal actualizado. El enlace anterior dejó de funcionar.")
	return web.RedirectRoute("workspaces.reps.index", "workspace", workspace.ID)
}

func Destroy(r *web.Request) *web.Response {
	workspace, rep, resp := shared.WorkspaceAnd[models.Rep](r, "rep")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.DeleteRep(&rep)); err != nil {
		return web.Fail(err)
	}

	hasStatements, err := model.Query[models.Statement]().WhereEq("rep_id", rep.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	hasTransactions, err := model.Query[models.Transaction]().WhereEq("rep_id", rep.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasStatements || hasTransactions {
		return web.Fail(auth.Deny("Este vendedor tiene liquidaciones o movimientos asociados y no se puede eliminar. Desactivalo en su lugar."))
	}

	if err := model.Delete(r, &rep); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Vendedor eliminado.")
	return web.RedirectRoute("workspaces.reps.index", "workspace", workspace.ID)
}
