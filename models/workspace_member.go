package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type WorkspaceMember struct {
	ID          int64         `json:"id"`
	WorkspaceID int64         `json:"workspace_id"`
	UserID      int64         `json:"user_id"`
	Role        WorkspaceRole `json:"role"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
}

func ViewWorkspaceMember(member *WorkspaceMember) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return viewWorkspaceAbility(ctx, user, member.WorkspaceID)
	}
}

func CreateWorkspaceMember(workspaceID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, workspaceID)
	}
}

func UpdateWorkspaceMember(member *WorkspaceMember) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, member.WorkspaceID)
	}
}

func DeleteWorkspaceMember(member *WorkspaceMember) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return writeWorkspaceAbility(ctx, user, member.WorkspaceID)
	}
}
