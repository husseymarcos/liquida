package shared

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func PeriodClosedInvalid(field string) *web.Response {
	return web.Invalid(field, actions.PeriodClosedMessage)
}

func GuardOpenPeriod(period models.Period, field string) *web.Response {
	if err := actions.RequireOpenPeriod(period); err != nil {
		return PeriodClosedInvalid(field)
	}
	return nil
}

func InvalidIfPeriodClosed(err error, field string) *web.Response {
	if errors.Is(err, actions.ErrPeriodClosed) {
		return PeriodClosedInvalid(field)
	}
	return nil
}

func DenyPeriodClosed() *web.Response {
	return web.Fail(auth.Deny(actions.PeriodClosedMessage))
}
