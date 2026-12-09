package seeders

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// demoMonths are the seeded periods, oldest first. Every month but the
// last is calculated and closed; the last stays in review with only its
// first week of sales, so the dashboard shows a month in progress.
var demoMonths = []string{"2026-09", "2026-10", "2026-11", "2026-12"}

const demoInProgressDays = 7

type demoRep struct {
	code, name, email string
	// monthlyCents is the rep's typical gross sales for a full month.
	monthlyCents int64
}

var demoReps = []demoRep{
	{"MGO", "Martín Gómez", "martin.gomez@example.com", 9_800_000_00},
	{"LFE", "Lucía Fernández", "lucia.fernandez@example.com", 8_400_000_00},
	{"SHE", "Sofía Herrera", "sofia.herrera@example.com", 6_900_000_00},
	{"DRI", "Diego Ríos", "diego.rios@example.com", 5_200_000_00},
	{"VPA", "Valentina Paz", "valentina.paz@example.com", 4_100_000_00},
	{"TAC", "Tomás Acosta", "tomas.acosta@example.com", 2_700_000_00},
}

type demoClient struct {
	name, rawCategory string
}

// demoClients carry the raw category their CSV rows would have; the
// empty ones resolve through category rules on the client name, and the
// two without a rule land in the unclassified inbox.
var demoClients = []demoClient{
	{"Ferretería El Tornillo", "Hardware"},
	{"Estudio Contable Ruiz", "Software"},
	{"Clínica San Jorge", "Servicios"},
	{"Panadería La Espiga", "Insumos"},
	{"Licencias Sur SRL", ""},
	{"Soporte Técnico Patagonia", ""},
	{"Imprenta Norte", "Insumos"},
	{"Colegio Belgrano", "Hardware"},
	{"Agro Pampa SA", "Servicios"},
	{"Distribuidora Litoral", "Software"},
}

var demoUnclassifiedClients = []string{"Kiosco Don Pedro", "Almacén La Esquina"}

var demoMethods = []string{"Tarjeta", "Transferencia", "Transferencia", "Efectivo"}

// demo builds a believable workspace by running the same calculate and
// close actions the app uses, so every number on screen is real.
func demo(ctx context.Context, user models.User) error {
	rng := rand.New(rand.NewPCG(2026, 12))

	workspace, err := factories.Workspace.Create(ctx, func(w *models.Workspace) {
		w.Name = "Distribuidora Andina"
		w.Slug = "distribuidora-andina"
		w.Currency = "ARS"
		w.DefaultIvaRateBps = 2100
	})
	if err != nil {
		return err
	}
	if _, err := factories.WorkspaceMember.For("workspace", workspace).For("user", user).Create(ctx, func(m *models.WorkspaceMember) {
		m.Role = models.WorkspaceRoleOwner
	}); err != nil {
		return err
	}

	reps := make([]models.Rep, len(demoReps))
	for i, seed := range demoReps {
		email := seed.email
		reps[i], err = factories.Rep.For("workspace", workspace).Create(ctx, func(r *models.Rep) {
			r.Code = seed.code
			r.Name = seed.name
			r.Email = &email
		})
		if err != nil {
			return err
		}
	}

	if err := demoPlans(ctx, workspace, reps[0]); err != nil {
		return err
	}
	if err := demoCategoryRules(ctx, workspace); err != nil {
		return err
	}

	template, err := factories.ImportTemplate.For("workspace", workspace).Create(ctx, func(t *models.ImportTemplate) {
		t.Name = "Ventas ERP"
		t.SourceKind = models.SourcePrimarySales
		t.ColumnMapJSON = db.NewJSON(map[string]any{
			"date":           "Fecha",
			"rep_code":       "Vendedor",
			"client_name":    "Cliente",
			"category":       "Rubro",
			"payment_method": "Medio de pago",
			"gross_amount":   "Monto",
			"status":         "Estado",
		})
		t.FilterRulesJSON = db.NewJSON(map[string]any{"exclude": []any{}})
	})
	if err != nil {
		return err
	}

	for i, yearMonth := range demoMonths {
		inProgress := i == len(demoMonths)-1
		// Each month grows a little, so the dashboard has a trend to show.
		growthBps := int64(10_000 + i*600)
		if err := demoPeriod(ctx, rng, workspace, template, reps, yearMonth, growthBps, inProgress); err != nil {
			return fmt.Errorf("demo period %s: %w", yearMonth, err)
		}
	}
	return nil
}

func demoPlans(ctx context.Context, workspace models.Workspace, topRep models.Rep) error {
	base := map[string]any{
		"default_rate_bps": 300,
		"rate_rules": []any{
			map[string]any{"payment_method": "", "category": "Software", "rate_bps": 600, "split_bps": nil},
			map[string]any{"payment_method": "", "category": "Servicios", "rate_bps": 450, "split_bps": nil},
			map[string]any{"payment_method": "Efectivo", "category": "", "rate_bps": 250, "split_bps": nil},
		},
		"promos": []any{
			map[string]any{"payment_method": "", "category": "Hardware", "extra_bps": 100, "start_date": "2026-11-15", "end_date": "2026-11-30"},
		},
	}
	if _, err := factories.CommissionPlan.For("workspace", workspace).Create(ctx, func(p *models.CommissionPlan) {
		p.Name = "Plan general 2026"
		p.ValidFrom = "2026-01"
		p.IvaMode = models.IvaIncluded
		p.IvaRateBps = 2100
		p.SplitBps = 10_000
		p.RulesJSON = db.NewJSON(base)
	}); err != nil {
		return err
	}

	senior := map[string]any{
		"default_rate_bps": 400,
		"rate_rules": []any{
			map[string]any{"payment_method": "", "category": "Software", "rate_bps": 700, "split_bps": nil},
		},
		"promos": []any{},
	}
	_, err := factories.CommissionPlan.For("workspace", workspace).Create(ctx, func(p *models.CommissionPlan) {
		p.RepID = &topRep.ID
		p.Name = "Plan senior"
		p.ValidFrom = "2026-01"
		p.IvaMode = models.IvaIncluded
		p.IvaRateBps = 2100
		p.SplitBps = 10_000
		p.RulesJSON = db.NewJSON(senior)
	})
	return err
}

