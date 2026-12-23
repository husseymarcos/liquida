package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_workspaces_table", Run: createWorkspacesTable},
	{Name: "0001_01_01_000004_create_workspace_members_table", Run: createWorkspaceMembersTable},
	{Name: "0001_01_01_000005_create_reps_table", Run: createRepsTable},
	{Name: "0001_01_01_000006_create_periods_table", Run: createPeriodsTable},
	{Name: "0001_01_01_000007_create_commission_plans_table", Run: createCommissionPlansTable},
	{Name: "0001_01_01_000008_create_category_rules_table", Run: createCategoryRulesTable},
	{Name: "0001_01_01_000009_create_import_templates_table", Run: createImportTemplatesTable},
	{Name: "0001_01_01_000010_create_imports_table", Run: createImportsTable},
	{Name: "0001_01_01_000011_create_transactions_table", Run: createTransactionsTable},
	{Name: "0001_01_01_000012_create_statements_table", Run: createStatementsTable},
	{Name: "0001_01_01_000013_create_statement_lines_table", Run: createStatementLinesTable},
	{Name: "0001_01_01_000014_create_adjustments_table", Run: createAdjustmentsTable},
	{Name: "0001_01_01_000015_add_snapshot_columns_to_statement_lines_table", Run: addSnapshotColumnsToStatementLinesTable},
	{Name: "0001_01_01_000016_verify_existing_users", Run: verifyExistingUsers},
	{Name: "0001_01_01_000017_add_signup_source_to_workspaces_table", Run: addSignupSourceToWorkspacesTable},
	{Name: "0001_01_01_000018_create_partner_invites_table", Run: createPartnerInvitesTable},
	{Name: "0001_01_01_000019_add_out_of_month_count_to_imports_table", Run: addOutOfMonthCountToImportsTable},
}
