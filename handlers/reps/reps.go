package reps

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/shared"
	"app/models"
)

// repProp is the rep shape sent to Inertia pages. The portal token never
// leaves the server as a bare field; pages get the copyable portal path.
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

func workspaceAndRep(r *web.Request) (models.Workspace, models.Rep, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return workspace, models.Rep{}, web.Fail(err)
	}

	rep, err := model.FromRoute[models.Rep](r, "rep")
	if err != nil {
		return workspace, rep, web.Fail(err)
	}
	if rep.WorkspaceID != workspace.ID {
		return workspace, rep, shared.NotFound()
	}

	return workspace, rep, nil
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
		).Label("código"),
		rule.Field(&f.Name, rule.Required, rule.Max(255)).Label("nombre"),
		rule.Field(&f.Email, rule.Email, rule.Max(255)).Label("correo"),
	), nil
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
	workspace, rep, resp := workspaceAndRep(r)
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

	rep, err := model.FromRoute[models.Rep](r, "rep")
	if err != nil {
		return err
	}
	if rep.WorkspaceID != workspace.ID {
		return auth.DenyAsNotFound()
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

	workspace, rep, resp := workspaceAndRep(r)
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

// RotatePortalToken replaces the rep's portal token with a fresh
// unguessable one. The previous token stops working immediately
// because portal lookup is an exact match against this column.
func RotatePortalToken(r *web.Request) *web.Response {
	workspace, rep, resp := workspaceAndRep(r)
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
	workspace, rep, resp := workspaceAndRep(r)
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
