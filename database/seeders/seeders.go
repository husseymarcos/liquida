package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// database seeds the demo login (test@example.com / password) and a
// workspace with four months of calculated commissions.
func database(ctx context.Context) error {
	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Carla Suárez"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	return demo(ctx, user)
}
