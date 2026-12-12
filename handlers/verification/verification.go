package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/handlers/workspaces"
	"app/mails"
	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return workspaces.Landing(r)
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return workspaces.Landing(r)
	}

	if err := mails.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Te mandamos un enlace nuevo. Revisá tu bandeja de entrada.")
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		return web.RedirectRoute("verification.notice").
			With("status", "El enlace venció o no es válido. Pedí uno nuevo.")
	case err != nil:
		return web.Fail(err)
	}

	return workspaces.Landing(r).With("status", "¡Listo! Tu correo está verificado.")
}
