package actions

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/importcsv"
	"app/models"
)

var ErrAlreadyOnboarded = errors.New("actions: workspace is already set up")

var ErrNoSales = errors.New("No encontramos ventas para liquidar en ese archivo.")

var unpaidStatuses = importcsv.FilterRules{Exclude: []importcsv.ExclusionRule{
	{Field: string(importcsv.FieldStatus), Operator: importcsv.OpContains, Value: "anul"},
	{Field: string(importcsv.FieldStatus), Operator: importcsv.OpContains, Value: "cancel"},
	{Field: string(importcsv.FieldStatus), Operator: importcsv.OpContains, Value: "rechaz"},
	{Field: string(importcsv.FieldStatus), Operator: importcsv.OpContains, Value: "pendiente"},
	{Field: string(importcsv.FieldStatus), Operator: importcsv.OpContains, Value: "demo"},
}}

type SalesReading struct {
	Headers          []string                 `json:"headers"`
	Mapping          importcsv.ColumnMapping  `json:"mapping"`
	Missing          []importcsv.LogicalField `json:"missing"`
	YearMonth        string                   `json:"year_month"`
	Label            string                   `json:"label"`
	SaleCount        int                      `json:"sale_count"`
	GrossCents       int64                    `json:"gross_cents"`
	OtherMonthCount  int                      `json:"other_month_count"`
	UnassignedCount  int                      `json:"unassigned_count"`
	ExcludedStatuses map[string]int           `json:"excluded_statuses"`
	Sellers          []string                 `json:"sellers"`
	Categories       []string                 `json:"categories"`
}

func ReadSales(file io.ReadSeeker, mapping importcsv.ColumnMapping) (SalesReading, error) {
	headers, _, err := importcsv.Preview(file, 0)
	if err != nil {
		return SalesReading{}, err
	}
	reading := SalesReading{
		Headers:          headers,
		Mapping:          fillMapping(mapping, importcsv.GuessMapping(headers)),
		Missing:          []importcsv.LogicalField{},
		ExcludedStatuses: map[string]int{},
		Sellers:          []string{},
		Categories:       []string{},
	}
	for _, field := range append([]importcsv.LogicalField{importcsv.FieldRepCode}, importcsv.RequiredFields...) {
		if reading.Mapping.HeaderFor(field) == "" {
			reading.Missing = append(reading.Missing, field)
		}
	}
	if len(reading.Missing) > 0 {
		return reading, nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return SalesReading{}, err
	}
	result, err := importcsv.Parse(file, reading.Mapping, unpaidStatuses)
	if err != nil {
		return SalesReading{}, err
	}
	if len(result.Rows) == 0 {
		return SalesReading{}, ErrNoSales
	}

	reading.ExcludedStatuses = result.ExcludedStatuses
	reading.SaleCount = len(result.Rows)
	salesByMonth := map[string]int{}
	for _, row := range result.Rows {
		month := row.OccurredOn.String()[:len("2006-01")]
		salesByMonth[month]++
		if salesByMonth[month] > salesByMonth[reading.YearMonth] {
			reading.YearMonth = month
		}
		reading.GrossCents += row.GrossCents
		if row.RepCode == "" {
			reading.UnassignedCount++
		} else {
			reading.Sellers = appendFold(reading.Sellers, row.RepCode)
		}
		if row.RawCategory != nil {
			reading.Categories = appendFold(reading.Categories, *row.RawCategory)
		}
	}
	reading.Label = PeriodLabelES(reading.YearMonth)
	reading.OtherMonthCount = reading.SaleCount - salesByMonth[reading.YearMonth]
	return reading, nil
}

type OnboardingRep struct {
	Name string
	Code string
}

type Onboarding struct {
	Reps           []OnboardingRep
	DefaultRateBps int
	CategoryRates  []models.PlanRateRule
	IvaMode        models.IvaMode
	Sales          SalesReading
	StoragePath    string
	FileName       string
}

func AwaitsOnboarding(ctx context.Context, workspaceID int64) (bool, error) {
	hasPeriods, err := model.Query[models.Period]().WhereEq("workspace_id", workspaceID).Exists(ctx)
	if err != nil || hasPeriods {
		return false, err
	}
	hasReps, err := model.Query[models.Rep]().WhereEq("workspace_id", workspaceID).Exists(ctx)
	if err != nil || hasReps {
		return false, err
	}
	hasPlans, err := model.Query[models.CommissionPlan]().WhereEq("workspace_id", workspaceID).Exists(ctx)
	return !hasPlans, err
}

