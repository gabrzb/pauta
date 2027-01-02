import { useState } from 'react';
import { router, useForm } from '@inertiajs/react';
import { Copy, MoreHorizontal, UserMinus, UserPlus } from 'lucide-react';
import { Avatar } from '@/components/avatar';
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
import { copy } from '@/lib/clipboard';
import { asUser, ROLE_LABELS, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn, emailOk } from '@/lib/utils';
import type { Role } from '@/types';
import { Pager, SearchFilter, useFilters, type Page } from '@/components/table-tools';
import { t } from '@/lang';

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
    people: Page<Member>;
    filters: { q: string };
    total: number;
    pendingInvites: number;
    inviteLink: string;
}

const ROLES: Role[] = ['admin', 'member', 'guest', 'messages_only'];
const DAY = 86_400_000;

function Invite({ link }: { link: string }) {
    const { workspace } = useWorkspace();
    const [open, setOpen] = useState(false);
    const form = useForm({ emails: [] as string[] });
    const [emails, setEmails] = useState('');
    const list = emails.split(/[\s,;]+/).filter(Boolean);
    const bad = list.filter((e) => !emailOk(e));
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
                {t.people.invite}
            </DialogTrigger>
            <DialogContent className="sm:max-w-md">
                <DialogHeader>
                    <DialogTitle>{t.people.inviteTo(workspace.name)}</DialogTitle>
                    <DialogDescription>
                        {workspace.domain ? t.people.inviteDomain(workspace.domain) : t.people.inviteGuests}
                    </DialogDescription>
                </DialogHeader>
                <div className="space-y-1.5">
                    <Label htmlFor="emails">{t.people.emails}</Label>
                    <Input
                        id="emails"
                        placeholder={t.people.emailsExample}
                        value={emails}
                        onChange={(e) => setEmails(e.target.value)}
                        aria-invalid={bad.length > 0}
                    />
                    {bad.length > 0 && <p className="text-xs text-destructive">{t.people.badEmails(bad.join(', '))}</p>}
                    {Object.keys(form.errors).length > 0 && (
                        <p className="text-xs text-destructive">{Object.values(form.errors)[0]}</p>
                    )}
                </div>
                <div className="flex items-center gap-2 rounded-md border bg-muted px-3 py-2 text-xs">
                    <span className="flex-1 truncate font-mono">{link}</span>
                    <Button variant="ghost" size="xs" onClick={() => copy(link, t.common.linkCopied)}>
                        <Copy />
                        {t.common.copy}
                    </Button>
                </div>
                <DialogFooter>
                    <Button variant="outline" onClick={() => setOpen(false)}>
                        {t.common.cancel}
                    </Button>
                    <Button disabled={!list.length || bad.length > 0 || form.processing} onClick={send}>
                        {t.people.sendInvites}
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}

export default function Members({ people, filters, total, pendingInvites, inviteLink }: Props) {
    const s = useWorkspace();
    const filter = useFilters(`/w/${s.ws}/admin`, filters);
    const [removing, setRemoving] = useState<Member | null>(null);
    const [typed, setTyped] = useState('');
    const path = (m: Member) => `/w/${s.ws}/admin/members/${m.id}`;

    return (
        <>
            <div className="flex-1 overflow-y-auto p-4 md:p-6">
                <div className="space-y-4">
                    <div className="flex flex-wrap items-end justify-between gap-3">
                        <div>
                            <h2 className="text-xl font-bold">{t.common.members}</h2>
                            <p className="text-muted-foreground">
                                {t.common.peopleCount(total)} · {t.people.pendingInvites(pendingInvites)}
                            </p>
                        </div>
                        <Invite link={inviteLink} />
                    </div>
                    <SearchFilter
                        label={t.people.filterMembers}
                        placeholder={t.people.filterMembersBy}
                        value={filters.q}
                        onChange={(q) => filter({ q })}
                    />
                    <div className="relative overflow-x-auto rounded-lg border bg-card">
                        <table className="stack-table w-full text-left md:min-w-[640px]">
                            <thead className="bg-muted text-xs text-muted-foreground">
                                <tr>
                                    <th className="px-4 py-2 font-semibold">{t.common.name}</th>
                                    <th className="font-semibold">{t.common.role}</th>
                                    <th className="font-semibold">{t.common.lastAccess}</th>
                                    <th className="font-semibold">{t.common.messages}</th>
                                    <th>
                                        <span className="sr-only">{t.common.actions}</span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody>
                                {people.data.map((u) => {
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
                                                        aria-label={t.people.roleOf(u.name)}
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
                                                data-label={t.common.lastAccess}
                                                className={cn(stale ? 'text-destructive' : 'text-muted-foreground')}
                                            >
                                                {seenAgo(u.last_seen_at)}
                                            </td>
                                            <td
                                                data-label={t.common.messages}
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
                                                                    aria-label={t.common.actionsFor(u.name)}
                                                                />
                                                            }
                                                        >
                                                            <MoreHorizontal />
                                                        </DropdownMenuTrigger>
                                                        <DropdownMenuContent align="end" className="w-auto">
                                                            <DropdownMenuItem
                                                                onClick={() =>
                                                                    router.post(
                                                                        `${path(u)}/password`,
                                                                        {},
                                                                        { preserveScroll: true },
                                                                    )
                                                                }
                                                            >
                                                                {t.people.resetPassword}
                                                            </DropdownMenuItem>
                                                            <DropdownMenuSeparator />
                                                            <DropdownMenuItem
                                                                variant="destructive"
                                                                onClick={() => (setTyped(''), setRemoving(u))}
                                                            >
                                                                <UserMinus />
                                                                {t.people.removeFromWorkspace}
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
                    <Pager page={people} />
                </div>
            </div>

            <AlertDialog open={!!removing} onOpenChange={(o) => !o && setRemoving(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>{t.people.removeAsk(removing?.name ?? '')}</AlertDialogTitle>
                        <AlertDialogDescription>{t.people.removeDesc}</AlertDialogDescription>
                    </AlertDialogHeader>
                    <div className="space-y-1.5">
                        <Label htmlFor="confirm">{t.people.typeToConfirm(t.people.removeWord)}</Label>
                        <Input
                            id="confirm"
                            autoComplete="off"
                            className="font-mono"
                            value={typed}
                            onChange={(e) => setTyped(e.target.value)}
                        />
                    </div>
                    <AlertDialogFooter>
                        <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                        <AlertDialogAction
                            variant="destructive"
                            disabled={typed !== t.people.removeWord}
                            onClick={() =>
                                removing &&
                                router.delete(path(removing), {
                                    preserveScroll: true,
                                    onSuccess: () => setRemoving(null),
                                })
                            }
                        >
                            <UserMinus />
                            {t.people.removeMember}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </>
    );
}
