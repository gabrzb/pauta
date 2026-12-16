package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_13_000000_add_identity_to_users_table", Run: addIdentityToUsersTable},
	{Name: "2026_12_13_000001_create_auth_codes_table", Run: createAuthCodesTable},
	{Name: "2026_12_13_000002_create_trusted_devices_table", Run: createTrustedDevicesTable},
	{Name: "2026_12_13_000003_create_workspaces_table", Run: createWorkspacesTable},
	{Name: "2026_12_13_000004_create_workspace_members_table", Run: createWorkspaceMembersTable},
	{Name: "2026_12_13_000005_create_role_permissions_table", Run: createRolePermissionsTable},
	{Name: "2026_12_13_000006_create_invites_table", Run: createInvitesTable},
	{Name: "2026_12_13_000007_create_conversations_table", Run: createConversationsTable},
	{Name: "2026_12_13_000008_create_conversation_members_table", Run: createConversationMembersTable},
	{Name: "2026_12_14_000000_create_audit_log_table", Run: createAuditLogTable},
	{Name: "2026_12_14_000001_add_profile_to_workspace_members_table", Run: addProfileToWorkspaceMembersTable},
	{Name: "2026_12_15_000000_add_settings_to_conversations_table", Run: addSettingsToConversationsTable},
	{Name: "2026_12_15_000001_create_messages_table", Run: createMessagesTable},
	{Name: "2026_12_15_000002_create_message_extras_tables", Run: createMessageExtrasTables},
	{Name: "2026_12_16_000000_create_attachments_table", Run: createAttachmentsTable},
	{Name: "2026_12_17_000000_create_groups_tables", Run: createGroupsTables},
	{Name: "2026_12_18_000000_create_access_codes_table", Run: createAccessCodesTable},
	{Name: "2026_12_19_000000_add_search_index_to_messages_table", Run: addSearchIndexToMessagesTable},
	{Name: "2026_12_20_000000_require_employee_emails", Run: requireEmployeeEmails},
	{Name: "2026_12_21_000000_add_preferences_to_users_table", Run: addPreferencesToUsersTable},
	{Name: "2026_12_22_000000_add_reply_to_to_messages_table", Run: addReplyToToMessagesTable},
	{Name: "2026_12_23_000000_add_superadmin_to_users_table", Run: addSuperadminToUsersTable},
	{Name: "2026_12_23_000001_add_role_to_invites_table", Run: addRoleToInvitesTable},
	{Name: "2026_12_23_000002_remove_former_members_from_groups", Run: removeFormerMembersFromGroups},
}
