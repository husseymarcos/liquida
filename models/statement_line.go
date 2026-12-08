package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type StatementLine struct {
	ID              int64     `json:"id"`
	WorkspaceID     int64     `json:"workspace_id"`
	StatementID     int64     `json:"statement_id"`
	TransactionID   *int64    `json:"transaction_id"`
	Description     string    `json:"description"`
	BaseCents       int64     `json:"base_cents"`
	RateBps         int       `json:"rate_bps"`
	SplitBps        int       `json:"split_bps"`
	IvaAdjusted     bool      `json:"iva_adjusted" db:",default"`
	CommissionCents int64     `json:"commission_cents"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Workspace   *Workspace   `json:"workspace,omitzero" model:"belongs_to"`
	Statement   *Statement   `json:"statement,omitzero" model:"belongs_to"`
	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}

func ViewStatementLine(line *StatementLine) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, line.WorkspaceID)
	}
}

func CreateStatementLine(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateStatementLine(line *StatementLine) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, line.WorkspaceID)
	}
}

func DeleteStatementLine(line *StatementLine) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, line.WorkspaceID)
	}
}
