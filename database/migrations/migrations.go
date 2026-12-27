package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_27_181710_create_invoices_table", Run: createInvoicesTable},
	{Name: "2026_12_27_181714_create_invoice_items_table", Run: createInvoiceItemsTable},
	{Name: "2026_12_27_185921_create_visitors_table", Run: createVisitorsTable},
	{Name: "2026_12_27_185925_add_visitor_id_to_invoices_table", Run: addVisitorIDToInvoicesTable},
}
