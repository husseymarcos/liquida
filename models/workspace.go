package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type WorkspaceRole string

const (
	WorkspaceRoleOwner  WorkspaceRole = "owner"
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleMember WorkspaceRole = "member"
)

type Workspace struct {
	ID                int64     `json:"id"`
	Name              string    `json:"name"`
	Slug              string    `json:"slug"`
	Currency          string    `json:"currency" db:",default"`
	DefaultIvaRateBps int       `json:"default_iva_rate_bps" db:",default"`
	LogoPath          *string   `json:"logo_path"`
	SignupSource      *string   `json:"-"`
	SignupPlacement   *string   `json:"-"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Members         []WorkspaceMember `json:"members,omitzero" model:"has_many"`
	Users           []User            `json:"users,omitzero" model:"belongs_to_many,table=workspace_members,parent_column=workspace_id,related_column=user_id"`
	Reps            []Rep             `json:"reps,omitzero" model:"has_many"`
	CommissionPlans []CommissionPlan  `json:"commission_plans,omitzero" model:"has_many"`
	CategoryRules   []CategoryRule    `json:"category_rules,omitzero" model:"has_many"`
	ImportTemplates []ImportTemplate  `json:"import_templates,omitzero" model:"has_many"`
	Imports         []Import          `json:"imports,omitzero" model:"has_many"`
	Transactions    []Transaction     `json:"transactions,omitzero" model:"has_many"`
	Periods         []Period          `json:"periods,omitzero" model:"has_many"`
	Statements      []Statement       `json:"statements,omitzero" model:"has_many"`
	StatementLines  []StatementLine   `json:"statement_lines,omitzero" model:"has_many"`
	Adjustments     []Adjustment      `json:"adjustments,omitzero" model:"has_many"`
}

func ViewWorkspace(workspace *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, workspace.ID)
	}
}

func UpdateWorkspace(workspace *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspace.ID)
	}
}

func DeleteWorkspace(workspace *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, err := memberRole(ctx, workspace.ID, user.ID)
		if err != nil {
			return err
		}
		if role == "" {
			return auth.DenyAsNotFound()
		}
		return auth.Allow(role == WorkspaceRoleOwner)
	}
}

func memberRole(ctx context.Context, workspaceID, userID int64) (WorkspaceRole, error) {
	member, err := model.Query[WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		First(ctx)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return member.Role, nil
}

func viewWorkspaceAbility(ctx context.Context, user *User, workspaceID int64) error {
	role, err := memberRole(ctx, workspaceID, user.ID)
	if err != nil {
		return err
	}
	if role == "" {
		return auth.DenyAsNotFound()
	}

	return nil
}

func writeWorkspaceAbility(ctx context.Context, user *User, workspaceID int64) error {
	role, err := memberRole(ctx, workspaceID, user.ID)
	if err != nil {
		return err
	}
	if role == "" {
		return auth.DenyAsNotFound()
	}
	if role != WorkspaceRoleOwner && role != WorkspaceRoleAdmin {
		return auth.Deny("Only workspace owners and admins can modify this workspace's records.")
	}

	return nil
}
