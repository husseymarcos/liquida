package categoryrules

import (
	"fmt"
	"regexp"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/shared"
	"app/models"
)

func workspaceAndRule(r *web.Request) (models.Workspace, models.CategoryRule, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return workspace, models.CategoryRule{}, web.Fail(err)
	}

	categoryRule, err := model.FromRoute[models.CategoryRule](r, "category_rule")
	if err != nil {
		return workspace, categoryRule, web.Fail(err)
	}
	if categoryRule.WorkspaceID != workspace.ID {
		return workspace, categoryRule, shared.NotFound()
	}

	return workspace, categoryRule, nil
}

// RuleForm is the create/edit form for a categorization rule.
type RuleForm struct {
	MatchType    models.MatchType `json:"match_type"`
	Pattern      string           `json:"pattern"`
	CategoryName string           `json:"category_name"`
	Priority     int              `json:"priority"`
}

func (RuleForm) Authorize(r *web.Request) error {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return err
	}

	if r.PathValue("category_rule") == "" {
		return auth.Authorize(r, models.CreateCategoryRule(workspace.ID))
	}

	categoryRule, err := model.FromRoute[models.CategoryRule](r, "category_rule")
	if err != nil {
		return err
	}
	if categoryRule.WorkspaceID != workspace.ID {
		return auth.DenyAsNotFound()
	}

	return auth.Authorize(r, models.UpdateCategoryRule(&categoryRule))
}

func (f *RuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MatchType,
			rule.Required,
			rule.In(models.MatchExact, models.MatchContains, models.MatchRegex),
		).Label("tipo de coincidencia"),
		rule.Field(&f.Pattern, rule.Required, rule.Max(255)).Label("patrón"),
		rule.Field(&f.CategoryName, rule.Required, rule.Max(255)).Label("categoría"),
		rule.Field(&f.Priority, rule.Min(0), rule.Max(100000)).Label("prioridad"),
	)
}

func checkPattern(form RuleForm) *web.Response {
	if form.MatchType != models.MatchRegex {
		return nil
	}
	if _, err := regexp.Compile(form.Pattern); err != nil {
		return web.Invalid("pattern", fmt.Sprintf("La expresión regular no es válida: %v.", err))
	}

	return nil
}

func applyForm(categoryRule *models.CategoryRule, form RuleForm) {
	categoryRule.MatchType = form.MatchType
	categoryRule.Pattern = form.Pattern
	categoryRule.CategoryName = form.CategoryName
	categoryRule.Priority = form.Priority
}

func Index(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	rules, err := model.Query[models.CategoryRule]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("priority").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canWrite, err := auth.Can(r, models.CreateCategoryRule(workspace.ID))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CategoryRules/Index", inertia.Props{
		"workspace": shared.Prop(workspace),
		"rules":     rules,
		"canWrite":  canWrite,
	})
}

func Create(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateCategoryRule(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CategoryRules/Create", inertia.Props{
		"workspace": shared.Prop(workspace),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if resp := checkPattern(form); resp != nil {
		return resp
	}

	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}

	categoryRule := models.CategoryRule{WorkspaceID: workspace.ID}
	applyForm(&categoryRule, form)
	if err := model.Create(r, &categoryRule); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Regla creada.")
	return web.RedirectRoute("workspaces.category-rules.index", "workspace", workspace.ID)
}

func Edit(r *web.Request) *web.Response {
	workspace, categoryRule, resp := workspaceAndRule(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdateCategoryRule(&categoryRule)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CategoryRules/Edit", inertia.Props{
		"workspace": shared.Prop(workspace),
		"rule":      categoryRule,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if resp := checkPattern(form); resp != nil {
		return resp
	}

	workspace, categoryRule, resp := workspaceAndRule(r)
	if resp != nil {
		return resp
	}

	applyForm(&categoryRule, form)
	if err := model.Save(r, &categoryRule); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Regla actualizada.")
	return web.RedirectRoute("workspaces.category-rules.index", "workspace", workspace.ID)
}

func Destroy(r *web.Request) *web.Response {
	workspace, categoryRule, resp := workspaceAndRule(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.DeleteCategoryRule(&categoryRule)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &categoryRule); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Regla eliminada.")
	return web.RedirectRoute("workspaces.category-rules.index", "workspace", workspace.ID)
}
