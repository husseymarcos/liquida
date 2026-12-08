package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type adminFixture struct {
	workspace models.Workspace
	owner     models.User
	member    models.User
}

func addMembership(t *testing.T, client *laraveltest.Client, workspace models.Workspace, user models.User, role models.WorkspaceRole) {
	t.Helper()

	client.Create(factories.WorkspaceMember.For("workspace", workspace).For("user", user), func(m *models.WorkspaceMember) {
		m.Role = role
	})
}

func buildAdminWorkspace(t *testing.T, client *laraveltest.Client) adminFixture {
	t.Helper()

	f := adminFixture{}
	f.workspace = client.Create(factories.Workspace)
	f.owner = client.Create(factories.User)
	f.member = client.Create(factories.User)
	addMembership(t, client, f.workspace, f.owner, models.WorkspaceRoleOwner)
	addMembership(t, client, f.workspace, f.member, models.WorkspaceRoleMember)

	return f
}

func workspaceURL(workspaceID int64, suffix string) string {
	return fmt.Sprintf("/workspaces/%d%s", workspaceID, suffix)
}

func TestRepsIndexListsOnlyOwnWorkspaceReps(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)

	ana := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Code = "ANA1"
		r.Name = "Ana"
	})
	beto := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Code = "BETO1"
		r.Name = "Beto"
	})
	// The column default applies on insert, so deactivate via an update.
	if err := model.Update(client.Context(), &beto, db.Values{"active": false}); err != nil {
		t.Fatalf("deactivate beto: %v", err)
	}
	client.Create(factories.Rep.For("workspace", foreign.workspace), func(r *models.Rep) {
		r.Name = "Aaa Foreign"
	})

	client.ActingAs(&own.owner).
		Get(workspaceURL(own.workspace.ID, "/reps")).
		AssertOK().
		AssertInertia("Reps/Index").
		AssertProp("canWrite", true).
		AssertProp("reps.0.code", ana.Code).
		AssertProp("reps.1.code", beto.Code).
		AssertProp("reps.1.active", false).
		AssertProp("reps.0.portal_url", "/s/"+ana.PortalToken).
		AssertPropMissing("reps.0.portal_token")
}

func TestUsersCanCreateARep(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)

	client.ActingAs(&own.owner).
		Post(workspaceURL(own.workspace.ID, "/reps"), url.Values{
			"code":   {"v001"},
			"name":   {"Martín López"},
			"email":  {"MARTIN@Example.com"},
			"active": {"true"},
		}).
		AssertRedirect(workspaceURL(own.workspace.ID, "/reps")).
		AssertFlash("toast", "Vendedor creado.")

	client.AssertDatabaseHas("reps", db.Values{
		"workspace_id": own.workspace.ID,
		"code":         "V001",
		"name":         "Martín López",
		"email":        "martin@example.com",
		"active":       true,
	})

	rep, err := model.Query[models.Rep]().
		WhereEq("workspace_id", own.workspace.ID).
		WhereEq("code", "V001").
		First(client.Context())
	if err != nil {
		t.Fatalf("load created rep: %v", err)
	}
	if len(rep.PortalToken) != 64 {
		t.Errorf("portal token length = %d, want 64", len(rep.PortalToken))
	}
	if !rep.Active {
		t.Error("rep active = false, want true")
	}
}

func TestRepValidationErrors(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	existing := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Code = "DUP1"
	})

	createURL := workspaceURL(own.workspace.ID, "/reps/create")
	storeURL := workspaceURL(own.workspace.ID, "/reps")

	client.ActingAs(&own.owner).
		From(createURL).
		Post(storeURL, url.Values{
			"code":   {"NEW1"},
			"active": {"true"},
		}).
		AssertRedirectBackWithErrors("name")

	client.ActingAs(&own.owner).
		From(createURL).
		Post(storeURL, url.Values{
			"code":   {"dup1"},
			"name":   {"Duplicado"},
			"active": {"true"},
		}).
		AssertRedirectBackWithErrors("code")

	client.ActingAs(&own.owner).
		From(createURL).
		Post(storeURL, url.Values{
			"code":   {"NEW2"},
			"name":   {"Sin correo válido"},
			"email":  {"not-an-email"},
			"active": {"true"},
		}).
		AssertRedirectBackWithErrors("email").
		AssertInvalid("email")

	client.AssertDatabaseMissing("reps", db.Values{"workspace_id": own.workspace.ID, "code": "NEW1"})
	client.AssertDatabaseHas("reps", db.Values{"id": existing.ID, "code": "DUP1"})
}

