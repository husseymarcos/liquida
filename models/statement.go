package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type StatementStatus string

const (
	StatementDraft StatementStatus = "draft"
	StatementFinal StatementStatus = "final"
)

func (s StatementStatus) Label() string {
	if s == StatementFinal {
		return "Período cerrado"
	}
	return "Borrador"
}

type SummaryGroup struct {
	Category        string `json:"category"`
	PaymentMethod   string `json:"payment_method"`
	LineCount       int    `json:"line_count"`
	GrossCents      int64  `json:"gross_cents"`
	BaseCents       int64  `json:"base_cents"`
	CommissionCents int64  `json:"commission_cents"`
}

type SnapshotAdjustment struct {
	AmountCents  int64  `json:"amount_cents"`
	Reason       string `json:"reason"`
	AdjustmentID int64  `json:"adjustment_id"`
}

type StatementSummary struct {
	Groups            []SummaryGroup       `json:"groups"`
	BaseVolumeCents   int64                `json:"base_volume_cents"`
	LineCount         int                  `json:"line_count"`
	UnclassifiedCount int                  `json:"unclassified_count"`
	Adjustments       []SnapshotAdjustment `json:"adjustments"`
}

type Statement struct {
	ID               int64                     `json:"id"`
	WorkspaceID      int64                     `json:"workspace_id"`
	PeriodID         int64                     `json:"period_id"`
	RepID            int64                     `json:"rep_id"`
	PlanID           *int64                    `json:"plan_id"`
	GrossVolumeCents int64                     `json:"gross_volume_cents" db:",default"`
	CommissionCents  int64                     `json:"commission_cents" db:",default"`
	AdjustmentsCents int64                     `json:"adjustments_cents" db:",default"`
	NetPayoutCents   int64                     `json:"net_payout_cents" db:",default"`
	IvaMode          IvaMode                   `json:"iva_mode" db:",default"`
	SummaryJSON      db.JSON[StatementSummary] `json:"summary_json" db:",default"`
	PdfPath          *string                   `json:"pdf_path"`
	CsvPath          *string                   `json:"csv_path"`
	Status           StatementStatus           `json:"status" db:",default"`
	CreatedAt        time.Time                 `json:"created_at"`
	UpdatedAt        time.Time                 `json:"updated_at"`

	Workspace *Workspace      `json:"workspace,omitzero" model:"belongs_to"`
	Period    *Period         `json:"period,omitzero" model:"belongs_to"`
	Rep       *Rep            `json:"rep,omitzero" model:"belongs_to"`
	Plan      *CommissionPlan `json:"plan,omitzero" model:"belongs_to"`
	Lines     []StatementLine `json:"lines,omitzero" model:"has_many"`
}

func ViewStatement(statement *Statement) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, statement.WorkspaceID)
	}
}

func CreateStatement(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateStatement(statement *Statement) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, statement.WorkspaceID)
	}
}

func DeleteStatement(statement *Statement) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, statement.WorkspaceID)
	}
}
