package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type tenantGraph struct {
	workspace  models.Workspace
	owner      models.User
	rep        models.Rep
	plan       models.CommissionPlan
	rule       models.CategoryRule
	template   models.ImportTemplate
	period     models.Period
	imp        models.Import
	txn        models.Transaction
	statement  models.Statement
	line       models.StatementLine
	adjustment models.Adjustment
}

func buildTenantGraph(t *testing.T, client *laraveltest.Client) tenantGraph {
	t.Helper()

	g := tenantGraph{}
	g.workspace = client.Create(factories.Workspace)
	g.owner = client.Create(factories.User)
	client.Create(factories.WorkspaceMember.For("workspace", g.workspace).For("user", g.owner), func(m *models.WorkspaceMember) {
		m.Role = models.WorkspaceRoleOwner
	})
	g.rep = client.Create(factories.Rep.For("workspace", g.workspace))
	g.plan = client.Create(factories.CommissionPlan.For("workspace", g.workspace), func(p *models.CommissionPlan) {
		p.RepID = &g.rep.ID
		p.ValidFrom = "2026-10"
	})
	g.rule = client.Create(factories.CategoryRule.For("workspace", g.workspace))
	g.template = client.Create(factories.ImportTemplate.For("workspace", g.workspace))
	g.period = client.Create(factories.Period.For("workspace", g.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
	})
	g.imp = client.Create(factories.Import.For("workspace", g.workspace).For("period", g.period))
	g.txn = client.Create(factories.Transaction.For("workspace", g.workspace).For("period", g.period).For("import", g.imp), func(txn *models.Transaction) {
		txn.RepID = &g.rep.ID
	})
	g.statement = client.Create(factories.Statement.For("workspace", g.workspace).For("period", g.period).For("rep", g.rep), func(s *models.Statement) {
		s.PlanID = &g.plan.ID
	})
	g.line = client.Create(factories.StatementLine.For("workspace", g.workspace).For("statement", g.statement))
	g.adjustment = client.Create(factories.Adjustment.For("workspace", g.workspace).For("period", g.period).For("rep", g.rep).For("creator", g.owner))

	return g
}

func abilitiesFor(g *tenantGraph) map[string]auth.Ability[models.User] {
	return map[string]auth.Ability[models.User]{
		"workspace view":     models.ViewWorkspace(&g.workspace),
		"workspace update":   models.UpdateWorkspace(&g.workspace),
		"rep view":           models.ViewRep(&g.rep),
		"rep update":         models.UpdateRep(&g.rep),
		"rep delete":         models.DeleteRep(&g.rep),
		"rep create":         models.CreateRep(g.workspace.ID),
		"plan view":          models.ViewCommissionPlan(&g.plan),
		"plan update":        models.UpdateCommissionPlan(&g.plan),
		"rule view":          models.ViewCategoryRule(&g.rule),
		"rule delete":        models.DeleteCategoryRule(&g.rule),
		"template view":      models.ViewImportTemplate(&g.template),
		"template update":    models.UpdateImportTemplate(&g.template),
		"period view":        models.ViewPeriod(&g.period),
		"period update":      models.UpdatePeriod(&g.period),
		"import view":        models.ViewImport(&g.imp),
		"import delete":      models.DeleteImport(&g.imp),
		"transaction view":   models.ViewTransaction(&g.txn),
		"transaction update": models.UpdateTransaction(&g.txn),
		"statement view":     models.ViewStatement(&g.statement),
		"statement delete":   models.DeleteStatement(&g.statement),
		"line view":          models.ViewStatementLine(&g.line),
		"line update":        models.UpdateStatementLine(&g.line),
		"adjustment view":    models.ViewAdjustment(&g.adjustment),
		"adjustment delete":  models.DeleteAdjustment(&g.adjustment),
	}
}

func TestWorkspacePoliciesIsolateTenants(t *testing.T) {
	client := tests.New(t)

	own := buildTenantGraph(t, client)
	foreign := buildTenantGraph(t, client)

	ownCtx := auth.WithUser(client.Context(), &own.owner)
	for name, ability := range abilitiesFor(&own) {
		if err := auth.Authorize(ownCtx, ability); err != nil {
			t.Errorf("%s: own-workspace owner denied: %v", name, err)
		}
	}
	if err := auth.Authorize(ownCtx, models.DeleteWorkspace(&own.workspace)); err != nil {
		t.Errorf("workspace delete: own-workspace owner denied: %v", err)
	}

	for name, ability := range abilitiesFor(&foreign) {
		if err := auth.Authorize(ownCtx, ability); err == nil {
			t.Errorf("%s: cross-workspace owner allowed", name)
		}
	}
	if err := auth.Authorize(ownCtx, models.DeleteWorkspace(&foreign.workspace)); err == nil {
		t.Error("workspace delete: cross-workspace owner allowed")
	}

	if err := auth.AuthorizeFor(client.Context(), (*models.User)(nil), models.ViewRep(&own.rep)); err == nil {
		t.Error("rep view: guest allowed")
	}
}

