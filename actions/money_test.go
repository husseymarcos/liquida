package actions

import "testing"

func TestFormatCents(t *testing.T) {
	for _, tc := range []struct {
		cents int64
		want  string
	}{
		{0, "$ 0,00"},
		{5, "$ 0,05"},
		{50, "$ 0,50"},
		{12000, "$ 120,00"},
		{-15050, "-$ 150,50"},
		{181500, "$ 1.815,00"},
		{123456789, "$ 1.234.567,89"},
		{-100000000, "-$ 1.000.000,00"},
	} {
		if got := FormatCents(tc.cents); got != tc.want {
			t.Errorf("FormatCents(%d) = %q, want %q", tc.cents, got, tc.want)
		}
	}
}

func TestFormatBps(t *testing.T) {
	for _, tc := range []struct {
		bps  int
		want string
	}{
		{0, "0 %"},
		{500, "5 %"},
		{550, "5,5 %"},
		{505, "5,05 %"},
		{1100, "11 %"},
		{10000, "100 %"},
		{-250, "-2,5 %"},
	} {
		if got := FormatBps(tc.bps); got != tc.want {
			t.Errorf("FormatBps(%d) = %q, want %q", tc.bps, got, tc.want)
		}
	}
}

func TestFormatChangeBps(t *testing.T) {
	for _, tc := range []struct {
		current, previous int64
		want              string
	}{
		{12000, 10000, "+20 %"},
		{9000, 10000, "-10 %"},
		{10000, 10000, "0 %"},
		{5000, 0, "—"},
	} {
		if got := FormatChangeBps(tc.current, tc.previous); got != tc.want {
			t.Errorf("FormatChangeBps(%d, %d) = %q, want %q", tc.current, tc.previous, got, tc.want)
		}
	}
}
