package commission

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// MatchType is how a CategoryRule pattern is matched against a subject
// (a client name or item description).
type MatchType string

const (
	MatchExact    MatchType = "exact"
	MatchContains MatchType = "contains"
	MatchRegex    MatchType = "regex"
)

// UnclassifiedCategory is the category assigned when no rule matches.
// Such lines land in the Unclassified Inbox before close; they still
// calculate at the plan default rate and are flagged on the line so
// reconciliation can warn about them.
const UnclassifiedCategory = "Unclassified"

// ErrInvalidCategoryRule reports a structurally invalid category rule.
var ErrInvalidCategoryRule = errors.New("commission: invalid category rule")

// CategoryRule maps a subject to a category. Priority orders the
// non-exact rules: a smaller priority wins, and ties keep slice order.
// Exact rules always win over contains/regex rules regardless of
// priority.
type CategoryRule struct {
	MatchType MatchType
	Pattern   string
	Category  string
	Priority  int
}

type compiledRule struct {
	rule  CategoryRule
	regex *regexp.Regexp
	lower string // lower-cased trimmed pattern, for contains matching
}

// Categorizer is a compiled set of category rules. Build one with
// NewCategorizer; the zero value categorizes everything as unclassified.
type Categorizer struct {
	exact []compiledRule
	other []compiledRule // contains/regex, stable-sorted by priority
}

// NewCategorizer validates and compiles rules. Regex patterns are
// compiled eagerly so an invalid pattern fails fast instead of failing
// mid-calculation.
func NewCategorizer(rules []CategoryRule) (*Categorizer, error) {
	c := &Categorizer{}
	for i, rule := range rules {
		if strings.TrimSpace(rule.Category) == "" {
			return nil, fmt.Errorf("%w: rules[%d] has an empty category", ErrInvalidCategoryRule, i)
		}
		if strings.TrimSpace(rule.Pattern) == "" {
			return nil, fmt.Errorf("%w: rules[%d] has an empty pattern", ErrInvalidCategoryRule, i)
		}
		compiled := compiledRule{rule: rule, lower: strings.ToLower(strings.TrimSpace(rule.Pattern))}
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
	sort.SliceStable(c.other, func(i, j int) bool {
		return c.other[i].rule.Priority < c.other[j].rule.Priority
	})
	return c, nil
}

// Categorize resolves subject to a category. Matching order is exact
// rules first (slice order), then contains/regex rules in priority
// order. Exact and contains matching are case-insensitive and ignore
// surrounding whitespace; regex matching follows the pattern as written
// (use (?i) in the pattern for case-insensitivity). When nothing
// matches it returns UnclassifiedCategory and matched=false.
func (c *Categorizer) Categorize(subject string) (category string, matched bool) {
	if c == nil {
		return UnclassifiedCategory, false
	}
	trimmed := strings.TrimSpace(subject)
	for _, rule := range c.exact {
		if strings.EqualFold(trimmed, strings.TrimSpace(rule.rule.Pattern)) {
			return rule.rule.Category, true
		}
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
	return UnclassifiedCategory, false
}

// Resolve picks a transaction's category. Rules are tried against the
// client name first, then against the raw category from the import;
// with no rule match the raw category itself is used, and only an
// empty raw category leaves the transaction Unclassified. A nil
// Categorizer applies no rules.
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

// Categorize is a convenience wrapper that compiles rules and resolves
// one subject in a single call.
func Categorize(subject string, rules []CategoryRule) (string, bool, error) {
	c, err := NewCategorizer(rules)
	if err != nil {
		return "", false, err
	}
	category, matched := c.Categorize(subject)
	return category, matched, nil
}
