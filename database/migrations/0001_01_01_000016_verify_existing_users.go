package migrations

import (
	"context"

	"go.laravel.com/db"
)

func verifyExistingUsers(ctx context.Context) error {
	_, err := db.Exec(ctx, "update users set email_verified_at = created_at where email_verified_at is null")
	return err
}
