import { useEffect, useMemo, useState } from 'react';
import { router, usePage } from '@inertiajs/react';
import { toast } from 'sonner';
import { CircleAlert, KeyRound, Plus, Trash2 } from 'lucide-react';
import type { Group } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet';
import { useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import { NativeSelect } from '@/components/native-select';
import { t } from '@/lang';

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

const blank = (): Line => ({ name: '', employee_number: '', email: '' });

export function AddEmployees({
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
                        <NativeSelect
                            id="group"
                            value={group}
                            onChange={setGroup}
                            className="w-full"
                            empty={t.people.noGroup}
                            options={fieldTeams.map((g) => ({ value: g.id, label: g.name }))}
                        />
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
