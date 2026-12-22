// Package partnerinvite invites people who close a commission period to Bulto,
// the sister app where wholesalers share catalogs and take orders.
package partnerinvite

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// URL is Bulto's landing. from and at tell it which sign-ups came from here.
const URL = "https://bulto.click/?from=liquida&at=cierre"

// Show reports whether to invite the user next to a period, and records the
// first time it does. Only owners and admins looking at a closed period are
// invited, until they dismiss it.
func Show(ctx context.Context, user *models.User, period *models.Period) (bool, error) {
	if period.Status != models.PeriodClosed {
		return false, nil
	}
	canWrite, err := auth.Can(ctx, models.UpdatePeriod(period))
	if err != nil || !canWrite {
		return false, err
	}
	invite, err := find(ctx, user.ID)
	return err == nil && invite.DismissedAt == nil, err
}

// Open records that the person followed the invitation.
func Open(ctx context.Context, userID int64) error {
	return stamp(ctx, userID, "opened_at")
}

// Dismiss stops inviting the person, in every workspace.
func Dismiss(ctx context.Context, userID int64) error {
	return stamp(ctx, userID, "dismissed_at")
}

func stamp(ctx context.Context, userID int64, column string) error {
	invite, err := find(ctx, userID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &invite, db.Values{column: time.Now()})
}

func find(ctx context.Context, userID int64) (models.PartnerInvite, error) {
	invite, _, err := model.FirstOrCreate[models.PartnerInvite](ctx, db.Values{"user_id": userID}, nil)
	return invite, err
}
