import { useState } from 'react';
import { router, useForm, usePage } from '@inertiajs/react';
import { MoreHorizontal, Plus } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { FormDialog } from '@/components/form-dialog';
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
import { Field } from '@/components/field';
import { usePlatform } from '@/lib/platform';
import { locale, t } from '@/lang';

interface Row {
    id: number;
    name: string;
    suspended: boolean;
    created_at: string;
    admins: string[];
    pending_admins: string[];
}

interface Props {
    workspaces: Page<Row>;
    filters: { q: string; status: string };
    [key: string]: unknown;
}

const day = (at: string) => new Date(at).toLocaleDateString(locale, { day: 'numeric', month: 'long', year: 'numeric' });

function CreateWorkspace({ onClose }: { onClose: () => void }) {
    const { inviteDays } = usePlatform();
    const form = useForm({ name: '', admin_email: '' });

    return (
        <FormDialog
            title={t.platform.createWorkspace}
            description={t.platform.createDesc(t.common.days(inviteDays))}
            action={t.platform.createAndInvite}
            processing={form.processing}
            onSubmit={() => form.post('/superadmin/workspaces', { preserveScroll: true, onSuccess: onClose })}
            onClose={onClose}
        >
            <Field
                id="ws-name"
                label={t.common.workspaceName}
                autoFocus
                value={form.data.name}
                onChange={(e) => form.setData('name', e.target.value)}
                error={form.errors.name}
            />
            <Field
                id="ws-admin"
                label={t.common.adminEmail}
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
            title={t.platform.inviteAdmin}
            description={t.platform.inviteAdminDesc(t.common.days(inviteDays), workspace.name)}
            action={t.platform.sendInvite}
            processing={form.processing}
            onSubmit={() =>
                form.post(`/superadmin/workspaces/${workspace.id}/admins`, { preserveScroll: true, onSuccess: onClose })
            }
            onClose={onClose}
        >
            <Field
                id="admin-email"
                label={t.common.adminEmail}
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
    { value: 'active', label: t.platform.situations.active },
    { value: 'suspended', label: t.platform.situations.suspended },
    { value: 'no-admin', label: t.platform.situations.no_admin },
    { value: 'invited', label: t.platform.situations.pending },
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
                    {t.platform.createWorkspace}
                </Button>
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <SearchFilter label={t.platform.searchWorkspace} value={filters.q} onChange={(q) => filter({ q })} />
                <SelectFilter
                    label={t.platform.situation}
                    all={t.platform.allSituations}
                    options={STATUS}
                    value={filters.status}
                    onChange={(status) => filter({ status })}
                />
                <ExportButton path="/superadmin/workspaces/export" filters={filters} />
            </div>
            <div className="relative overflow-x-auto rounded-lg border bg-card">
                <table className="stack-table w-full text-left md:min-w-[720px]">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">Workspace</th>
                            <th className="px-4 font-semibold">{t.common.administration}</th>
                            <th className="px-4 font-semibold">{t.platform.createdOn}</th>
                            <th>
                                <span className="sr-only">{t.common.actions}</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {workspaces.data.map((w) => (
                            <tr key={w.id} className="border-t">
                                <td data-cell="main" className="px-4 py-3 break-words">
                                    <span className="mr-2 font-semibold">{w.name}</span>
                                    {w.suspended && <Badge variant="destructive">{t.platform.suspended}</Badge>}
                                </td>
                                <td className="px-4 py-3 break-words">
                                    {w.admins.length > 0 ? (
                                        w.admins.join(', ')
                                    ) : (
                                        <Badge variant="outline">{t.platform.noAdmin}</Badge>
                                    )}
                                    {w.pending_admins.length > 0 && (
                                        <p className="text-xs text-muted-foreground">
                                            {t.platform.invited(w.pending_admins.join(', '))}
                                        </p>
                                    )}
                                </td>
                                <td
                                    data-label={t.platform.createdOn}
                                    className="px-4 whitespace-nowrap text-muted-foreground"
                                >
                                    {day(w.created_at)}
                                </td>
                                <td data-cell="actions" className="pr-3 text-right">
                                    <DropdownMenu>
                                        <DropdownMenuTrigger
                                            render={
                                                <Button
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    aria-label={t.common.actionsFor(w.name)}
                                                />
                                            }
                                        >
                                            <MoreHorizontal />
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="end" className="w-auto max-w-80">
                                            {!w.suspended && (
                                                <DropdownMenuItem onClick={() => setInviting(w)}>
                                                    {t.platform.inviteAdmin}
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
                                                    {t.platform.cancelInvite(email)}
                                                </DropdownMenuItem>
                                            ))}
                                            <DropdownMenuSeparator />
                                            {w.suspended ? (
                                                <DropdownMenuItem
                                                    onClick={() =>
                                                        router.delete(`${path(w)}/suspension`, { preserveScroll: true })
                                                    }
                                                >
                                                    {t.platform.reactivate}
                                                </DropdownMenuItem>
                                            ) : (
                                                <DropdownMenuItem
                                                    variant="destructive"
                                                    onClick={() => setSuspending(w)}
                                                >
                                                    {t.platform.suspend}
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
                                    {filters.q || filters.status ? t.platform.noneFiltered : t.platform.none}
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
                        <AlertDialogTitle>{t.platform.suspendAsk(suspending?.name ?? '')}</AlertDialogTitle>
                        <AlertDialogDescription>{t.platform.suspendDesc}</AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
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
                            {t.platform.suspend}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    );
}
