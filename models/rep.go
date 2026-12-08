package models

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"go.laravel.com/auth"
)

type Rep struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Email       *string   `json:"email"`
	Active      bool      `json:"active" db:",default"`
	PortalToken string    `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Workspace       *Workspace       `json:"workspace,omitzero" model:"belongs_to"`
	CommissionPlans []CommissionPlan `json:"commission_plans,omitzero" model:"has_many"`
	Transactions    []Transaction    `json:"transactions,omitzero" model:"has_many"`
	Statements      []Statement      `json:"statements,omitzero" model:"has_many"`
	Adjustments     []Adjustment     `json:"adjustments,omitzero" model:"has_many"`
}

func GeneratePortalToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func ViewRep(rep *Rep) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, rep.WorkspaceID)
	}
}

func CreateRep(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateRep(rep *Rep) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, rep.WorkspaceID)
	}
}

func DeleteRep(rep *Rep) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, rep.WorkspaceID)
	}
}
