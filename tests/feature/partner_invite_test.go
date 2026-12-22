package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/partnerinvite"
	"app/tests"
)

func TestClosingAPeriodInvitesOwnersToBultoUntilTheyDismissIt(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Cliente A", "Software", "Tarjeta", 100000, "2026-10-01", string(models.SourcePrimarySales))

	invited := func(user models.User, want bool) {
		t.Helper()
		client.ActingAs(&user).Get(w.showURL()).AssertOK().AssertProp("inviteToBulto", want)
	}
	invite := func() models.PartnerInvite {
		t.Helper()
		invite, err := model.Query[models.PartnerInvite]().WhereEq("user_id", w.fix.owner.ID).Sole(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return invite
	}

	cfCalculate(t, client, w)
	invited(w.fix.owner, false)
	cfClose(t, client, w)
	invited(w.fix.owner, true)
	invited(w.fix.member, false)

	client.ActingAs(&w.fix.owner).Get("/invitaciones/bulto").AssertRedirect(partnerinvite.URL)
	if invite().OpenedAt == nil {
		t.Error("opening the invitation was not recorded")
	}
	invited(w.fix.owner, true)

	client.ActingAs(&w.fix.owner).Delete("/invitaciones/bulto").AssertRedirect(w.showURL())
	if invite().DismissedAt == nil {
		t.Error("dismissing the invitation was not recorded")
	}
	invited(w.fix.owner, false)
}
