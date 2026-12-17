package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Removing a member now takes them out of their groups; this does it for those
// removed before, whose groups would make them admins again on coming back.
func removeFormerMembersFromGroups(ctx context.Context) error {
	_, err := db.Exec(ctx, `delete from group_members using groups, workspace_members
		where groups.id = group_members.group_id
			and workspace_members.workspace_id = groups.workspace_id
			and workspace_members.user_id = group_members.user_id
			and workspace_members.removed_at is not null`)

	return err
}
