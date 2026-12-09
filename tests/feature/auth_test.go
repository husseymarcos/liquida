package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func signUpForm(email string) url.Values {
	return url.Values{
		"name":                  {"Carla Suárez"},
		"workspace_name":        {"Distribuidora Andina"},
		"email":                 {email},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
	}
}

func TestAuthPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestRegisterCreatesOwnerWorkspaceAndSignsIn(t *testing.T) {
	client := tests.New(t)

	resp := client.Post("/register", signUpForm("Carla@Example.com"))

	user, err := model.Query[models.User]().WhereEq("email", "carla@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("user not created: %v", err)
	}
	if user.Password == "secreto123" {
		t.Error("password stored in plain text")
	}
	member, err := model.Query[models.WorkspaceMember]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatalf("membership not created: %v", err)
	}
	if member.Role != models.WorkspaceRoleOwner {
		t.Errorf("role = %q, want owner", member.Role)
	}
	workspace, err := model.Find[models.Workspace](client.Context(), member.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if workspace.Name != "Distribuidora Andina" || workspace.Slug != "distribuidora-andina" {
		t.Errorf("workspace = %q / %q", workspace.Name, workspace.Slug)
	}

	resp.AssertRedirect(workspaceURL(workspace.ID, "")).AssertAuthenticatedAs(&user)
}

func TestRegisterSlugsAvoidCollisionsAndAccents(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Workspace, func(w *models.Workspace) {
		w.Slug = "panaderia-la-espiga"
	})

	form := signUpForm("dueno@example.com")
	form.Set("workspace_name", "Panadería La Espiga")
	client.Post("/register", form)

	exists, err := model.Query[models.Workspace]().WhereEq("slug", "panaderia-la-espiga-2").Exists(client.Context())
	if err != nil || !exists {
		t.Errorf("want slug panaderia-la-espiga-2, err %v", err)
	}
}

func TestRegisterValidation(t *testing.T) {
	client := tests.New(t)
	taken := client.Create(factories.User)

	mismatch := signUpForm("nueva@example.com")
	mismatch.Set("password_confirmation", "otra-cosa")
	client.Post("/register", mismatch).
		AssertInvalidMessage("password", "Las contraseñas no coinciden.").
		AssertGuest()

	short := signUpForm("nueva@example.com")
	short.Set("password", "corta")
	short.Set("password_confirmation", "corta")
	client.Post("/register", short).AssertInvalid("password")

	client.Post("/register", signUpForm(taken.Email)).
		AssertInvalidMessage("email", "Ya hay una cuenta con ese correo.")

	client.Post("/register", url.Values{}).AssertInvalid("name", "workspace_name", "email", "password")
}

func TestLoginFailureIsInSpanish(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"incorrecta"}}).
		AssertInvalidMessage("email", "El correo o la contraseña no coinciden.").
		AssertGuest()
}
