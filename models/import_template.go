package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/internal/importcsv"
)

type SourceKind string

const (
	SourcePrimarySales       SourceKind = "primary_sales"
	SourceSecondaryTransfers SourceKind = "secondary_transfers"
)

type ImportTemplate struct {
	ID              int64                            `json:"id"`
	WorkspaceID     int64                            `json:"workspace_id"`
	Name            string                           `json:"name"`
	SourceKind      SourceKind                       `json:"source_kind"`
	ColumnMapJSON   db.JSON[importcsv.ColumnMapping] `json:"column_map_json" db:",default"`
	FilterRulesJSON db.JSON[importcsv.FilterRules]   `json:"filter_rules_json" db:",default"`
	CreatedAt       time.Time                        `json:"created_at"`
	UpdatedAt       time.Time                        `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	Imports   []Import   `json:"imports,omitzero" model:"has_many"`
}

func ViewImportTemplate(template *ImportTemplate) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, template.WorkspaceID)
	}
}

func CreateImportTemplate(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateImportTemplate(template *ImportTemplate) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, template.WorkspaceID)
	}
}

func DeleteImportTemplate(template *ImportTemplate) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, template.WorkspaceID)
	}
}
