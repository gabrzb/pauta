import { useState, type ReactNode } from 'react';
import { router, useForm, usePage } from '@inertiajs/react';
import { MoreHorizontal, Plus } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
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
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { ExportButton, Pager, SearchFilter, SelectFilter, useFilters, type Page } from '@/components/table-tools';
import { Field } from '@/layouts/auth-layout';
import { days, usePlatform } from '@/lib/platform';

interface Row {
    id: number;
    name: string;
    suspended: boolean;
    created_at: string;
    admins: string[];
    /** The e-mails whose admin invite still works. */
    pending_admins: string[];
}

interface Props {
    workspaces: Page<Row>;
    filters: { q: string; status: string };
    [key: string]: unknown;
}

const day = (at: string) =>
    new Date(at).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });

/** A dialog with one form; it closes by unmounting, so it always opens empty. */
function FormDialog(props: {
    title: string;
    description: string;
    action: string;
    processing: boolean;
    onSubmit: () => void;
    onClose: () => void;
    children: ReactNode;
}) {
    return (
        <Dialog open onOpenChange={(open) => !open && props.onClose()}>
            <DialogContent>
                <form
                    className="space-y-4"
                    noValidate
                    onSubmit={(e) => {
                        e.preventDefault();
                        props.onSubmit();
                    }}
                >
                    <DialogHeader>
                        <DialogTitle>{props.title}</DialogTitle>
                        <DialogDescription>{props.description}</DialogDescription>
                    </DialogHeader>
                    {props.children}
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={props.onClose}>
                            Cancelar
                        </Button>
                        <Button type="submit" disabled={props.processing}>
                            {props.action}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

function CreateWorkspace({ onClose }: { onClose: () => void }) {
    const { inviteDays } = usePlatform();
    const form = useForm({ name: '', admin_email: '' });

    return (
        <FormDialog
            title="Criar workspace"
            description={`O administrador recebe um convite por e-mail, válido por ${days(inviteDays)}, e monta os canais e a equipe.`}
            action="Criar e enviar convite"
            processing={form.processing}
            onSubmit={() => form.post('/superadmin/workspaces', { preserveScroll: true, onSuccess: onClose })}
            onClose={onClose}
        >
            <Field
                id="ws-name"
                label="Nome do workspace"
                autoFocus
                value={form.data.name}
                onChange={(e) => form.setData('name', e.target.value)}
                error={form.errors.name}
            />
            <Field
                id="ws-admin"
                label="E-mail do administrador"
                type="email"
                value={form.data.admin_email}
                onChange={(e) => form.setData('admin_email', e.target.value)}
                error={form.errors.admin_email}
            />
        </FormDialog>
    );
}

function InviteAdmin({ workspace, onClose }: { workspace: Row; onClose: () => void }) {
    const { inviteDays } = usePlatform();
    const form = useForm({ email: '' });

    return (
        <FormDialog
            title="Convidar administrador"
            description={`A pessoa recebe um convite por e-mail, válido por ${days(inviteDays)}, para administrar ${workspace.name}.`}
            action="Enviar convite"
            processing={form.processing}
            onSubmit={() =>
                form.post(`/superadmin/workspaces/${workspace.id}/admins`, { preserveScroll: true, onSuccess: onClose })
            }
            onClose={onClose}
        >
            <Field
                id="admin-email"
                label="E-mail do administrador"
                type="email"
                autoFocus
                value={form.data.email}
                onChange={(e) => form.setData('email', e.target.value)}
                error={form.errors.email}
            />
        </FormDialog>
    );
}

const STATUS = [
    { value: 'ativos', label: 'Ativos' },
    { value: 'suspensos', label: 'Suspensos' },
    { value: 'sem-admin', label: 'Sem administrador' },
    { value: 'convite', label: 'Com convite pendente' },
];

export default function Workspaces() {
    const { workspaces, filters } = usePage<Props>().props;
    const [creating, setCreating] = useState(false);
    const [inviting, setInviting] = useState<Row | null>(null);
    const [suspending, setSuspending] = useState<Row | null>(null);
    const filter = useFilters('/superadmin', filters);
    const path = (w: Row) => `/superadmin/workspaces/${w.id}`;

    return (
        <div className="space-y-5 p-4 md:p-8">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-xl font-bold md:text-[22px]">Workspaces</h1>
                <Button onClick={() => setCreating(true)}>
                    <Plus />
                    Criar workspace
                </Button>
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <SearchFilter
                    label="Buscar workspace, administrador ou convite"
                    value={filters.q}
                    onChange={(q) => filter({ q })}
                />
                <SelectFilter
                    label="Situação"
                    all="Situação: todas"
                    options={STATUS}
                    value={filters.status}
                    onChange={(status) => filter({ status })}
                />
                <ExportButton path="/superadmin/workspaces/export" filters={filters} />
            </div>
            <div className="relative overflow-x-auto rounded-lg border bg-card">
                <table className="w-full min-w-[720px] text-left">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">Workspace</th>
                            <th className="px-4 font-semibold">Administração</th>
                            <th className="px-4 font-semibold">Criado em</th>
                            <th>
                                <span className="sr-only">Ações</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {workspaces.data.map((w) => (
                            <tr key={w.id} className="border-t">
                                <td className="px-4 py-3 break-words">
                                    <span className="mr-2 font-semibold">{w.name}</span>
                                    {w.suspended && <Badge variant="destructive">Suspenso</Badge>}
                                </td>
                                <td className="px-4 py-3 break-words">
                                    {w.admins.length > 0 ? (
                                        w.admins.join(', ')
                                    ) : (
                                        <Badge variant="outline">Sem administrador</Badge>
                                    )}
                                    {w.pending_admins.length > 0 && (
                                        <p className="text-xs text-muted-foreground">
                                            Convite enviado a {w.pending_admins.join(', ')}
                                        </p>
                                    )}
                                </td>
                                <td className="px-4 whitespace-nowrap text-muted-foreground">{day(w.created_at)}</td>
                                <td className="pr-3 text-right">
                                    <DropdownMenu>
                                        <DropdownMenuTrigger
                                            render={
                                                <Button
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    aria-label={`Ações para ${w.name}`}
                                                />
                                            }
                                        >
                                            <MoreHorizontal />
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="end" className="w-auto max-w-80">
                                            {!w.suspended && (
                                                <DropdownMenuItem onClick={() => setInviting(w)}>
                                                    Convidar administrador
                                                </DropdownMenuItem>
                                            )}
                                            {w.pending_admins.map((email) => (
                                                <DropdownMenuItem
                                                    key={email}
                                                    onClick={() =>
                                                        router.delete(`${path(w)}/admins`, {
                                                            data: { email },
                                                            preserveScroll: true,
                                                        })
                                                    }
                                                >
                                                    Cancelar convite de {email}
                                                </DropdownMenuItem>
                                            ))}
                                            <DropdownMenuSeparator />
                                            {w.suspended ? (
                                                <DropdownMenuItem
                                                    onClick={() =>
                                                        router.delete(`${path(w)}/suspension`, { preserveScroll: true })
                                                    }
                                                >
                                                    Reativar workspace
                                                </DropdownMenuItem>
                                            ) : (
                                                <DropdownMenuItem
                                                    variant="destructive"
                                                    onClick={() => setSuspending(w)}
                                                >
                                                    Suspender workspace
                                                </DropdownMenuItem>
                                            )}
                                        </DropdownMenuContent>
                                    </DropdownMenu>
                                </td>
                            </tr>
                        ))}
                        {workspaces.data.length === 0 && (
                            <tr className="border-t">
                                <td colSpan={4} className="px-4 py-6 text-muted-foreground">
                                    {filters.q || filters.status
                                        ? 'Nenhum workspace com esses filtros.'
                                        : 'Nenhum workspace ainda.'}
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pager page={workspaces} />
            {creating && <CreateWorkspace onClose={() => setCreating(false)} />}
            {inviting && <InviteAdmin workspace={inviting} onClose={() => setInviting(null)} />}
            <AlertDialog open={!!suspending} onOpenChange={(open) => !open && setSuspending(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Suspender {suspending?.name}?</AlertDialogTitle>
                        <AlertDialogDescription>
                            Ninguém consegue entrar, nem os administradores, e os convites param de funcionar. Nada é
                            apagado, e você pode reativar quando quiser.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancelar</AlertDialogCancel>
                        <AlertDialogAction
                            variant="destructive"
                            onClick={() =>
                                suspending &&
                                router.post(
                                    `${path(suspending)}/suspension`,
                                    {},
                                    { preserveScroll: true, onSuccess: () => setSuspending(null) },
                                )
                            }
                        >
                            Suspender workspace
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    );
}
