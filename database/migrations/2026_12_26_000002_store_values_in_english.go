package migrations

import (
	"context"

	"go.laravel.com/db"
)

func storeValuesInEnglish(ctx context.Context) error {
	for _, query := range []string{
		`update conversations set kind = case kind when 'canal' then 'channel' else 'group' end where kind in ('canal', 'grupo')`,
		`update message_mentions set kind = case kind when 'canal' then 'channel' when 'grupo' then 'group' else 'user' end
			where kind in ('canal', 'grupo', 'pessoa')`,
		`update workspace_members set access_state = case access_state when 'ativo' then 'active' when 'aguardando' then 'waiting' else 'blocked' end
			where access_state in ('ativo', 'aguardando', 'bloqueado')`,
		`alter table workspace_members alter column access_state set default 'active'`,
		`update users set preferences = preferences || jsonb_build_object(
			'theme', case preferences->>'theme' when 'claro' then 'light' when 'escuro' then 'dark' else 'system' end,
			'density', case preferences->>'density' when 'confortavel' then 'comfortable' else 'compact' end,
			'notify', case preferences->>'notify' when 'tudo' then 'all' when 'nada' then 'none' else 'mentions' end)
			where preferences is not null`,
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			return err
		}
	}

	return nil
}
