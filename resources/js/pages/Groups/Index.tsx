import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Copy, Hash, Info, MoreHorizontal, Pencil, Plus, UserPlus, UsersRound } from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { EmptyState } from '@/components/page';
import { GroupIcon, ProfileBadge, PROFILES, type Group, type Person } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { copy } from '@/lib/clipboard';
import { asUser, ROLE_LABELS, seenAgo, useWorkspace } from '@/lib/workspace';
import { SearchInput } from '@/components/search-input';
import { Pager, type Page } from '@/components/table-tools';
import { t } from '@/lang';

interface Props {
    groups: Group[];
    ungrouped: Page<Person>;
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
    const loose = ungrouped.data;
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
                    <h2 className="text-xl font-bold">{t.common.groups}</h2>
                    <p className="text-muted-foreground">{t.groups.indexSub}</p>
                </div>
                <Button render={<Link href={`/w/${ws}/admin/groups/new`} />}>
                    <Plus />
                    {t.groups.create}
                </Button>
            </div>
            <div className="flex flex-wrap gap-2">
                <SearchInput
                    label={t.groups.filter}
                    className="w-full max-w-xs max-md:max-w-none"
                    value={q}
                    onChange={setQ}
                />
                <select
                    aria-label={t.common.accessProfile}
                    value={profile}
                    onChange={(e) => setProfile(e.target.value)}
                    className="h-8 rounded-md border bg-card px-2 outline-none max-md:flex-1 focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <option value="">{t.groups.allProfiles}</option>
                    {PROFILES.map((p) => (
                        <option key={p.value} value={p.value}>
                            {ROLE_LABELS[p.value]}
                        </option>
                    ))}
                </select>
            </div>
            <div className="relative overflow-x-auto rounded-lg border bg-card">
                <table className="stack-table w-full text-left md:min-w-[760px]">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">{t.common.group}</th>
                            <th className="font-semibold">{t.common.accessProfile}</th>
                            <th className="font-semibold">{t.common.people}</th>
                            <th className="font-semibold">{t.groups.autoChannels}</th>
                            <th>
                                <span className="sr-only">{t.common.actions}</span>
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
                                                    aria-label={t.common.actionsFor(g.name)}
                                                />
                                            }
                                        >
                                            <MoreHorizontal />
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="end" className="w-auto max-w-72">
                                            <DropdownMenuItem
                                                onClick={() => router.visit(`/w/${ws}/admin/groups/${g.id}`)}
                                            >
                                                <Pencil />
                                                {t.groups.openAndEdit}
                                            </DropdownMenuItem>
                                            <DropdownMenuItem
                                                onClick={() => copy(`@${g.handle}`, t.groups.handleCopied)}
                                            >
                                                <Copy />
                                                {t.groups.copyHandle(g.handle)}
                                            </DropdownMenuItem>
                                        </DropdownMenuContent>
                                    </DropdownMenu>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                {!list.length && (
                    <EmptyState icon={UsersRound} title={t.groups.none}>
                        {groups.length ? t.groups.noneFiltered : t.groups.createFirst}
                    </EmptyState>
                )}
            </div>
            {groups.length > 0 && (
                <p className="flex flex-wrap items-center gap-x-2 text-muted-foreground">
                    <Info className="size-4" />
                    {t.groups.summary(
                        t.common.peopleCount(new Set(groups.flatMap((g) => g.members)).size),
                        groups.length,
                        ungrouped.total,
                    )}
                    {ungrouped.total > 0 && (
                        <a href="#ungrouped" className="font-semibold text-primary hover:underline">
                            {t.groups.seeUngrouped}
                        </a>
                    )}
                </p>
            )}

            <section className="rounded-lg border bg-card" aria-labelledby="ungrouped">
                <header className="flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3">
                    <div>
                        <h2 id="ungrouped" className="font-bold">
                            {t.groups.ungrouped(ungrouped.total)}
                        </h2>
                        <p className="text-xs text-muted-foreground">{t.groups.ungroupedHelp}</p>
                    </div>
                    {groups.length > 0 && (
                        <div className="flex items-center gap-2">
                            <select
                                aria-label={t.groups.target}
                                value={target}
                                onChange={(e) => setTarget(e.target.value)}
                                className="h-7 min-w-0 rounded-md border bg-background px-2"
                            >
                                <option value="">{t.groups.pickGroup}</option>
                                {groups.map((g) => (
                                    <option key={g.id} value={g.id}>
                                        {g.name}
                                    </option>
                                ))}
                            </select>
                            <Button size="sm" variant="outline" disabled={!picked.length || !target} onClick={add}>
                                <UserPlus />
                                {t.common.add} {picked.length || ''}
                            </Button>
                        </div>
                    )}
                </header>
                {ungrouped.total ? (
                    <ul>
                        {loose.map((p) => {
                            const id = String(p.user_id);
                            return (
                                <li key={id}>
                                    <label className="flex cursor-pointer items-center gap-3 border-b px-4 py-2.5 last:border-0">
                                        <Checkbox
                                            aria-label={t.common.select(p.name)}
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
                    <p className="p-4 text-muted-foreground">{t.groups.allGrouped}</p>
                )}
                {(ungrouped.prev_page_url || ungrouped.next_page_url) && (
                    <div className="border-t px-4 py-2.5">
                        <Pager page={ungrouped} preserveState />
                    </div>
                )}
            </section>
        </div>
    );
}
