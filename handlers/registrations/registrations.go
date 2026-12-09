// Package registrations serves sign-up: a new account and the workspace
// it owns.
package registrations

import (
	"context"
	"strconv"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"golang.org/x/text/unicode/norm"

	"app/models"
)

type SignUp struct {
	Name          string `json:"name"`
	WorkspaceName string `json:"workspace_name"`
	Email         string `json:"email" transform:"lowercase"`
	Password      string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("Contanos tu nombre."),
			rule.Max(255),
		).Label("nombre"),
		rule.Field(&f.WorkspaceName,
			rule.Required.Message("Poné el nombre de tu empresa."),
			rule.Max(255),
		).Label("empresa"),
		rule.Field(&f.Email,
			rule.Required.Message("Ingresá tu correo."),
			rule.Email.Message("Ese correo no parece válido."),
			model.Unique[models.User]().Message("Ya hay una cuenta con ese correo."),
		).Label("correo"),
		rule.Field(&f.Password,
			rule.Required.Message("Elegí una contraseña."),
			rule.Min(8).Message("La contraseña necesita al menos :min caracteres."),
			hash.Password,
			rule.Confirmed.Message("Las contraseñas no coinciden."),
		).Label("contraseña"),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: strings.TrimSpace(form.Name), Email: form.Email, Password: hashed}
	var workspace models.Workspace
	err = db.Transaction(r, func(tx context.Context) error {
		if err := model.Create(tx, &user); err != nil {
			return err
		}
		slug, err := uniqueSlug(tx, form.WorkspaceName)
		if err != nil {
			return err
		}
		workspace = models.Workspace{Name: strings.TrimSpace(form.WorkspaceName), Slug: slug, Currency: "ARS", DefaultIvaRateBps: 2100}
		if err := model.Create(tx, &workspace); err != nil {
			return err
		}
		return model.Create(tx, &models.WorkspaceMember{
			WorkspaceID: workspace.ID,
			UserID:      user.ID,
			Role:        models.WorkspaceRoleOwner,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.show", "workspace", workspace.ID)
}

// uniqueSlug turns a company name into a URL slug ("Distribuidora Andina"
// → "distribuidora-andina"), adding a numeric suffix when it is taken.
func uniqueSlug(ctx context.Context, name string) (string, error) {
	base := slugify(name)
	if base == "" {
		base = "empresa"
	}
	slug := base
	for n := 2; ; n++ {
		taken, err := model.Query[models.Workspace]().WhereEq("slug", slug).Exists(ctx)
		if err != nil || !taken {
			return slug, err
		}
		slug = base + "-" + strconv.Itoa(n)
	}
}

func slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFD.String(strings.ToLower(name)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			// Drop accents: "á" decomposes to "a" plus a combining mark.
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		case b.Len() > 0 && !dash:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
