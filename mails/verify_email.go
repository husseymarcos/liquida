package mails

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/models"
)

type VerifyEmail struct {
	Name string
	URL  string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		Subject: "Confirmá tu correo en Liquida",
		View:    "mails.verify-email",
		Data:    m,
	}
}

func SendVerificationLink(r *web.Request, user *models.User) error {
	return auth.SendVerificationLinkWith(r, user, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, VerifyEmail{Name: firstName(user.Name), URL: link})
	})
}

func firstName(name string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")
	return first
}
