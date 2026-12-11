// Package adjustments serves manual signed adjustments on a period.
package adjustments

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/shared"
	"app/models"
)

const closedMessage = "Este período ya está cerrado y no se puede modificar."

// StoreAdjustmentForm is one manual signed adjustment. The amount is
// signed integer cents; the reason is required so every cent of a
// payout stays explainable.
type StoreAdjustmentForm struct {
	RepID       int64  `json:"rep_id"`
	AmountCents int64  `json:"amount_cents"`
	Reason      string `json:"reason"`
}

func (StoreAdjustmentForm) Authorize(r *web.Request) error {
	workspace, _, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return auth.DenyAsNotFound()
	}
	return auth.Authorize(r, models.CreateAdjustment(workspace.ID))
}

func (f *StoreAdjustmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RepID, rule.Required, rule.Min(1)).Label("vendedor"),
		rule.Field(&f.AmountCents, rule.Required).Label("monto"),
		rule.Field(&f.Reason, rule.Required, rule.Max(255)).Label("motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}

	form, err := r.Validate[StoreAdjustmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("period", closedMessage)
	}
	if form.AmountCents == 0 {
		return web.Invalid("amount_cents", "El monto no puede ser cero.")
	}
	if strings.TrimSpace(form.Reason) == "" {
		return web.Invalid("reason", "Indicá un motivo para el ajuste.")
	}

	owned, err := model.Query[models.Rep]().
		WhereEq("id", form.RepID).
		WhereEq("workspace_id", workspace.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !owned {
		return web.Invalid("rep_id", "El vendedor seleccionado no pertenece a este espacio.")
	}

	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	adj := models.Adjustment{
		WorkspaceID: workspace.ID,
		PeriodID:    period.ID,
		RepID:       form.RepID,
		AmountCents: form.AmountCents,
		Reason:      strings.TrimSpace(form.Reason),
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &adj); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ajuste creado. Recalculá el período para reflejarlo en las liquidaciones.")
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}

func Destroy(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}

	adj, err := model.Query[models.Adjustment]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		FromRoute(r, "adjustment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteAdjustment(&adj)); err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("period", closedMessage)
	}

	if err := model.Delete(r, &adj); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ajuste eliminado. Recalculá el período.")
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}
