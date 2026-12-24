import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Copy, Hash, Info, MoreHorizontal, Pencil, Plus, Search, UserPlus, UsersRound } from 'lucide-react';
import { toast } from 'sonner';
import { Avatar, EmptyState } from '@/components/chat';
import { GroupIcon, ProfileBadge, PROFILES, asUser, type Group, type Person } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { ROLE_LABELS, seenAgo, useWorkspace } from '@/lib/workspace';

interface Props {
    groups: Group[];
    ungrouped: string[];
    people: Person[];
}

export default function Groups({ groups, ungrouped, people }: Props) {
    const { ws } = useWorkspace();
    const [q, setQ] = useState('');
    const [profile, setProfile] = useState('');
    const [picked, setPicked] = useState<string[]>([]);
    const [target, setTarget] = useState('');
    const byId = new Map(people.map((p) => [String(p.user_id), p]));
    const list = groups.filter(
        (g) => g.name.toLowerCase().includes(q.toLowerCase()) && (!profile || g.profile === profile),
    );
    const loose = ungrouped.flatMap((id) => byId.get(id) ?? []);
    const add = () =>
        router.post(
            `/w/${ws}/admin/groups/${target}/members`,
            { user_ids: picked.map(Number) },
            { preserveScroll: true, onSuccess: () => setPicked([]) },
        );

    return (
        <div className="flex-1 space-y-5 overflow-y-auto p-4 md:p-6">
            <div className="flex flex-wrap items-start justify-between gap-3 md:flex-nowrap">
                <div className="min-w-0">
                    <h2 className="text-xl font-bold">Grupos</h2>
                    <p className="text-muted-foreground">
                        Agrupe pessoas por equipe, turno ou unidade. Um grupo entra nos canais dele automaticamente e
                        pode ser mencionado com @.
                    </p>
                </div>
                <Button render={<Link href={`/w/${ws}/admin/groups/new`} />}>
                    <Plus />
                    Criar grupo
                </Button>
            </div>
            <div className="flex flex-wrap gap-2">
                <div className="relative w-full max-w-xs max-md:max-w-none">
                    <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                    <Input
                        aria-label="Filtrar grupos"
                        placeholder="Filtrar grupos"
                        className="pl-8"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
                <select
                    aria-label="Perfil de acesso"
                    value={profile}
                    onChange={(e) => setProfile(e.target.value)}
                    className="h-8 rounded-md border bg-card px-2 outline-none max-md:flex-1 focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <option value="">Perfil: todos</option>
                    {PROFILES.map((p) => (
                        <option key={p.value} value={p.value}>
                            {ROLE_LABELS[p.value]}
                        </option>
                    ))}
                </select>
            </div>
            <div className="overflow-x-auto rounded-lg border bg-card">
                <table className="stack-table w-full text-left md:min-w-[760px]">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">Grupo</th>
                            <th className="font-semibold">Perfil de acesso</th>
                            <th className="font-semibold">Pessoas</th>
                            <th className="font-semibold">Canais automáticos</th>
                            <th>
                                <span className="sr-only">Ações</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {list.map((g) => (
                            <tr key={g.id} className="border-t hover:bg-accent/50">
                                <td data-cell="main" className="px-4 py-2.5">
                                    <Link
                                        href={`/w/${ws}/admin/groups/${g.id}`}
                                        className="flex items-center gap-2.5 outline-none focus-visible:underline"
                                    >
                                        <GroupIcon g={g} />
                                        <span>
                                            <span className="block font-semibold">{g.name}</span>
                                            <span className="font-mono text-xs text-muted-foreground">@{g.handle}</span>
                                        </span>
                                    </Link>
                                </td>
                                <td>
                                    <ProfileBadge profile={g.profile} />
                                </td>
                                <td>
                                    <span className="flex items-center gap-2">
                                        <span className="flex -space-x-1.5">
                                            {g.members.slice(0, 4).flatMap((id) => {
                                                const p = byId.get(id);
                                                return p ? (
                                                    <Avatar
                                                        key={id}
                                                        user={asUser(p)}
                                                        size={24}
                                                        className="ring-2 ring-card"
                                                    />
                                                ) : (
                                                    []
                                                );
                                            })}
                                        </span>
                                        <strong>{g.members.length}</strong>
                                    </span>
                                </td>
                                <td>
                                    <span className="flex flex-wrap gap-1">
                                        {g.channels.map((c) => (
                                            <span
                                                key={c.id}
                                                className="inline-flex items-center gap-0.5 rounded border px-2 py-0.5 text-xs"
                                            >
                                                <Hash className="size-3" />
                                                {c.name}
                                            </span>
                                        ))}
                                    </span>
                                </td>
                                <td data-cell="actions" className="pr-3 text-right">
                                    <DropdownMenu>
                                        <DropdownMenuTrigger
                                            render={
                                                <Button
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    aria-label={`Ações para ${g.name}`}
                                                />
                                            }
                                        >
                                            <MoreHorizontal />
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="end" className="w-48">
                                            <DropdownMenuItem
                                                onClick={() => router.visit(`/w/${ws}/admin/groups/${g.id}`)}
                                            >
                                                <Pencil />
                                                Abrir e editar
                                            </DropdownMenuItem>
                                            <DropdownMenuItem
                                                onClick={() => (
                                                    navigator.clipboard?.writeText(`@${g.handle}`),
                                                    toast('Menção copiada')
                                                )}
                                            >
                                                <Copy />
                                                Copiar @{g.handle}
                                            </DropdownMenuItem>
                                        </DropdownMenuContent>
                                    </DropdownMenu>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                {!list.length && (
                    <EmptyState icon={UsersRound} title="Nenhum grupo encontrado">
                        {groups.length ? 'Ajuste o filtro ou crie um grupo novo.' : 'Crie o primeiro grupo.'}
                    </EmptyState>
                )}
            </div>
            {groups.length > 0 && (
                <p className="flex flex-wrap items-center gap-x-2 text-muted-foreground">
                    <Info className="size-4" />
                    {new Set(groups.flatMap((g) => g.members)).size} pessoas em {groups.length}{' '}
                    {groups.length === 1 ? 'grupo' : 'grupos'} · {loose.length} sem grupo
                    {loose.length > 0 && (
                        <a href="#sem-grupo" className="font-semibold text-primary hover:underline">
                            Ver quem está sem grupo
                        </a>
                    )}
                </p>
            )}

            <section className="rounded-lg border bg-card" aria-labelledby="sem-grupo">
                <header className="flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3">
                    <div>
                        <h2 id="sem-grupo" className="font-bold">
                            Pessoas sem grupo · {loose.length}
                        </h2>
                        <p className="text-xs text-muted-foreground">
                            Sem grupo, a pessoa não entra automaticamente em nenhum canal de trabalho.
                        </p>
                    </div>
                    {groups.length > 0 && (
                        <div className="flex items-center gap-2">
                            <select
                                aria-label="Grupo de destino"
                                value={target}
                                onChange={(e) => setTarget(e.target.value)}
                                className="h-7 min-w-0 rounded-md border bg-background px-2"
                            >
                                <option value="">Escolher grupo…</option>
                                {groups.map((g) => (
                                    <option key={g.id} value={g.id}>
                                        {g.name}
                                    </option>
                                ))}
                            </select>
                            <Button size="sm" variant="outline" disabled={!picked.length || !target} onClick={add}>
                                <UserPlus />
                                Adicionar {picked.length || ''}
                            </Button>
                        </div>
                    )}
                </header>
                {loose.length ? (
                    <ul>
                        {loose.map((p) => {
                            const id = String(p.user_id);
                            return (
                                <li key={id}>
                                    <label className="flex cursor-pointer items-center gap-3 border-b px-4 py-2.5 last:border-0">
                                        <Checkbox
                                            aria-label={`Selecionar ${p.name}`}
                                            checked={picked.includes(id)}
                                            onCheckedChange={(v) =>
                                                setPicked((x) => (v ? [...x, id] : x.filter((y) => y !== id)))
                                            }
                                        />
                                        <Avatar user={asUser(p)} size={30} />
                                        <span className="flex-1">
                                            <span className="block font-semibold">{p.name}</span>
                                            <span className="text-xs text-muted-foreground">{p.title}</span>
                                        </span>
                                        <span className="text-xs text-muted-foreground">{seenAgo(p.last_seen_at)}</span>
                                    </label>
                                </li>
                            );
                        })}
                    </ul>
                ) : (
                    <p className="p-4 text-muted-foreground">Todo mundo está em algum grupo.</p>
                )}
            </section>
        </div>
    );
}
