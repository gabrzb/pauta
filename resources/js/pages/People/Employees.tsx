import { useEffect, useMemo, useState } from 'react';
import { router, usePage } from '@inertiajs/react';
import { toast } from 'sonner';
import {
    Ban,
    Check,
    CircleAlert,
    Clock4,
    ClockAlert,
    HardHat,
    KeyRound,
    MoreHorizontal,
    Plus,
    RefreshCw,
    Trash2,
    Upload,
    User as UserIcon,
    UserPlus,
} from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { EmptyState } from '@/components/page';
import type { Group } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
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
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet';
import { asUser, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import { SearchInput } from '@/components/search-input';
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
    code_expires_at: string | null;
}

interface LineError {
    line: number;
    name: string;
    message: string;
}

interface Line {
    name: string;
    employee_number: string;
    email: string;
}

const ACCESS = {
    active: { label: t.people.states.active, icon: Check, cls: 'text-muted-foreground' },
    waiting: { label: t.people.states.waiting, icon: Clock4, cls: 'text-muted-foreground' },
    expired: { label: t.people.states.expired, icon: ClockAlert, cls: 'text-destructive' },
    blocked: { label: t.people.states.blocked, icon: Ban, cls: 'text-destructive' },
} as const;

const blank = (): Line => ({ name: '', employee_number: '', email: '' });

function note(e: Employee) {
    if (e.access_state === 'blocked' && e.blocked_at)
        return t.people.suspendedOn(new Date(e.blocked_at).toLocaleDateString(locale));
    if (e.access_state === 'waiting' && e.code_sent_at) return t.people.codeSent(seenAgo(e.code_sent_at));
    return ACCESS[e.access_state].label;
}