func TestMemberRoleCanViewButNotWrite(t *testing.T) {
	client := tests.New(t)
	own := buildTenantGraph(t, client)

	member := client.Create(factories.User)
	client.Create(factories.WorkspaceMember.For("workspace", own.workspace).For("user", member), func(m *models.WorkspaceMember) {
		m.Role = models.WorkspaceRoleMember
	})

	ctx := auth.WithUser(client.Context(), &member)
	if err := auth.Authorize(ctx, models.ViewRep(&own.rep)); err != nil {
		t.Errorf("rep view: plain member denied: %v", err)
	}
	if err := auth.Authorize(ctx, models.UpdateRep(&own.rep)); err == nil {
		t.Error("rep update: plain member allowed")
	}
	if err := auth.Authorize(ctx, models.CreateRep(own.workspace.ID)); err == nil {
		t.Error("rep create: plain member allowed")
	}
}

func TestWorkspaceScopedQueriesReturnOnlyOwnRows(t *testing.T) {
	client := tests.New(t)
	own := buildTenantGraph(t, client)
	foreign := buildTenantGraph(t, client)
	extra := client.Create(factories.Rep.For("workspace", own.workspace))

	ctx := client.Context()
	reps, err := model.Query[models.Rep]().
		WhereEq("workspace_id", own.workspace.ID).
		With("workspace").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		t.Fatalf("query own reps: %v", err)
	}
	if len(reps) != 2 || reps[0].ID != own.rep.ID || reps[1].ID != extra.ID {
		t.Fatalf("own reps = %+v, want %d and %d", reps, own.rep.ID, extra.ID)
	}
	if reps[0].Workspace == nil || reps[0].Workspace.ID != own.workspace.ID {
		t.Fatalf("own rep workspace = %+v, want %d", reps[0].Workspace, own.workspace.ID)
	}
	if foreign.rep.ID == reps[0].ID || foreign.rep.ID == reps[1].ID {
		t.Fatal("query leaked a foreign workspace rep")
	}
}

func TestRepCodeAndPortalTokenUniqueness(t *testing.T) {
	client := tests.New(t)
	own := buildTenantGraph(t, client)
	foreign := buildTenantGraph(t, client)
	ctx := client.Context()

	token, err := models.GeneratePortalToken()
	if err != nil {
		t.Fatalf("generate portal token: %v", err)
	}
	if len(token) != 64 {
		t.Fatalf("portal token length = %d, want 64", len(token))
	}
	other, err := models.GeneratePortalToken()
	if err != nil {
		t.Fatalf("generate second portal token: %v", err)
	}
	if token == other {
		t.Fatal("portal tokens collided")
	}

	dup := models.Rep{WorkspaceID: own.workspace.ID, Code: own.rep.Code, Name: "Dup", Active: true, PortalToken: token}
	if err := model.Create(ctx, &dup); err == nil {
		t.Error("duplicate rep code in same workspace allowed")
	}

	sameCodeOtherWorkspace := models.Rep{WorkspaceID: foreign.workspace.ID, Code: own.rep.Code, Name: "Other", Active: true, PortalToken: token}
	if err := model.Create(ctx, &sameCodeOtherWorkspace); err != nil {
		t.Errorf("same rep code in another workspace denied: %v", err)
	}

	dupToken := models.Rep{WorkspaceID: own.workspace.ID, Code: "UNIQUE1", Name: "Dup", Active: true, PortalToken: own.rep.PortalToken}
	if err := model.Create(ctx, &dupToken); err == nil {
		t.Error("duplicate portal token allowed")
	}
}

