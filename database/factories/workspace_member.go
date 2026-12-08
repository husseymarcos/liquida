package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var WorkspaceMember = factory.New(func(fake *factory.Faker) models.WorkspaceMember {
	return models.WorkspaceMember{
		Role: models.WorkspaceRole(fake.Pick("owner", "admin", "member")),
	}
}).For("workspace", Workspace).For("user", User)
