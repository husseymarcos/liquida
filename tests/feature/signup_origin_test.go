package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestSignUpsRememberTheAppThatSentThem(t *testing.T) {
	client := tests.New(t)

	for i, test := range []struct {
		landings          []string
		source, placement string
	}{
		{[]string{"/?from=bulto&at=inicio", "/register"}, "bulto", "inicio"},
		{[]string{"/?from=bulto&at=inicio", "/?from=instagram"}, "instagram", ""},
		{[]string{"/?from=%3Cb%3E&at=inicio"}, "", ""},
		{[]string{"/"}, "", ""},
	} {
		browser := client.NewBrowser()
		for _, path := range test.landings {
			browser.Get(path).AssertOK()
		}
		form := signUpForm(fmt.Sprintf("origen%d@example.com", i))
		name := fmt.Sprintf("Empresa %d", i)
		form.Set("workspace_name", name)
		browser.Post("/register", form)

		workspace, err := model.Query[models.Workspace]().WhereEq("name", name).Sole(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		source, placement := "", ""
		if workspace.SignupSource != nil {
			source = *workspace.SignupSource
		}
		if workspace.SignupPlacement != nil {
			placement = *workspace.SignupPlacement
		}
		if source != test.source || placement != test.placement {
			t.Errorf("%v: origin %q/%q, want %q/%q", test.landings, source, placement, test.source, test.placement)
		}
	}
}
