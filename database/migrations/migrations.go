package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "0001_01_01_000004_create_password_reset_codes_table", Run: createPasswordResetCodesTable},
	{Name: "0001_01_01_000005_create_posts_table", Run: createPostsTable},
}
