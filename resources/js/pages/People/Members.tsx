import { useState } from 'react';
import { router, useForm } from '@inertiajs/react';
import { Copy, MoreHorizontal, Search, UserMinus, UserPlus } from 'lucide-react';
import { toast } from 'sonner';
import { Avatar } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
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
import { ROLE_LABELS, initials, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { Role, User } from '@/types';

interface Member {
    id: number;
    user_id: number;
    name: string;
    email: string;
    role: Role;
    title: string;
    last_seen_at: string | null;
    messages: number;
}

interface Props {
    members: Member[];
    pendingInvites: number;
    inviteLink: string;
}

const ROLES: Role[] = ['admin', 'member', 'guest', 'messages_only'];
const DAY = 86_400_000;

const asUser = (m: Member): User => ({
    id: String(m.user_id),
    name: m.name,
    initials: initials(m.name),
    title: m.title,
    email: m.email,
    presence: 'offline',
    lastSeen: '',
});

function Invite({ link }: { link: string }) {
    const { workspace } = useWorkspace();
    const [open, setOpen] = useState(false);
    const form = useForm({ emails: [] as string[] });
    const [emails, setEmails] = useState('');
    const list = emails.split(/[\s,;]+/).filter(Boolean);
    const bad = list.filter((e) => !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(e));
    const send = () => {
        form.transform(() => ({ emails: list }));
        form.post(`/w/${workspace.id}/admin/invites`, {
            preserveScroll: true,
            onSuccess: () => (setEmails(''), setOpen(false)),
        });
    };
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button />}>
                <UserPlus />
                Convidar pessoas
            </DialogTrigger>
            <DialogContent className="sm:max-w-md">
                <DialogHeader>
                    <DialogTitle>Convidar para {workspace.name}</DialogTitle>
                    <DialogDescription>
                        {workspace.domain
                            ? `Quem usa @${workspace.domain} entra como membro. Outros domínios entram como convidados.`
                            : 'Todos entram como convidados.'}
                    </DialogDescription>
                </DialogHeader>
                <div className="space-y-1.5">
                    <Label htmlFor="em">E-mails</Label>
                    <Input
                        id="em"
                        placeholder="nome@empresa.com.br, outro@empresa.com.br"
                        value={emails}
                        onChange={(e) => setEmails(e.target.value)}
                        aria-invalid={bad.length > 0}
                    />
                    {bad.length > 0 && <p className="text-xs text-destructive">E-mail inválido: {bad.join(', ')}</p>}
                    {Object.keys(form.errors).length > 0 && (
                        <p className="text-xs text-destructive">{Object.values(form.errors)[0]}</p>
                    )}
                </div>
                <div className="flex items-center gap-2 rounded-md border bg-muted px-3 py-2 text-xs">
                    <span className="flex-1 truncate font-mono">{link}</span>
                    <Button
                        variant="ghost"
                        size="xs"
                        onClick={() => (navigator.clipboard?.writeText(link), toast('Link copiado'))}
                    >
                        <Copy />
                        Copiar
                    </Button>
                </div>
                <DialogFooter>
                    <Button variant="outline" onClick={() => setOpen(false)}>
                        Cancelar
                    </Button>
                    <Button disabled={!list.length || bad.length > 0 || form.processing} onClick={send}>
                        Enviar convites
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}

