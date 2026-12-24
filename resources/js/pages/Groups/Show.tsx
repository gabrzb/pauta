import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { ArrowRightLeft, Hash, Search, Send, ShieldCheck, Trash2, UserMinus, UserPlus, Users } from 'lucide-react';
import { Avatar, EmptyState } from '@/components/chat';
import { GroupIcon, ProfileBadge, Trail, asUser, type Group, type Person } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuGroup,
    DropdownMenuLabel,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { ROLE_LABELS, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';

interface Props {
    group: Group;
    groups: Group[];
    people: Person[];
}

type Open = 'remover' | 'excluir' | 'mensagem' | 'adicionar' | null;

const toolbarButton =
    'flex h-7 max-md:h-10 items-center gap-1.5 rounded-md border border-background/30 px-2.5 text-xs font-semibold hover:bg-background/10';

export default function GroupDetail({ group: g, groups, people }: Props) {
    const { ws } = useWorkspace();
    const [tab, setTab] = useState<'pessoas' | 'canais' | 'perfil'>('pessoas');
    const [picked, setPicked] = useState<string[]>([]);
    const [open, setOpen] = useState<Open>(null);
    const [notify, setNotify] = useState(true);
    const [q, setQ] = useState('');
    const [body, setBody] = useState('');
    const [adding, setAdding] = useState<string[]>([]);
    const path = `/w/${ws}/admin/groups/${g.id}`;
    const byId = new Map(people.map((p) => [String(p.user_id), p]));
    const members = g.members.flatMap((id) => byId.get(id) ?? []);
    const shown = members.filter((p) => p.name.toLowerCase().includes(q.toLowerCase()));
    const outside = people.filter((p) => p.role !== 'owner' && !g.members.includes(String(p.user_id)));
    const names = picked.map((id) => byId.get(id)?.name.split(' ')[0] ?? '');
    const allOn = shown.length > 0 && shown.every((p) => picked.includes(String(p.user_id)));
    const ids = picked.map(Number);
    const done = () => (setPicked([]), setOpen(null));
    const owner = byId.get(g.owner);

    return (
        <div className="flex-1 space-y-4 overflow-y-auto p-4 md:p-6">
            <Trail ws={ws}>{g.name}</Trail>
            <div className="flex flex-wrap items-center gap-3.5">
                <GroupIcon g={g} size={48} />
                <div className="min-w-0 flex-1 max-md:basis-[calc(100%-62px)]">
                    <h2 className="flex flex-wrap items-center gap-2.5 text-xl font-bold">
                        {g.name}
                        <ProfileBadge profile={g.profile} />
                    </h2>
                    <p className="text-muted-foreground">
                        @{g.handle}
                        {g.unit && ` · ${g.unit}`}
                        {owner && ` · Responsável: ${owner.name}`} · criado em{' '}
                        {new Date(g.createdAt).toLocaleDateString('pt-BR')}
                    </p>
                </div>
                <Button onClick={() => (setAdding([]), setOpen('adicionar'))} disabled={!outside.length}>
                    <UserPlus />
                    Adicionar pessoas
                </Button>
            </div>
            {g.description && <p className="max-w-2xl">{g.description}</p>}

            <div role="tablist" aria-label="Seções do grupo" className="flex gap-5 border-b">
                {(
                    [
                        ['pessoas', `Pessoas · ${g.members.length}`],
                        ['canais', `Canais · ${g.channels.length}`],
                        ['perfil', 'Perfil de acesso'],
                    ] as const
                ).map(([k, l]) => (
                    <button
                        key={k}
                        role="tab"
                        aria-selected={tab === k}
                        onClick={() => setTab(k)}
                        className={cn(
                            '-mb-px border-b-2 md:px-0.5 pb-2.5 max-md:pt-2 outline-none focus-visible:text-primary',
                            tab === k
                                ? 'border-primary font-bold'
                                : 'border-transparent text-muted-foreground hover:text-foreground',
                        )}
                    >
                        {l}
                    </button>
                ))}
            </div>

            {tab === 'pessoas' && (
                <>
                    {picked.length > 0 ? (
                        <div
                            className="flex flex-wrap items-center gap-2 rounded-lg bg-foreground px-3 py-2 text-background"
                            role="toolbar"
                            aria-label="Ações em lote"
                        >
                            <strong className="flex-1">
                                {picked.length} {picked.length === 1 ? 'selecionado' : 'selecionados'}
                            </strong>
                            {groups.length > 1 && (
                                <DropdownMenu>
                                    <DropdownMenuTrigger render={<button className={toolbarButton} />}>
                                        <ArrowRightLeft className="size-3.5" />
                                        Mover para outro grupo
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent>
                                        <DropdownMenuGroup>
                                            <DropdownMenuLabel>Mover {picked.length} para…</DropdownMenuLabel>
                                            {groups
                                                .filter((x) => x.id !== g.id)
                                                .map((x) => (
                                                    <DropdownMenuItem
                                                        key={x.id}
                                                        onClick={() =>
                                                            router.post(
                                                                `${path}/moves`,
                                                                { user_ids: ids, to: Number(x.id) },
                                                                { preserveScroll: true, onSuccess: done },
                                                            )
                                                        }
                                                    >
                                                        {x.name}
                                                    </DropdownMenuItem>
                                                ))}
                                        </DropdownMenuGroup>
                                    </DropdownMenuContent>
                                </DropdownMenu>
                            )}
                            <button onClick={() => (setBody(''), setOpen('mensagem'))} className={toolbarButton}>
                                <Send className="size-3.5" />
                                Enviar mensagem
                            </button>
                            <button
                                onClick={() => setOpen('remover')}
                                className="flex h-7 max-md:h-10 items-center gap-1.5 rounded-md border border-[#FDA4AF] px-2.5 text-xs font-semibold text-[#FDA4AF] hover:bg-[#FDA4AF]/10 dark:border-destructive dark:text-destructive"
                            >
                                <UserMinus className="size-3.5" />
                                Remover do grupo
                            </button>
                        </div>
                    ) : (
                        <div className="relative max-w-xs max-md:max-w-none">
                            <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                            <Input
                                aria-label="Buscar no grupo"
                                placeholder="Buscar no grupo"
                                className="pl-8"
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                            />
                        </div>
                    )}
                    <div className="overflow-x-auto rounded-lg border bg-card">
                        <table className="stack-table w-full text-left md:min-w-[640px]">
                            <thead className="bg-muted text-xs text-muted-foreground">
                                <tr>
                                    <th className="w-10 px-4 py-2">
                                        <Checkbox
                                            aria-label="Selecionar todos"
                                            checked={allOn}
                                            indeterminate={!allOn && picked.length > 0}
                                            onCheckedChange={(v) =>
                                                setPicked(v ? shown.map((p) => String(p.user_id)) : [])
                                            }
                                        />
                                    </th>
                                    <th className="font-semibold">Nome</th>
                                    <th className="font-semibold">Função</th>
                                    <th className="font-semibold">Último acesso</th>
                                </tr>
                            </thead>
                            <tbody>
                                {shown.map((p) => {
                                    const id = String(p.user_id);
                                    return (
                                        <tr
                                            key={id}
                                            className={cn('border-t', picked.includes(id) && 'bg-sidebar-accent')}
                                        >
                                            <td className="px-4 py-2.5">
                                                <Checkbox
                                                    aria-label={`Selecionar ${p.name}`}
                                                    checked={picked.includes(id)}
                                                    onCheckedChange={(v) =>
                                                        setPicked((x) => (v ? [...x, id] : x.filter((y) => y !== id)))
                                                    }
                                                />
                                            </td>
                                            <td data-cell="main">
                                                <span className="flex items-center gap-2.5">
                                                    <Avatar user={asUser(p)} size={30} />
                                                    <span className="font-semibold">{p.name}</span>
                                                </span>
                                            </td>
                                            <td className="text-muted-foreground">{ROLE_LABELS[p.role]}</td>
                                            <td
                                                data-label="Último acesso"
                                                className={
                                                    p.last_seen_at ? 'text-muted-foreground' : 'text-destructive'
                                                }
                                            >
                                                {seenAgo(p.last_seen_at)}
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                        {!shown.length && (
                            <EmptyState icon={Users} title="Ninguém aqui">
                                {q ? `Ninguém com “${q}” neste grupo.` : 'Adicione pessoas ao grupo.'}
                            </EmptyState>
                        )}
                    </div>
                </>
            )}

            {tab === 'canais' &&
                (g.channels.length ? (
                    <ul className="divide-y rounded-lg border bg-card">
                        {g.channels.map((c) => (
                            <li key={c.id}>
                                <Link
                                    href={`/w/${ws}/c/${c.id}`}
                                    className="flex items-center gap-3 px-4 py-3 hover:bg-accent/50"
                                >
                                    <Hash className="size-4 text-muted-foreground" />
                                    <span className="flex-1">
                                        <span className="block font-semibold">{c.name}</span>
                                        <span className="text-xs text-muted-foreground">
                                            {c.members} {c.members === 1 ? 'membro' : 'membros'}
                                            {c.topic && ` · ${c.topic}`}
                                        </span>
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <EmptyState icon={Hash} title="Nenhum canal automático">
                        As pessoas deste grupo não entram em nenhum canal ao chegar.
                    </EmptyState>
                ))}

            {tab === 'perfil' && (
                <div className="max-w-xl space-y-3 rounded-lg border bg-card p-4">
                    <p>
                        Todas as pessoas deste grupo usam o perfil <ProfileBadge profile={g.profile} />.
                    </p>
                    <p className="text-muted-foreground">
                        Para mudar o que esse perfil permite, edite em Perfis de acesso. A mudança vale para todos os
                        grupos com o mesmo perfil.
                    </p>
                    <Button variant="outline" render={<Link href={`/w/${ws}/admin/roles`} />}>
                        <ShieldCheck />
                        Abrir Perfis de acesso
                    </Button>
                </div>
            )}

            <div className="flex flex-wrap items-center gap-3 rounded-lg border px-4 py-3.5">
                <div className="flex-1 max-md:basis-60">
                    <p className="font-bold">Excluir grupo</p>
                    <p className="text-xs text-muted-foreground">
                        As {g.members.length} pessoas continuam no workspace e nos canais, mas perdem o perfil do grupo
                        e voltam para “sem grupo”.
                    </p>
                </div>
                <Button variant="destructive" onClick={() => setOpen('excluir')}>
                    <Trash2 />
                    Excluir grupo
                </Button>
            </div>

            <AlertDialog open={open === 'remover' || open === 'excluir'} onOpenChange={(o) => !o && setOpen(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            {open === 'excluir'
                                ? `Excluir ${g.name}?`
                                : `Remover ${picked.length} ${picked.length === 1 ? 'pessoa' : 'pessoas'} de ${g.name}?`}
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            {open === 'excluir'
                                ? `@${g.handle} deixa de funcionar. As ${g.members.length} pessoas continuam no workspace, sem grupo.`
                                : `${names.join(', ')} ${picked.length === 1 ? 'sai' : 'saem'} dos canais do grupo${
                                      g.channels.length ? ` (${g.channels.map((c) => `#${c.name}`).join(', ')})` : ''
                                  }, a não ser que outro grupo as mantenha lá. Continuam no workspace.`}
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    {open === 'remover' && (
                        <label className="flex items-center gap-2 text-sm">
                            <Checkbox checked={notify} onCheckedChange={(v) => setNotify(!!v)} />
                            Avisar por mensagem direta
                        </label>
                    )}
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancelar</AlertDialogCancel>
                        {open === 'excluir' ? (
                            <AlertDialogAction variant="destructive" onClick={() => router.delete(path)}>
                                <Trash2 />
                                Excluir grupo
                            </AlertDialogAction>
                        ) : (
                            <AlertDialogAction
                                variant="destructive"
                                onClick={() =>
                                    router.delete(`${path}/members`, {
                                        data: { user_ids: ids, notify },
                                        preserveScroll: true,
                                        onSuccess: done,
                                    })
                                }
                            >
                                <UserMinus />
                                Remover {picked.length}
                            </AlertDialogAction>
                        )}
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>

            <Dialog open={open === 'mensagem'} onOpenChange={(o) => !o && setOpen(null)}>
                <DialogContent className="sm:max-w-md">
                    <DialogHeader>
                        <DialogTitle>
                            Mensagem para {picked.length} {picked.length === 1 ? 'pessoa' : 'pessoas'}
                        </DialogTitle>
                        <DialogDescription>
                            Cada pessoa recebe a mensagem na sua conversa direta com você.
                        </DialogDescription>
                    </DialogHeader>
                    <div className="space-y-1.5">
                        <Label htmlFor="bulk-body">Mensagem</Label>
                        <Textarea id="bulk-body" value={body} onChange={(e) => setBody(e.target.value)} />
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setOpen(null)}>
                            Cancelar
                        </Button>
                        <Button
                            disabled={!body.trim()}
                            onClick={() =>
                                router.post(
                                    `${path}/messages`,
                                    { user_ids: ids, body },
                                    { preserveScroll: true, onSuccess: done },
                                )
                            }
                        >
                            <Send />
                            Enviar
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={open === 'adicionar'} onOpenChange={(o) => !o && setOpen(null)}>
                <DialogContent className="sm:max-w-md">
                    <DialogHeader>
                        <DialogTitle>Adicionar a {g.name}</DialogTitle>
                        <DialogDescription>Quem entrar vai também para os canais do grupo.</DialogDescription>
                    </DialogHeader>
                    <ul className="max-h-72 overflow-y-auto rounded-md border">
                        {outside.map((p) => {
                            const id = String(p.user_id);
                            return (
                                <li key={id}>
                                    <label className="flex cursor-pointer items-center gap-2.5 border-b px-3 py-2 last:border-0 hover:bg-accent/50">
                                        <Checkbox
                                            checked={adding.includes(id)}
                                            onCheckedChange={(v) =>
                                                setAdding((x) => (v ? [...x, id] : x.filter((y) => y !== id)))
                                            }
                                        />
                                        <Avatar user={asUser(p)} size={26} />
                                        <span className="font-semibold">{p.name}</span>
                                    </label>
                                </li>
                            );
                        })}
                    </ul>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setOpen(null)}>
                            Cancelar
                        </Button>
                        <Button
                            disabled={!adding.length}
                            onClick={() =>
                                router.post(
                                    `${path}/members`,
                                    { user_ids: adding.map(Number) },
                                    { preserveScroll: true, onSuccess: () => setOpen(null) },
                                )
                            }
                        >
                            <UserPlus />
                            Adicionar {adding.length || ''}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}