func OnboardingIvaRateBps(workspace models.Workspace) int {
	if workspace.DefaultIvaRateBps > 0 {
		return workspace.DefaultIvaRateBps
	}
	return 2100
}

func OnboardWorkspace(ctx context.Context, workspace models.Workspace, setup Onboarding) (*models.Import, error) {
	var imp *models.Import
	err := db.Transaction(ctx, func(tx context.Context) error {
		awaits, err := AwaitsOnboarding(tx, workspace.ID)
		if err != nil {
			return err
		}
		if !awaits {
			return ErrAlreadyOnboarded
		}

		for _, rep := range withFileSellers(setup.Reps, setup.Sales.Sellers) {
			token, err := models.GeneratePortalToken()
			if err != nil {
				return err
			}
			if err := model.Create(tx, &models.Rep{
				WorkspaceID: workspace.ID,
				Code:        strings.ToUpper(rep.Code),
				Name:        rep.Name,
				Active:      true,
				PortalToken: token,
			}); err != nil {
				return err
			}
		}

		plan := models.CommissionPlan{
			WorkspaceID: workspace.ID,
			Name:        "Plan general",
			ValidFrom:   setup.Sales.YearMonth,
			IvaMode:     setup.IvaMode,
			IvaRateBps:  OnboardingIvaRateBps(workspace),
			SplitBps:    10_000,
			RulesJSON: db.NewJSON(models.PlanRules{
				DefaultRateBps: setup.DefaultRateBps,
				RateRules:      matchFileCategories(setup.CategoryRates, setup.Sales.Categories),
				Promos:         []models.PlanPromo{},
			}),
		}
		if err := EnginePlan(plan).Validate(); err != nil {
			return err
		}
		if err := model.Create(tx, &plan); err != nil {
			return err
		}

		template := models.ImportTemplate{
			WorkspaceID:     workspace.ID,
			Name:            "Ventas del mes",
			SourceKind:      models.SourcePrimarySales,
			ColumnMapJSON:   db.NewJSON(setup.Sales.Mapping),
			FilterRulesJSON: db.NewJSON(unpaidStatuses),
		}
		if err := model.Create(tx, &template); err != nil {
			return err
		}
		imp, err = RegisterImportForYearMonth(tx, workspace, template, setup.Sales.YearMonth, setup.StoragePath, setup.FileName, nil)
		return err
	})
	return imp, err
}

func fillMapping(chosen, guess importcsv.ColumnMapping) importcsv.ColumnMapping {
	for _, field := range []struct{ chosen, guess *string }{
		{&chosen.Date, &guess.Date},
		{&chosen.RepCode, &guess.RepCode},
		{&chosen.ClientName, &guess.ClientName},
		{&chosen.GrossAmount, &guess.GrossAmount},
	} {
		if *field.chosen != "" {
			*field.guess = *field.chosen
		}
	}
	return guess
}

func withFileSellers(reps []OnboardingRep, sellers []string) []OnboardingRep {
	all := make([]OnboardingRep, 0, len(reps)+len(sellers))
	var codes []string
	for _, rep := range reps {
		if rep.Code == "" {
			rep.Code = rep.Name
		}
		codes = append(codes, rep.Code)
		all = append(all, rep)
	}
	for _, seller := range sellers {
		if !containsFold(codes, seller) {
			all = append(all, OnboardingRep{Name: seller, Code: seller})
		}
	}
	return all
}

func matchFileCategories(rates []models.PlanRateRule, categories []string) []models.PlanRateRule {
	matched := []models.PlanRateRule{}
	for _, rate := range rates {
		found := false
		for _, category := range categories {
			if importcsv.Fold(category) == importcsv.Fold(rate.Category) {
				found = true
				spelled := rate
				spelled.Category = category
				matched = append(matched, spelled)
			}
		}
		if !found {
			matched = append(matched, rate)
		}
	}
	return matched
}

func containsFold(values []string, value string) bool {
	return slices.ContainsFunc(values, func(v string) bool { return strings.EqualFold(v, value) })
}

func appendFold(values []string, value string) []string {
	if containsFold(values, value) {
		return values
	}
	return append(values, value)
}
