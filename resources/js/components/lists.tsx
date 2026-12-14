import { Link } from '@inertiajs/react';
import { Avatar, RichText, when } from '@/components/chat';
import { useWorkspace } from '@/lib/workspace';
import type { Message } from '@/types';

/** A message out of its conversation (Atividade, Threads, Itens salvos), linking to it. */
export function MessageCard({ m, note }: { m: Message; note?: string }) {
    const s = useWorkspace();
    const c = s.conv(m.convId);
    const u = s.user(m.userId);
    const to = `/w/${s.ws}/c/${m.convId}${m.parentId ? `?painel=thread:${m.parentId}` : ''}`;
    return (
        <li>
            <Link
                href={to}
                className="flex gap-2.5 border-b px-4 py-3 outline-none hover:bg-accent/60 focus-visible:bg-accent/60 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
            >
                <Avatar user={u} />
                <div className="min-w-0 flex-1">
                    <p className="text-xs text-muted-foreground">
                        {note && <strong className="text-foreground">{note} · </strong>}
                        {c ? (c.kind === 'canal' ? `#${c.name}` : c.name) : 'Canal arquivado'} · {when(m.ts)}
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
