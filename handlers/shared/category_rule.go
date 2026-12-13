package shared

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
)

func CategoryRuleInvalid(err error) *web.Response {
	var validationErr *actions.CategoryRuleValidationError
	if errors.As(err, &validationErr) {
		return web.Invalid(validationErr.Field, validationErr.Message)
	}
	return web.Fail(err)
}
