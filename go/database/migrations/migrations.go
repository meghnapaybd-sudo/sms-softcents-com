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
	{Name: "2026_12_18_190017_create_options_table", Run: createOptionsTable},
	{Name: "2026_12_18_190018_create_sms_gateways_table", Run: createSmsGatewaysTable},
	{Name: "2026_12_18_190019_create_user_permissions_table", Run: createUserPermissionsTable},
	{Name: "2026_12_18_190020_create_password_reset_tokens_table", Run: createPasswordResetTokensTable},
	{Name: "2026_12_18_190021_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_18_190022_add_mail_settings_to_users", Run: addMailSettingsToUsers},
	{Name: "2026_12_18_190030_create_currencies_table", Run: createCurrenciesTable},
	{Name: "2026_12_18_190031_create_gateway_types_table", Run: createGatewayTypesTable},
	{Name: "2026_12_18_190032_create_blog_comments_table", Run: createBlogCommentsTable},
	{Name: "2026_12_18_190033_add_gateway_fields_to_messages", Run: addGatewayFieldsToMessages},
	{Name: "2026_12_18_190040_add_is_default_to_sender_ids", Run: addIsDefaultToSenderIDs},
	{Name: "2026_12_18_190050_add_white_label_favicon_to_users", Run: addWhiteLabelFaviconToUsers},
	{Name: "2026_12_18_190041_add_currency_code_to_users", Run: addCurrencyCodeToUsers},
	{Name: "2026_12_18_190060_add_scheduled_at_to_messages", Run: addScheduledAtToMessages},
	{Name: "2026_12_18_190070_create_roles_role_permissions_campaign_groups", Run: createRolesRolePermissionsCampaignGroups},
	{Name: "2026_12_18_190080_admin_parity_columns", Run: addAdminParityColumns},
	{Name: "2026_12_18_190090_reseller_parity_columns", Run: addResellerParityColumns},
	{Name: "2026_12_18_190100_customer_panel_parity_columns", Run: addCustomerPanelParityColumns},
	{Name: "2026_12_19_190110_legacy_import_columns", Run: addLegacyImportColumns},
}
