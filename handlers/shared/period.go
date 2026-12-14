package shared

import (
	"time"

	"app/models"
)

type PeriodProp struct {
	ID        int64                  `json:"id"`
	YearMonth string                 `json:"year_month"`
	Status    models.PeriodStatus    `json:"status"`
	ClosedAt  *time.Time             `json:"closed_at"`
	Warnings  []models.PeriodWarning `json:"warnings"`
}

func ToPeriodProp(period models.Period) PeriodProp {
	warnings := period.WarningsJSON.V
	if warnings == nil {
		warnings = []models.PeriodWarning{}
	}
	return PeriodProp{
		ID:        period.ID,
		YearMonth: period.YearMonth,
		Status:    period.Status,
		ClosedAt:  period.ClosedAt,
		Warnings:  warnings,
	}
}