func demoCategoryRules(ctx context.Context, workspace models.Workspace) error {
	rules := []models.CategoryRule{
		{MatchType: models.MatchContains, Pattern: "Licencias", CategoryName: "Software", Priority: 10},
		{MatchType: models.MatchContains, Pattern: "Soporte", CategoryName: "Servicios", Priority: 20},
	}
	for _, rule := range rules {
		if _, err := factories.CategoryRule.For("workspace", workspace).Create(ctx, func(r *models.CategoryRule) {
			r.MatchType = rule.MatchType
			r.Pattern = rule.Pattern
			r.CategoryName = rule.CategoryName
			r.Priority = rule.Priority
		}); err != nil {
			return err
		}
	}
	return nil
}

func demoPeriod(
	ctx context.Context,
	rng *rand.Rand,
	workspace models.Workspace,
	template models.ImportTemplate,
	reps []models.Rep,
	yearMonth string,
	growthBps int64,
	inProgress bool,
) error {
	first, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return err
	}
	days := first.AddDate(0, 1, -1).Day()
	if inProgress {
		days = demoInProgressDays
	}

	period, err := factories.Period.For("workspace", workspace).Create(ctx, func(p *models.Period) {
		p.YearMonth = yearMonth
		p.Status = models.PeriodDraft
	})
	if err != nil {
		return err
	}

	minDate := date.Of(first)
	maxDate := date.Of(first.AddDate(0, 0, days-1))
	templateID := template.ID
	imp, err := factories.Import.For("workspace", workspace).For("period", period).Create(ctx, func(m *models.Import) {
		m.TemplateID = &templateID
		m.SourceKind = models.SourcePrimarySales
		m.OriginalFilename = "ventas-" + yearMonth + ".csv"
		m.StoragePath = nil
		m.Status = models.ImportCompleted
		m.MinDate = &minDate
		m.MaxDate = &maxDate
	})
	if err != nil {
		return err
	}

	rows := 0
	for i := range reps {
		rep := reps[i]
		// Scale the full-month target to the days covered, then grow it.
		target := demoReps[i].monthlyCents * int64(days) / int64(first.AddDate(0, 1, -1).Day())
		target = target * growthBps / 10_000
		for spent := int64(0); spent < target; rows++ {
			client := demoClients[rng.IntN(len(demoClients))]
			gross := int64(80_000_00 + rng.IntN(520_000_00))
			if spent+gross > target {
				gross = max(target-spent, 15_000_00)
			}
			spent += gross
			if err := demoTransaction(ctx, workspace, period, imp, &rep.ID, client.name, client.rawCategory,
				demoMethods[rng.IntN(len(demoMethods))], gross, first.AddDate(0, 0, rng.IntN(days)), rows); err != nil {
				return err
			}
		}
	}

	if inProgress {
		for _, name := range demoUnclassifiedClients {
			rep := reps[rng.IntN(len(reps))]
			if err := demoTransaction(ctx, workspace, period, imp, &rep.ID, name, "",
				"Efectivo", int64(25_000_00+rng.IntN(60_000_00)), first.AddDate(0, 0, rng.IntN(days)), rows); err != nil {
				return err
			}
			rows++
		}
	}

	if err := model.Update(ctx, &imp, db.Values{"row_count": rows}); err != nil {
		return err
	}

	if err := actions.CalculatePeriod(ctx, period); err != nil {
		return err
	}
	if inProgress {
		return nil
	}
	if _, err := actions.ClosePeriod(ctx, period); err != nil {
		return err
	}

	// Backdate the history so the activity feed reads like a real close:
	// sales imported on the 1st, period closed on the 3rd.
	nextMonth := first.AddDate(0, 1, 0)
	if err := model.Update(ctx, &imp, db.Values{"created_at": nextMonth.Add(9 * time.Hour)}); err != nil {
		return err
	}
	return model.Update(ctx, &period, db.Values{"closed_at": nextMonth.AddDate(0, 0, 2).Add(18 * time.Hour)})
}

func demoTransaction(
	ctx context.Context,
	workspace models.Workspace,
	period models.Period,
	imp models.Import,
	repID *int64,
	clientName, rawCategory, method string,
	grossCents int64,
	occurred time.Time,
	row int,
) error {
	ref := fmt.Sprintf("V-%s-%04d", period.YearMonth, row+1)
	var raw *string
	if rawCategory != "" {
		raw = &rawCategory
	}
	_, err := factories.Transaction.For("workspace", workspace).For("period", period).For("import", imp).Create(ctx, func(t *models.Transaction) {
		t.RepID = repID
		t.OccurredOn = date.Of(occurred)
		t.ExternalRef = &ref
		t.ClientName = clientName
		t.RawCategory = raw
		t.PaymentMethod = &method
		t.GrossCents = grossCents
		t.SourceKind = models.SourcePrimarySales
	})
	return err
}
