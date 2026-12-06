package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_174926_create_customers_table", Run: createCustomersTable},
	{Name: "2026_12_05_174932_create_order_number_sequences_table", Run: createOrderNumberSequencesTable},
	{Name: "2026_12_05_174937_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_05_174942_create_order_events_table", Run: createOrderEventsTable},
	{Name: "2026_12_05_174948_create_order_attachments_table", Run: createOrderAttachmentsTable},
	{Name: "2026_12_06_103738_add_performance_indexes", Run: addPerformanceIndexes},
	{Name: "2026_12_06_103844_add_orders_customer_index", Run: addOrdersCustomerIndex},
}