export default function Members({ members, pendingInvites, inviteLink }: Props) {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const [removing, setRemoving] = useState<Member | null>(null);
    const [typed, setTyped] = useState('');
    const list = members.filter((u) => `${u.name} ${u.email}`.toLowerCase().includes(q.toLowerCase()));
    const path = (m: Member) => `/w/${s.ws}/admin/members/${m.id}`;

    return (
        <>
            <div className="flex-1 overflow-y-auto p-4 md:p-6">
                <div className="space-y-4">
                    <div className="flex flex-wrap items-end justify-between gap-3">
                        <div>
                            <h2 className="text-xl font-bold">Membros</h2>
                            <p className="text-muted-foreground">
                                {members.length} {members.length === 1 ? 'pessoa' : 'pessoas'} · {pendingInvites}{' '}
                                {pendingInvites === 1 ? 'convite pendente' : 'convites pendentes'}
                            </p>
                        </div>
                        <Invite link={inviteLink} />
                    </div>
                    <div className="relative max-w-xs max-md:max-w-none">
                        <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                        <Input
                            aria-label="Filtrar membros"
                            placeholder="Filtrar por nome ou e-mail"
                            className="pl-8"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                        />
                    </div>
                    <div className="overflow-x-auto rounded-lg border bg-card">
                        <table className="stack-table w-full text-left md:min-w-[640px]">
                            <thead className="bg-muted text-xs text-muted-foreground">
                                <tr>
                                    <th className="px-4 py-2 font-semibold">Nome</th>
                                    <th className="font-semibold">Função</th>
                                    <th className="font-semibold">Último acesso</th>
                                    <th className="font-semibold">Mensagens</th>
                                    <th>
                                        <span className="sr-only">Ações</span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody>
                                {list.map((u) => {
                                    const locked = u.role === 'owner' || String(u.user_id) === s.me.id || !s.isAdmin;
                                    const stale =
                                        !!u.last_seen_at && Date.now() - new Date(u.last_seen_at).getTime() > 30 * DAY;
                                    return (
                                        <tr key={u.id} className="border-t">
                                            <td data-cell="main" className="px-4 py-2.5">
                                                <div className="flex items-center gap-2.5">
                                                    <Avatar user={asUser(u)} size={30} />
                                                    <div>
                                                        <p className="font-semibold">{u.name}</p>
                                                        <p className="text-xs text-muted-foreground">{u.email}</p>
                                                    </div>
                                                </div>
                                            </td>
                                            <td className="max-md:basis-full">
                                                {locked ? (
                                                    <span className="md:px-2">{ROLE_LABELS[u.role]}</span>
                                                ) : (
                                                    <select
                                                        aria-label={`Função de ${u.name}`}
                                                        value={u.role}
                                                        onChange={(e) =>
                                                            router.patch(
                                                                path(u),
                                                                { role: e.target.value },
                                                                { preserveScroll: true },
                                                            )
                                                        }
                                                        className="h-8 rounded-md border bg-background px-2 outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                                    >
                                                        {ROLES.map((r) => (
                                                            <option key={r} value={r}>
                                                                {ROLE_LABELS[r]}
                                                            </option>
                                                        ))}
                                                    </select>
                                                )}
                                            </td>
                                            <td
                                                data-label="Último acesso"
                                                className={cn(stale ? 'text-destructive' : 'text-muted-foreground')}
                                            >
                                                {seenAgo(u.last_seen_at)}
                                            </td>
                                            <td
                                                data-label="Mensagens"
                                                className="font-mono text-xs max-md:font-sans max-md:text-sm max-md:text-muted-foreground"
                                            >
                                                {u.messages}
                                            </td>
                                            <td data-cell="actions" className="pr-3 text-right">
                                                {!locked && (
                                                    <DropdownMenu>
                                                        <DropdownMenuTrigger
                                                            render={
                                                                <Button
                                                                    variant="ghost"
                                                                    size="icon-sm"
                                                                    aria-label={`Ações para ${u.name}`}
                                                                />
                                                            }
                                                        >
                                                            <MoreHorizontal />
                                                        </DropdownMenuTrigger>
                                                        <DropdownMenuContent align="end" className="w-48">
                                                            <DropdownMenuItem
                                                                onClick={() =>
                                                                    router.post(
                                                                        `${path(u)}/password`,
                                                                        {},
                                                                        { preserveScroll: true },
                                                                    )
                                                                }
                                                            >
                                                                Redefinir senha
                                                            </DropdownMenuItem>
                                                            <DropdownMenuSeparator />
                                                            <DropdownMenuItem
                                                                variant="destructive"
                                                                onClick={() => (setTyped(''), setRemoving(u))}
                                                            >
                                                                <UserMinus />
                                                                Remover do workspace
                                                            </DropdownMenuItem>
                                                        </DropdownMenuContent>
                                                    </DropdownMenu>
                                                )}
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>

            <AlertDialog open={!!removing} onOpenChange={(o) => !o && setRemoving(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Remover {removing?.name} do workspace?</AlertDialogTitle>
                        <AlertDialogDescription>
                            Perde acesso aos canais e às mensagens diretas. As {removing?.messages ?? 0} mensagens
                            enviadas continuam visíveis com o nome. Para voltar, será preciso um novo convite.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <div className="space-y-1.5">
                        <Label htmlFor="conf">Digite REMOVER para confirmar</Label>
                        <Input
                            id="conf"
                            autoComplete="off"
                            className="font-mono"
                            value={typed}
                            onChange={(e) => setTyped(e.target.value)}
                        />
                    </div>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancelar</AlertDialogCancel>
                        <AlertDialogAction
                            variant="destructive"
                            disabled={typed !== 'REMOVER'}
                            onClick={() =>
                                removing &&
                                router.delete(path(removing), {
                                    preserveScroll: true,
                                    onSuccess: () => setRemoving(null),
                                })
                            }
                        >
                            <UserMinus />
                            Remover membro
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </>
    );
}