func TestPeriodAndPlanUniquenessWithinWorkspace(t *testing.T) {
	client := tests.New(t)
	own := buildTenantGraph(t, client)
	foreign := buildTenantGraph(t, client)
	ctx := client.Context()

	dupPeriod := models.Period{WorkspaceID: own.workspace.ID, YearMonth: own.period.YearMonth, Status: models.PeriodDraft}
	if err := model.Create(ctx, &dupPeriod); err == nil {
		t.Error("duplicate year_month in same workspace allowed")
	}
	otherPeriod := models.Period{WorkspaceID: foreign.workspace.ID, YearMonth: "2026-11", Status: models.PeriodDraft}
	if err := model.Create(ctx, &otherPeriod); err != nil {
		t.Errorf("period in another workspace denied: %v", err)
	}

	dupPlan := models.CommissionPlan{WorkspaceID: own.workspace.ID, RepID: &own.rep.ID, Name: "Dup", ValidFrom: own.plan.ValidFrom, IvaMode: models.IvaNone, SplitBps: 10000}
	if err := model.Create(ctx, &dupPlan); err == nil {
		t.Error("duplicate rep plan for same valid_from allowed")
	}

	dupDefault := models.CommissionPlan{WorkspaceID: own.workspace.ID, Name: "Default", ValidFrom: "2026-10", IvaMode: models.IvaNone, SplitBps: 10000}
	if err := model.Create(ctx, &dupDefault); err != nil {
		t.Fatalf("first workspace-default plan denied: %v", err)
	}
	dupDefault2 := models.CommissionPlan{WorkspaceID: own.workspace.ID, Name: "Default2", ValidFrom: "2026-10", IvaMode: models.IvaNone, SplitBps: 10000}
	if err := model.Create(ctx, &dupDefault2); err == nil {
		t.Error("duplicate workspace-default plan for same valid_from allowed")
	}

	dupStatement := models.Statement{WorkspaceID: own.workspace.ID, PeriodID: own.period.ID, RepID: own.rep.ID, IvaMode: models.IvaNone, Status: models.StatementDraft}
	if err := model.Create(ctx, &dupStatement); err == nil {
		t.Error("duplicate statement for same period and rep allowed")
	}
}

// TestEveryRouteModelIsScopedToItsWorkspace asks for each of another
// workspace's route models under the signed-in owner's own workspace:
// each one must be a 404, like a row that does not exist.
func TestEveryRouteModelIsScopedToItsWorkspace(t *testing.T) {
	client := tests.New(t)
	own := buildTenantGraph(t, client)
	other := buildTenantGraph(t, client)

	ws := func(format string, args ...any) string {
		return fmt.Sprintf("/workspaces/%d", own.workspace.ID) + fmt.Sprintf(format, args...)
	}
	ownPeriod := own.period.ID
	empty := url.Values{}

	gets := []string{
		ws("/periods/%d", other.period.ID),
		ws("/periods/%d/total-company", other.period.ID),
		ws("/periods/%d/total-company.pdf", other.period.ID),
		ws("/periods/%d/statements/%d/audit.csv", ownPeriod, other.statement.ID),
		ws("/periods/%d/statements/%d/statement.pdf", ownPeriod, other.statement.ID),
		ws("/reps/%d/edit", other.rep.ID),
		ws("/plans/%d/edit", other.plan.ID),
		ws("/category-rules/%d/edit", other.rule.ID),
		ws("/import-templates/%d", other.template.ID),
		ws("/import-templates/%d/edit", other.template.ID),
		ws("/imports/%d", other.imp.ID),
	}
	for _, path := range gets {
		client.ActingAs(&own.owner).Get(path).AssertNotFound()
	}

	posts := []string{
		ws("/periods/%d/calculate", other.period.ID),
		ws("/periods/%d/close", other.period.ID),
		ws("/periods/%d/adjustments", other.period.ID),
		ws("/periods/%d/statements/%d/render-pdf", ownPeriod, other.statement.ID),
		ws("/reps/%d/rotate-portal-token", other.rep.ID),
		ws("/import-templates/%d/imports", other.template.ID),
	}
	for _, path := range posts {
		client.ActingAs(&own.owner).Post(path, empty).AssertNotFound()
	}

	puts := []string{
		ws("/reps/%d", other.rep.ID),
		ws("/plans/%d", other.plan.ID),
		ws("/category-rules/%d", other.rule.ID),
		ws("/import-templates/%d", other.template.ID),
	}
	for _, path := range puts {
		client.ActingAs(&own.owner).Put(path, empty).AssertNotFound()
	}

	deletes := []string{
		ws("/periods/%d", other.period.ID),
		ws("/periods/%d/adjustments/%d", ownPeriod, other.adjustment.ID),
		ws("/reps/%d", other.rep.ID),
		ws("/plans/%d", other.plan.ID),
		ws("/category-rules/%d", other.rule.ID),
		ws("/import-templates/%d", other.template.ID),
	}
	for _, path := range deletes {
		client.ActingAs(&own.owner).Delete(path).AssertNotFound()
	}
}
