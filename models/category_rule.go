package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type MatchType string

const (
	MatchExact    MatchType = "exact"
	MatchContains MatchType = "contains"
	MatchRegex    MatchType = "regex"
)

type CategoryRule struct {
	ID           int64     `json:"id"`
	WorkspaceID  int64     `json:"workspace_id"`
	MatchType    MatchType `json:"match_type"`
	Pattern      string    `json:"pattern"`
	CategoryName string    `json:"category_name"`
	Priority     int       `json:"priority" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}

func ViewCategoryRule(rule *CategoryRule) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, rule.WorkspaceID)
	}
}

func CreateCategoryRule(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateCategoryRule(rule *CategoryRule) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, rule.WorkspaceID)
	}
}

func DeleteCategoryRule(rule *CategoryRule) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, rule.WorkspaceID)
	}
}
