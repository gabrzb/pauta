import { useEffect, useState } from 'react';
import { Link, usePage } from '@inertiajs/react';
import { Search, SquarePen } from 'lucide-react';
import { Avatar, PresenceDot } from '@/components/avatar';
import { plain } from '@/components/rich-text';
import { hourOrDay } from '@/lib/dates';
import { RowsSkeleton } from '@/components/loading';
import { Monogram } from '@/components/monogram';
import { NewMessage } from '@/components/people-picker';
import { Button } from '@/components/ui/button';
import { useOnlineIds } from '@/lib/realtime';
import { initials, messagePath, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { Conversation, User, WorkspaceProps } from '@/types';
import { t } from '@/lang';

type Match = { id: string; convId: string; parentId?: string; text: string; ts: string };
type Filter = 'all' | 'unread' | 'mentions';

const sum = (list: Conversation[], key: 'unread' | 'mentions') => list.reduce((n, c) => n + (c[key] ?? 0), 0);

export function DmList() {
    const s = useWorkspace();
    const { dms = [] } = usePage<WorkspaceProps>().props;
    const onlineIds = useOnlineIds();
    const [filter, setFilter] = useState<Filter>('all');
    const [q, setQ] = useState('');
    const [found, setFound] = useState<{ q: string; list: Match[] }>({ q: '', list: [] });
    const term = q.trim().toLowerCase();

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

    const openId = s.openId;
    const all = dms.flatMap((g) => g.conversations);
    const match = (id: string) => (found.q === term ? found.list.find((m) => m.convId === id) : undefined);
    const shown = (c: Conversation) =>
        term
            ? c.name.toLowerCase().includes(term) || !!match(c.id)
            : filter === 'all' || c.id === openId || !!c[filter];
    const groups = s.workspaces
        .map((w) => ({ w, dms: dms.find((g) => g.workspace === w.id) }))
        .map(({ w, dms }) => ({ w, people: dms?.people ?? [], list: dms?.conversations.filter(shown) ?? [] }))
        .filter((g) => g.list.length > 0);
    // The presence channel is this workspace's: elsewhere, who was around in the last minutes counts too.
    // shortcut: someone online only in another workspace shows after they load a page, join its channel if that isn't enough.
    const isOnline = (u: User, ws: string) =>
        onlineIds?.has(u.id) || (ws !== s.ws && seenAgo(u.lastSeenAt) === t.common.now);

    return (
        <>
            <header className="flex h-13 shrink-0 items-center justify-between border-b border-sidebar-border px-3.5 max-md:h-14 max-md:px-4">
                <h2 className="text-[0.95rem] font-bold">{t.common.directMessages}</h2>
                <NewMessage
                    trigger={
                        <Button
                            variant="outline"
                            size="icon-sm"
                            aria-label={t.common.newMessage}
                            title={t.common.newMessage}
                        />
                    }
                >
                    <SquarePen />
                </NewMessage>
            </header>
            <div className="space-y-2.5 px-2 py-2.5 max-md:px-4 max-md:py-3">
                <label className="flex h-8 items-center gap-2 rounded-md border bg-card px-2.5 focus-within:ring-2 focus-within:ring-ring max-md:h-11">
                    <Search className="size-3.5 shrink-0 text-muted-foreground" />
                    <input
                        type="search"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        aria-label={t.channels.searchDms}
                        placeholder={t.channels.searchDms}
                        className="min-w-0 flex-1 bg-transparent text-base outline-none md:text-[13px] placeholder:text-muted-foreground"
                    />
                </label>
                {!term && (
                    <div role="group" aria-label={t.channels.filterDms} className="flex flex-wrap gap-1.5">
                        {(
                            [
                                ['all', t.channels.all, 0],
                                ['unread', t.channels.unread, sum(all, 'unread')],
                                ['mentions', t.common.mentions, sum(all, 'mentions')],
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
            <nav
                aria-label={t.common.directMessages}
                className="min-h-0 flex-1 space-y-1.5 overflow-y-auto px-2 pt-0.5 pb-2 max-md:px-[7px]"
            >
                {groups.map(({ w, people, list }) => {
                    const unread = sum(list, 'unread');
                    return (
                        <section key={w.id} aria-label={w.name}>
                            <h3 className="flex items-center gap-2 px-1.5 max-md:px-[9px] pt-2.5 pb-1.5 text-xs font-bold">
                                <Monogram ws={w.id} />
                                <span className="min-w-0 flex-1 truncate">{w.name}</span>
                                {unread > 0 && (
                                    <span className="text-[11px] font-normal text-muted-foreground">
                                        {t.common.unread(unread)}
                                    </span>
                                )}
                            </h3>
                            <ul className="space-y-0.5">
                                {list.map((c) => {
                                    const others = people.filter((u) => u.id !== s.me.id && c.members.includes(u.id));
                                    const hit = term ? match(c.id) : undefined;
                                    const at = hit?.ts ?? c.lastAt;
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
                                                            {c.kind === 'group'
                                                                ? others.map((u) => u.name.split(' ')[0]).join(', ')
                                                                : c.name || t.common.removedPerson}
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
                                                                {hourOrDay(at)}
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
                                                            {plain(hit?.text ?? c.last ?? t.channels.noMessages)}
                                                        </span>
                                                        {!!c.unread && (
                                                            <span
                                                                aria-label={t.common.unread(c.unread)}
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
                            ? t.channels.nothingFor(q.trim())
                            : filter === 'unread'
                              ? t.channels.noUnread
                              : filter === 'mentions'
                                ? t.channels.noUnreadMentions
                                : t.channels.noConversations}
                    </p>
                )}
            </nav>
        </>
    );
}
