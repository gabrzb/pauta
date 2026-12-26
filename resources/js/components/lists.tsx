import { Link } from '@inertiajs/react';
import { Avatar } from '@/components/avatar';
import { RichText } from '@/components/rich-text';
import { when } from '@/lib/dates';
import { convLabel, messagePath, useWorkspace } from '@/lib/workspace';
import type { Message } from '@/types';
import { t } from '@/lang';

export function MessageCard({ m, note }: { m: Message; note?: string }) {
    const s = useWorkspace();
    const c = s.conv(m.convId);
    const u = s.user(m.userId);
    return (
        <li>
            <Link
                href={messagePath(s.ws, m)}
                className="flex gap-2.5 border-b px-4 py-3 outline-none hover:bg-accent/60 focus-visible:bg-accent/60 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
            >
                <Avatar user={u} />
                <div className="min-w-0 flex-1">
                    <p className="text-xs text-muted-foreground">
                        {note && <strong className="text-foreground">{note} · </strong>}
                        {c ? convLabel(c) : t.workspace.archived} · {when(m.ts)}
                    </p>
                    <p className="font-bold">{u.name}</p>
                    <div className="line-clamp-3">
                        <RichText text={m.text} />
                    </div>
                </div>
            </Link>
        </li>
    );
}
