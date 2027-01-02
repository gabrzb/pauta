import { useState } from 'react';
import { router } from '@inertiajs/react';
import {
    Ban,
    Check,
    Clock4,
    ClockAlert,
    HardHat,
    MoreHorizontal,
    RefreshCw,
    Upload,
    User as UserIcon,
    UserPlus,
} from 'lucide-react';
import { AddEmployees } from '@/components/add-employees';
import { Avatar } from '@/components/avatar';
import { EmptyState } from '@/components/page';
import type { Group } from '@/components/groups';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { ConfirmDialog } from '@/components/confirm-dialog';
import { asUser, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import { Pager, SearchFilter, SelectFilter, useFilters, type Page } from '@/components/table-tools';
import { locale, t } from '@/lang';

type Access = 'active' | 'waiting' | 'expired' | 'blocked';

interface Employee {
    id: number;
    user_id: number;
    name: string;
    employee_number: string | null;
    email: string;
    access_state: Access;
    blocked_at: string | null;
    group_id: number | null;
    group_name: string | null;
    code_sent_at: string | null;
}

const ACCESS = {
    active: { label: t.people.states.active, icon: Check, cls: 'text-muted-foreground' },
    waiting: { label: t.people.states.waiting, icon: Clock4, cls: 'text-muted-foreground' },
    expired: { label: t.people.states.expired, icon: ClockAlert, cls: 'text-destructive' },
    blocked: { label: t.people.states.blocked, icon: Ban, cls: 'text-destructive' },
} as const;

function note(e: Employee) {
    if (e.access_state === 'blocked' && e.blocked_at)
        return t.people.suspendedOn(new Date(e.blocked_at).toLocaleDateString(locale));
    if (e.access_state === 'waiting' && e.code_sent_at) return t.people.codeSent(seenAgo(e.code_sent_at));
    return ACCESS[e.access_state].label;
}

interface Props {
    employees: Page<Employee>;
    filters: { q: string; status: '' | Access; group: number };
    counts: Partial<Record<Access, number>>;
    groups: Group[];
}

export default function Employees({ employees, filters, counts, groups }: Props) {
    const { ws } = useWorkspace();
    const [open, setOpen] = useState(false);
    const [sheet, setSheet] = useState(false);
    const filter = useFilters(`/w/${ws}/admin/employees`, filters);
    const [blocking, setBlocking] = useState<Employee | null>(null);

    const { status } = filters;
    const filtered = !!(filters.q || status || filters.group);
    const path = (u: Employee) => `/w/${ws}/admin/employees/${u.id}`;
    const newCode = (u: Employee) => router.post(`${path(u)}/codes`, {}, { preserveScroll: true });
    const add = (sheet: boolean) => (setSheet(sheet), setOpen(true));

    return (
        <div className="flex-1 space-y-5 overflow-y-auto p-4 md:p-6">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h2 className="text-xl font-bold">{t.common.employees}</h2>
                    <p className="text-muted-foreground">{t.people.employeesSub}</p>
                </div>
                <div className="flex flex-wrap gap-2">
                    <Button variant="outline" onClick={() => add(true)}>
                        <Upload />
                        {t.people.importSheet}
                    </Button>
                    <Button onClick={() => add(false)}>
                        <UserPlus />
                        {t.people.addEmployees}
                    </Button>
                </div>
            </div>
            <div className="grid grid-cols-3 gap-2 sm:gap-3">
                {(
                    [
                        ['active', t.people.stats.active, t.people.stats.activeHelp],
                        ['waiting', t.people.states.waiting, t.people.stats.waitingHelp],
                        ['blocked', t.people.stats.blocked, t.people.stats.blockedHelp],
                    ] as const
                ).map(([k, l, d]) => (
                    <button
                        key={k}
                        onClick={() => filter({ status: status === k ? '' : k })}
                        aria-pressed={status === k}
                        className={cn(
                            'flex flex-col rounded-lg border bg-card px-4 py-3 text-left max-sm:px-3 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                            status === k && 'border-primary bg-sidebar-accent',
                        )}
                    >
                        <span className="block text-2xl font-bold">{counts[k] ?? 0}</span>
                        <span className="block font-semibold max-sm:text-xs">{l}</span>
                        <span className="text-xs text-muted-foreground max-sm:hidden">{d}</span>
                    </button>
                ))}
            </div>
            <div className="flex flex-wrap gap-2">
                <SearchFilter label={t.people.nameOrNumber} value={filters.q} onChange={(q) => filter({ q })} />
                <SelectFilter
                    label={t.common.group}
                    all={t.people.allGroups}
                    options={groups.map((g) => ({ value: g.id, label: g.name }))}
                    value={String(filters.group || '')}
                    onChange={(group) => filter({ group: Number(group) })}
                />
                <SelectFilter
                    label={t.common.status}
                    all={t.people.allStatuses}
                    options={Object.entries(ACCESS).map(([value, { label }]) => ({ value, label }))}
                    value={status}
                    onChange={(status) => filter({ status: status as Access })}
                />
            </div>
            <div className="relative overflow-x-auto rounded-lg border bg-card">
                <table className="stack-table w-full text-left md:min-w-[720px]">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">{t.common.name}</th>
                            <th className="font-semibold">{t.common.group}</th>
                            <th className="font-semibold">{t.people.access}</th>
                            <th>
                                <span className="sr-only">{t.common.actions}</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {employees.data.map((u) => {
                            const a = ACCESS[u.access_state];
                            return (
                                <tr key={u.id} className="border-t">
                                    <td data-cell="main" className="px-4 py-2.5">
                                        <span className="flex items-center gap-2.5">
                                            <Avatar user={asUser(u)} size={30} />
                                            <span>
                                                <span className="block font-semibold">{u.name}</span>
                                                <span className="text-[11px] text-muted-foreground">
                                                    {t.people.number} {u.employee_number}
                                                </span>
                                            </span>
                                        </span>
                                    </td>
                                    <td className={u.group_name ? '' : 'text-destructive'}>
                                        {u.group_name ?? t.people.noGroup}
                                    </td>
                                    <td>
                                        <span className={cn('flex items-center gap-1.5 text-xs', a.cls)}>
                                            <a.icon className="size-3.5" />
                                            {note(u)}
                                        </span>
                                    </td>
                                    <td data-cell="actions" className="pr-3 text-right">
                                        <span className="inline-flex items-center gap-1">
                                            {(u.access_state === 'waiting' || u.access_state === 'expired') && (
                                                <Button size="xs" variant="outline" onClick={() => newCode(u)}>
                                                    <RefreshCw />
                                                    {t.people.resend}
                                                </Button>
                                            )}
                                            {u.access_state === 'blocked' && (
                                                <Button
                                                    size="xs"
                                                    variant="outline"
                                                    onClick={() =>
                                                        router.delete(`${path(u)}/block`, { preserveScroll: true })
                                                    }
                                                >
                                                    {t.people.unblock}
                                                </Button>
                                            )}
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
                                                <DropdownMenuContent align="end" className="w-52">
                                                    <DropdownMenuItem
                                                        onClick={() =>
                                                            router.patch(
                                                                `/w/${ws}/admin/members/${u.id}`,
                                                                { role: 'member' },
                                                                { preserveScroll: true },
                                                            )
                                                        }
                                                    >
                                                        <UserIcon />
                                                        {t.people.promote}
                                                    </DropdownMenuItem>
                                                    {u.access_state !== 'blocked' && (
                                                        <>
                                                            <DropdownMenuSeparator />
                                                            <DropdownMenuItem
                                                                variant="destructive"
                                                                onClick={() => setBlocking(u)}
                                                            >
                                                                <Ban />
                                                                {t.people.blockAccess}
                                                            </DropdownMenuItem>
                                                        </>
                                                    )}
                                                </DropdownMenuContent>
                                            </DropdownMenu>
                                        </span>
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
                {!employees.total && (
                    <EmptyState icon={HardHat} title={filtered ? t.people.noneFiltered : t.people.noEmployees}>
                        {filtered ? t.people.noneFilteredHelp : t.people.noEmployeesHelp}
                    </EmptyState>
                )}
            </div>
            <Pager page={employees} />
            <AddEmployees open={open} onOpenChange={setOpen} sheet={sheet} groups={groups} />

            <ConfirmDialog
                open={!!blocking}
                title={t.people.blockAsk(blocking?.name ?? '')}
                description={t.people.blockDesc}
                action={
                    <>
                        <Ban />
                        {t.people.block}
                    </>
                }
                onConfirm={() => (
                    router.post(`${path(blocking!)}/block`, {}, { preserveScroll: true }),
                    setBlocking(null)
                )}
                onClose={() => setBlocking(null)}
            />
        </div>
    );
}
