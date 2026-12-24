import { useEffect, useState } from 'react';
import { router } from '@inertiajs/react';
import { FileText, Hash, MessageSquare, SearchX, User as UserIcon } from 'lucide-react';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command';
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog';
import { messagePath, openDm, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import { when } from '@/components/chat';
import { RowsSkeleton } from '@/components/loading';
import { formatSize } from '@/lib/uploads';

interface Results {
    mensagens: { id: string; convId: string; parentId: string | null; userId: string; text: string; ts: string }[];
    arquivos: { id: string; name: string; size: number; convId: string }[];
    canais: { id: string; name: string; members: number; archived: boolean }[];
    pessoas: { id: string; name: string; title: string }[];
}

const EMPTY: Results = { mensagens: [], arquivos: [], canais: [], pessoas: [] };

const DATES = { qualquer: 'Qualquer data', hoje: 'Hoje', '7d': 'Últimos 7 dias', '30d': 'Últimos 30 dias' } as const;
const TYPES = {
    tudo: 'Tudo',
    mensagens: 'Mensagens',
    arquivos: 'Arquivos',
    canais: 'Canais',
    pessoas: 'Pessoas',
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
    const [who, setWho] = useState('todos');
    const [where, setWhere] = useState('todos');
    const [date, setDate] = useState<keyof typeof DATES>('qualquer');
    const [type, setType] = useState<keyof typeof TYPES>('tudo');
    const people = Object.fromEntries([['todos', 'Qualquer pessoa'], ...s.members.map((u) => [u.id, u.name])]);
    const chans = Object.fromEntries([
        ['todos', 'Qualquer lugar'],
        ...s.convs.map((c) => [c.id, c.kind === 'canal' ? `#${c.name}` : c.name]),
    ]);

    const [r, setR] = useState<Results>(EMPTY);
    const [searching, setSearching] = useState(true);
    const found = Object.values(r).some((list) => list.length > 0);
    useEffect(() => {
        if (!open) return;
        setSearching(true);
        const params = new URLSearchParams({ q });
        if (who !== 'todos') params.set('de', who);
        if (where !== 'todos') params.set('em', where);
        if (date !== 'qualquer') params.set('data', date);
        if (type !== 'tudo') params.set('tipo', type);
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
    const clear = () => (setWho('todos'), setWhere('todos'), setDate('qualquer'), setType('tudo'));
    const any = who !== 'todos' || where !== 'todos' || date !== 'qualquer' || type !== 'tudo';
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
                <DialogTitle className="sr-only">Buscar</DialogTitle>
                <Command shouldFilter={false} className="rounded-none!">
                    <CommandInput
                        value={q}
                        onValueChange={setQ}
                        placeholder="Buscar mensagens, arquivos, canais e pessoas"
                    />
                    <div
                        className="flex items-center gap-2 border-b px-3 py-2 max-md:overflow-x-auto md:flex-wrap"
                        role="group"
                        aria-label="Filtros"
                    >
                        <Filter label="De" value={who} options={people} onChange={setWho} def="todos" />
                        <Filter label="Em" value={where} options={chans} onChange={setWhere} def="todos" />
                        <Filter label="Data" value={date} options={DATES} onChange={setDate} def="qualquer" />
                        <Filter label="Tipo" value={type} options={TYPES} onChange={setType} def="tudo" />
                        {any && (
                            <button
                                onClick={clear}
                                className="shrink-0 text-xs font-semibold text-primary hover:underline max-md:h-10"
                            >
                                Limpar
                            </button>
                        )}
                    </div>
                    <CommandList className="max-h-[60vh]">
                        {searching && !found && <RowsSkeleton rows={4} />}
                        {!searching && (
                            <CommandEmpty>
                                <span className="flex flex-col items-center gap-1.5 text-muted-foreground">
                                    <SearchX className="size-5" />
                                    Nada encontrado{q && <> para “{q}”</>}. Tente outro termo ou remova filtros.
                                </span>
                            </CommandEmpty>
                        )}
                        {r.mensagens.length > 0 && (
                            <CommandGroup heading={`Mensagens · ${r.mensagens.length}`}>
                                {r.mensagens.map((m) => {
                                    const c = s.conv(m.convId);
                                    return (
                                        <CommandItem key={m.id} value={m.id} onSelect={() => go(messagePath(ws, m))}>
                                            <MessageSquare />
                                            <span className="min-w-0 flex-1">
                                                <span className="block truncate">
                                                    <Hi text={m.text.replace(/```[\s\S]*?```/g, '[código]')} />
                                                </span>
                                                <span className="text-xs text-muted-foreground">
                                                    {s.user(m.userId).name}
                                                    {c && <> em {c.kind === 'canal' ? `#${c.name}` : c.name}</>} ·{' '}
                                                    {when(m.ts)}
                                                </span>
                                            </span>
                                        </CommandItem>
                                    );
                                })}
                            </CommandGroup>
                        )}
                        {r.arquivos.length > 0 && (
                            <CommandGroup heading={`Arquivos · ${r.arquivos.length}`}>
                                {r.arquivos.map((a) => (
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
                        {r.canais.length > 0 && (
                            <CommandGroup heading="Canais">
                                {r.canais.map((c) => (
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
                                            {c.archived ? 'arquivado · ' : ''}
                                            {c.members} membros
                                        </span>
                                    </CommandItem>
                                ))}
                            </CommandGroup>
                        )}
                        {r.pessoas.length > 0 && (
                            <CommandGroup heading="Pessoas">
                                {r.pessoas.map((u) => (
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
                        <span>↑↓ navegar</span>
                        <span>↵ abrir</span>
                        <span>Tab filtros</span>
                        <span>Esc fechar</span>
                    </div>
                </Command>
            </DialogContent>
        </Dialog>
    );
}
