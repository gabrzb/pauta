import { useEffect, useMemo, useState } from 'react';
import { createPortal } from 'react-dom';
import { router, usePage } from '@inertiajs/react';
import {
    Ban,
    Check,
    CircleAlert,
    Clock4,
    ClockAlert,
    Copy,
    HardHat,
    KeyRound,
    MoreHorizontal,
    Plus,
    Printer,
    RefreshCw,
    Search,
    Trash2,
    Upload,
    User as UserIcon,
    UserPlus,
} from 'lucide-react';
import { toast } from 'sonner';
import { Avatar, EmptyState } from '@/components/chat';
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
import { initials, seenAgo, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';

type Access = 'ativo' | 'aguardando' | 'expirado' | 'bloqueado';

interface Employee {
    id: number;
    user_id: number;
    name: string;
    employee_number: string | null;
    contact_email: string | null;
    access_state: Access;
    blocked_at: string | null;
    group_id: number | null;
    group_name: string | null;
    code_sent_at: string | null;
    code_expires_at: string | null;
}

interface Code {
    name: string;
    code: string;
    emailed: boolean;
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
    ativo: { label: 'Ativo', icon: Check, cls: 'text-muted-foreground' },
    aguardando: { label: 'Aguardando primeiro acesso', icon: Clock4, cls: 'text-muted-foreground' },
    expirado: { label: 'Código expirado', icon: ClockAlert, cls: 'text-destructive' },
    bloqueado: { label: 'Bloqueado', icon: Ban, cls: 'text-destructive' },
} as const;

const blank = (): Line => ({ name: '', employee_number: '', email: '' });

function note(e: Employee) {
    if (e.access_state === 'bloqueado' && e.blocked_at)
        return `Suspenso em ${new Date(e.blocked_at).toLocaleDateString('pt-BR')}`;
    if (e.access_state === 'aguardando' && e.code_sent_at) return `Código enviado ${seenAgo(e.code_sent_at)}`;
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
    const [mode, setMode] = useState<'um' | 'planilha'>(sheet ? 'planilha' : 'um');
    const [rows, setRows] = useState<Line[]>([blank()]);
    const [paste, setPaste] = useState('');
    const fieldTeams = groups.filter((g) => g.profile === 'messages_only');
    const [group, setGroup] = useState(fieldTeams[0]?.id ?? '');
    const [busy, setBusy] = useState(false);
    useEffect(() => setMode(sheet ? 'planilha' : 'um'), [sheet, open]);

    const parsed: Line[] = useMemo(
        () =>
            paste
                .split('\n')
                .map((l) => l.split(/[;,\t]/).map((x) => x.trim()))
                .filter((c) => c[0])
                .map(([name, employee_number = '', email = '']) => ({ name, employee_number, email })),
        [paste],
    );
    const list = mode === 'um' ? rows.filter((r) => r.name.trim()) : parsed;
    const bad = list.filter((r) => r.name.trim().split(/\s+/).length < 2 || !/^\d{4,6}$/.test(r.employee_number));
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
                onSuccess: (page) => {
                    if (!(page.flash.lineErrors as LineError[] | undefined)?.length) reset();
                },
            },
        );

    return (
        <Sheet open={open} onOpenChange={(v) => (onOpenChange(v), !v && reset())}>
            <SheetContent className="w-full gap-0 p-0 sm:max-w-md">
                <SheetHeader className="border-b p-5">
                    <SheetTitle>Adicionar funcionários</SheetTitle>
                    <SheetDescription>Entram com perfil Só mensagens. Não precisam de e-mail.</SheetDescription>
                </SheetHeader>
                <div className="flex-1 space-y-4 overflow-y-auto p-5">
                    <div role="tablist" className="grid grid-cols-2 rounded-lg bg-muted p-0.5">
                        {(['um', 'planilha'] as const).map((m) => (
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
                                {m === 'um' ? 'Um por um' : 'Planilha'}
                            </button>
                        ))}
                    </div>
                    {mode === 'um' ? (
                        <>
                            {rows.map((r, i) => (
                                <fieldset key={i} className="space-y-2.5 rounded-lg border bg-card p-3">
                                    <legend className="sr-only">Pessoa {i + 1}</legend>
                                    <div className="flex items-center justify-between text-xs font-bold text-muted-foreground">
                                        Pessoa {i + 1}
                                        {rows.length > 1 && (
                                            <Button
                                                variant="ghost"
                                                size="icon-xs"
                                                aria-label={`Remover pessoa ${i + 1}`}
                                                onClick={() => setRows(rows.filter((_, k) => k !== i))}
                                            >
                                                <Trash2 />
                                            </Button>
                                        )}
                                    </div>
                                    <div className="grid grid-cols-[1fr_110px] gap-2.5">
                                        <div className="space-y-1">
                                            <Label htmlFor={`n${i}`} className="text-xs">
                                                Nome completo
                                            </Label>
                                            <Input
                                                id={`n${i}`}
                                                value={r.name}
                                                onChange={(e) => setRow(i, { name: e.target.value })}
                                            />
                                        </div>
                                        <div className="space-y-1">
                                            <Label htmlFor={`m${i}`} className="text-xs">
                                                Matrícula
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
                                            E-mail para receber o código
                                        </Label>
                                        <Input
                                            id={`e${i}`}
                                            type="email"
                                            placeholder="nome@email.com"
                                            value={r.email}
                                            onChange={(e) => setRow(i, { email: e.target.value })}
                                        />
                                        {!r.email && (
                                            <p className="text-[11px] text-muted-foreground">
                                                Sem e-mail? Deixe vazio e entregue o código impresso.
                                            </p>
                                        )}
                                    </div>
                                </fieldset>
                            ))}
                            <button
                                onClick={() => setRows([...rows, blank()])}
                                className="flex items-center gap-1.5 font-semibold text-primary hover:underline"
                            >
                                <Plus className="size-3.5" />
                                Adicionar outra pessoa
                            </button>
                        </>
                    ) : (
                        <div className="space-y-1.5">
                            <Label htmlFor="cola">Cole da planilha: nome; matrícula; e-mail</Label>
                            <Textarea
                                id="cola"
                                rows={7}
                                className="font-mono text-xs"
                                placeholder={'Roberto Nunes; 20431; roberto@email.com\nAline Costa; 20311;'}
                                value={paste}
                                onChange={(e) => setPaste(e.target.value)}
                            />
                            <p className="text-xs text-muted-foreground">{parsed.length} linhas reconhecidas.</p>
                        </div>
                    )}
                    <div className="space-y-1.5">
                        <Label htmlFor="grp">Grupo</Label>
                        <select
                            id="grp"
                            value={group}
                            onChange={(e) => setGroup(e.target.value)}
                            className="h-8 w-full rounded-md border bg-background px-2"
                        >
                            <option value="">Sem grupo</option>
                            {fieldTeams.map((g) => (
                                <option key={g.id} value={g.id}>
                                    {g.name}
                                </option>
                            ))}
                        </select>
                        <p className="text-xs text-muted-foreground">Define os canais em que a pessoa vai conversar.</p>
                    </div>
                    {bad.length > 0 && list.length > 0 && (
                        <p role="alert" className="flex gap-1.5 text-xs text-destructive">
                            <CircleAlert className="mt-px size-3.5 shrink-0" />
                            Confira {bad.map((b) => b.name || 'linha sem nome').join(', ')}: precisa de nome e sobrenome
                            e matrícula de 4 a 6 dígitos.
                        </p>
                    )}
                    {errors.lines && (
                        <p role="alert" className="text-xs text-destructive">
                            {errors.lines}
                        </p>
                    )}
                    {lineErrors && lineErrors.length > 0 && (
                        <div role="alert" className="space-y-1 rounded-md border border-destructive/40 p-3 text-xs">
                            <p className="font-semibold text-destructive">Estas linhas não foram adicionadas:</p>
                            <ul className="space-y-0.5">
                                {lineErrors.map((e) => (
                                    <li key={e.line}>
                                        Linha {e.line} ({e.name || 'sem nome'}): {e.message}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </div>
                <SheetFooter className="flex-row justify-end gap-2 border-t p-4">
                    <Button variant="outline" onClick={() => onOpenChange(false)}>
                        Cancelar
                    </Button>
                    <Button disabled={!list.length || bad.length > 0 || busy} onClick={submit}>
                        <KeyRound />
                        Gerar {list.length || ''} {list.length === 1 ? 'código' : 'códigos'} de acesso
                    </Button>
                </SheetFooter>
            </SheetContent>
        </Sheet>
    );
}

function Codes({ codes, skipped, onClose }: { codes: Code[] | null; skipped: LineError[]; onClose: () => void }) {
    const { workspace } = useWorkspace();
    const login = `${location.origin}/login/code`;
    return (
        <>
            <Sheet open={!!codes} onOpenChange={(v) => !v && onClose()}>
                <SheetContent className="w-full gap-0 p-0 sm:max-w-md">
                    <SheetHeader className="border-b p-5">
                        <SheetTitle>Códigos de acesso gerados</SheetTitle>
                        <SheetDescription>
                            Envie por e-mail ou imprima e entregue. Cada código vale por 7 dias e só funciona uma vez.
                            Ele não aparece de novo depois que você fechar.
                        </SheetDescription>
                    </SheetHeader>
                    <ul className="flex-1 space-y-2 overflow-y-auto p-5">
                        {skipped.length > 0 && (
                            <li role="alert" className="space-y-1 rounded-md border border-destructive/40 p-3 text-xs">
                                <p className="font-semibold text-destructive">Estas linhas não foram adicionadas:</p>
                                {skipped.map((e) => (
                                    <p key={e.line}>
                                        Linha {e.line} ({e.name || 'sem nome'}): {e.message}
                                    </p>
                                ))}
                            </li>
                        )}
                        {codes?.map((c) => (
                            <li key={c.code} className="flex items-center gap-3 rounded-lg border bg-card p-3">
                                <span className="flex-1">
                                    <span className="block font-semibold">{c.name}</span>
                                    {c.emailed && (
                                        <span className="text-xs text-muted-foreground">Enviado por e-mail</span>
                                    )}
                                </span>
                                <code className="rounded bg-muted px-2 py-1 font-mono text-sm font-bold tracking-wider">
                                    {c.code}
                                </code>
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    aria-label={`Copiar código de ${c.name}`}
                                    onClick={() => (navigator.clipboard?.writeText(c.code), toast('Código copiado'))}
                                >
                                    <Copy />
                                </Button>
                            </li>
                        ))}
                    </ul>
                    <SheetFooter className="flex-row justify-end gap-2 border-t p-4">
                        <Button variant="outline" onClick={() => print()}>
                            <Printer />
                            Imprimir
                        </Button>
                        <Button onClick={onClose}>Concluir</Button>
                    </SheetFooter>
                </SheetContent>
            </Sheet>
            {codes &&
                createPortal(
                    <div id="print-codes" className="hidden text-black print:block">
                        {codes.map((c) => (
                            <section key={c.code} className="break-inside-avoid border-b border-dashed py-6">
                                <p className="text-lg font-bold">{c.name}</p>
                                <p>Seu código de acesso à {workspace.name} na Pauta:</p>
                                <p className="my-2 font-mono text-3xl font-bold tracking-widest">{c.code}</p>
                                <p>
                                    Entre em <strong>{login}</strong> e digite o código. Ele vale por 7 dias e só
                                    funciona uma vez.
                                </p>
                            </section>
                        ))}
                    </div>,
                    document.body,
                )}
        </>
    );
}

export default function Employees({ employees, groups }: { employees: Employee[]; groups: Group[] }) {
    const { ws } = useWorkspace();
    const { flash } = usePage();
    const [open, setOpen] = useState(false);
    const [sheet, setSheet] = useState(false);
    const [codes, setCodes] = useState<Code[] | null>(null);
    const [skipped, setSkipped] = useState<LineError[]>([]);
    const [q, setQ] = useState('');
    const [status, setStatus] = useState<'todos' | Access>('todos');
    const [group, setGroup] = useState('todos');
    const [blocking, setBlocking] = useState<Employee | null>(null);

    useEffect(() => {
        const fresh = flash.codes as Code[] | undefined;
        if (!fresh?.length) return;
        setCodes(fresh);
        setSkipped((flash.lineErrors as LineError[] | undefined) ?? []);
        setOpen(false);
    }, [flash]);

    const list = employees.filter(
        (u) =>
            `${u.name} ${u.employee_number ?? ''}`.toLowerCase().includes(q.toLowerCase()) &&
            (status === 'todos' || u.access_state === status) &&
            (group === 'todos' || String(u.group_id) === group),
    );
    const count = (k: Access) => employees.filter((u) => u.access_state === k).length;
    const path = (u: Employee) => `/w/${ws}/admin/employees/${u.id}`;
    const newCode = (u: Employee, send: boolean) => router.post(`${path(u)}/codes`, { send }, { preserveScroll: true });
    const add = (planilha: boolean) => (setSheet(planilha), setOpen(true));

    return (
        <div className="flex-1 space-y-5 overflow-y-auto p-4 md:p-6">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h2 className="text-xl font-bold">Funcionários</h2>
                    <p className="text-muted-foreground">
                        Pessoas com perfil Só mensagens. Entram com código de acesso, sem precisar de e-mail
                        corporativo.
                    </p>
                </div>
                <div className="flex gap-2">
                    <Button variant="outline" onClick={() => add(true)}>
                        <Upload />
                        Importar planilha
                    </Button>
                    <Button onClick={() => add(false)}>
                        <UserPlus />
                        Adicionar funcionários
                    </Button>
                </div>
            </div>
            <div className="grid gap-3 sm:grid-cols-3">
                {(
                    [
                        ['ativo', 'Ativos', 'já entraram com o código'],
                        ['aguardando', 'Aguardando primeiro acesso', 'código enviado, ainda não entraram'],
                        ['bloqueado', 'Bloqueados', 'acesso suspenso pelo administrador'],
                    ] as const
                ).map(([k, l, d]) => (
                    <button
                        key={k}
                        onClick={() => setStatus(status === k ? 'todos' : k)}
                        aria-pressed={status === k}
                        className={cn(
                            'rounded-lg border bg-card px-4 py-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring',
                            status === k && 'border-primary bg-sidebar-accent',
                        )}
                    >
                        <span className="block text-2xl font-bold">{count(k)}</span>
                        <span className="block font-semibold">{l}</span>
                        <span className="text-xs text-muted-foreground">{d}</span>
                    </button>
                ))}
            </div>
            <div className="flex flex-wrap gap-2">
                <div className="relative w-full max-w-xs">
                    <Search className="absolute top-2 left-2.5 size-4 text-muted-foreground" />
                    <Input
                        aria-label="Nome ou matrícula"
                        placeholder="Nome ou matrícula"
                        className="pl-8"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
                <select
                    aria-label="Grupo"
                    value={group}
                    onChange={(e) => setGroup(e.target.value)}
                    className="h-8 rounded-md border bg-card px-2"
                >
                    <option value="todos">Grupo: todos</option>
                    {groups.map((g) => (
                        <option key={g.id} value={g.id}>
                            {g.name}
                        </option>
                    ))}
                </select>
                <select
                    aria-label="Status"
                    value={status}
                    onChange={(e) => setStatus(e.target.value as typeof status)}
                    className="h-8 rounded-md border bg-card px-2"
                >
                    <option value="todos">Status: todos</option>
                    {Object.entries(ACCESS).map(([k, v]) => (
                        <option key={k} value={k}>
                            {v.label}
                        </option>
                    ))}
                </select>
            </div>
            <div className="overflow-x-auto rounded-lg border bg-card">
                <table className="w-full min-w-[720px] text-left">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">Nome</th>
                            <th className="font-semibold">Grupo</th>
                            <th className="font-semibold">Acesso</th>
                            <th>
                                <span className="sr-only">Ações</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {list.map((u) => {
                            const a = ACCESS[u.access_state];
                            return (
                                <tr key={u.id} className="border-t">
                                    <td className="px-4 py-2.5">
                                        <span className="flex items-center gap-2.5">
                                            <Avatar
                                                user={{
                                                    id: String(u.user_id),
                                                    name: u.name,
                                                    initials: initials(u.name),
                                                    color: '#78716C',
                                                    title: 'Funcionário',
                                                    email: u.contact_email ?? '',
                                                    presence: 'offline',
                                                    lastSeen: '',
                                                }}
                                                size={30}
                                            />
                                            <span>
                                                <span className="block font-semibold">{u.name}</span>
                                                <span className="text-[11px] text-muted-foreground">
                                                    Matrícula {u.employee_number}
                                                </span>
                                            </span>
                                        </span>
                                    </td>
                                    <td className={u.group_name ? '' : 'text-destructive'}>
                                        {u.group_name ?? 'Sem grupo'}
                                    </td>
                                    <td>
                                        <span className={cn('flex items-center gap-1.5 text-xs', a.cls)}>
                                            <a.icon className="size-3.5" />
                                            {note(u)}
                                        </span>
                                    </td>
                                    <td className="pr-3 text-right">
                                        <span className="inline-flex items-center gap-1">
                                            {(u.access_state === 'aguardando' || u.access_state === 'expirado') && (
                                                <Button size="xs" variant="outline" onClick={() => newCode(u, true)}>
                                                    <RefreshCw />
                                                    Reenviar código
                                                </Button>
                                            )}
                                            {u.access_state === 'bloqueado' && (
                                                <Button
                                                    size="xs"
                                                    variant="outline"
                                                    onClick={() =>
                                                        router.delete(`${path(u)}/block`, { preserveScroll: true })
                                                    }
                                                >
                                                    Desbloquear
                                                </Button>
                                            )}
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
                                                <DropdownMenuContent align="end" className="w-52">
                                                    {u.access_state !== 'bloqueado' && (
                                                        <DropdownMenuItem onClick={() => newCode(u, false)}>
                                                            <KeyRound />
                                                            Gerar novo código
                                                        </DropdownMenuItem>
                                                    )}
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
                                                        Promover a Membro
                                                    </DropdownMenuItem>
                                                    {u.access_state !== 'bloqueado' && (
                                                        <>
                                                            <DropdownMenuSeparator />
                                                            <DropdownMenuItem
                                                                variant="destructive"
                                                                onClick={() => setBlocking(u)}
                                                            >
                                                                <Ban />
                                                                Bloquear acesso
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
                    <EmptyState
                        icon={HardHat}
                        title={employees.length ? 'Ninguém com esses filtros' : 'Nenhum funcionário'}
                    >
                        {employees.length
                            ? 'Limpe a busca ou escolha outro status.'
                            : 'Adicione as pessoas de campo, uma por uma ou colando da planilha.'}
                    </EmptyState>
                )}
            </div>
            <AddEmployees open={open} onOpenChange={setOpen} sheet={sheet} groups={groups} />
            <Codes codes={codes} skipped={skipped} onClose={() => setCodes(null)} />
            <AlertDialog open={!!blocking} onOpenChange={(o) => !o && setBlocking(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Bloquear o acesso de {blocking?.name}?</AlertDialogTitle>
                        <AlertDialogDescription>
                            A pessoa sai na hora de todos os aparelhos e não consegue entrar de novo até ser
                            desbloqueada. As mensagens enviadas continuam nos canais.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancelar</AlertDialogCancel>
                        <AlertDialogAction
                            variant="destructive"
                            onClick={() => (
                                router.post(`${path(blocking!)}/block`, {}, { preserveScroll: true }),
                                setBlocking(null)
                            )}
                        >
                            <Ban />
                            Bloquear
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    );
}
