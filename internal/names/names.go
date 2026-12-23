// Package names decides when two spellings refer to the same seller, category or payment method.
package names

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Fold ignores capitals, accents and surrounding spaces.
func Fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(spelled(s)) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func Same(a, b string) bool {
	return Fold(a) == Fold(b)
}

func spelled(s string) string {
	return norm.NFC.String(strings.ToLower(strings.TrimSpace(s)))
}

// Index finds names in a list. An exact spelling wins over one that differs by accents.
type Index struct {
	spelled map[string][]int
	folded  map[string][]int
}

func NewIndex(names []string) Index {
	index := Index{spelled: map[string][]int{}, folded: map[string][]int{}}
	for i, name := range names {
		index.spelled[spelled(name)] = append(index.spelled[spelled(name)], i)
		index.folded[Fold(name)] = append(index.folded[Fold(name)], i)
	}
	return index
}

// Find returns the positions of every name that matches, in list order.
func (index Index) Find(name string) []int {
	if exact := index.spelled[spelled(name)]; len(exact) > 0 {
		return exact
	}
	return index.folded[Fold(name)]
}

// FindOne reports false when the name is missing or could be more than one of the list.
func (index Index) FindOne(name string) (int, bool) {
	found := index.Find(name)
	if len(found) != 1 {
		return 0, false
	}
	return found[0], true
}
