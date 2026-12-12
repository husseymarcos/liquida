package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	WorkspaceMemberships []WorkspaceMember `json:"workspace_memberships,omitzero" model:"has_many"`
	Workspaces           []Workspace       `json:"workspaces,omitzero" model:"belongs_to_many,table=workspace_members,parent_column=user_id,related_column=workspace_id"`
	Adjustments          []Adjustment      `json:"adjustments,omitzero" model:"has_many,foreign_key=created_by"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
