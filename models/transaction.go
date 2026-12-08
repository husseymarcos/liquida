package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

type Transaction struct {
	ID               int64      `json:"id"`
	WorkspaceID      int64      `json:"workspace_id"`
	PeriodID         int64      `json:"period_id"`
	ImportID         int64      `json:"import_id"`
	RepID            *int64     `json:"rep_id"`
	OccurredOn       date.Date  `json:"occurred_on"`
	ExternalRef      *string    `json:"external_ref"`
	ClientName       string     `json:"client_name"`
	RawCategory      *string    `json:"raw_category"`
	ResolvedCategory *string    `json:"resolved_category"`
	PaymentMethod    *string    `json:"payment_method"`
	GrossCents       int64      `json:"gross_cents"`
	SourceKind       SourceKind `json:"source_kind"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Workspace      *Workspace      `json:"workspace,omitzero" model:"belongs_to"`
	Period         *Period         `json:"period,omitzero" model:"belongs_to"`
	Import         *Import         `json:"import,omitzero" model:"belongs_to"`
	Rep            *Rep            `json:"rep,omitzero" model:"belongs_to"`
	StatementLines []StatementLine `json:"statement_lines,omitzero" model:"has_many"`
}

func ViewTransaction(txn *Transaction) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, txn.WorkspaceID)
	}
}

func CreateTransaction(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateTransaction(txn *Transaction) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, txn.WorkspaceID)
	}
}

func DeleteTransaction(txn *Transaction) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, txn.WorkspaceID)
	}
}
