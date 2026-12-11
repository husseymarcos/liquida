package commission

import (
	"errors"
	"testing"
)

func TestCategorizerOrder(t *testing.T) {
	rules := []CategoryRule{
		{MatchType: MatchRegex, Pattern: `^Acme`, Category: "Retail", Priority: 1},
		{MatchType: MatchExact, Pattern: "Acme Corp", Category: "Wholesale", Priority: 99},
		{MatchType: MatchContains, Pattern: "acme", Category: "Partner", Priority: 5},
		{MatchType: MatchContains, Pattern: "globex", Category: "Partner", Priority: 5},
		{MatchType: MatchRegex, Pattern: `(?i)^umbrella`, Category: "Retail", Priority: 2},
	}
	c, err := NewCategorizer(rules)
	if err != nil {
		t.Fatalf("NewCategorizer: %v", err)
	}
	tests := []struct {
		name         string
		subject      string
		wantCategory string
		wantMatched  bool
	}{
		{"exact beats higher-priority regex", "Acme Corp", "Wholesale", true},
		{"regex priority beats contains", "Acme Ltd", "Retail", true},
		{"contains is case-insensitive and trimmed", "  GLOBEX SA ", "Partner", true},
		{"regex with inline case flag", "Umbrella LLC", "Retail", true},
		{"exact is case-insensitive", "acme corp", "Wholesale", true},
		{"unmatched is unclassified", "Nobody Co", UnclassifiedCategory, false},
		{"empty subject is unclassified", "", UnclassifiedCategory, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, matched := c.Categorize(tt.subject)
			if got != tt.wantCategory || matched != tt.wantMatched {
				t.Errorf("Categorize(%q) = %q, %v; want %q, %v", tt.subject, got, matched, tt.wantCategory, tt.wantMatched)
			}
		})
	}
}

func TestCategorizerPriorityAmongContains(t *testing.T) {
	// Both contains rules match "acme"; the smaller priority wins even
	// though it appears later in the slice.
	rules := []CategoryRule{
		{MatchType: MatchContains, Pattern: "acme", Category: "ListedFirst", Priority: 10},
		{MatchType: MatchContains, Pattern: "acme", Category: "LowerPriorityNumber", Priority: 1},
	}
	got, matched, err := Categorize("ACME Europe", rules)
	if err != nil {
		t.Fatalf("Categorize: %v", err)
	}
	if !matched || got != "LowerPriorityNumber" {
		t.Errorf("Categorize = %q, %v; want LowerPriorityNumber, true", got, matched)
	}

	// Equal priorities keep slice order (stable).
	rules[1].Priority = 10
	got, _, _ = Categorize("ACME Europe", rules)
	if got != "ListedFirst" {
		t.Errorf("equal-priority Categorize = %q, want ListedFirst", got)
	}
}

func TestCategorizerValidation(t *testing.T) {
	tests := []struct {
		name  string
		rules []CategoryRule
	}{
		{"invalid regex", []CategoryRule{{MatchType: MatchRegex, Pattern: "([", Category: "X"}}},
		{"unknown match type", []CategoryRule{{MatchType: "prefix", Pattern: "a", Category: "X"}}},
		{"empty pattern", []CategoryRule{{MatchType: MatchExact, Pattern: " ", Category: "X"}}},
		{"empty category", []CategoryRule{{MatchType: MatchContains, Pattern: "a", Category: ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewCategorizer(tt.rules); !errors.Is(err, ErrInvalidCategoryRule) {
				t.Errorf("err = %v, want ErrInvalidCategoryRule", err)
			}
		})
	}

	// Nil categorizer and nil rules both leave everything unclassified.
	var nilCategorizer *Categorizer
	if got, matched := nilCategorizer.Categorize("Acme"); matched || got != UnclassifiedCategory {
		t.Errorf("nil categorizer = %q, %v; want Unclassified, false", got, matched)
	}
}

func TestCategorizerResolvePrecedence(t *testing.T) {
	c, err := NewCategorizer([]CategoryRule{
		{MatchType: MatchExact, Pattern: "Acme Corp", Category: "Wholesale"},
		{MatchType: MatchContains, Pattern: "soft", Category: "Software", Priority: 1},
	})
	if err != nil {
		t.Fatalf("NewCategorizer: %v", err)
	}
	tests := []struct {
		name        string
		categorizer *Categorizer
		client      string
		raw         string
		want        string
	}{
		{"client rule wins over raw rule", c, "Acme Corp", "software", "Wholesale"},
		{"raw category rule when client matches nothing", c, "Nobody", "Software licences", "Software"},
		{"raw category kept as written when no rule matches", c, "Nobody", "  Hardware ", "Hardware"},
		{"empty raw category is unclassified", c, "Nobody", "  ", UnclassifiedCategory},
		{"nil categorizer keeps raw category", nil, "Acme Corp", "Hardware", "Hardware"},
		{"nil categorizer without raw is unclassified", nil, "Acme Corp", "", UnclassifiedCategory},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.categorizer.Resolve(tt.client, tt.raw); got != tt.want {
				t.Errorf("Resolve(%q, %q) = %q, want %q", tt.client, tt.raw, got, tt.want)
			}
		})
	}
}
