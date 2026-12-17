import { useState, type ReactNode } from 'react';
import { useForm, usePage } from '@inertiajs/react';
import { Plus, Search } from 'lucide-react';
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
import { Input } from '@/components/ui/input';
import { Field } from '@/layouts/auth-layout';

interface Row {
    id: number;
    name: string;
    created_at: string;
    admins: string[];
    /** The e-mails whose admin invite still works. */
    pending_admins: string[];
}

interface Props {
    workspaces: Row[];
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
    const form = useForm({ name: '', admin_email: '' });

    return (
        <FormDialog
            title="Criar workspace"
            description="O administrador recebe um convite por e-mail, válido por 7 dias, e monta os canais e a equipe."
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
    const form = useForm({ email: '' });

    return (
        <FormDialog
            title="Convidar administrador"
            description={`A pessoa recebe um convite por e-mail, válido por 7 dias, para administrar ${workspace.name}.`}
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

export default function Workspaces() {
    const { workspaces } = usePage<Props>().props;
    const [creating, setCreating] = useState(false);
    const [inviting, setInviting] = useState<Row | null>(null);
    const [q, setQ] = useState('');
    const term = q.trim().toLowerCase();
    const list = workspaces.filter((w) =>
        [w.name, ...w.admins, ...w.pending_admins].some((text) => text.toLowerCase().includes(term)),
    );

    return (
        <div className="space-y-5 p-4 md:p-8">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-xl font-bold md:text-[22px]">Workspaces</h1>
                <Button onClick={() => setCreating(true)}>
                    <Plus />
                    Criar workspace
                </Button>
            </div>
            {workspaces.length === 0 ? (
                <p className="border-t py-6 text-muted-foreground">Nenhum workspace ainda.</p>
            ) : (
                <>
                    <div className="relative max-w-sm">
                        <Search className="absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            aria-label="Buscar workspace ou administrador"
                            placeholder="Buscar workspace ou administrador"
                            className="pl-8"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                        />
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
                                {list.map((w) => (
                                    <tr key={w.id} className="border-t">
                                        <td className="px-4 py-3 font-semibold break-words">{w.name}</td>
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
                                        <td className="px-4 whitespace-nowrap text-muted-foreground">
                                            {day(w.created_at)}
                                        </td>
                                        <td className="pr-3 text-right">
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                aria-label={`Convidar administrador para ${w.name}`}
                                                onClick={() => setInviting(w)}
                                            >
                                                Convidar administrador
                                            </Button>
                                        </td>
                                    </tr>
                                ))}
                                {list.length === 0 && (
                                    <tr className="border-t">
                                        <td colSpan={4} className="px-4 py-6 text-muted-foreground">
                                            Nenhum resultado para “{q.trim()}”.
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                </>
            )}
            {creating && <CreateWorkspace onClose={() => setCreating(false)} />}
            {inviting && <InviteAdmin workspace={inviting} onClose={() => setInviting(null)} />}
        </div>
    );
}
