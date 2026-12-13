package actions

import (
	"context"
	"sort"

	"go.laravel.com/model"

	"app/models"
)

// periodSnapshot is one loaded pass over a period's calculation inputs,
// statements and lines, with guardrails already computed from that same
// snapshot. Handlers and the dashboard share it instead of re-querying.
type periodSnapshot struct {
	inputs           periodInputs
	statements       []models.Statement
	lines            []models.StatementLine
	linesByStatement map[int64][]models.StatementLine
	guardrails       Guardrails
}

func loadPeriodSnapshot(ctx context.Context, period models.Period) (periodSnapshot, error) {
	var snap periodSnapshot
	in, err := loadPeriodInputs(ctx, period)
	if err != nil {
		return snap, err
	}
	snap.inputs = in
	snap.statements, snap.lines, snap.linesByStatement, err = loadPeriodStatementLines(ctx, period.WorkspaceID, period.ID)
	if err != nil {
		return snap, err
	}
	snap.guardrails, err = computeGuardrails(in, snap.statements, snap.linesByStatement)
	return snap, err
}

func loadPeriodStatementLines(ctx context.Context, workspaceID, periodID int64) ([]models.Statement, []models.StatementLine, map[int64][]models.StatementLine, error) {
	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("period_id", periodID).
		OrderBy("rep_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	linesByStatement := map[int64][]models.StatementLine{}
	if len(statements) == 0 {
		return statements, nil, linesByStatement, nil
	}
	ids := make([]int64, len(statements))
	for i, stmt := range statements {
		ids[i] = stmt.ID
	}
	lines, err := model.Query[models.StatementLine]().
		WhereEq("workspace_id", workspaceID).
		WhereIn("statement_id", ids).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, line := range lines {
		linesByStatement[line.StatementID] = append(linesByStatement[line.StatementID], line)
	}
	return statements, lines, linesByStatement, nil
}

// PeriodWorkspace is the read model behind the period detail page: imports,
// templates, reps, statements with their lines, adjustments (newest first)
// and guardrails, all loaded in one pass.
type PeriodWorkspace struct {
	Period           models.Period
	Imports          []models.Import
	Templates        []models.ImportTemplate
	Reps             []models.Rep
	RepByID          map[int64]models.Rep
	Statements       []models.Statement
	LinesByStatement map[int64][]models.StatementLine
	Adjustments      []models.Adjustment
	Guardrails       Guardrails
}

func LoadPeriodWorkspace(ctx context.Context, workspace models.Workspace, period models.Period) (PeriodWorkspace, error) {
	ws := PeriodWorkspace{Period: period}
	snap, err := loadPeriodSnapshot(ctx, period)
	if err != nil {
		return ws, err
	}
	ws.Statements = snap.statements
	ws.LinesByStatement = snap.linesByStatement
	ws.Guardrails = snap.guardrails

	adjustments := make([]models.Adjustment, len(snap.inputs.adjs))
	copy(adjustments, snap.inputs.adjs)
	sort.SliceStable(adjustments, func(i, j int) bool { return adjustments[i].ID > adjustments[j].ID })
	ws.Adjustments = adjustments

	ws.Imports, err = model.Query[models.Import]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return ws, err
	}

	ws.Templates, err = model.Query[models.ImportTemplate]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return ws, err
	}

	ws.Reps, err = model.Query[models.Rep]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return ws, err
	}
	ws.RepByID = make(map[int64]models.Rep, len(ws.Reps))
	for _, rep := range ws.Reps {
		ws.RepByID[rep.ID] = rep
	}
	return ws, nil
}
