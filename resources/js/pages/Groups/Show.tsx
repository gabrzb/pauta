import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { ArrowRightLeft, Hash, Send, ShieldCheck, Trash2, UserMinus, UserPlus, Users } from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { EmptyState } from '@/components/page';
import { GroupIcon, ProfileBadge, Trail, type Group, type Person } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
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
import { asUser, ROLE_LABELS, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import { SearchInput } from '@/components/search-input';
import { locale, t } from '@/lang';

interface Props {
    group: Group;
    groups: Group[];
    people: Person[];
}

type Open = 'remove' | 'delete' | 'message' | 'add' | null;

const toolbarButton =
    'flex h-7 max-md:h-10 items-center gap-1.5 rounded-md border border-background/30 px-2.5 text-xs font-semibold hover:bg-background/10';

export default function GroupDetail({ group: g, groups, people }: Props) {
    const { ws } = useWorkspace();
    const [tab, setTab] = useState<'people' | 'channels' | 'profile'>('people');
    const [picked, setPicked] = useState<string[]>([]);
    const [open, setOpen] = useState<Open>(null);
    const [notify, setNotify] = useState(true);
    const [q, setQ] = useState('');
    const [body, setBody] = useState('');
    const [key, setKey] = useState('');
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
                        {owner && ` · ${t.groups.ownerIs(owner.name)}`} ·{' '}
                        {t.groups.createdOn(new Date(g.createdAt).toLocaleDateString(locale))}
                    </p>
                </div>
                <Button onClick={() => (setAdding([]), setOpen('add'))} disabled={!outside.length}>
                    <UserPlus />
                    {t.groups.addPeople}
                </Button>
            </div>
            {g.description && <p className="max-w-2xl">{g.description}</p>}

            <div role="tablist" aria-label={t.groups.sections} className="flex gap-5 border-b">
                {(
                    [
                        ['people', t.groups.peopleTab(g.members.length)],
                        ['channels', t.groups.channelsTab(g.channels.length)],
                        ['profile', t.common.accessProfile],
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

            {tab === 'people' && (
                <>
                    {picked.length > 0 ? (
                        <div
                            className="flex flex-wrap items-center gap-2 rounded-lg bg-foreground px-3 py-2 text-background"
                            role="toolbar"
                            aria-label={t.groups.bulk}
                        >
                            <strong className="flex-1">
                                {picked.length} {picked.length === 1 ? 'selecionado' : 'selecionados'}
                            </strong>
                            {groups.length > 1 && (
                                <DropdownMenu>
                                    <DropdownMenuTrigger render={<button className={toolbarButton} />}>
                                        <ArrowRightLeft className="size-3.5" />
                                        {t.groups.move}
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent>
                                        <DropdownMenuGroup>
                                            <DropdownMenuLabel>{t.groups.moveTo(picked.length)}</DropdownMenuLabel>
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
                            <button
                                onClick={() => (setBody(''), setKey(crypto.randomUUID()), setOpen('message'))}
                                className={toolbarButton}
                            >
                                <Send className="size-3.5" />
                                {t.groups.sendMessage}
                            </button>
                            <button
                                onClick={() => setOpen('remove')}
                                className="flex h-7 max-md:h-10 items-center gap-1.5 rounded-md border border-[#FDA4AF] px-2.5 text-xs font-semibold text-[#FDA4AF] hover:bg-[#FDA4AF]/10 dark:border-destructive dark:text-destructive"
                            >
                                <UserMinus className="size-3.5" />
                                {t.groups.removeFromGroup}
                            </button>
                        </div>
                    ) : (
                        <SearchInput
                            label={t.groups.searchIn}
                            className="max-w-xs max-md:max-w-none"
                            value={q}
                            onChange={setQ}
                        />
                    )}
                    <div className="relative overflow-x-auto rounded-lg border bg-card">
                        <table className="stack-table w-full text-left md:min-w-[640px]">
                            <thead className="bg-muted text-xs text-muted-foreground">
                                <tr>
                                    <th className="w-10 px-4 py-2">
                                        <Checkbox
                                            aria-label={t.common.selectAll}
                                            checked={allOn}
                                            indeterminate={!allOn && picked.length > 0}
                                            onCheckedChange={(v) =>
                                                setPicked(v ? shown.map((p) => String(p.user_id)) : [])
                                            }
                                        />
                                    </th>
                                    <th className="font-semibold">{t.common.name}</th>
                                    <th className="font-semibold">{t.common.role}</th>
                                    <th className="font-semibold">{t.common.lastAccess}</th>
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
                                                    aria-label={t.common.select(p.name)}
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
                                                data-label={t.common.lastAccess}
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
                            <EmptyState icon={Users} title={t.groups.empty}>
                                {q ? t.groups.nobodyWith(q) : t.groups.emptyHelp}
                            </EmptyState>
                        )}
                    </div>
                </>
            )}

            {tab === 'channels' &&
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
                                            {t.common.memberCount(c.members)}
                                            {c.topic && ` · ${c.topic}`}
                                        </span>
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <EmptyState icon={Hash} title={t.groups.noChannels}>
                        {t.groups.noChannelsHelp}
                    </EmptyState>
                ))}

            {tab === 'profile' && (
                <div className="max-w-xl space-y-3 rounded-lg border bg-card p-4">
                    <p>
                        {t.groups.profileOfAll} <ProfileBadge profile={g.profile} />
                    </p>
                    <p className="text-muted-foreground">{t.groups.profileChange}</p>
                    <Button variant="outline" render={<Link href={`/w/${ws}/admin/roles`} />}>
                        <ShieldCheck />
                        {t.groups.openProfiles}
                    </Button>
                </div>
            )}

            <div className="flex flex-wrap items-center gap-3 rounded-lg border px-4 py-3.5">
                <div className="flex-1 max-md:basis-60">
                    <p className="font-bold">{t.groups.delete}</p>
                    <p className="text-xs text-muted-foreground">{t.groups.deleteHelp}</p>
                </div>
                <Button variant="destructive" onClick={() => setOpen('delete')}>
                    <Trash2 />
                    {t.groups.delete}
                </Button>
            </div>

            <AlertDialog open={open === 'remove' || open === 'delete'} onOpenChange={(o) => !o && setOpen(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            {open === 'delete'
                                ? t.groups.deleteAsk(g.name)
                                : t.groups.removeAsk(t.common.peopleCount(picked.length), g.name)}
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            {open === 'delete'
                                ? t.groups.deleteDesc(g.handle)
                                : t.groups.removeDesc(
                                      names.join(', '),
                                      picked.length,
                                      g.channels.map((c) => `#${c.name}`).join(', '),
                                  )}
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    {open === 'remove' && (
                        <label className="flex items-center gap-2 text-sm">
                            <Checkbox checked={notify} onCheckedChange={(v) => setNotify(!!v)} />
                            {t.groups.tellByDm}
                        </label>
                    )}
                    <AlertDialogFooter>
                        <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                        {open === 'delete' ? (
                            <AlertDialogAction variant="destructive" onClick={() => router.delete(path)}>
                                <Trash2 />
                                {t.groups.delete}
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
                                {t.common.remove} {picked.length}
                            </AlertDialogAction>
                        )}
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>

            <Dialog open={open === 'message'} onOpenChange={(o) => !o && setOpen(null)}>
                <DialogContent className="sm:max-w-md">
                    <DialogHeader>
                        <DialogTitle>{t.groups.messageFor(t.common.peopleCount(picked.length))}</DialogTitle>
                        <DialogDescription>{t.groups.messageHelp}</DialogDescription>
                    </DialogHeader>
                    <div className="space-y-1.5">
                        <Label htmlFor="bulk-body">{t.common.message}</Label>
                        <Textarea id="bulk-body" value={body} onChange={(e) => setBody(e.target.value)} />
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setOpen(null)}>
                            {t.common.cancel}
                        </Button>
                        <Button
                            disabled={!body.trim()}
                            onClick={() =>
                                router.post(
                                    `${path}/messages`,
                                    { user_ids: ids, body, key },
                                    { preserveScroll: true, onSuccess: done },
                                )
                            }
                        >
                            <Send />
                            {t.common.send}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={open === 'add'} onOpenChange={(o) => !o && setOpen(null)}>
                <DialogContent className="sm:max-w-md">
                    <DialogHeader>
                        <DialogTitle>{t.groups.addTo(g.name)}</DialogTitle>
                        <DialogDescription>{t.groups.addToHelp}</DialogDescription>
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
                            {t.common.cancel}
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
                            {t.common.add} {adding.length || ''}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}
