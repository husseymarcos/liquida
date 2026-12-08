package actions

import (
	"math/big"
	"strconv"
	"strings"
)

// FormatCents renders integer cents in LATAM money format
// ($ 1.234.567,89) using integer math only, matching the frontend
// formatCents helper.
func FormatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	intPart := cents / 100
	fracPart := cents % 100
	digits := strconv.FormatInt(intPart, 10)
	var grouped strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(r)
	}
	frac := strconv.FormatInt(fracPart, 10)
	if len(frac) == 1 {
		frac = "0" + frac
	}
	return sign + "$ " + grouped.String() + "," + frac
}

// FormatBps renders basis points as a percent label (550 → "5,5 %")
// with integer math only, matching the frontend formatBps helper.
func FormatBps(bps int) string {
	sign := ""
	if bps < 0 {
		sign = "-"
		bps = -bps
	}
	whole := bps / 100
	frac := bps % 100
	if frac == 0 {
		return sign + strconv.Itoa(whole) + " %"
	}
	fracText := strconv.Itoa(frac)
	if frac < 10 {
		fracText = "0" + fracText
	}
	fracText = strings.TrimRight(fracText, "0")
	return sign + strconv.Itoa(whole) + "," + fracText + " %"
}

// FormatChangeBps renders the percent change from previous to current
// basis points, rounded half away from zero. It returns an em dash when
// previous is zero, where no change ratio exists.
func FormatChangeBps(current, previous int64) string {
	if previous == 0 {
		return "—"
	}
	bps := changeBps(current, previous)
	if bps > 0 {
		return "+" + FormatBps(int(bps))
	}
	return FormatBps(int(bps))
}

func changeBps(current, previous int64) int64 {
	diff := big.NewInt(current)
	diff.Sub(diff, big.NewInt(previous))
	diff.Mul(diff, big.NewInt(10_000))
	den := big.NewInt(previous)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(diff, den, r)
	twice := new(big.Int).Abs(r)
	twice.Lsh(twice, 1)
	absDen := new(big.Int).Abs(den)
	if twice.Cmp(absDen) >= 0 {
		if diff.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q.Int64()
}
