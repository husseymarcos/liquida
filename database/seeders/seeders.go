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
