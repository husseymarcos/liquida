package actions

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/internal/importcsv"
	"app/internal/names"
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
	reading.YearMonth = busiestMonth(result.Rows)
	reading.Label = PeriodLabelES(reading.YearMonth)
	rows, outOfMonth := splitByMonth(result.Rows, reading.YearMonth)
	reading.SaleCount = len(rows)
	reading.OtherMonthCount = outOfMonth
	for _, row := range rows {
		reading.GrossCents += row.GrossCents
		if row.RepCode == "" {
			reading.UnassignedCount++
		} else {
			reading.Sellers = appendName(reading.Sellers, row.RepCode)
		}
		if row.RawCategory != nil {
			reading.Categories = appendName(reading.Categories, *row.RawCategory)
		}
	}
	return reading, nil
}

func busiestMonth(rows []importcsv.ParsedRow) string {
	busiest := ""
	salesByMonth := map[string]int{}
	for _, row := range rows {
		month := row.OccurredOn.String()[:len("2006-01")]
		salesByMonth[month]++
		if salesByMonth[month] > salesByMonth[busiest] {
			busiest = month
		}
	}
	return busiest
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
	File           *web.Upload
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

func OnboardWorkspace(ctx context.Context, workspace models.Workspace, setup Onboarding, enqueue ImportEnqueuer) (models.Import, error) {
	return takeImport(ctx, workspace.ID, ImportFile{Upload: setup.File}, enqueue, func(tx context.Context, stored storedImportFile) (models.Import, error) {
		awaits, err := AwaitsOnboarding(tx, workspace.ID)
		if err != nil {
			return models.Import{}, err
		}
		if !awaits {
			return models.Import{}, ErrAlreadyOnboarded
		}

		for _, rep := range withFileSellers(setup.Reps, setup.Sales.Sellers) {
			token, err := models.GeneratePortalToken()
			if err != nil {
				return models.Import{}, err
			}
			if err := model.Create(tx, &models.Rep{
				WorkspaceID: workspace.ID,
				Code:        strings.ToUpper(rep.Code),
				Name:        rep.Name,
				Active:      true,
				PortalToken: token,
			}); err != nil {
				return models.Import{}, err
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
				RateRules:      setup.CategoryRates,
				Promos:         []models.PlanPromo{},
			}),
		}
		if err := EnginePlan(plan).Validate(); err != nil {
			return models.Import{}, err
		}
		if err := model.Create(tx, &plan); err != nil {
			return models.Import{}, err
		}

		template := models.ImportTemplate{
			WorkspaceID:     workspace.ID,
			Name:            "Ventas del mes",
			SourceKind:      models.SourcePrimarySales,
			ColumnMapJSON:   db.NewJSON(setup.Sales.Mapping),
			FilterRulesJSON: db.NewJSON(unpaidStatuses),
		}
		return registerImport(tx, template, setup.Sales.YearMonth, stored)
	})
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
	codes := make([]string, len(reps))
	for i, rep := range reps {
		if rep.Code == "" {
			rep.Code = rep.Name
		}
		codes[i] = rep.Code
		all = append(all, rep)
	}
	known := names.NewIndex(codes)
	for _, seller := range sellers {
		if len(known.Find(seller)) == 0 {
			all = append(all, OnboardingRep{Name: seller, Code: seller})
		}
	}
	return all
}

func appendName(list []string, name string) []string {
	if slices.ContainsFunc(list, func(known string) bool { return names.Same(known, name) }) {
		return list
	}
	return append(list, name)
}