func TestUsersCanUpdateARepAndToggleActive(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Code = "OLD1"
		r.Name = "Original"
	})

	repURL := workspaceURL(own.workspace.ID, fmt.Sprintf("/reps/%d", rep.ID))

	// A partial update with only `active` must leave the other fields alone.
	client.ActingAs(&own.owner).
		Patch(repURL, url.Values{"active": {"false"}}).
		AssertRedirect(workspaceURL(own.workspace.ID, "/reps"))

	updated, err := model.Find[models.Rep](client.Context(), rep.ID)
	if err != nil {
		t.Fatalf("load rep after toggle: %v", err)
	}
	if updated.Active {
		t.Error("rep active = true after toggle off, want false")
	}
	if updated.Code != "OLD1" || updated.Name != "Original" {
		t.Errorf("partial update changed other fields: %+v", updated)
	}

	// Keeping the same code on edit must not trip the uniqueness rule.
	newEmail := "nuevo@example.com"
	client.ActingAs(&own.owner).
		Patch(repURL, url.Values{
			"code":   {"old1"},
			"name":   {"Renombrado"},
			"email":  {"NUEVO@example.com"},
			"active": {"true"},
		}).
		AssertRedirect(workspaceURL(own.workspace.ID, "/reps"))

	updated, err = model.Find[models.Rep](client.Context(), rep.ID)
	if err != nil {
		t.Fatalf("load rep after edit: %v", err)
	}
	if updated.Code != "OLD1" || updated.Name != "Renombrado" || !updated.Active {
		t.Errorf("updated rep = %+v, want OLD1/Renombrado/true", updated)
	}
	if updated.Email == nil || *updated.Email != newEmail {
		t.Errorf("updated email = %v, want %s", updated.Email, newEmail)
	}
}

func TestRepsCanBeDeletedOnlyWithoutHistory(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)

	free := client.Create(factories.Rep.For("workspace", own.workspace))
	client.ActingAs(&own.owner).
		Delete(workspaceURL(own.workspace.ID, fmt.Sprintf("/reps/%d", free.ID))).
		AssertRedirect(workspaceURL(own.workspace.ID, "/reps"))
	client.AssertDatabaseMissing("reps", db.Values{"id": free.ID})

	withHistory := client.Create(factories.Rep.For("workspace", own.workspace))
	period := client.Create(factories.Period.For("workspace", own.workspace))
	client.Create(factories.Statement.For("workspace", own.workspace).For("period", period).For("rep", withHistory))

	client.ActingAs(&own.owner).
		Delete(workspaceURL(own.workspace.ID, fmt.Sprintf("/reps/%d", withHistory.ID))).
		AssertForbidden()
	client.AssertDatabaseHas("reps", db.Values{"id": withHistory.ID})
}

func TestRepsAreWorkspaceScoped(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace))

	// Guests cannot see the index.
	client.Get(workspaceURL(own.workspace.ID, "/reps")).AssertForbidden()

	// Members of another workspace get a 404 everywhere.
	client.ActingAs(&foreign.owner).
		Get(workspaceURL(own.workspace.ID, "/reps")).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Post(workspaceURL(own.workspace.ID, "/reps"), url.Values{
			"code":   {"HACK1"},
			"name":   {"Intruso"},
			"active": {"true"},
		}).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Get(workspaceURL(foreign.workspace.ID, fmt.Sprintf("/reps/%d/edit", rep.ID))).
		AssertNotFound()

	// Plain members can read but not write.
	client.ActingAs(&own.member).
		Get(workspaceURL(own.workspace.ID, "/reps")).
		AssertOK().
		AssertInertia("Reps/Index").
		AssertProp("canWrite", false)
	client.ActingAs(&own.member).
		Post(workspaceURL(own.workspace.ID, "/reps"), url.Values{
			"code":   {"HACK2"},
			"name":   {"Intruso"},
			"active": {"true"},
		}).
		AssertForbidden()
	client.ActingAs(&own.member).
		Patch(workspaceURL(own.workspace.ID, fmt.Sprintf("/reps/%d", rep.ID)), url.Values{
			"active": {"false"},
		}).
		AssertForbidden()

	client.AssertDatabaseMissing("reps", db.Values{"code": "HACK1"})
	client.AssertDatabaseMissing("reps", db.Values{"code": "HACK2"})
}
