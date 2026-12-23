package names_test

import (
	"slices"
	"testing"

	"app/internal/names"
)

func TestIndexFind(t *testing.T) {
	cases := []struct {
		name  string
		list  []string
		find  string
		want  []int
		isOne bool
	}{
		{"ignores accents, capitals and outer spaces", []string{"MARTIN GOMEZ", "Lucía"}, " Martín Gómez ", []int{0}, true},
		{"treats ñ as n", []string{"Peña"}, "pena", []int{0}, true},
		{"exact spelling wins", []string{"Peña", "Pena"}, "PENA", []int{1}, true},
		{"matches combining accents", []string{"Marti\u0301n"}, "martín", []int{0}, true},
		{"several candidates are ambiguous", []string{"Peña", "Pena"}, "Péna", []int{0, 1}, false},
		{"inner spaces matter", []string{"Ana Paz"}, "AnaPaz", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			index := names.NewIndex(tc.list)
			if got := index.Find(tc.find); !slices.Equal(got, tc.want) {
				t.Errorf("Find(%q) = %v, want %v", tc.find, got, tc.want)
			}
			if _, ok := index.FindOne(tc.find); ok != tc.isOne {
				t.Errorf("FindOne(%q) ok = %v, want %v", tc.find, ok, tc.isOne)
			}
		})
	}
}
