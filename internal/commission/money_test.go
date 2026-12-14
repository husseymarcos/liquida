package commission

import (
	"math"
	"testing"
)

func TestChangeBps(t *testing.T) {
	tests := []struct {
		name     string
		current  int64
		previous int64
		wantBps  int64
		wantOK   bool
	}{
		{"increase", 12000, 10000, 2000, true},
		{"decrease", 9000, 10000, -1000, true},
		{"no change", 10000, 10000, 0, true},
		{"zero previous is undefined", 5000, 0, 0, false},
		{"zero current", 0, 10000, -10000, true},
		{"negative previous", -5000, -10000, -5000, true},
		{"zero over negative previous", 0, -10000, -10000, true},
		{"half rounds away from zero up", 20001, 20000, 1, true},
		{"half rounds away from zero down", 19999, 20000, -1, true},
		{"one and a half rounds away from zero up", 20003, 20000, 2, true},
		{"one and a half rounds away from zero down", 19997, 20000, -2, true},
		{"third rounds down", 30001, 30000, 0, true},
		{"two thirds rounds up", 30002, 30000, 1, true},
		{"negative previous half away up", -20001, -20000, 1, true},
		{"negative previous half away down", -19999, -20000, -1, true},
		{"large intermediate stays exact", 4_000_000_000_000_000, 2_000_000_000_000_000, 10000, true},
		{"max over max is no change", math.MaxInt64, math.MaxInt64, 0, true},
		{"tiny over max is minus one hundred percent", 1, math.MaxInt64, -10000, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBps, gotOK := ChangeBps(tt.current, tt.previous)
			if gotBps != tt.wantBps || gotOK != tt.wantOK {
				t.Errorf("ChangeBps(%d, %d) = %d, %v, want %d, %v", tt.current, tt.previous, gotBps, gotOK, tt.wantBps, tt.wantOK)
			}
		})
	}
}

func TestShareBps(t *testing.T) {
	tests := []struct {
		name   string
		part   int64
		total  int64
		want   int64
		wantOK bool
	}{
		{"half", 5000, 10000, 5000, true},
		{"whole", 10000, 10000, 10000, true},
		{"part over total", 20000, 10000, 20000, true},
		{"a third rounds down", 1, 3, 3333, true},
		{"two thirds rounds up", 2, 3, 6667, true},
		{"half a basis point rounds away from zero", 1, 20000, 1, true},
		{"one and a half basis points rounds away from zero", 3, 20000, 2, true},
		{"quarter basis point rounds down", 1, 40000, 0, true},
		{"zero part", 0, 10000, 0, false},
		{"zero total", 5000, 0, 0, false},
		{"negative part", -5000, 10000, 0, false},
		{"negative total", 5000, -10000, 0, false},
		{"both negative", -5000, -10000, 0, false},
		{"large intermediate stays exact", 9_000_000_000_000_000, 9_000_000_000_000_000, 10000, true},
		{"max over max is the whole", math.MaxInt64, math.MaxInt64, 10000, true},
		{"tiny over max rounds down", 1, math.MaxInt64, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ShareBps(tt.part, tt.total)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ShareBps(%d, %d) = (%d, %v), want (%d, %v)", tt.part, tt.total, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
