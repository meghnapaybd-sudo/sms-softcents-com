package migrations

import "go.laravel.com/db"

// All lists every migration in run order, one table per migration so a
// failure is easy to isolate. All migrations use the schema builder only
// (no raw SQL), so they run unchanged on PostgreSQL and SQLite.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_18_190001_create_sender_ids_table", Run: createSenderIDsTable},
	{Name: "2026_12_18_190002_create_contacts_table", Run: createContactsTable},
	{Name: "2026_12_18_190003_create_contact_groups_table", Run: createContactGroupsTable},
	{Name: "2026_12_18_190004_create_contact_group_members_table", Run: createContactGroupMembersTable},
	{Name: "2026_12_18_190005_create_campaigns_table", Run: createCampaignsTable},
	{Name: "2026_12_18_190006_create_messages_table", Run: createMessagesTable},
	{Name: "2026_12_18_190007_create_packages_table", Run: createPackagesTable},
	{Name: "2026_12_18_190008_create_transactions_table", Run: createTransactionsTable},
	{Name: "2026_12_18_190009_create_api_keys_table", Run: createAPIKeysTable},
	{Name: "2026_12_18_190010_create_templates_table", Run: createTemplatesTable},
	{Name: "2026_12_18_190011_create_sender_ips_table", Run: createSenderIPsTable},
	{Name: "2026_12_18_190012_create_inbox_messages_table", Run: createInboxMessagesTable},
	{Name: "2026_12_18_190013_create_support_tickets_table", Run: createSupportTicketsTable},
	{Name: "2026_12_18_190014_add_reseller_columns_to_users", Run: addResellerColumnsToUsers},
	{Name: "2026_12_18_190015_create_plans_recharges_tables", Run: createPlansRechargesTables},
	{Name: "2026_12_18_190016_parity_whmcs_cms_payments", Run: parityWhmcsCmsPayments},
}
