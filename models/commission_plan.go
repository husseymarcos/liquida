package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type IvaMode string

const (
	IvaIncluded IvaMode = "included"
	IvaExcluded IvaMode = "excluded"
	IvaNone     IvaMode = "none"
)

type PlanRateRule struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	RateBps       int    `json:"rate_bps"`
	SplitBps      *int   `json:"split_bps"`
}

type PlanPromo struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	ExtraBps      int    `json:"extra_bps"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

type PlanRules struct {
	DefaultRateBps int            `json:"default_rate_bps"`
	RateRules      []PlanRateRule `json:"rate_rules"`
	Promos         []PlanPromo    `json:"promos"`
}

type CommissionPlan struct {
	ID          int64              `json:"id"`
	WorkspaceID int64              `json:"workspace_id"`
	RepID       *int64             `json:"rep_id"`
	Name        string             `json:"name"`
	ValidFrom   string             `json:"valid_from"`
	IvaMode     IvaMode            `json:"iva_mode" db:",default"`
	IvaRateBps  int                `json:"iva_rate_bps" db:",default"`
	SplitBps    int                `json:"split_bps" db:",default"`
	RulesJSON   db.JSON[PlanRules] `json:"rules_json" db:",default"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`

	Workspace  *Workspace  `json:"workspace,omitzero" model:"belongs_to"`
	Rep        *Rep        `json:"rep,omitzero" model:"belongs_to"`
	Statements []Statement `json:"statements,omitzero" model:"has_many"`
}

func ViewCommissionPlan(plan *CommissionPlan) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, plan.WorkspaceID)
	}
}

func CreateCommissionPlan(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateCommissionPlan(plan *CommissionPlan) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, plan.WorkspaceID)
	}
}

func DeleteCommissionPlan(plan *CommissionPlan) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, plan.WorkspaceID)
	}
}
