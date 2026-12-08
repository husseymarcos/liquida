package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Adjustment struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	PeriodID    int64     `json:"period_id"`
	RepID       int64     `json:"rep_id"`
	AmountCents int64     `json:"amount_cents"`
	Reason      string    `json:"reason"`
	CreatedBy   int64     `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	Period    *Period    `json:"period,omitzero" model:"belongs_to"`
	Rep       *Rep       `json:"rep,omitzero" model:"belongs_to"`
	Creator   *User      `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}

func ViewAdjustment(adjustment *Adjustment) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, adjustment.WorkspaceID)
	}
}

func CreateAdjustment(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateAdjustment(adjustment *Adjustment) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, adjustment.WorkspaceID)
	}
}

func DeleteAdjustment(adjustment *Adjustment) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, adjustment.WorkspaceID)
	}
}
