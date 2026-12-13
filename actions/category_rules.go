package actions

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

var (
	ErrCategoryRuleReservedName = errors.New("actions: category name is reserved")
	ErrCategoryRuleInvalidRegex = errors.New("actions: invalid regex pattern")
	ErrCategoryRuleDuplicate    = errors.New("actions: duplicate category rule")
)

const ReservedCategoryName = "Unclassified"

type CategoryRuleValidationError struct {
	Field   string
	Message string
	Err     error
}

func (e *CategoryRuleValidationError) Error() string { return e.Message }

func (e *CategoryRuleValidationError) Unwrap() error { return e.Err }

type CategoryRuleInput struct {
	MatchType    models.MatchType
	Pattern      string
	CategoryName string
	Priority     int
}

func normalizeCategoryRuleInput(input CategoryRuleInput) (CategoryRuleInput, error) {
	input.Pattern = strings.TrimSpace(input.Pattern)
	input.CategoryName = strings.TrimSpace(input.CategoryName)

	if input.Pattern == "" {
		return input, &CategoryRuleValidationError{
			Field:   "pattern",
			Message: "Indicá un patrón para la regla.",
		}
	}
	if input.CategoryName == "" {
		return input, &CategoryRuleValidationError{
			Field:   "category_name",
			Message: "Indicá una categoría para la regla.",
		}
	}
	if strings.EqualFold(input.CategoryName, ReservedCategoryName) {
		return input, &CategoryRuleValidationError{
			Field:   "category_name",
			Message: "La categoría no puede ser «Unclassified».",
			Err:     ErrCategoryRuleReservedName,
		}
	}
	if input.MatchType == models.MatchRegex {
		if _, err := regexp.Compile(input.Pattern); err != nil {
			return input, &CategoryRuleValidationError{
				Field:   "pattern",
				Message: fmt.Sprintf("La expresión regular no es válida: %v.", err),
				Err:     ErrCategoryRuleInvalidRegex,
			}
		}
	}
	return input, nil
}

func findDuplicateCategoryRule(ctx context.Context, workspaceID int64, input CategoryRuleInput, excludeID int64) (bool, error) {
	matches, err := model.Query[models.CategoryRule]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("match_type", input.MatchType).
		WhereEq("pattern", input.Pattern).
		Get(ctx)
	if err != nil {
		return false, err
	}
	for _, match := range matches {
		if match.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func checkCategoryRuleDuplicate(ctx context.Context, workspaceID int64, input CategoryRuleInput, excludeID int64) error {
	duplicate, err := findDuplicateCategoryRule(ctx, workspaceID, input, excludeID)
	if err != nil {
		return err
	}
	if duplicate {
		return &CategoryRuleValidationError{
			Field:   "pattern",
			Message: "Ya existe una regla con este patrón en este espacio.",
			Err:     ErrCategoryRuleDuplicate,
		}
	}
	return nil
}

func CreateCategoryRule(ctx context.Context, workspaceID int64, input CategoryRuleInput) (models.CategoryRule, error) {
	normalized, err := normalizeCategoryRuleInput(input)
	if err != nil {
		return models.CategoryRule{}, err
	}
	if err := checkCategoryRuleDuplicate(ctx, workspaceID, normalized, 0); err != nil {
		return models.CategoryRule{}, err
	}

	rule := models.CategoryRule{
		WorkspaceID:  workspaceID,
		MatchType:    normalized.MatchType,
		Pattern:      normalized.Pattern,
		CategoryName: normalized.CategoryName,
		Priority:     normalized.Priority,
	}
	if err := model.Create(ctx, &rule); err != nil {
		return models.CategoryRule{}, err
	}
	return rule, nil
}

func UpdateCategoryRule(ctx context.Context, existing models.CategoryRule, input CategoryRuleInput) (models.CategoryRule, error) {
	normalized, err := normalizeCategoryRuleInput(input)
	if err != nil {
		return models.CategoryRule{}, err
	}
	if err := checkCategoryRuleDuplicate(ctx, existing.WorkspaceID, normalized, existing.ID); err != nil {
		return models.CategoryRule{}, err
	}

	existing.MatchType = normalized.MatchType
	existing.Pattern = normalized.Pattern
	existing.CategoryName = normalized.CategoryName
	existing.Priority = normalized.Priority
	if err := model.Save(ctx, &existing); err != nil {
		return models.CategoryRule{}, err
	}
	return existing, nil
}
