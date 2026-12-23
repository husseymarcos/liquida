package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type PeriodStatus string

const (
	PeriodDraft  PeriodStatus = "draft"
	PeriodReview PeriodStatus = "review"
	PeriodClosed PeriodStatus = "closed"
)

const WarningCalculateFailed = "calculate_failed"

type PeriodWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Period struct {
	ID           int64                    `json:"id"`
	WorkspaceID  int64                    `json:"workspace_id"`
	YearMonth    string                   `json:"year_month"`
	Status       PeriodStatus             `json:"status" db:",default"`
	ClosedAt     *time.Time               `json:"closed_at"`
	WarningsJSON db.JSON[[]PeriodWarning] `json:"warnings_json" db:",default"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`

	ImportsCount             *int  `json:"imports_count,omitzero" model:"count"`
	TransactionsCount        *int  `json:"transactions_count,omitzero" model:"count"`
	StatementsNetPayoutCents int64 `json:"statements_net_payout_cents,omitzero" model:"sum=statements.net_payout_cents"`

	Workspace    *Workspace    `json:"workspace,omitzero" model:"belongs_to"`
	Imports      []Import      `json:"imports,omitzero" model:"has_many"`
	Transactions []Transaction `json:"transactions,omitzero" model:"has_many"`
	Statements   []Statement   `json:"statements,omitzero" model:"has_many"`
	Adjustments  []Adjustment  `json:"adjustments,omitzero" model:"has_many"`
}

func ViewPeriod(period *Period) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, period.WorkspaceID)
	}
}

func CreatePeriod(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdatePeriod(period *Period) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, period.WorkspaceID)
	}
}

func DeletePeriod(period *Period) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, period.WorkspaceID)
	}
}
