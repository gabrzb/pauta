import { useEffect, useState } from 'react';
import { router } from '@inertiajs/react';
import { FileText, Hash, MessageSquare, SearchX, User as UserIcon } from 'lucide-react';
import { plain } from '@/components/rich-text';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command';
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog';
import { convLabel, messagePath, openDm, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import { when } from '@/lib/dates';
import { RowsSkeleton } from '@/components/loading';
import { formatSize } from '@/lib/uploads';
import { t } from '@/lang';

interface Results {
    messages: { id: string; convId: string; parentId: string | null; userId: string; text: string; ts: string }[];
    files: { id: string; name: string; size: number; convId: string }[];
    channels: { id: string; name: string; members: number; archived: boolean }[];
    people: { id: string; name: string; title: string }[];
}

const EMPTY: Results = { messages: [], files: [], channels: [], people: [] };

const DATES = { any: t.search.anyDate, today: t.common.today, '7d': t.search.last7, '30d': t.search.last30 } as const;
const TYPES = {
    all: t.search.everything,
    messages: t.common.messages,
    files: t.common.files,
    channels: t.common.channels,
    people: t.common.people,
} as const;

function Filter<T extends string>({
    label,
    value,
    options,
    onChange,
    def,
}: {
    label: string;
    value: T;
    options: Record<T, string>;
    onChange: (v: T) => void;
    def: T;
}) {
    const on = value !== def;
    return (
        <label
            className={cn(
                'flex h-7 shrink-0 items-center gap-1 max-md:h-10 rounded-md border px-2 text-xs focus-within:ring-2 focus-within:ring-ring',
                on ? 'border-primary bg-mention text-primary' : 'text-muted-foreground',
            )}
        >
            {label}:
            <select
                value={value}
                onChange={(e) => onChange(e.target.value as T)}
                className={cn('bg-transparent font-semibold outline-none', on ? 'text-primary' : 'text-foreground')}
            >
                {Object.entries(options).map(([k, v]) => (
                    <option key={k} value={k} className="text-foreground">
                        {v as string}
                    </option>
                ))}
            </select>
        </label>
    );
}

export function SearchDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (v: boolean) => void }) {
    const s = useWorkspace();
    const ws = s.ws;
    const [q, setQ] = useState('');
    const [who, setWho] = useState('all');
    const [where, setWhere] = useState('all');
    const [date, setDate] = useState<keyof typeof DATES>('any');
    const [type, setType] = useState<keyof typeof TYPES>('all');
    const people = Object.fromEntries([['all', t.search.anyone], ...s.members.map((u) => [u.id, u.name])]);
    const chans = Object.fromEntries([['all', t.search.anywhere], ...s.convs.map((c) => [c.id, convLabel(c)])]);

    const [r, setR] = useState<Results>(EMPTY);
    const [searching, setSearching] = useState(true);
    const found = Object.values(r).some((list) => list.length > 0);
    useEffect(() => {
        if (!open) return;
        setSearching(true);
        const params = new URLSearchParams({ q });
        if (who !== 'all') params.set('from', who);
        if (where !== 'all') params.set('in', where);
        if (date !== 'any') params.set('since', date);
        if (type !== 'all') params.set('type', type);
        const ctl = new AbortController();
        const t = setTimeout(
            () =>
                fetch(`/w/${ws}/search?${params}`, { signal: ctl.signal, headers: { Accept: 'application/json' } })
                    .then((res) => (res.ok ? res.json() : EMPTY))
                    .catch(() => EMPTY)
                    .then((results) => {
                        if (ctl.signal.aborted) return;
                        setR(results);
                        setSearching(false);
                    }),
            200,
        );
        return () => (clearTimeout(t), ctl.abort());
    }, [open, ws, q, who, where, date, type]);

    const go = (path: string) => (onOpenChange(false), router.visit(path));
    const clear = () => (setWho('all'), setWhere('all'), setDate('any'), setType('all'));
    const any = who !== 'all' || where !== 'all' || date !== 'any' || type !== 'all';
    const Hi = ({ text }: { text: string }) => {
        const t = q.trim();
        if (!t) return <>{text}</>;
        const i = text.toLowerCase().indexOf(t.toLowerCase());
        return i < 0 ? (
            <>{text}</>
        ) : (
            <>
                {text.slice(0, i)}
                <mark className="rounded-sm bg-mention text-mention-foreground">{text.slice(i, i + t.length)}</mark>
                {text.slice(i + t.length)}
            </>
        );
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent
                showCloseButton={false}
                className="top-2 translate-y-0 md:top-[12%] gap-0 overflow-hidden p-0 sm:max-w-2xl"
            >
                <DialogTitle className="sr-only">{t.common.search}</DialogTitle>
                <Command shouldFilter={false} className="rounded-none!">
                    <CommandInput value={q} onValueChange={setQ} placeholder={t.search.placeholder} />
                    <div
                        className="flex items-center gap-2 border-b px-3 py-2 max-md:overflow-x-auto md:flex-wrap"
                        role="group"
                        aria-label={t.search.filters}
                    >
                        <Filter label={t.search.from} value={who} options={people} onChange={setWho} def="all" />
                        <Filter label={t.search.in} value={where} options={chans} onChange={setWhere} def="all" />
                        <Filter label={t.search.date} value={date} options={DATES} onChange={setDate} def="any" />
                        <Filter label={t.search.type} value={type} options={TYPES} onChange={setType} def="all" />
                        {any && (
                            <button
                                onClick={clear}
                                className="shrink-0 text-xs font-semibold text-primary hover:underline max-md:h-10"
                            >
                                {t.common.clear}
                            </button>
                        )}
                    </div>
                    <CommandList className="max-h-[60vh]">
                        {searching && !found && <RowsSkeleton rows={4} />}
                        {!searching && (
                            <CommandEmpty>
                                <span className="flex flex-col items-center gap-1.5 text-muted-foreground">
                                    <SearchX className="size-5" />
                                    {t.search.nothing(q)}
                                </span>
                            </CommandEmpty>
                        )}
                        {r.messages.length > 0 && (
                            <CommandGroup heading={t.search.messagesCount(r.messages.length)}>
                                {r.messages.map((m) => {
                                    const c = s.conv(m.convId);
                                    return (
                                        <CommandItem key={m.id} value={m.id} onSelect={() => go(messagePath(ws, m))}>
                                            <MessageSquare />
                                            <span className="min-w-0 flex-1">
                                                <span className="block truncate">
                                                    <Hi
                                                        text={plain(m.text.replace(/```[\s\S]*?```/g, t.search.code))}
                                                    />
                                                </span>
                                                <span className="text-xs text-muted-foreground">
                                                    {s.user(m.userId).name}
                                                    {c && ` ${t.chat.in} ${convLabel(c)}`} · {when(m.ts)}
                                                </span>
                                            </span>
                                        </CommandItem>
                                    );
                                })}
                            </CommandGroup>
                        )}
                        {r.files.length > 0 && (
                            <CommandGroup heading={t.search.filesCount(r.files.length)}>
                                {r.files.map((a) => (
                                    <CommandItem
                                        key={a.id}
                                        value={`f-${a.id}`}
                                        onSelect={() => go(`/w/${ws}/c/${a.convId}`)}
                                    >
                                        <FileText />
                                        <span className="flex-1">
                                            <Hi text={a.name} />
                                        </span>
                                        <span className="text-xs text-muted-foreground">{formatSize(a.size)}</span>
                                    </CommandItem>
                                ))}
                            </CommandGroup>
                        )}
                        {r.channels.length > 0 && (
                            <CommandGroup heading={t.common.channels}>
                                {r.channels.map((c) => (
                                    <CommandItem
                                        key={c.id}
                                        value={`c-${c.id}`}
                                        onSelect={() => go(`/w/${ws}/c/${c.id}`)}
                                    >
                                        <Hash />
                                        <span className="flex-1">
                                            <Hi text={c.name} />
                                        </span>
                                        <span className="text-xs text-muted-foreground">
                                            {c.archived ? `${t.search.archived} · ` : ''}
                                            {t.common.memberCount(c.members)}
                                        </span>
                                    </CommandItem>
                                ))}
                            </CommandGroup>
                        )}
                        {r.people.length > 0 && (
                            <CommandGroup heading={t.common.people}>
                                {r.people.map((u) => (
                                    <CommandItem
                                        key={u.id}
                                        value={`u-${u.id}`}
                                        onSelect={() => (onOpenChange(false), openDm(ws, u.id))}
                                    >
                                        <UserIcon />
                                        <span className="flex-1">
                                            <Hi text={u.name} />
                                        </span>
                                        <span className="text-xs text-muted-foreground">{u.title}</span>
                                    </CommandItem>
                                ))}
                            </CommandGroup>
                        )}
                    </CommandList>
                    <div
                        className="flex gap-4 border-t bg-muted max-md:hidden px-4 py-2 font-mono text-[11px] text-muted-foreground"
                        aria-hidden
                    >
                        <span>↑↓ {t.search.navigate}</span>
                        <span>↵ {t.search.open}</span>
                        <span>Tab {t.search.filterKey}</span>
                        <span>Esc {t.search.closeKey}</span>
                    </div>
                </Command>
            </DialogContent>
        </Dialog>
    );
}
