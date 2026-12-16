import { useState, type ReactNode } from 'react';
import { router, useForm, usePage } from '@inertiajs/react';
import { LogOut, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Field, Logo } from '@/layouts/auth-layout';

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

    return (
        <div className="mx-auto min-h-dvh max-w-3xl space-y-8 p-4 md:p-8">
            <header className="flex items-center justify-between">
                <Logo />
                <Button variant="ghost" onClick={() => router.post('/logout')}>
                    <LogOut />
                    Sair
                </Button>
            </header>
            <main className="space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h1 className="text-2xl font-bold">Workspaces</h1>
                    <Button onClick={() => setCreating(true)}>
                        <Plus />
                        Criar workspace
                    </Button>
                </div>
                {workspaces.length === 0 ? (
                    <p className="border-t py-6 text-muted-foreground">Nenhum workspace ainda.</p>
                ) : (
                    <ul className="divide-y border-y">
                        {workspaces.map((w) => (
                            <li key={w.id} className="flex flex-wrap items-center justify-between gap-3 py-4">
                                <div className="min-w-0 flex-1 basis-60 space-y-0.5 break-words">
                                    <h2 className="font-semibold">{w.name}</h2>
                                    <p>
                                        {w.admins.length > 0
                                            ? `Administração: ${w.admins.join(', ')}`
                                            : 'Sem administrador'}
                                    </p>
                                    {w.pending_admins.length > 0 && (
                                        <p className="text-muted-foreground">
                                            Convite enviado a {w.pending_admins.join(', ')}
                                        </p>
                                    )}
                                    <p className="text-xs text-muted-foreground">Criado em {day(w.created_at)}</p>
                                </div>
                                <Button
                                    variant="outline"
                                    size="sm"
                                    aria-label={`Convidar administrador para ${w.name}`}
                                    onClick={() => setInviting(w)}
                                >
                                    Convidar administrador
                                </Button>
                            </li>
                        ))}
                    </ul>
                )}
            </main>
            {creating && <CreateWorkspace onClose={() => setCreating(false)} />}
            {inviting && <InviteAdmin workspace={inviting} onClose={() => setInviting(null)} />}
        </div>
    );
}
