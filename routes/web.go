package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adjustments"
	"app/handlers/categoryrules"
	"app/handlers/demostatements"
	"app/handlers/designsystem"
	"app/handlers/imports"
	"app/handlers/importtemplates"
	"app/handlers/onboarding"
	"app/handlers/onboardingpreviews"
	"app/handlers/partnerinvites"
	"app/handlers/periods"
	"app/handlers/plans"
	"app/handlers/portal"
	"app/handlers/registrations"
	"app/handlers/reps"
	"app/handlers/sessions"
	"app/handlers/statements"
	"app/handlers/verification"
	"app/handlers/welcome"
	"app/handlers/workspaces"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/demo/liquidacion.pdf", demostatements.ShowPDF).Name("demo.pdf")
	route.Get("/demo/auditoria.csv", demostatements.AuditCSV).Name("demo.audit_csv")

	if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
		route.Get("/design-system", designsystem.Show).Name("design_system")
	}

	route.Middleware(middleware.CacheHeaders{NoCache: true, NoStore: true}).Group(func(route *routing.Router) {
		route.Get("/s/{token}", portal.Show).Name("portal.show")
		route.Get("/s/{token}/statements/{statement}/audit.csv", portal.AuditCSV).Name("portal.audit_csv")
		route.Get("/s/{token}/statements/{statement}/statement.pdf", portal.ShowPDF).Name("portal.pdf")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	signedIn := route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{})
	signedIn.Get("/invitaciones/bulto", partnerinvites.Show).Name("partner_invite.show")
	signedIn.Delete("/invitaciones/bulto", partnerinvites.Destroy).Name("partner_invite.destroy")
	signedIn.Get("/workspaces/{workspace}", workspaces.Show).Name("workspaces.show")

	signedIn.Get("/workspaces/{workspace}/onboarding", onboarding.Create).Name("workspaces.onboarding.create")
	signedIn.Post("/workspaces/{workspace}/onboarding", onboarding.Store).Name("workspaces.onboarding.store")
	signedIn.Get("/workspaces/{workspace}/onboarding/{period}", onboarding.Show).Name("workspaces.onboarding.show")
	signedIn.Post("/workspaces/{workspace}/onboarding-previews", onboardingpreviews.Store).
		Name("workspaces.onboarding_previews.store")

	signedIn.Post("/workspaces/{workspace}/import-template-previews", importtemplates.Preview).
		Name("workspaces.import_template_previews.store")

	importWorkspace := signedIn.Prefix("/workspaces/{workspace}").Name("workspaces.")
	importWorkspace.Resource("import-templates", routing.Resource{
		Index:   importtemplates.Index,
		Create:  importtemplates.Create,
		Store:   importtemplates.Store,
		Show:    importtemplates.Show,
		Edit:    importtemplates.Edit,
		Update:  importtemplates.Update,
		Destroy: importtemplates.Destroy,
	})
	importWorkspace.Post("/import-templates/{import_template}/imports", imports.StoreWithTemplate).
		Name("import_templates.imports.store")
	importWorkspace.Resource("imports", routing.Resource{
		Index: imports.Index,
		Show:  imports.Show,
	})

	periodWorkspace := signedIn.Prefix("/workspaces/{workspace}").Name("workspaces.")
	periodWorkspace.Resource("periods", routing.Resource{
		Index:   periods.Index,
		Create:  periods.Create,
		Store:   periods.Store,
		Show:    periods.Show,
		Destroy: periods.Destroy,
	})
	periodWorkspace.Post("/periods/{period}/calculate", periods.Calculate).
		Name("periods.calculate")
	periodWorkspace.Post("/periods/{period}/close", periods.Close).
		Name("periods.close")
	periodWorkspace.Post("/periods/{period}/imports", periods.AttachImport).
		Name("periods.imports.store")
	periodWorkspace.Post("/periods/{period}/unclassified-tags", periods.TagUnclassified).
		Name("periods.unclassified_tags.store")
	periodWorkspace.Post("/periods/{period}/adjustments", adjustments.Store).
		Name("periods.adjustments.store")
	periodWorkspace.Delete("/periods/{period}/adjustments/{adjustment}", adjustments.Destroy).
		Name("periods.adjustments.destroy")
	periodWorkspace.Get("/periods/{period}/statements/{statement}/audit.csv", statements.AuditCSV).
		Name("periods.statements.audit_csv")
	periodWorkspace.Post("/periods/{period}/statements/{statement}/render-pdf", statements.RenderPDF).
		Name("periods.statements.render_pdf")
	periodWorkspace.Get("/periods/{period}/statements/{statement}/statement.pdf", statements.ShowPDF).
		Name("periods.statements.pdf")
	periodWorkspace.Get("/periods/{period}/total-company", statements.TotalCompany).
		Name("periods.total_company")
	periodWorkspace.Get("/periods/{period}/total-company.pdf", statements.TotalCompanyPDF).
		Name("periods.total_company_pdf")

	workspace := signedIn.Prefix("/workspaces/{workspace}").Name("workspaces.")
	workspace.Resource("reps", routing.Resource{
		Index:   reps.Index,
		Create:  reps.Create,
		Store:   reps.Store,
		Edit:    reps.Edit,
		Update:  reps.Update,
		Destroy: reps.Destroy,
	})
	workspace.Post("/reps/{rep}/rotate-portal-token", reps.RotatePortalToken).
		Name("reps.rotate_portal_token")
	workspace.Resource("plans", routing.Resource{
		Index:   plans.Index,
		Create:  plans.Create,
		Store:   plans.Store,
		Edit:    plans.Edit,
		Update:  plans.Update,
		Destroy: plans.Destroy,
	})
	workspace.Resource("category-rules", routing.Resource{
		Parameter: "category_rule",
		Index:     categoryrules.Index,
		Create:    categoryrules.Create,
		Store:     categoryrules.Store,
		Edit:      categoryrules.Edit,
		Update:    categoryrules.Update,
		Destroy:   categoryrules.Destroy,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
