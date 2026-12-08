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

// ErrInvalidYearMonth reports a period string that is not YYYY-MM with a
// month in 01..12.
var ErrInvalidYearMonth = errors.New("commission: invalid year-month")

// bpsDenominator is 100% expressed in basis points.
const bpsDenominator = 10_000

// roundDiv returns round(numerator / denominator) with halves rounded
// away from zero.
func roundDiv(numerator *big.Int, denominator int64) int64 {
	if denominator < 0 {
		denominator = -denominator
		numerator = new(big.Int).Neg(numerator)
	}
	den := big.NewInt(denominator)
	q, r := new(big.Int), new(big.Int)
	// QuoRem truncates toward zero; r carries the numerator's sign.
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

// applyRateAndSplit returns
// round(baseCents * rateBps * splitBps / 10_000^2) in a single rounding
// step, so line commissions never accumulate double-rounding error.
func applyRateAndSplit(baseCents int64, rateBps, splitBps int) int64 {
	product := big.NewInt(baseCents)
	product.Mul(product, big.NewInt(int64(rateBps)))
	product.Mul(product, big.NewInt(int64(splitBps)))
	return roundDiv(product, bpsDenominator*bpsDenominator)
}

// stripIVA returns the net-of-IVA base: round(gross * 10_000 /
// (10_000 + ivaRateBps)). For a 21% IVA rate this is the classic ÷ 1.21.
func stripIVA(grossCents int64, ivaRateBps int) int64 {
	product := big.NewInt(grossCents)
	product.Mul(product, big.NewInt(bpsDenominator))
	return roundDiv(product, bpsDenominator+int64(ivaRateBps))
}

// projectMonthEnd prorates a through-day-N total to a full month:
// round(amount * daysInMonth / throughDay).
func projectMonthEnd(amountCents int64, daysInMonth, throughDay int) int64 {
	product := big.NewInt(amountCents)
	product.Mul(product, big.NewInt(int64(daysInMonth)))
	return roundDiv(product, int64(throughDay))
}

// changeBps returns round((current - previous) * 10_000 / previous).
// Callers must guarantee previous != 0.
func changeBps(current, previous int64) int64 {
	diff := big.NewInt(current)
	diff.Sub(diff, big.NewInt(previous))
	diff.Mul(diff, big.NewInt(bpsDenominator))
	return roundDiv(diff, previous)
}

// parseYearMonth validates a YYYY-MM period string and returns its year
// and month. Valid YYYY-MM strings sort lexicographically in
// chronological order, which the effective-dating comparisons rely on.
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

// ValidateYearMonth reports whether yearMonth is a valid YYYY-MM period.
func ValidateYearMonth(yearMonth string) error {
	_, _, err := parseYearMonth(yearMonth)
	return err
}

// DaysInMonth returns the number of days in a YYYY-MM period, honouring
// leap years.
func DaysInMonth(yearMonth string) (int, error) {
	year, month, err := parseYearMonth(yearMonth)
	if err != nil {
		return 0, err
	}
	// Day zero of the following month is the last day of this month.
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day(), nil
}

// parseDate validates a YYYY-MM-DD calendar date.
func parseDate(date string) (time.Time, error) {
	return time.Parse("2006-01-02", date)
}

// equalFoldTrimmed compares two dimension values (payment method or
// category) ignoring surrounding whitespace and case.
func equalFoldTrimmed(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
