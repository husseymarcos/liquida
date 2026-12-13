// Package commission is the pure Go calculation, categorization,
// reconciliation and pacing engine for Liquida.
//
// It has zero HTTP or database dependencies: callers (handlers, queued
// jobs, tests) map their rows into the plain structs in this package and
// map the results back to persistence. Editing a plan later never mutates
// an already calculated Statement, because a Statement is a snapshot of
// the rates, splits and IVA treatment applied to each line.
//
// Money is always integer minor units (int64 cents) and rates/splits are
// basis points (1 bps = 0.01%, so 10_000 bps = 100%). No floating point is
// used anywhere, including intermediates: every product is computed with
// math/big and rounded once to the nearest cent, half away from zero (so
// credit-note lines round symmetrically with sale lines). Per-line
// commissions are rounded per line and then summed as integers, which
// keeps totals free of accumulation drift.
package commission

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidYearMonth = errors.New("commission: invalid year-month")

const bpsDenominator = 10_000

func roundDiv(numerator *big.Int, denominator int64) int64 {
	if denominator < 0 {
		denominator = -denominator
		numerator = new(big.Int).Neg(numerator)
	}
	den := big.NewInt(denominator)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(numerator, den, r)

	twice := new(big.Int).Abs(r)
	twice.Lsh(twice, 1)
	if twice.Cmp(den) >= 0 {
		if numerator.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q.Int64()
}

func applyRateAndSplit(baseCents int64, rateBps, splitBps int) int64 {
	product := big.NewInt(baseCents)
	product.Mul(product, big.NewInt(int64(rateBps)))
	product.Mul(product, big.NewInt(int64(splitBps)))
	return roundDiv(product, bpsDenominator*bpsDenominator)
}

func stripIVA(grossCents int64, ivaRateBps int) int64 {
	product := big.NewInt(grossCents)
	product.Mul(product, big.NewInt(bpsDenominator))
	return roundDiv(product, bpsDenominator+int64(ivaRateBps))
}

func projectMonthEnd(amountCents int64, daysInMonth, throughDay int) int64 {
	product := big.NewInt(amountCents)
	product.Mul(product, big.NewInt(int64(daysInMonth)))
	return roundDiv(product, int64(throughDay))
}

// ChangeBps returns the change from previous to current in basis points,
// rounded half away from zero. It reports false when previous is zero,
// because a change relative to zero is undefined.
func ChangeBps(current, previous int64) (int64, bool) {
	if previous == 0 {
		return 0, false
	}
	diff := big.NewInt(current)
	diff.Sub(diff, big.NewInt(previous))
	diff.Mul(diff, big.NewInt(bpsDenominator))
	return roundDiv(diff, previous), true
}

// ShareBps returns part as a share of total in basis points, rounded half
// away from zero. It returns 0 when part or total is not positive: a share
// of a non-positive total, or a non-positive part, has no dashboard meaning.
func ShareBps(part, total int64) int64 {
	if total <= 0 || part <= 0 {
		return 0
	}
	product := big.NewInt(part)
	product.Mul(product, big.NewInt(bpsDenominator))
	return roundDiv(product, total)
}

func parseYearMonth(yearMonth string) (year, month int, err error) {
	parts := strings.Split(yearMonth, "-")
	if len(parts) != 2 || len(parts[0]) != 4 || len(parts[1]) != 2 {
		return 0, 0, fmt.Errorf("%w: %q, want YYYY-MM", ErrInvalidYearMonth, yearMonth)
	}
	year, errYear := strconv.Atoi(parts[0])
	month, errMonth := strconv.Atoi(parts[1])
	if errYear != nil || errMonth != nil || month < 1 || month > 12 {
		return 0, 0, fmt.Errorf("%w: %q, want YYYY-MM with month 01..12", ErrInvalidYearMonth, yearMonth)
	}
	return year, month, nil
}

func ValidateYearMonth(yearMonth string) error {
	_, _, err := parseYearMonth(yearMonth)
	return err
}

func DaysInMonth(yearMonth string) (int, error) {
	year, month, err := parseYearMonth(yearMonth)
	if err != nil {
		return 0, err
	}
	// Day zero of the following month is the last day of this month.
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day(), nil
}

func parseDate(date string) (time.Time, error) {
	return time.Parse("2006-01-02", date)
}

func equalFoldTrimmed(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