function AddEmployees({
    open,
    onOpenChange,
    sheet,
    groups,
}: {
    open: boolean;
    onOpenChange: (v: boolean) => void;
    sheet: boolean;
    groups: Group[];
}) {
    const { ws } = useWorkspace();
    const { errors } = usePage().props;
    const lineErrors = usePage().flash.lineErrors as LineError[] | undefined;
    const [mode, setMode] = useState<'single' | 'sheet'>(sheet ? 'sheet' : 'single');
    const [rows, setRows] = useState<Line[]>([blank()]);
    const [paste, setPaste] = useState('');
    const fieldTeams = groups.filter((g) => g.profile === 'messages_only');
    const [group, setGroup] = useState(fieldTeams[0]?.id ?? '');
    const [busy, setBusy] = useState(false);
    useEffect(() => setMode(sheet ? 'sheet' : 'single'), [sheet, open]);

    const parsed: Line[] = useMemo(
        () =>
            paste
                .split('\n')
                .map((l) => l.split(/[;,\t]/).map((x) => x.trim()))
                .filter((c) => c[0])
                .map(([name, employee_number = '', email = '']) => ({ name, employee_number, email })),
        [paste],
    );
    const list = mode === 'single' ? rows.filter((r) => r.name.trim()) : parsed;
    const bad = list.filter(
        (r) =>
            r.name.trim().split(/\s+/).length < 2 ||
            !/^\d{4,6}$/.test(r.employee_number) ||
            !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(r.email.trim()),
    );
    const reset = () => (setRows([blank()]), setPaste(''));
    const setRow = (i: number, p: Partial<Line>) => setRows(rows.map((r, k) => (k === i ? { ...r, ...p } : r)));
    const submit = () =>
        router.post(
            `/w/${ws}/admin/employees`,
            { group_id: Number(group) || 0, lines: list as never },
            {
                preserveScroll: true,
                onStart: () => setBusy(true),
                onFinish: () => setBusy(false),
                onError: (errors) => errors.group_id && toast.error(errors.group_id),
                onSuccess: (page) => {
                    if ((page.flash.lineErrors as LineError[] | undefined)?.length) return;
                    reset();
                    onOpenChange(false);
                },
            },
        );

    return (
        <Sheet open={open} onOpenChange={(v) => (onOpenChange(v), !v && reset())}>
            <SheetContent className="gap-0 p-0 data-[side=right]:w-full data-[side=right]:sm:max-w-md">
                <SheetHeader className="border-b p-5">
                    <SheetTitle>{t.people.addEmployees}</SheetTitle>
                    <SheetDescription>{t.people.addEmployeesDesc}</SheetDescription>
                </SheetHeader>
                <div className="flex-1 space-y-4 overflow-y-auto p-5">
                    <div role="tablist" className="grid grid-cols-2 rounded-lg bg-muted p-0.5">
                        {(['single', 'sheet'] as const).map((m) => (
                            <button
                                key={m}
                                role="tab"
                                aria-selected={mode === m}
                                onClick={() => setMode(m)}
                                className={cn(
                                    'h-7 rounded-md text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                    mode === m ? 'border bg-card font-semibold' : 'text-muted-foreground',
                                )}
                            >
                                {m === 'single' ? t.people.oneByOne : t.people.sheet}
                            </button>
                        ))}
                    </div>
                    {mode === 'single' ? (
                        <>
                            {rows.map((r, i) => (
                                <fieldset key={i} className="space-y-2.5 rounded-lg border bg-card p-3">
                                    <legend className="sr-only">{t.people.person(i + 1)}</legend>
                                    <div className="flex items-center justify-between text-xs font-bold text-muted-foreground">
                                        {t.people.person(i + 1)}
                                        {rows.length > 1 && (
                                            <Button
                                                variant="ghost"
                                                size="icon-xs"
                                                aria-label={t.people.removePerson(i + 1)}
                                                onClick={() => setRows(rows.filter((_, k) => k !== i))}
                                            >
                                                <Trash2 />
                                            </Button>
                                        )}
                                    </div>
                                    <div className="grid grid-cols-[1fr_110px] gap-2.5">
                                        <div className="space-y-1">
                                            <Label htmlFor={`n${i}`} className="text-xs">
                                                {t.common.fullName}
                                            </Label>
                                            <Input
                                                id={`n${i}`}
                                                value={r.name}
                                                onChange={(e) => setRow(i, { name: e.target.value })}
                                            />
                                        </div>
                                        <div className="space-y-1">
                                            <Label htmlFor={`m${i}`} className="text-xs">
                                                {t.people.number}
                                            </Label>
                                            <Input
                                                id={`m${i}`}
                                                inputMode="numeric"
                                                className="font-mono"
                                                value={r.employee_number}
                                                onChange={(e) =>
                                                    setRow(i, { employee_number: e.target.value.replace(/\D/g, '') })
                                                }
                                            />
                                        </div>
                                    </div>
                                    <div className="space-y-1">
                                        <Label htmlFor={`e${i}`} className="text-xs">
                                            {t.people.personEmail}
                                        </Label>
                                        <Input
                                            id={`e${i}`}
                                            type="email"
                                            placeholder={t.people.personEmailExample}
                                            value={r.email}
                                            onChange={(e) => setRow(i, { email: e.target.value })}
                                        />
                                        <p className="text-[11px] text-muted-foreground">{t.people.personEmailHelp}</p>
                                    </div>
                                </fieldset>
                            ))}
                            <button
                                onClick={() => setRows([...rows, blank()])}
                                className="flex items-center gap-1.5 font-semibold text-primary hover:underline"
                            >
                                <Plus className="size-3.5" />
                                {t.people.addAnother}
                            </button>
                        </>
                    ) : (
                        <div className="space-y-1.5">
                            <Label htmlFor="paste">{t.people.pasteSheet}</Label>
                            <Textarea
                                id="paste"
                                rows={7}
                                className="font-mono text-xs"
                                placeholder={
                                    'Roberto Nunes; 20431; roberto@email.com\nAline Costa; 20311; aline@email.com'
                                }
                                value={paste}
                                onChange={(e) => setPaste(e.target.value)}
                            />
                            <p className="text-xs text-muted-foreground">{t.people.recognized(parsed.length)}</p>
                        </div>
                    )}
                    <div className="space-y-1.5">
                        <Label htmlFor="group">{t.common.group}</Label>
                        <select
                            id="group"
                            value={group}
                            onChange={(e) => setGroup(e.target.value)}
                            className="h-8 w-full rounded-md border bg-background px-2"
                        >
                            <option value="">{t.people.noGroup}</option>
                            {fieldTeams.map((g) => (
                                <option key={g.id} value={g.id}>
                                    {g.name}
                                </option>
                            ))}
                        </select>
                        <p className="text-xs text-muted-foreground">{t.people.groupHelp}</p>
                    </div>
                    {bad.length > 0 && list.length > 0 && (
                        <p role="alert" className="flex gap-1.5 text-xs text-destructive">
                            <CircleAlert className="mt-px size-3.5 shrink-0" />
                            {t.people.check(bad.map((b) => b.name || t.people.namelessLine).join(', '))}
                        </p>
                    )}
                    {errors.lines && (
                        <p role="alert" className="text-xs text-destructive">
                            {errors.lines}
                        </p>
                    )}
                    {lineErrors && lineErrors.length > 0 && (
                        <div role="alert" className="space-y-1 rounded-md border border-destructive/40 p-3 text-xs">
                            <p className="font-semibold text-destructive">{t.people.notAdded}</p>
                            <ul className="space-y-0.5">
                                {lineErrors.map((e) => (
                                    <li key={e.line}>
                                        {t.people.line(e.line, e.name || t.people.nameless, e.message)}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </div>
                <SheetFooter className="flex-row justify-end gap-2 border-t p-4">
                    <Button variant="outline" onClick={() => onOpenChange(false)}>
                        {t.common.cancel}
                    </Button>
                    <Button disabled={!list.length || bad.length > 0 || busy} onClick={submit}>
                        <KeyRound />
                        {t.people.sendCodes(list.length)}
                    </Button>
                </SheetFooter>
            </SheetContent>
        </Sheet>
    );
}

export default function Employees({ employees, groups }: { employees: Employee[]; groups: Group[] }) {
    const { ws } = useWorkspace();
    const [open, setOpen] = useState(false);
    const [sheet, setSheet] = useState(false);
    const [q, setQ] = useState('');
    const [status, setStatus] = useState<'all' | Access>('all');
    const [group, setGroup] = useState('all');
    const [blocking, setBlocking] = useState<Employee | null>(null);

    const list = employees.filter(
        (u) =>
            `${u.name} ${u.employee_number ?? ''}`.toLowerCase().includes(q.toLowerCase()) &&
            (status === 'all' || u.access_state === status) &&
            (group === 'all' || String(u.group_id) === group),
    );
    const count = (k: Access) => employees.filter((u) => u.access_state === k).length;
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
                        onClick={() => setStatus(status === k ? 'all' : k)}
                        aria-pressed={status === k}
                        className={cn(
                            'flex flex-col rounded-lg border bg-card px-4 py-3 text-left max-sm:px-3 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                            status === k && 'border-primary bg-sidebar-accent',
                        )}
                    >
                        <span className="block text-2xl font-bold">{count(k)}</span>
                        <span className="block font-semibold max-sm:text-xs">{l}</span>
                        <span className="text-xs text-muted-foreground max-sm:hidden">{d}</span>
                    </button>
                ))}
            </div>
            <div className="flex flex-wrap gap-2">
                <SearchInput
                    label={t.people.nameOrNumber}
                    className="w-full max-w-xs max-md:max-w-none"
                    value={q}
                    onChange={setQ}
                />
                <select
                    aria-label={t.common.group}
                    value={group}
                    onChange={(e) => setGroup(e.target.value)}
                    className="h-8 rounded-md border bg-card px-2 max-md:min-w-0 max-md:flex-1"
                >
                    <option value="all">{t.people.allGroups}</option>
                    {groups.map((g) => (
                        <option key={g.id} value={g.id}>
                            {g.name}
                        </option>
                    ))}
                </select>
                <select
                    aria-label={t.common.status}
                    value={status}
                    onChange={(e) => setStatus(e.target.value as typeof status)}
                    className="h-8 rounded-md border bg-card px-2 max-md:min-w-0 max-md:flex-1"
                >
                    <option value="all">{t.people.allStatuses}</option>
                    {Object.entries(ACCESS).map(([k, v]) => (
                        <option key={k} value={k}>
                            {v.label}
                        </option>
                    ))}
                </select>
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
                        {list.map((u) => {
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
                {!list.length && (
                    <EmptyState icon={HardHat} title={employees.length ? t.people.noneFiltered : t.people.noEmployees}>
                        {employees.length ? t.people.noneFilteredHelp : t.people.noEmployeesHelp}
                    </EmptyState>
                )}
            </div>
            <AddEmployees open={open} onOpenChange={setOpen} sheet={sheet} groups={groups} />

            <AlertDialog open={!!blocking} onOpenChange={(o) => !o && setBlocking(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>{t.people.blockAsk(blocking?.name ?? '')}</AlertDialogTitle>
                        <AlertDialogDescription>{t.people.blockDesc}</AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                        <AlertDialogAction
                            variant="destructive"
                            onClick={() => (
                                router.post(`${path(blocking!)}/block`, {}, { preserveScroll: true }),
                                setBlocking(null)
                            )}
                        >
                            <Ban />
                            {t.people.block}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    );
}
