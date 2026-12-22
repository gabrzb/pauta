import { useEffect, useState } from 'react';
import { Link, usePage } from '@inertiajs/react';
import { Search, SquarePen } from 'lucide-react';
import { Avatar, PresenceDot, hhmm, plain, shortDay } from '@/components/chat';
import { RowsSkeleton } from '@/components/loading';
import { Monogram } from '@/components/monogram';
import { NewMessage } from '@/components/people-picker';
import { Button } from '@/components/ui/button';
import { useOnlineIds } from '@/lib/realtime';
import { initials, messagePath, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { Conversation, User, WorkspaceProps } from '@/types';

type Match = { id: string; convId: string; parentId?: string; text: string; ts: string };
type Filter = 'todas' | 'unread' | 'mentions';

const sum = (list: Conversation[], key: 'unread' | 'mentions') => list.reduce((n, c) => n + (c[key] ?? 0), 0);

/** The DMs of every workspace, in the sidebar's place. */
export function DmList() {
    const s = useWorkspace();
    const { dms = [] } = usePage<WorkspaceProps>().props;
    const onlineIds = useOnlineIds();
    const [filter, setFilter] = useState<Filter>('todas');
    const [q, setQ] = useState('');
    const [found, setFound] = useState<{ q: string; list: Match[] }>({ q: '', list: [] });
    const term = q.trim().toLowerCase();

    // Names are matched here, and the messages by the server.
    useEffect(() => {
        if (!term) return;
        const ctl = new AbortController();
        const t = setTimeout(
            () =>
                fetch(`/w/${s.ws}/dms/search?${new URLSearchParams({ q: term })}`, {
                    signal: ctl.signal,
                    headers: { Accept: 'application/json' },
                })
                    .then((res) => (res.ok ? res.json() : []))
                    .then((list: Match[]) => setFound({ q: term, list }))
                    .catch(() => ctl.signal.aborted || setFound({ q: term, list: [] })),
            200,
        );
        return () => (clearTimeout(t), ctl.abort());
    }, [term, s.ws]);

    const openId = s.url.match(/\/c\/(\d+)/)?.[1];
    const all = dms.flatMap((g) => g.conversations);
    const match = (id: string) => (found.q === term ? found.list.find((m) => m.convId === id) : undefined);
    const shown = (c: Conversation) =>
        term
            ? c.name.toLowerCase().includes(term) || !!match(c.id)
            : // The one being read stays, though opening it read it.
              filter === 'todas' || c.id === openId || !!c[filter];
    const groups = s.workspaces
        .map((w) => ({ w, dms: dms.find((g) => g.workspace === w.id) }))
        .map(({ w, dms }) => ({ w, people: dms?.people ?? [], list: dms?.conversations.filter(shown) ?? [] }))
        .filter((g) => g.list.length > 0);
    // The presence channel is this workspace's: elsewhere, who was around in the last minutes counts too.
    // shortcut: someone online only in another workspace shows after they load a page, join its channel if that isn't enough.
    const isOnline = (u: User, ws: string) =>
        onlineIds?.has(u.id) || (ws !== s.ws && seenAgo(u.lastSeenAt) === 'agora');

    return (
        <>
            <header className="flex h-13 shrink-0 items-center justify-between border-b border-sidebar-border px-3.5">
                <h2 className="text-[0.95rem] font-bold">Mensagens diretas</h2>
                <NewMessage
                    trigger={
                        <Button variant="outline" size="icon-sm" aria-label="Nova mensagem" title="Nova mensagem" />
                    }
                >
                    <SquarePen />
                </NewMessage>
            </header>
            <div className="space-y-2.5 px-2 py-2.5">
                <label className="flex h-8 items-center gap-2 rounded-md border bg-card px-2.5 focus-within:ring-2 focus-within:ring-ring max-md:h-11">
                    <Search className="size-3.5 shrink-0 text-muted-foreground" />
                    <input
                        type="search"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        aria-label="Buscar pessoas e mensagens"
                        placeholder="Buscar pessoas e mensagens"
                        className="min-w-0 flex-1 bg-transparent text-[13px] outline-none placeholder:text-muted-foreground"
                    />
                </label>
                {!term && (
                    <div role="group" aria-label="Filtrar conversas" className="flex flex-wrap gap-1.5">
                        {(
                            [
                                ['todas', 'Todas', 0],
                                ['unread', 'Não lidas', sum(all, 'unread')],
                                ['mentions', 'Menções', sum(all, 'mentions')],
                            ] as const
                        ).map(([id, label, n]) => (
                            <button
                                key={id}
                                aria-pressed={filter === id}
                                onClick={() => setFilter(id)}
                                className={cn(
                                    'h-[26px] rounded-full border px-2.5 text-xs font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring max-md:h-9 max-md:px-3.5',
                                    filter === id
                                        ? 'border-foreground bg-foreground text-background'
                                        : 'bg-card hover:border-muted-foreground',
                                )}
                            >
                                {label}
                                {n > 0 && ` ${n}`}
                            </button>
                        ))}
                    </div>
                )}
            </div>
            <nav aria-label="Mensagens diretas" className="min-h-0 flex-1 space-y-1.5 overflow-y-auto px-2 pt-0.5 pb-2">
                {groups.map(({ w, people, list }) => {
                    const unread = sum(list, 'unread');
                    return (
                        <section key={w.id} aria-label={w.name}>
                            <h3 className="flex items-center gap-2 px-1.5 pt-2.5 pb-1.5 text-xs font-bold">
                                <Monogram ws={w.id} />
                                <span className="min-w-0 flex-1 truncate">{w.name}</span>
                                {unread > 0 && (
                                    <span className="text-[11px] font-normal text-muted-foreground">
                                        {unread} {unread === 1 ? 'não lida' : 'não lidas'}
                                    </span>
                                )}
                            </h3>
                            <ul className="space-y-0.5">
                                {list.map((c) => {
                                    const others = people.filter((u) => u.id !== s.me.id && c.members.includes(u.id));
                                    const hit = term ? match(c.id) : undefined;
                                    const at = hit?.ts ?? c.lastAt;
                                    const day = at && shortDay(at);
                                    const on = c.id === openId;
                                    return (
                                        <li key={c.id}>
                                            <Link
                                                href={hit ? messagePath(w.id, hit) : `/w/${w.id}/c/${c.id}`}
                                                aria-current={on ? 'page' : undefined}
                                                className={cn(
                                                    'flex items-center gap-2.5 rounded-lg border p-2 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                                    on ? 'bg-card' : 'border-transparent hover:bg-accent',
                                                )}
                                            >
                                                <span className="relative">
                                                    <Avatar
                                                        user={others[0] ?? { id: c.id, initials: initials(c.name) }}
                                                        ws={w.id}
                                                        size={34}
                                                    />
                                                    <PresenceDot
                                                        presence={
                                                            others.some((u) => isOnline(u, w.id)) ? 'online' : 'offline'
                                                        }
                                                        className="absolute -right-0.5 -bottom-0.5 size-2.5 bg-sidebar ring-2 ring-sidebar data-[presence=online]:bg-success"
                                                    />
                                                </span>
                                                <span className="min-w-0 flex-1">
                                                    <span className="flex items-center gap-1.5">
                                                        <span
                                                            className={cn(
                                                                'min-w-0 flex-1 truncate text-[13px]',
                                                                c.unread ? 'font-bold' : 'font-semibold',
                                                            )}
                                                        >
                                                            {c.kind === 'grupo'
                                                                ? others.map((u) => u.name.split(' ')[0]).join(', ')
                                                                : c.name || 'Pessoa removida'}
                                                        </span>
                                                        {at && (
                                                            <time
                                                                dateTime={at}
                                                                className={cn(
                                                                    'text-[11px]',
                                                                    c.unread
                                                                        ? 'font-semibold text-primary'
                                                                        : 'text-muted-foreground',
                                                                )}
                                                            >
                                                                {day === 'hoje' ? hhmm(at) : day}
                                                            </time>
                                                        )}
                                                    </span>
                                                    <span className="mt-0.5 flex items-center gap-1.5">
                                                        <span
                                                            className={cn(
                                                                'min-w-0 flex-1 truncate text-xs',
                                                                !c.unread && 'text-muted-foreground',
                                                            )}
                                                        >
                                                            {plain(hit?.text ?? c.last ?? 'Sem mensagens')}
                                                        </span>
                                                        {!!c.unread && (
                                                            <span
                                                                aria-label={`${c.unread} não lidas`}
                                                                className="rounded-full bg-primary px-1.5 text-[11px] leading-[18px] font-bold text-primary-foreground"
                                                            >
                                                                {c.unread}
                                                            </span>
                                                        )}
                                                    </span>
                                                </span>
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        </section>
                    );
                })}
                {!groups.length && term && found.q !== term && <RowsSkeleton className="p-2" />}
                {!groups.length && (!term || found.q === term) && (
                    <p className="px-2 py-6 text-center text-muted-foreground">
                        {term
                            ? `Nada encontrado para “${q.trim()}”.`
                            : filter === 'unread'
                              ? 'Nenhuma conversa não lida.'
                              : filter === 'mentions'
                                ? 'Nenhuma menção não lida.'
                                : 'Nenhuma conversa ainda.'}
                    </p>
                )}
            </nav>
        </>
    );
}
