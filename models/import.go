package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

type ImportStatus string

const (
	ImportPending    ImportStatus = "pending"
	ImportProcessing ImportStatus = "processing"
	ImportCompleted  ImportStatus = "completed"
	ImportFailed     ImportStatus = "failed"
)

type Import struct {
	ID               int64        `json:"id"`
	WorkspaceID      int64        `json:"workspace_id"`
	PeriodID         int64        `json:"period_id"`
	TemplateID       *int64       `json:"template_id"`
	SourceKind       SourceKind   `json:"source_kind"`
	OriginalFilename string       `json:"original_filename"`
	StoragePath      *string      `json:"storage_path"`
	RowCount         int          `json:"row_count" db:",default"`
	OutOfMonthCount  int          `json:"out_of_month_count" db:",default"`
	MinDate          *date.Date   `json:"min_date"`
	MaxDate          *date.Date   `json:"max_date"`
	Status           ImportStatus `json:"status" db:",default"`
	ErrorMessage     *string      `json:"error_message"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`

	Workspace    *Workspace      `json:"workspace,omitzero" model:"belongs_to"`
	Period       *Period         `json:"period,omitzero" model:"belongs_to"`
	Template     *ImportTemplate `json:"template,omitzero" model:"belongs_to"`
	Transactions []Transaction   `json:"transactions,omitzero" model:"has_many"`
}

func ViewImport(imp *Import) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, imp.WorkspaceID)
	}
}

func CreateImport(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateImport(imp *Import) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, imp.WorkspaceID)
	}
}

func DeleteImport(imp *Import) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, imp.WorkspaceID)
	}
}
