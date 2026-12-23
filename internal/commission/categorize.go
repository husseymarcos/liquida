package commission

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"app/internal/names"
)

type MatchType string

const (
	MatchExact    MatchType = "exact"
	MatchContains MatchType = "contains"
	MatchRegex    MatchType = "regex"
)

const UnclassifiedCategory = "Unclassified"

var ErrInvalidCategoryRule = errors.New("commission: invalid category rule")

type CategoryRule struct {
	MatchType MatchType
	Pattern   string
	Category  string
	Priority  int
}

type compiledRule struct {
	rule   CategoryRule
	regex  *regexp.Regexp
	lower  string
	folded string
}

type Categorizer struct {
	exact      []compiledRule
	exactIndex names.Index
	other      []compiledRule
}

func NewCategorizer(rules []CategoryRule) (*Categorizer, error) {
	c := &Categorizer{}
	for i, rule := range rules {
		if strings.TrimSpace(rule.Category) == "" {
			return nil, fmt.Errorf("%w: rules[%d] has an empty category", ErrInvalidCategoryRule, i)
		}
		if strings.TrimSpace(rule.Pattern) == "" {
			return nil, fmt.Errorf("%w: rules[%d] has an empty pattern", ErrInvalidCategoryRule, i)
		}
		compiled := compiledRule{rule: rule, lower: strings.ToLower(strings.TrimSpace(rule.Pattern)), folded: names.Fold(rule.Pattern)}
		switch rule.MatchType {
		case MatchExact, MatchContains:
		case MatchRegex:
			re, err := regexp.Compile(rule.Pattern)
			if err != nil {
				return nil, fmt.Errorf("%w: rules[%d] pattern: %w", ErrInvalidCategoryRule, i, err)
			}
			compiled.regex = re
		default:
			return nil, fmt.Errorf("%w: rules[%d] unknown match_type %q", ErrInvalidCategoryRule, i, rule.MatchType)
		}
		if rule.MatchType == MatchExact {
			c.exact = append(c.exact, compiled)
		} else {
			c.other = append(c.other, compiled)
		}
	}
	patterns := make([]string, len(c.exact))
	for i, rule := range c.exact {
		patterns[i] = rule.rule.Pattern
	}
	c.exactIndex = names.NewIndex(patterns)
	sort.SliceStable(c.other, func(i, j int) bool {
		return c.other[i].rule.Priority < c.other[j].rule.Priority
	})
	return c, nil
}

func (c *Categorizer) Categorize(subject string) (category string, matched bool) {
	if c == nil {
		return UnclassifiedCategory, false
	}
	trimmed := strings.TrimSpace(subject)
	if found := c.exactIndex.Find(trimmed); len(found) > 0 {
		return c.exact[found[0]].rule.Category, true
	}
	lowered := strings.ToLower(trimmed)
	for _, rule := range c.other {
		switch rule.rule.MatchType {
		case MatchContains:
			if strings.Contains(lowered, rule.lower) {
				return rule.rule.Category, true
			}
		case MatchRegex:
			if rule.regex.MatchString(trimmed) {
				return rule.rule.Category, true
			}
		}
	}
	folded := names.Fold(trimmed)
	for _, rule := range c.other {
		if rule.rule.MatchType == MatchContains && strings.Contains(folded, rule.folded) {
			return rule.rule.Category, true
		}
	}
	return UnclassifiedCategory, false
}

func (c *Categorizer) Resolve(clientName, rawCategory string) string {
	if category, matched := c.Categorize(clientName); matched {
		return category
	}
	raw := strings.TrimSpace(rawCategory)
	if raw == "" {
		return UnclassifiedCategory
	}
	if category, matched := c.Categorize(raw); matched {
		return category
	}
	return raw
}

func Categorize(subject string, rules []CategoryRule) (string, bool, error) {
	c, err := NewCategorizer(rules)
	if err != nil {
		return "", false, err
	}
	category, matched := c.Categorize(subject)
	return category, matched, nil
}
