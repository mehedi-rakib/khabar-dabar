package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_084119_create_lunch_entries_table", Run: createLunchEntriesTable},
	{Name: "2026_12_09_084124_create_pricing_table", Run: createPricingTable},
	{Name: "2026_12_09_084126_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_09_084128_create_whatsapp_messages_table", Run: createWhatsappMessagesTable},
	{Name: "2026_12_09_084244_add_rbac_to_users_table", Run: addRbacToUsersTable},
}
