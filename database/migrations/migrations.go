package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_13_000000_add_identity_to_users_table", Run: addIdentityToUsersTable},
	{Name: "2026_12_13_000001_create_auth_codes_table", Run: createAuthCodesTable},
	{Name: "2026_12_13_000002_create_trusted_devices_table", Run: createTrustedDevicesTable},
}
