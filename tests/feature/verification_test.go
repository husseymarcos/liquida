package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestNewAccountsVerifyTheirEmailBeforeUsingTheirWorkspace(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", signUpForm("carla@example.com"))
	user, err := model.Query[models.User]().WhereEq("email", "carla@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	member, err := model.Query[models.WorkspaceMember]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	dashboard := workspaceURL(member.WorkspaceID, "")

	client.Get(workspaceURL(member.WorkspaceID, "/reps")).AssertRedirect("/email/verify")
	client.Get(dashboard).AssertRedirect("/email/verify")
	client.Get("/email/verify").AssertOK().AssertInertia("Auth/VerifyEmail").AssertProp("email", "carla@example.com")

	emails.AssertQueued(func(m mails.VerifyEmail, email mail.QueuedEmail) bool {
		return email.HasTo("carla@example.com") && email.Subject == "Confirmá tu correo en Liquida" &&
			m.Name == "Carla" && strings.Contains(email.HTML, "Confirmar mi correo") &&
			strings.Contains(email.Text, m.URL) && strings.Contains(email.HTML, "/apple-touch-icon.png") &&
			strings.Contains(email.HTML, "© Liquida") && !strings.Contains(email.HTML, "Laravel")
	})

	client.Get(verificationPath(t, emails)).AssertRedirect(dashboard)
	client.Get(dashboard).AssertOK().AssertProp("offerOnboarding", true)
	client.Get("/email/verify").AssertRedirect(dashboard)
}

func TestUnverifiedUsersCanAskForANewLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil).AssertRedirect("/")
	emails.AssertQueuedTimes[mails.VerifyEmail](1)

	verified := client.Create(factories.User)
	client.ActingAs(&verified).Post("/email/verification-notification", nil).AssertRedirect("/")
	emails.AssertQueuedTimes[mails.VerifyEmail](1)
}

func TestBrokenVerificationLinksSendUsersBackToTheNotice(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link := verificationPath(t, emails)

	client.ActingAs(&user).Get(link + "x").AssertRedirect("/email/verify")
	client.ActingAs(&other).Get(link).AssertRedirect("/email/verify")

	client.Travel(2 * time.Hour)
	client.ActingAs(&user).Get(link).AssertRedirect("/email/verify")

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "email_verified_at": nil})
}

func verificationPath(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()
	sent := emails.Queued[mails.VerifyEmail]()
	if len(sent) == 0 {
		t.Fatal("no verification email queued")
	}
	link, err := url.Parse(sent[len(sent)-1].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	return link.RequestURI()
}
